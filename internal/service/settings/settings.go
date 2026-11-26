// Package settings is the back office's venue settings (phase 10, Task 6,
// ADR-129): who the venue is, and one write path for the settings table that
// knows every key and refuses a bad value when it is saved rather than when
// a shift is counted or a bill is paid.
package settings

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/shift"
	"github.com/mez-pos/mez/internal/domain/tax"
	svcorder "github.com/mez-pos/mez/internal/service/order"
	svcshift "github.com/mez-pos/mez/internal/service/shift"
)

// ErrNoVenue means the venue does not exist.
var ErrNoVenue = errors.New("no such venue")

// Invalid is a setting that cannot be saved, and the field it is about.
type Invalid struct {
	Field   string
	Message string
}

func (e *Invalid) Error() string { return e.Field + ": " + e.Message }

// Clock is where the service gets the time.
type Clock interface{ Now() time.Time }

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

// Options configures a Service.
type Options struct {
	DB    *db.DB
	Clock Clock
	// OnChange is told the venue after a committed edit to the menu (a tax
	// class), so connected devices read the menu again.
	OnChange func(venueID int64)
	// Backups is the venue's backup, for the Backups section. Nil is a
	// server with none to configure.
	Backups Backups
}

// Service is the venue settings.
type Service struct {
	db       *db.DB
	clock    Clock
	onChange func(venueID int64)
	backups  Backups
}

// New returns a Service.
func New(o Options) (*Service, error) {
	if o.DB == nil {
		return nil, errors.New("settings: a database is required")
	}
	if o.Clock == nil {
		o.Clock = systemClock{}
	}
	if o.OnChange == nil {
		o.OnChange = func(int64) {}
	}
	s := &Service{db: o.DB, clock: o.Clock, onChange: o.OnChange}
	s.backups = o.Backups
	return s, nil
}

// Limits on what a venue is called: labels printed on a receipt, not prose.
const (
	maxName      = 60
	maxLegalName = 120
)

// Venue is who the venue is. Currency is here to be shown: it is never
// edited, since changing it would reinterpret every amount recorded.
type Venue struct {
	Name      string `json:"name"`
	LegalName string `json:"legal_name"`
	Currency  string `json:"currency"`
	Timezone  string `json:"timezone"`
	// FSSAI is the venue's food licence number, empty when it has none
	// (Phase 19 Task 15a). It is a setting, kept beside the venue's own
	// columns because the owner edits it with them.
	FSSAI string `json:"fssai"`
	// Address, Phone and Email are where the venue is and how it is
	// reached (Phase 20 Task 28a), settings too, empty when not given: the
	// address a line to a line.
	Address string `json:"address"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
}

// Details is the part of a venue the owner edits here. A nil FSSAI,
// address, phone or email leaves it as it is, so a client that does not
// know of it cannot wipe it; an empty one clears it, and no bill prints one
// from then on.
type Details struct {
	Name      string  `json:"name"`
	LegalName string  `json:"legal_name"`
	Timezone  string  `json:"timezone"`
	FSSAI     *string `json:"fssai,omitempty"`
	Address   *string `json:"address,omitempty"`
	Phone     *string `json:"phone,omitempty"`
	Email     *string `json:"email,omitempty"`
}

// Entry is one key: what it is set to, and what it is when it is not set.
type Entry struct {
	Key     string `json:"key"`
	Value   string `json:"value"` // empty when not set
	Set     bool   `json:"set"`
	Default string `json:"default"`
}

// Overview is everything the venue is set to.
type Overview struct {
	Venue   Venue
	Entries []Entry
}

// Read is the venue and every key, in the registry's order.
func (s *Service) Read(ctx context.Context, venueID int64) (Overview, error) {
	q := s.db.Queries()
	v, err := q.VenueByID(ctx, venueID)
	if errors.Is(err, sql.ErrNoRows) {
		return Overview{}, ErrNoVenue
	}
	if err != nil {
		return Overview{}, fmt.Errorf("reading venue %d: %w", venueID, err)
	}
	rows, err := q.SettingsForVenue(ctx, venueID)
	if err != nil {
		return Overview{}, fmt.Errorf("reading the settings of venue %d: %w", venueID, err)
	}
	stored := make(map[string]string, len(rows))
	for _, r := range rows {
		stored[r.Key] = r.Value
	}
	out := Overview{
		Venue: Venue{
			Name: v.Name, LegalName: v.LegalName, Currency: v.Currency, Timezone: v.Timezone,
			FSSAI:   stored[svcorder.SettingFSSAI],
			Address: stored[svcorder.SettingAddress],
			Phone:   stored[svcorder.SettingPhone],
			Email:   stored[svcorder.SettingEmail],
		},
		Entries: make([]Entry, len(keys)),
	}
	for i, k := range keys {
		val, set := stored[k.Name]
		out.Entries[i] = Entry{Key: k.Name, Value: val, Set: set, Default: k.Default}
	}
	return out, nil
}

// Identity is what a paired device may know of its venue, signed in or not:
// the name, for a lock screen, and the IANA zone its clock reads in, for the
// status bar (ADR-148). Nothing here is private; both are on every receipt.
type Identity struct {
	Name     string
	Timezone string
	// TipsMaxPercent is the tip ceiling (ADR-261), so a till asks for a
	// manager before the server has to refuse the payment.
	TipsMaxPercent int
	// DayStart is when the venue's trading day begins, its local time,
	// "04:00": a screen's "today" is the trading day (ADR-385).
	DayStart string
	// UPICode is whether a till can show a UPI code for a payment (Phase 20
	// Task 38a, ADR-656): the venue has given a UPI address and sells in
	// rupees. The address itself is on every printed bill.
	UPICode bool
	// GSTR1 is whether the venue files GSTR-1, under regular GST (Phase 20
	// Task 40a, ADR-680): the back office offers a month's GST summaries
	// only then, rather than a button the server refuses.
	GSTR1 bool
}

// Identity reads the venue's name, its timezone, its tip ceiling, when its
// trading day begins and whether it can be paid by a UPI code, and nothing
// else: what any paired device may know.
func (s *Service) Identity(ctx context.Context, venueID int64) (Identity, error) {
	v, err := s.db.Queries().VenueByID(ctx, venueID)
	if errors.Is(err, sql.ErrNoRows) {
		return Identity{}, ErrNoVenue
	}
	if err != nil {
		return Identity{}, fmt.Errorf("reading venue %d: %w", venueID, err)
	}
	rows, err := s.db.Queries().SettingsForVenue(ctx, venueID)
	if err != nil {
		return Identity{}, fmt.Errorf("reading the settings of venue %d: %w", venueID, err)
	}
	tipMax, dayStart := "", shift.DefaultDayStart
	stored := make(map[string]string, len(rows))
	for _, r := range rows {
		stored[r.Key] = r.Value
		switch r.Key {
		case svcorder.SettingTipMaxPercent:
			tipMax = r.Value
		case svcshift.SettingDayStart:
			// Checked as it is saved (timeOfDay); one that will not read is
			// said, as the day's orders say it, not guessed at.
			if dayStart, err = shift.ParseDayStart(strings.TrimSpace(r.Value)); err != nil {
				return Identity{}, fmt.Errorf("venue %d's %s is %q: %w", venueID, svcshift.SettingDayStart, r.Value, err)
			}
		}
	}
	// A code can be shown where a link can be made: asked of the one rule
	// (payment.UPIAccount.Link), for the smallest sum there is.
	_, linkErr := svcorder.UPIAccountOf(v.Name, stored).Link(money.Amount{Minor: 1, Currency: v.Currency}, "")
	return Identity{
		Name: v.Name, Timezone: v.Timezone, TipsMaxPercent: svcorder.TipMaxPercentOf(tipMax),
		DayStart: shift.FormatDayStart(dayStart), UPICode: linkErr == nil, GSTR1: v.TaxProfile == tax.CodeGST,
	}, nil
}

// clean trims the details and refuses what cannot be used.
func (d Details) clean() (Details, error) {
	d.Name, d.LegalName, d.Timezone = strings.TrimSpace(d.Name), strings.TrimSpace(d.LegalName), strings.TrimSpace(d.Timezone)
	switch {
	case d.Name == "":
		return d, &Invalid{"name", "Give the venue a name."}
	case utf8.RuneCountInString(d.Name) > maxName:
		return d, &Invalid{"name", fmt.Sprintf("Keep the name to %d characters.", maxName)}
	case utf8.RuneCountInString(d.LegalName) > maxLegalName:
		return d, &Invalid{"legal_name", fmt.Sprintf("Keep the legal name to %d characters.", maxLegalName)}
	}
	// "Local" loads, as whatever zone this computer is in: a venue whose
	// times change with the machine is not a setting anyone meant.
	if d.Timezone == "" || strings.EqualFold(d.Timezone, "local") {
		return d, &Invalid{"timezone", "Choose a timezone, like Asia/Kolkata."}
	}
	if _, err := time.LoadLocation(d.Timezone); err != nil {
		return d, &Invalid{"timezone", "That is not a timezone name. Use one like Asia/Kolkata or Europe/London."}
	}
	// Last, as the card checks them: the name before the rest. Each is
	// kept and checked as its key is, so the card and the generic write
	// cannot keep one two ways.
	for _, f := range []struct {
		field, key string
		value      **string
	}{
		{"fssai", svcorder.SettingFSSAI, &d.FSSAI},
		{"address", svcorder.SettingAddress, &d.Address},
		{"phone", svcorder.SettingPhone, &d.Phone},
		{"email", svcorder.SettingEmail, &d.Email},
	} {
		kept, err := keptAs(f.field, f.key, *f.value)
		if err != nil {
			return d, err
		}
		*f.value = kept
	}
	return d, nil
}

// keptAs is a card's field as its setting keeps it: trimmed, then its key's
// Clean, then its key's Check, which refuses it under the card's field.
// Nil stays nil, a field the card left alone; "" clears the key.
func keptAs(field, name string, v *string) (*string, error) {
	if v == nil {
		return nil, nil
	}
	kept, problem, err := Keep(name, *v)
	if err != nil {
		return nil, err
	}
	if problem != "" {
		return nil, &Invalid{field, problem}
	}
	return &kept, nil
}

// Keep is value as the setting called name keeps it, trimmed and then its
// key's Clean, and what the owner is told when its key's Check refuses it,
// "" when it does not. "" is kept as "", which a write takes as no value.
// First run keeps the venue's address through it (ADR-602), so a venue the
// wizard made holds what its Venue card would. An error means name is no
// setting.
func Keep(name, value string) (kept, problem string, err error) {
	k, ok := find(name)
	if !ok {
		return "", "", fmt.Errorf("settings: %s is not a key", name)
	}
	kept = strings.TrimSpace(value)
	if k.Clean != nil {
		kept = k.Clean(kept)
	}
	if kept == "" {
		return "", "", nil
	}
	return kept, k.Check(kept), nil
}

// UpdateDetails saves the venue's name, legal name, timezone, FSSAI number,
// address, phone and email, all or none. Everything else about the venue is
// left as it is.
func (s *Service) UpdateDetails(ctx context.Context, venueID int64, in Details) error {
	in, err := in.clean()
	if err != nil {
		return err
	}
	return s.db.WriteTx(ctx, func(q *gen.Queries) error {
		v, err := q.VenueByID(ctx, venueID)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNoVenue
		}
		if err != nil {
			return fmt.Errorf("reading venue %d: %w", venueID, err)
		}
		if _, err := q.UpdateVenue(ctx, gen.UpdateVenueParams{
			ID: venueID, Name: in.Name, LegalName: in.LegalName, Timezone: in.Timezone,
			FinancialYearStartMonth: v.FinancialYearStartMonth, TaxProfile: v.TaxProfile,
			TaxRegistrationID: v.TaxRegistrationID, CashRoundingStepMinor: v.CashRoundingStepMinor,
			UpdatedAt: s.clock.Now().UTC(),
		}); err != nil {
			return fmt.Errorf("updating venue %d: %w", venueID, err)
		}
		kept := make(map[string]string, 4)
		for key, v := range map[string]*string{
			svcorder.SettingFSSAI: in.FSSAI, svcorder.SettingAddress: in.Address,
			svcorder.SettingPhone: in.Phone, svcorder.SettingEmail: in.Email,
		} {
			if v != nil {
				kept[key] = *v
			}
		}
		return saveKeys(ctx, q, venueID, kept, s.clock.Now().UTC())
	})
}

// Set saves values by key, all or none. A value of "" clears the key, so it
// takes its default again. A key nothing reads is refused, so a typo is not
// stored and then ignored forever.
//
// This is the write path the settings sections build on (6b to 6d); it checks
// each value alone, and the section that edits related keys checks them
// together before calling it.
func (s *Service) Set(ctx context.Context, venueID int64, values map[string]string) error {
	// A name that is no setting is refused before anything is read.
	for name := range values {
		if _, ok := find(name); !ok {
			return &Invalid{name, "That is not a setting."}
		}
	}
	now := s.clock.Now().UTC()
	return s.db.WriteTx(ctx, func(q *gen.Queries) error {
		// Read in the transaction that writes: a key that keeps what is
		// stored (KeepStored) is judged against what is stored now.
		_, stored, err := rawVenue(ctx, q, venueID)
		if err != nil {
			return err
		}
		kept, err := cleanValues(values, stored)
		if err != nil {
			return err
		}
		return saveKeys(ctx, q, venueID, kept, now)
	})
}

// cleanValues is each value as it is kept, or the first refused: trimmed,
// then its key's Clean, unless the key keeps what is stored and the value is
// that, sent back as it stands; then its key's Check. "" deletes its key.
func cleanValues(values, stored map[string]string) (map[string]string, error) {
	kept := make(map[string]string, len(values))
	for name, raw := range values {
		k, ok := find(name)
		if !ok {
			return nil, &Invalid{name, "That is not a setting."}
		}
		v := strings.TrimSpace(raw)
		switch {
		case k.KeepStored && v != "" && v == stored[name]:
		case k.Clean != nil:
			v = k.Clean(v)
		}
		if v != "" {
			if msg := k.Check(v); msg != "" {
				return nil, &Invalid{name, msg}
			}
		}
		kept[name] = v
	}
	return kept, nil
}

// saveKeys writes checked values inside a transaction the caller owns: a
// value of "" deletes its key.
func saveKeys(ctx context.Context, q *gen.Queries, venueID int64, values map[string]string, now time.Time) error {
	for name, v := range values {
		var err error
		if v == "" {
			err = q.DeleteSetting(ctx, gen.DeleteSettingParams{VenueID: venueID, Key: name})
		} else {
			err = q.SetSetting(ctx, gen.SetSettingParams{VenueID: venueID, Key: name, Value: v, UpdatedAt: now})
		}
		if err != nil {
			return fmt.Errorf("saving %s: %w", name, err)
		}
	}
	return nil
}
