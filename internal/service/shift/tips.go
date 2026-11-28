package shift

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/shift"
	"github.com/mez-pos/mez/internal/domain/tips"
)

// The tip pool's refusals (ADR-101).
var (
	ErrAlreadyPooled = errors.New("the shift's tips are already pooled")
	ErrNotStaff      = errors.New("not a staff member at this venue")
)

// The venue settings a pool reads. Unset, the rule is even and every role
// weighs 1.
const (
	SettingTipRule        = "tips.rule"         // even, hours or role_weight
	SettingTipRoleWeights = "tips.role_weights" // JSON: {"manager": 2, "cashier": 1}
)

// TipMember is one staff member's line of the tip report: what they took
// on their own tenders, and their share of the pool.
type TipMember struct {
	StaffID  int64        `json:"id"`
	PublicID string       `json:"staff_id"`
	Name     string       `json:"name"`
	Role     string       `json:"role"`
	InPool   bool         `json:"in_pool"`
	Minutes  int64        `json:"minutes"`
	Weight   int64        `json:"weight"`
	Taken    money.Amount `json:"taken"`
	Share    money.Amount `json:"share"`
}

// TipPool is a shift's tips: the pool, the rule, and each person. Before
// it is pooled it is a preview: the members suggested are everyone who
// took a tip or worked an order in the shift, but for those whose role
// weighs 0 under role weight, shared by the rule as far as the rule can go
// without hours.
type TipPool struct {
	ShiftID  int64        `json:"shift_id"`
	Pooled   bool         `json:"pooled"`
	Rule     tips.Rule    `json:"rule"`
	Total    money.Amount `json:"total"`
	Members  []TipMember  `json:"members"`
	PooledBy int64        `json:"pooled_by,omitempty"`
	PooledAt time.Time    `json:"pooled_at,omitempty"`
	// Problem says why the preview has no shares yet: "hours" needs them.
	Problem string `json:"problem,omitempty"`
	// TradingDay is the shift's, so the Tips page says which day it is for
	// (EB-19, Phase 20 Task 49e2, ADR-679). Not kept with a pool: read from
	// the shift each time.
	TradingDay string `json:"trading_day,omitempty"`
}

// PoolMember is someone put in the pool, by their public staff ID, and
// their time.
type PoolMember struct {
	Staff   string `json:"staff_id"`
	Minutes int64  `json:"minutes"`
}

// Tips is a shift's tip pool: as pooled, or a preview.
func (s *Service) Tips(ctx context.Context, venueID, shiftID int64) (TipPool, error) {
	q := s.db.Queries()
	row, err := shiftAt(ctx, q, venueID, shiftID)
	if err != nil {
		return TipPool{}, err
	}
	if stored, ok, err := storedPool(ctx, q, row.ID); err != nil || ok {
		return onDay(stored, err, row.TradingDay)
	}
	in, err := tipInputs(ctx, q, venueID, row.ID)
	if err != nil {
		return TipPool{}, err
	}
	// Someone whose role weighs 0 takes no share by the venue's rule, so is
	// not suggested (Phase 20 Task 52); one who took a tip is still listed.
	// Nobody worked, nobody is suggested and there is nothing to say; all
	// left out at 0, the preview says why and lists the takers.
	var suggested []PoolMember
	for _, id := range in.worked {
		if in.rule == tips.ByRoleWeight && in.weightOf(in.staff[id].RoleName) == 0 {
			continue
		}
		suggested = append(suggested, PoolMember{Staff: in.staff[id].PublicID})
	}
	if suggested == nil && len(in.worked) > 0 {
		suggested = []PoolMember{}
	}
	pool, err := in.preview(row.ID, suggested)
	return onDay(pool, err, row.TradingDay)
}

// onDay is a pool with its shift's trading day on it; an error as it is.
func onDay(p TipPool, err error, day string) (TipPool, error) {
	if err == nil {
		p.TradingDay = day
	}
	return p, err
}

// preview is the split for the people suggested, or, where it cannot be
// made yet (hours not entered; under Kept, tips that come to below nothing),
// the people and what they took with why. It never splits again to say so:
// a split that failed once fails the same way (Phase 19 Task 18c2).
func (in tipInput) preview(shiftID int64, suggested []PoolMember) (TipPool, error) {
	pool, err := in.pool(shiftID, suggested)
	if !errors.Is(err, tips.ErrInvalidPool) {
		return pool, err
	}
	total, terr := in.total()
	if terr != nil {
		return TipPool{}, terr
	}
	listed := suggested
	if in.rule == tips.Kept {
		listed = in.takers()
	}
	return TipPool{
		ShiftID: shiftID, Rule: in.rule, Total: total, Members: in.members(listed, nil),
		Problem: strings.TrimPrefix(err.Error(), tips.ErrInvalidPool.Error()+": "),
	}, nil
}

// PreviewTips is the split for these members, worked out and not
// recorded: what Pool would give, so a screen shows the server's shares
// before anyone commits to them. A shift already pooled answers with its
// pool.
func (s *Service) PreviewTips(ctx context.Context, venueID, shiftID int64, members []PoolMember) (TipPool, error) {
	q := s.db.Queries()
	row, err := shiftAt(ctx, q, venueID, shiftID)
	if err != nil {
		return TipPool{}, err
	}
	if stored, ok, err := storedPool(ctx, q, row.ID); err != nil || ok {
		return onDay(stored, err, row.TradingDay)
	}
	in, err := tipInputs(ctx, q, venueID, row.ID)
	if err != nil {
		return TipPool{}, err
	}
	pool, err := in.pool(row.ID, members)
	return onDay(pool, err, row.TradingDay)
}

// PoolTips splits a closed shift's tips among the members by the venue's
// rule, and records it. It is done once; the same pool retried by the same
// person gets it back, anything else is ErrAlreadyPooled.
func (s *Service) PoolTips(ctx context.Context, meta Meta, shiftID int64, members []PoolMember) (TipPool, error) {
	if err := meta.validate(); err != nil {
		return TipPool{}, err
	}
	now := s.clock.Now().UTC()
	err := s.db.WriteTx(ctx, func(q *gen.Queries) error {
		row, err := shiftAt(ctx, q, meta.VenueID, shiftID)
		if err != nil {
			return err
		}
		if shift.Status(row.Status) != shift.StatusClosed {
			return fmt.Errorf("%w: %s", ErrShiftStillOpen, row.PublicID)
		}
		in, err := tipInputs(ctx, q, meta.VenueID, row.ID)
		if err != nil {
			return err
		}
		if stored, ok, err := storedPool(ctx, q, row.ID); err != nil {
			return err
		} else if ok {
			// Under Kept the rule chose the members, so the same person retrying
			// is the same pool whoever they name.
			if stored.PooledBy == meta.ActorID && (stored.Rule == tips.Kept || samePool(stored, members)) {
				return nil
			}
			return fmt.Errorf("%w: %s", ErrAlreadyPooled, row.PublicID)
		}
		pool, err := in.pool(row.ID, members)
		if err != nil {
			return err
		}
		pool.Pooled, pool.PooledBy, pool.PooledAt = true, meta.ActorID, now
		body, err := json.Marshal(pool)
		if err != nil {
			return fmt.Errorf("encoding the tip pool: %w", err)
		}
		return q.CreateTipPool(ctx, gen.CreateTipPoolParams{
			ShiftID: row.ID, Rule: string(pool.Rule), Total: pool.Total.Minor, Body: string(body), PooledBy: meta.ActorID, PooledAt: now,
		})
	})
	if err != nil {
		return TipPool{}, fmt.Errorf("pooling the tips: %w", err)
	}
	s.onChange(meta.VenueID)
	return s.Tips(ctx, meta.VenueID, shiftID)
}

// tipInputs is what a pool is made from: the tips taken, the venue's rule
// and weights, and who's who.
type tipInput struct {
	currency string
	rule     tips.Rule
	weights  map[string]int64
	taken    map[int64]money.Amount
	staff    map[int64]gen.StaffRolesForVenueRow
	byPublic map[string]int64
	worked   []int64 // who took a tip or worked an order in the shift, by ID
}

func tipInputs(ctx context.Context, q *gen.Queries, venueID, shiftID int64) (tipInput, error) {
	v, err := venueOf(ctx, q, venueID)
	if err != nil {
		return tipInput{}, err
	}
	in := tipInput{currency: v.currency, staff: map[int64]gen.StaffRolesForVenueRow{}, byPublic: map[string]int64{}}
	if in.rule, in.weights, err = tipSettings(ctx, q, venueID); err != nil {
		return tipInput{}, err
	}
	orders, err := stampedOrders(ctx, q, shiftID)
	if err != nil {
		return tipInput{}, err
	}
	if in.taken, err = tips.Taken(v.currency, shiftID, orders); err != nil {
		return tipInput{}, err
	}
	rows, err := q.StaffRolesForVenue(ctx, venueID)
	if err != nil {
		return tipInput{}, fmt.Errorf("reading the staff: %w", err)
	}
	for _, r := range rows {
		in.staff[r.ID] = r
		in.byPublic[r.PublicID] = r.ID
	}
	for id := range in.taken {
		in.worked = append(in.worked, id)
	}
	for _, events := range orders {
		for _, se := range events {
			if se.ShiftID == shiftID && se.Event.ActorID > 0 {
				in.worked = append(in.worked, se.Event.ActorID)
			}
		}
	}
	slices.Sort(in.worked)
	in.worked = slices.Compact(in.worked)
	in.worked = slices.DeleteFunc(in.worked, func(id int64) bool { _, ok := in.staff[id]; return !ok })
	return in, nil
}

// total is every tip taken in the shift: the pool.
func (in tipInput) total() (money.Amount, error) {
	total, err := money.New(0, in.currency)
	if err != nil {
		return money.Amount{}, err
	}
	for _, t := range in.taken {
		if total, err = total.Add(t); err != nil {
			return money.Amount{}, err
		}
	}
	return total, nil
}

// pool splits the tips taken among members. Everyone who took a tip is on
// the report, in the pool or not.
func (in tipInput) pool(shiftID int64, members []PoolMember) (TipPool, error) {
	total, err := in.total()
	if err != nil {
		return TipPool{}, err
	}
	out := TipPool{ShiftID: shiftID, Rule: in.rule, Total: total}
	if in.rule == tips.Kept {
		// Each keeps their own: the members are whoever took a tip, whoever was asked for.
		members = in.takers()
	}
	if members == nil {
		return out, nil
	}
	split := make([]tips.Member, len(members))
	for i, m := range members {
		id, ok := in.byPublic[m.Staff]
		if !ok {
			return TipPool{}, fmt.Errorf("%w: %q", ErrNotStaff, m.Staff)
		}
		split[i] = tips.Member{StaffID: id, Minutes: m.Minutes, Weight: in.weightOf(in.staff[id].RoleName), Taken: in.taken[id]}
	}
	shares, err := tips.Split(total, in.rule, split)
	if err != nil {
		return TipPool{}, err
	}
	out.Members = in.members(members, shares)
	return out, nil
}

// members is the report's lines: the pool's members with their shares,
// then anyone who took a tip and is not in it. A payment whose tip was
// nothing is not a tip taken (Phase 19 Task 18c2).
func (in tipInput) members(members []PoolMember, shares []tips.Share) []TipMember {
	zero := money.Amount{Currency: in.currency}
	line := func(id, minutes int64, pooled bool) TipMember {
		r := in.staff[id]
		taken, ok := in.taken[id]
		if !ok {
			taken = zero
		}
		return TipMember{
			StaffID: id, PublicID: r.PublicID, Name: r.Name, Role: r.RoleName, InPool: pooled, Minutes: minutes,
			Weight: in.weightOf(r.RoleName), Taken: taken, Share: zero,
		}
	}
	out := []TipMember{}
	for i, m := range members {
		l := line(in.byPublic[m.Staff], m.Minutes, true)
		if i < len(shares) {
			l.Share = shares[i].Share
		}
		out = append(out, l)
	}
	for _, id := range slices.Sorted(maps.Keys(in.taken)) {
		if in.taken[id].Minor == 0 {
			continue
		}
		if !slices.ContainsFunc(members, func(m PoolMember) bool { return in.byPublic[m.Staff] == id }) {
			out = append(out, line(id, 0, false))
		}
	}
	return out
}

// takers is everyone whose own payments carried a tip that still stands, by
// ID, as the members Kept gives their own to. Never nil: with no tips it is
// nobody. A taker not on the venue's staff (none can be: a guest's payment
// carries no tip, and staff are never deleted) is left out, and the split
// then refuses, its shares short of the pool, rather than giving it to
// nobody.
func (in tipInput) takers() []PoolMember {
	out := []PoolMember{}
	for _, id := range slices.Sorted(maps.Keys(in.taken)) {
		r, ok := in.staff[id]
		if ok && in.taken[id].Minor != 0 {
			out = append(out, PoolMember{Staff: r.PublicID})
		}
	}
	return out
}

func (in tipInput) weightOf(role string) int64 {
	if w, ok := in.weights[role]; ok {
		return w
	}
	return 1
}

func tipSettings(ctx context.Context, q *gen.Queries, venueID int64) (tips.Rule, map[string]int64, error) {
	rule := tips.Even
	row, err := q.Setting(ctx, gen.SettingParams{VenueID: venueID, Key: SettingTipRule})
	switch {
	case err == nil:
		rule = tips.Rule(strings.TrimSpace(row.Value))
		if !slices.Contains(tips.Rules(), rule) {
			return "", nil, fmt.Errorf("%w: %s is %q, not one of %v", ErrVenueConfig, SettingTipRule, row.Value, tips.Rules())
		}
	case !errors.Is(err, sql.ErrNoRows):
		return "", nil, fmt.Errorf("reading %s: %w", SettingTipRule, err)
	}
	weights := map[string]int64{}
	row, err = q.Setting(ctx, gen.SettingParams{VenueID: venueID, Key: SettingTipRoleWeights})
	switch {
	case err == nil:
		if err := json.Unmarshal([]byte(row.Value), &weights); err != nil {
			return "", nil, fmt.Errorf("%w: %s is not a JSON object of role weights: %v", ErrVenueConfig, SettingTipRoleWeights, err)
		}
		for role, w := range weights {
			if w < 0 || w > tips.MaxWeight {
				return "", nil, fmt.Errorf("%w: %s gives %q a weight of %d, not 0 to %d", ErrVenueConfig, SettingTipRoleWeights, role, w, tips.MaxWeight)
			}
		}
	case !errors.Is(err, sql.ErrNoRows):
		return "", nil, fmt.Errorf("reading %s: %w", SettingTipRoleWeights, err)
	}
	return rule, weights, nil
}

func storedPool(ctx context.Context, q *gen.Queries, shiftID int64) (TipPool, bool, error) {
	row, err := q.TipPool(ctx, shiftID)
	if errors.Is(err, sql.ErrNoRows) {
		return TipPool{}, false, nil
	}
	if err != nil {
		return TipPool{}, false, fmt.Errorf("reading shift %d's tip pool: %w", shiftID, err)
	}
	var p TipPool
	if err := json.Unmarshal([]byte(row.Body), &p); err != nil {
		return TipPool{}, false, fmt.Errorf("decoding shift %d's tip pool: %w", shiftID, err)
	}
	return p, true, nil
}

// samePool reports whether members are the stored pool's, in order.
func samePool(p TipPool, members []PoolMember) bool {
	var in []PoolMember
	for _, m := range p.Members {
		if m.InPool {
			in = append(in, PoolMember{Staff: m.PublicID, Minutes: m.Minutes})
		}
	}
	return slices.Equal(in, members)
}
