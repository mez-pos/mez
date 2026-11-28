package shift

import (
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tips"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// withRoles names staff 1 to 3 with roles: Asha (cashier), Priya
// (manager), Ravi (cashier).
func withRoles(t *testing.T, f *fixture) {
	t.Helper()
	err := f.db.WriteTx(ctx, func(q *gen.Queries) error {
		roles := map[string]int64{}
		for _, name := range []string{"cashier", "manager"} {
			r, err := q.CreateRole(ctx, gen.CreateRoleParams{VenueID: 1, Name: name, Permissions: "[]", CreatedAt: start})
			if err != nil {
				return err
			}
			roles[name] = r.ID
		}
		for _, s := range []struct{ name, role string }{{"Asha", "cashier"}, {"Priya", "manager"}, {"Ravi", "cashier"}} {
			if _, err := q.CreateStaff(ctx, gen.CreateStaffParams{
				PublicID: "stf_" + s.name + "0001", VenueID: 1, RoleID: roles[s.role], Name: s.name, PinHash: "x", Active: true, CreatedAt: start, UpdatedAt: start,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func setting(t *testing.T, f *fixture, key, value string) {
	t.Helper()
	err := f.db.WriteTx(ctx, func(q *gen.Queries) error {
		return q.SetSetting(ctx, gen.SetSettingParams{VenueID: 1, Key: key, Value: value, UpdatedAt: start})
	})
	if err != nil {
		t.Fatal(err)
	}
}

// tippedDay is a shift in which Ravi (3) takes a 50.00 cash tip and Priya
// (2) a 20.00 card tip, and a 10.00 tip Ravi took is voided with its
// payment.
func tippedDay(t *testing.T) (*fixture, Shift) {
	t.Helper()
	f := newFixture(t)
	withRoles(t, f)
	w := newTillFor(t, f)
	open := must(f.svc.Open(ctx, cashier, float(t, 0)))
	w.sale(45000, cash(45000, 5000))

	priya := svcorder.Meta{VenueID: 1, ActorID: 2, DeviceID: 7}
	res := must(w.orders.Open(ctx, priya, svcorder.OpenOrder{Channel: order.ChannelCounter, Covers: 1}))
	must(w.orders.AddLine(ctx, priya, res.OrderID, svcorder.AddLine{ItemID: 1, Name: "Thali", Qty: 1, UnitPrice: inr(30000), Station: "kitchen"}))
	must(w.orders.TenderPayment(ctx, priya, res.OrderID, svcorder.TenderPayment{Method: order.PaymentCard, Amount: inr(30000), Tip: inr(2000)}))

	voided, _ := w.sale(10000)
	half := must(w.orders.TenderPayment(ctx, seller, voided, svcorder.TenderPayment{Method: order.PaymentCash, Amount: inr(5000), Tip: inr(1000)}))
	must(w.orders.VoidPayment(ctx, seller, voided, svcorder.VoidPayment{PaymentID: half.Events[0].Seq, Reason: "wrong bill", AuthorisedBy: 2}))
	return f, open
}

func member(p TipPool, id int64) TipMember {
	for _, m := range p.Members {
		if m.StaffID == id {
			return m
		}
	}
	return TipMember{}
}

func TestATipPoolSplitsEvenlyByDefault(t *testing.T) {
	f, open := tippedDay(t)

	preview := must(f.svc.Tips(ctx, 1, open.ID))
	if preview.Pooled || preview.Rule != tips.Even || preview.Total != inr(7000) || preview.Problem != "" || preview.TradingDay != open.TradingDay {
		t.Fatalf("preview = %+v", preview)
	}
	if len(preview.Members) != 2 || member(preview, 2).Share != inr(3500) || member(preview, 3).Share != inr(3500) {
		t.Errorf("preview members = %+v, want Priya and Ravi at 35.00 each", preview.Members)
	}
	if _, err := f.svc.PoolTips(ctx, cashier, open.ID, []PoolMember{{Staff: "stf_Priya0001"}}); !errors.Is(err, ErrShiftStillOpen) {
		t.Errorf("pooling an open shift: err = %v, want ErrShiftStillOpen", err)
	}

	closeExact(t, f, cashier, open.ID)
	manager := Meta{VenueID: 1, ActorID: 2}
	everyone := []PoolMember{{Staff: "stf_Asha0001"}, {Staff: "stf_Priya0001"}, {Staff: "stf_Ravi0001"}}
	peek := must(f.svc.PreviewTips(ctx, 1, open.ID, everyone))
	if peek.Pooled || member(peek, 1).Share != inr(2334) {
		t.Errorf("the preview for everyone = %+v", peek)
	}
	if again := must(f.svc.Tips(ctx, 1, open.ID)); again.Pooled {
		t.Error("a preview was recorded")
	}
	pool := must(f.svc.PoolTips(ctx, manager, open.ID, everyone))
	if !pool.Pooled || pool.PooledBy != 2 || pool.Total != inr(7000) {
		t.Fatalf("pool = %+v", pool)
	}
	// 70.00 three ways: 23.34, 23.33, 23.33.
	wants := []struct {
		id           int64
		name, role   string
		taken, share int64
	}{
		{1, "Asha", "cashier", 0, 2334},
		{2, "Priya", "manager", 2000, 2333},
		{3, "Ravi", "cashier", 5000, 2333},
	}
	sum := int64(0)
	for _, w := range wants {
		m := member(pool, w.id)
		if m.Name != w.name || m.Role != w.role || !m.InPool || m.Taken != inr(w.taken) || m.Share != inr(w.share) {
			t.Errorf("staff %d = %+v, want %+v", w.id, m, w)
		}
		sum += m.Share.Minor
	}
	if sum != pool.Total.Minor {
		t.Errorf("the shares come to %d, the pool is %d", sum, pool.Total.Minor)
	}

	if _, err := f.svc.PoolTips(ctx, manager, open.ID, everyone); err != nil {
		t.Errorf("the same pool retried: %v", err)
	}
	if _, err := f.svc.PoolTips(ctx, manager, open.ID, everyone[1:]); !errors.Is(err, ErrAlreadyPooled) {
		t.Errorf("a second, different pool: err = %v, want ErrAlreadyPooled", err)
	}
	if again := must(f.svc.Tips(ctx, 1, open.ID)); !again.Pooled || member(again, 1).Share != inr(2334) || member(again, 2).PublicID != "stf_Priya0001" {
		t.Errorf("reading the pool back = %+v", again)
	}

	// Each answer names the shift's trading day, so the Tips page can say
	// which day it is for (EB-19, Phase 20 Task 49e2, ADR-679).
	if again := must(f.svc.Tips(ctx, 1, open.ID)); again.TradingDay != open.TradingDay || open.TradingDay == "" {
		t.Errorf("the pool's day %q, the shift's %q", again.TradingDay, open.TradingDay)
	}
	if p := must(f.svc.PreviewTips(ctx, 1, open.ID, everyone)); p.TradingDay != open.TradingDay {
		t.Errorf("a pooled shift's preview's day %q, want %q", p.TradingDay, open.TradingDay)
	}
	// The day is read from the shift each time, never kept with the pool, so the two cannot disagree.
	var body string
	if err := f.db.Writer().QueryRowContext(ctx, `SELECT body FROM tip_pools WHERE shift_id = ?`, open.ID).Scan(&body); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(body, "trading_day") {
		t.Errorf("the stored pool keeps a day: %s", body)
	}

	// Tips never touch the sales: the report sells 450 + 300 + 100.
	z := must(f.svc.ZReportForShift(ctx, 1, open.ID))
	if z.Document.Report.Sales.Total != inr(75000) || z.Document.Report.Tips != inr(7000) {
		t.Errorf("sales %s, tips %s; want 750.00 sold and 70.00 in tips apart", z.Document.Report.Sales.Total, z.Document.Report.Tips)
	}
}

func TestATipPoolByHours(t *testing.T) {
	f, open := tippedDay(t)
	setting(t, f, SettingTipRule, "hours")

	preview := must(f.svc.Tips(ctx, 1, open.ID))
	if preview.Rule != tips.ByHours || preview.Problem == "" || len(preview.Members) != 2 || member(preview, 3).Taken != inr(5000) {
		t.Errorf("preview = %+v; want the takers listed and a note that hours are needed", preview)
	}
	closeExact(t, f, cashier, open.ID)
	if _, err := f.svc.PoolTips(ctx, cashier, open.ID, []PoolMember{{Staff: "stf_Priya0001", Minutes: 480}, {Staff: "stf_Ravi0001"}}); !errors.Is(err, tips.ErrInvalidPool) {
		t.Errorf("Ravi with no hours: err = %v, want ErrInvalidPool", err)
	}
	// Ravi pooled 8 hours, Priya 4: two thirds and a third.
	pool := must(f.svc.PoolTips(ctx, cashier, open.ID, []PoolMember{{Staff: "stf_Ravi0001", Minutes: 480}, {Staff: "stf_Priya0001", Minutes: 240}}))
	if member(pool, 3).Share != inr(4667) || member(pool, 2).Share != inr(2333) || member(pool, 3).Minutes != 480 {
		t.Errorf("pool = %+v, want 46.67 and 23.33", pool.Members)
	}
}

func TestATipPoolByRoleWeight(t *testing.T) {
	f, open := tippedDay(t)
	setting(t, f, SettingTipRule, "role_weight")
	setting(t, f, SettingTipRoleWeights, `{"manager": 2}`)
	closeExact(t, f, cashier, open.ID)
	// Priya weighs 2, Asha and Ravi 1: 35.00, 17.50, 17.50.
	pool := must(f.svc.PoolTips(ctx, cashier, open.ID, []PoolMember{{Staff: "stf_Asha0001"}, {Staff: "stf_Priya0001"}, {Staff: "stf_Ravi0001"}}))
	if member(pool, 2).Share != inr(3500) || member(pool, 2).Weight != 2 || member(pool, 1).Share != inr(1750) || member(pool, 3).Share != inr(1750) {
		t.Errorf("pool = %+v", pool.Members)
	}
}

// TestARoleWeighedZeroIsLeftOutOfThePool (Phase 20 Task 52, EC-15): a role
// at 0 is how a venue leaves its managers out by rule. The preview does not
// suggest them; one who took a tip is on the report with it, out of the
// pool. Put in by hand they take nothing, and a pool of only them is
// refused: the tips would go to nobody.
func TestARoleWeighedZeroIsLeftOutOfThePool(t *testing.T) {
	f, open := tippedDay(t)
	setting(t, f, SettingTipRule, "role_weight")
	setting(t, f, SettingTipRoleWeights, `{"manager": 0}`)

	preview := must(f.svc.Tips(ctx, 1, open.ID))
	priya, ravi := member(preview, 2), member(preview, 3)
	if preview.Problem != "" || len(preview.Members) != 2 {
		t.Fatalf("preview = %+v", preview)
	}
	if priya.InPool || priya.Weight != 0 || priya.Taken != inr(2000) || priya.Share != inr(0) {
		t.Errorf("Priya, a manager at 0, in the preview = %+v; want out of the pool with what she took", priya)
	}
	if !ravi.InPool || ravi.Weight != 1 || ravi.Share != inr(7000) {
		t.Errorf("Ravi in the preview = %+v; want in, with the whole pool", ravi)
	}

	closeExact(t, f, cashier, open.ID)
	manager := Meta{VenueID: 1, ActorID: 2}
	if _, err := f.svc.PoolTips(ctx, manager, open.ID, []PoolMember{{Staff: "stf_Priya0001"}}); !errors.Is(err, tips.ErrInvalidPool) {
		t.Errorf("a pool of only a role at 0: err = %v, want ErrInvalidPool", err)
	}
	pool := must(f.svc.PoolTips(ctx, manager, open.ID, []PoolMember{{Staff: "stf_Asha0001"}, {Staff: "stf_Priya0001"}, {Staff: "stf_Ravi0001"}}))
	if p := member(pool, 2); !p.InPool || p.Weight != 0 || p.Share != inr(0) || p.Taken != inr(2000) {
		t.Errorf("Priya put in = %+v; want in the pool, weighing 0, with no share", p)
	}
	if member(pool, 1).Share != inr(3500) || member(pool, 3).Share != inr(3500) {
		t.Errorf("pool = %+v; want Asha and Ravi at 35.00 each", pool.Members)
	}
}

// A shift whose only people weigh 0 suggests nobody, and says why there is
// no split yet; its takers are still listed.
func TestAPreviewOfOnlyRolesAtZero(t *testing.T) {
	f, open := tippedDay(t)
	setting(t, f, SettingTipRule, "role_weight")
	setting(t, f, SettingTipRoleWeights, `{"manager": 0, "cashier": 0}`)
	preview := must(f.svc.Tips(ctx, 1, open.ID))
	if preview.Problem == "" || len(preview.Members) != 2 || member(preview, 2).InPool || member(preview, 3).InPool || member(preview, 3).Taken != inr(5000) {
		t.Errorf("preview = %+v; want the takers listed out of the pool, and why", preview)
	}
}

// A shift nobody worked suggests nobody and has nothing to say about it,
// under any rule: only one whose people were all left out at 0 says why.
func TestAPreviewOfAShiftNobodyWorked(t *testing.T) {
	f := newFixture(t)
	withRoles(t, f)
	open := must(f.svc.Open(ctx, cashier, float(t, 0)))
	for _, rule := range []string{"even", "hours", "role_weight"} {
		setting(t, f, SettingTipRule, rule)
		setting(t, f, SettingTipRoleWeights, `{"manager": 0}`)
		if p := must(f.svc.Tips(ctx, 1, open.ID)); p.Problem != "" || len(p.Members) != 0 {
			t.Errorf("%s: preview = %+v, want nobody and no problem", rule, p)
		}
	}
}

// Someone who took a tip and is left out of the pool is still on the
// report, with what they took and no share.
func TestATakerLeftOutIsStillOnTheReport(t *testing.T) {
	f, open := tippedDay(t)
	closeExact(t, f, cashier, open.ID)
	pool := must(f.svc.PoolTips(ctx, cashier, open.ID, []PoolMember{{Staff: "stf_Ravi0001"}}))
	priya := member(pool, 2)
	if priya.InPool || priya.Taken != inr(2000) || priya.Share != inr(0) || member(pool, 3).Share != inr(7000) {
		t.Errorf("pool = %+v", pool.Members)
	}
}

func TestTipPoolRefusals(t *testing.T) {
	f, open := tippedDay(t)
	closeExact(t, f, cashier, open.ID)
	tests := []struct {
		name    string
		members []PoolMember
		want    error
	}{
		{"nobody", []PoolMember{}, tips.ErrInvalidPool},
		{"a stranger", []PoolMember{{Staff: "stf_NOBODY01"}}, ErrNotStaff},
		{"someone twice", []PoolMember{{Staff: "stf_Priya0001"}, {Staff: "stf_Priya0001"}}, tips.ErrInvalidPool},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := f.svc.PoolTips(ctx, cashier, open.ID, tt.members); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
	for _, s := range []struct{ key, value string }{
		{SettingTipRule, "coin_toss"},
		{SettingTipRoleWeights, "heavy"},
		{SettingTipRoleWeights, `{"manager": -1}`},
		{SettingTipRoleWeights, `{"manager": 101}`},
	} {
		setting(t, f, s.key, s.value)
		if _, err := f.svc.Tips(ctx, 1, open.ID); !errors.Is(err, ErrVenueConfig) {
			t.Errorf("%s = %q: err = %v, want ErrVenueConfig", s.key, s.value, err)
		}
		setting(t, f, SettingTipRule, "even")
		setting(t, f, SettingTipRoleWeights, "{}")
	}
}

func TestATipPoolCannotBeRewritten(t *testing.T) {
	f, open := tippedDay(t)
	closeExact(t, f, cashier, open.ID)
	must(f.svc.PoolTips(ctx, cashier, open.ID, []PoolMember{{Staff: "stf_Ravi0001"}}))
	for _, stmt := range []string{"UPDATE tip_pools SET total = 0", "DELETE FROM tip_pools"} {
		err := f.db.Tx(ctx, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, stmt)
			return err
		})
		if err == nil {
			t.Errorf("the database let %q through", stmt)
		}
	}
}

// Kept by whoever took them (Phase 19 Task 18c2): each keeps the tips on
// their own payments. The rule decides who is in, not the request.
func TestATipPoolKeptByWhoeverTookThem(t *testing.T) {
	f, open := tippedDay(t)
	setting(t, f, SettingTipRule, "kept")

	preview := must(f.svc.Tips(ctx, 1, open.ID))
	if preview.Rule != tips.Kept || preview.Problem != "" || preview.Total != inr(7000) || len(preview.Members) != 2 {
		t.Fatalf("preview = %+v; want Priya and Ravi, and no problem", preview)
	}
	if member(preview, 3).Share != inr(5000) || member(preview, 2).Share != inr(2000) || !member(preview, 3).InPool {
		t.Errorf("preview members = %+v; want Ravi 50.00 and Priya 20.00, each what they took", preview.Members)
	}

	closeExact(t, f, cashier, open.ID)
	// Asha sent in and Ravi left out: Asha took nothing, Ravi took 50.00.
	asked := []PoolMember{{Staff: "stf_Asha0001"}, {Staff: "stf_Priya0001"}}
	pool := must(f.svc.PoolTips(ctx, cashier, open.ID, asked))
	if !pool.Pooled || len(pool.Members) != 2 || member(pool, 1).StaffID != 0 {
		t.Fatalf("pool = %+v; want Priya and Ravi alone", pool.Members)
	}
	if member(pool, 3).Share != inr(5000) || member(pool, 2).Share != inr(2000) || !member(pool, 3).InPool || !member(pool, 2).InPool {
		t.Errorf("pool = %+v; want each keeping what they took", pool.Members)
	}
	// The same person retrying is the same pool, whoever they name: the rule made it.
	if _, err := f.svc.PoolTips(ctx, cashier, open.ID, asked); err != nil {
		t.Errorf("the same pool retried: %v", err)
	}
	if _, err := f.svc.PoolTips(ctx, Meta{VenueID: 1, ActorID: 2}, open.ID, asked); !errors.Is(err, ErrAlreadyPooled) {
		t.Errorf("someone else pooling again: err = %v, want ErrAlreadyPooled", err)
	}
}

// A day with no tips under Kept is recorded with nobody in it.
func TestATipPoolKeptWithNoTips(t *testing.T) {
	f := newFixture(t)
	withRoles(t, f)
	w := newTillFor(t, f)
	open := must(f.svc.Open(ctx, cashier, float(t, 0)))
	w.sale(45000, cash(45000, 0))
	setting(t, f, SettingTipRule, "kept")

	preview := must(f.svc.Tips(ctx, 1, open.ID))
	if preview.Problem != "" || preview.Total != inr(0) || len(preview.Members) != 0 {
		t.Errorf("preview = %+v; want nothing and nobody", preview)
	}
	closeExact(t, f, cashier, open.ID)
	pool := must(f.svc.PoolTips(ctx, cashier, open.ID, []PoolMember{}))
	if !pool.Pooled || pool.Total != inr(0) || len(pool.Members) != 0 {
		t.Errorf("pool = %+v", pool)
	}
}

// Under Kept, tips that come to below nothing (a day that only voids a tip
// from an earlier shift) cannot be split: the preview says why, with the
// rule, the pool and the person, and never comes back empty (the review of
// Phase 19 Task 18c2 found the fallback splitting again and losing it all).
func TestAKeptPreviewThatCannotBeSplitSaysWhy(t *testing.T) {
	ravi := gen.StaffRolesForVenueRow{ID: 3, PublicID: "stf_Ravi0001", Name: "Ravi", RoleName: "cashier"}
	tests := []struct {
		name  string
		taken map[int64]int64
		total int64
	}{
		{"tips below nothing", map[int64]int64{3: -500}, -500},
		// A taker not on the staff list (none can be today): the shares fall short of the pool.
		{"a taker who is nobody", map[int64]int64{3: 500, 99: 200}, 700},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := tipInput{
				currency: "INR", rule: tips.Kept, taken: map[int64]money.Amount{},
				staff: map[int64]gen.StaffRolesForVenueRow{3: ravi}, byPublic: map[string]int64{"stf_Ravi0001": 3},
			}
			for id, m := range tt.taken {
				in.taken[id] = inr(m)
			}
			got, err := in.preview(9, []PoolMember{{Staff: "stf_Ravi0001"}})
			if err != nil {
				t.Fatal(err)
			}
			if got.Rule != tips.Kept || got.ShiftID != 9 || got.Total != inr(tt.total) || got.Problem == "" {
				t.Errorf("preview = %+v; want the rule, the shift, a pool of %d and why", got, tt.total)
			}
			if member(got, 3).Name != "Ravi" || member(got, 3).Share != inr(0) {
				t.Errorf("members = %+v; want Ravi with no share yet", got.Members)
			}
		})
	}
}
