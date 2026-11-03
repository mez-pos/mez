package settings

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/menu"
)

// TestTillPhotosTravelWithTheMenu: "Show photos on the till" is off for a
// new venue; turning it on bumps the menu's version in the same write and
// tells the tills, so an open till reads the menu again and redraws; off
// takes the key away again (ADR-430).
func TestTillPhotosTravelWithTheMenu(t *testing.T) {
	s, d := newService(t)
	ctx := context.Background()
	var told []int64
	s.onChange = func(v int64) { told = append(told, v) }

	menuOf := func() menu.Menu {
		t.Helper()
		m, err := d.Menu(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	before := menuOf()
	if got, err := s.Till(ctx, 1); err != nil || got.ShowPhotos {
		t.Fatalf("a new venue: %+v, %v", got, err)
	}
	if before.TillPhotos {
		t.Fatal("a new venue's menu shows photos")
	}

	// A save that changes nothing moves nothing: every till would read the
	// whole menu again for no reason.
	steps := []struct {
		name  string
		on    bool
		moves bool
	}{
		{"on", true, true},
		{"on again", true, false},
		{"off", false, true},
		{"off again", false, false},
	}
	version, moves := before.Version, 0
	for _, step := range steps {
		if err := s.UpdateTill(ctx, 1, TillInput{ShowPhotos: step.on}); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		got, err := s.Till(ctx, 1)
		if err != nil || got.ShowPhotos != step.on {
			t.Fatalf("%s: read back %+v, %v", step.name, got, err)
		}
		m := menuOf()
		if m.TillPhotos != step.on {
			t.Errorf("%s: the menu says photos %v", step.name, m.TillPhotos)
		}
		want := version
		if step.moves {
			want, moves = version+1, moves+1
		}
		if m.Version != want {
			t.Errorf("%s: the menu's version went from %d to %d, want %d", step.name, version, m.Version, want)
		}
		version = m.Version
	}
	if len(told) != moves || told[0] != 1 {
		t.Errorf("the tills were told %v, want venue 1 once per change", told)
	}

	// Off is the default, stored as no key, so the list shows it unset.
	o, err := s.Read(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range o.Entries {
		if e.Key == menu.SettingTillPhotos && (e.Set || e.Default != "false") {
			t.Errorf("after off: %+v", e)
		}
	}
}

func TestTillOfAnUnknownVenue(t *testing.T) {
	s, d := newService(t)
	ctx := context.Background()
	s.onChange = func(int64) { t.Error("the tills were told of a refused save") }
	if _, err := s.Till(ctx, 99); !errors.Is(err, ErrNoVenue) {
		t.Errorf("reading: %v", err)
	}
	if err := s.UpdateTill(ctx, 99, TillInput{ShowPhotos: true}); !errors.Is(err, ErrNoVenue) {
		t.Errorf("saving: %v", err)
	}
	if v, err := d.Queries().MenuVersion(ctx, 99); err != nil || v != 1 {
		t.Errorf("a refused save moved venue 99's menu to %d, %v", v, err)
	}
}

// TestTillPhotosKey: the key takes only true and false, so a value typed by
// hand cannot leave the till guessing.
func TestTillPhotosKey(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	cases := []struct {
		value string
		ok    bool
	}{
		{"true", true},
		{"false", true},
		{"yes", false},
		{"1", false},
	}
	for _, tc := range cases {
		err := s.Set(ctx, 1, map[string]string{menu.SettingTillPhotos: tc.value})
		var inv *Invalid
		if tc.ok != (err == nil) || (!tc.ok && !errors.As(err, &inv)) {
			t.Errorf("%q: %v", tc.value, err)
		}
	}
}

// TestTillQuickNotesTravelWithTheMenu: a new venue's item dialog offers the
// defaults; the venue's own notes are cleaned, saved through the menu's
// write path and handed to the till with the menu. A save that leaves the
// notes out keeps them, an empty list is no chips, and the defaults are
// stored as no key (Phase 19 Task 7).
func TestTillQuickNotesTravelWithTheMenu(t *testing.T) {
	s, d := newService(t)
	ctx := context.Background()
	var told []int64
	s.onChange = func(v int64) { told = append(told, v) }

	menuOf := func() menu.Menu {
		t.Helper()
		m, err := d.Menu(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	before := menuOf()
	if got, err := s.Till(ctx, 1); err != nil || !slices.Equal(got.QuickNotes, menu.DefaultQuickNotes()) {
		t.Fatalf("a new venue: %+v, %v", got, err)
	}
	if !slices.Equal(before.TillQuickNotes, menu.DefaultQuickNotes()) {
		t.Fatalf("a new venue's menu offers %#v", before.TillQuickNotes)
	}

	steps := []struct {
		name   string
		in     TillInput
		want   []string
		stored string // "" is no key
		moves  bool
	}{
		{"its own, cleaned", TillInput{QuickNotes: []string{" Jain ", "", "less oil", "Less Oil"}}, []string{"Jain", "less oil"}, `["Jain","less oil"]`, true},
		{"the same again", TillInput{QuickNotes: []string{"Jain", "less oil"}}, []string{"Jain", "less oil"}, `["Jain","less oil"]`, false},
		{"photos alone keep them", TillInput{ShowPhotos: true}, []string{"Jain", "less oil"}, `["Jain","less oil"]`, true},
		{"left out again moves nothing", TillInput{ShowPhotos: true}, []string{"Jain", "less oil"}, `["Jain","less oil"]`, false},
		{"none", TillInput{ShowPhotos: true, QuickNotes: []string{}}, []string{}, "[]", true},
		{"left out keeps none", TillInput{ShowPhotos: true}, []string{}, "[]", false},
		{"blanks alone are none", TillInput{ShowPhotos: true, QuickNotes: []string{" ", ""}}, []string{}, "[]", false},
		{"the defaults", TillInput{ShowPhotos: true, QuickNotes: menu.DefaultQuickNotes()}, menu.DefaultQuickNotes(), "", true},
	}
	version, moves := before.Version, 0
	for _, step := range steps {
		if err := s.UpdateTill(ctx, 1, step.in); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		got, err := s.Till(ctx, 1)
		if err != nil || got.QuickNotes == nil || !slices.Equal(got.QuickNotes, step.want) {
			t.Fatalf("%s: read back %#v, %v", step.name, got, err)
		}
		m := menuOf()
		if m.TillQuickNotes == nil || !slices.Equal(m.TillQuickNotes, step.want) {
			t.Errorf("%s: the menu offers %#v", step.name, m.TillQuickNotes)
		}
		want := version
		if step.moves {
			want, moves = version+1, moves+1
		}
		if m.Version != want {
			t.Errorf("%s: the menu's version went from %d to %d, want %d", step.name, version, m.Version, want)
		}
		version = m.Version
		if e := entry(t, s, menu.SettingTillQuickNotes); e.Set != (step.stored != "") || e.Value != step.stored {
			t.Errorf("%s: stored %+v, want %q", step.name, e, step.stored)
		}
	}
	if len(told) != moves {
		t.Errorf("the tills were told %v, want once per change (%d)", told, moves)
	}
}

// entry is one key as the settings list shows it.
func entry(t *testing.T, s *Service, key string) Entry {
	t.Helper()
	o, err := s.Read(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range o.Entries {
		if e.Key == key {
			return e
		}
	}
	t.Fatalf("no %s in the settings list", key)
	return Entry{}
}

// TestTillQuickNotesRefused: too many notes, or one too long, is refused
// under the form's field, and nothing is written or told.
func TestTillQuickNotesRefused(t *testing.T) {
	s, d := newService(t)
	ctx := context.Background()
	s.onChange = func(int64) { t.Error("the tills were told of a refused save") }
	cases := []struct {
		name  string
		notes []string
		says  string
	}{
		{"five", []string{"a", "b", "c", "d", "e"}, "at most 4"},
		{"thirty one characters", []string{"No onion", strings.Repeat("x", 31)}, "quick note 2 to 30 characters"},
	}
	for _, tc := range cases {
		err := s.UpdateTill(ctx, 1, TillInput{ShowPhotos: true, QuickNotes: tc.notes})
		var inv *Invalid
		if !errors.As(err, &inv) || inv.Field != "quick_notes" || !strings.Contains(inv.Message, tc.says) {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
	if v, err := d.Queries().MenuVersion(ctx, 1); err != nil || v != 1 {
		t.Errorf("a refused save moved the menu to %d, %v", v, err)
	}
	if got, err := s.Till(ctx, 1); err != nil || got.ShowPhotos {
		t.Errorf("a refused save turned the photos on: %+v, %v", got, err)
	}
}

// TestTillQuickNotesKey: through the settings list the key takes a JSON
// list of strings the item dialog can show, and nothing else, so a value
// typed by hand cannot leave the till's chips to a guess.
func TestTillQuickNotesKey(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	if e := entry(t, s, menu.SettingTillQuickNotes); e.Set || e.Default != `["Extra chilli","Less spicy","No onion","Pack to go"]` {
		t.Errorf("a new venue: %+v", e)
	}
	cases := []struct {
		value string
		ok    bool
	}{
		{`[]`, true},
		{`["Jain"]`, true},
		{`["a","b","c","d"]`, true},
		{`No onion`, false},
		{`null`, false},
		{`{"a":"b"}`, false},
		{`[1,2]`, false},
		{`["a","b","c","d","e"]`, false},
		{`["` + strings.Repeat("x", 31) + `"]`, false},
	}
	for _, tc := range cases {
		err := s.Set(ctx, 1, map[string]string{menu.SettingTillQuickNotes: tc.value})
		var inv *Invalid
		if tc.ok != (err == nil) || (!tc.ok && !errors.As(err, &inv)) {
			t.Errorf("%q: %v", tc.value, err)
		}
	}
}

// TestTillAfterPaymentTravelsWithTheMenu: a new venue's till has Fast Cash
// off, prints the receipt with the payment and counts 8 seconds to the next
// order (Phase 19 Task 9b). Each is saved through the menu's write path and
// handed to the till with the menu; a save that leaves one out keeps it, so
// a back office from before Task 9b changes none of them; a default is
// stored as no key.
func TestTillAfterPaymentTravelsWithTheMenu(t *testing.T) {
	s, d := newService(t)
	ctx := context.Background()
	var told []int64
	s.onChange = func(v int64) { told = append(told, v) }
	yes, none, withPay := true, menu.TillReceiptNone, menu.TillReceiptPrint
	seconds := func(n int) *int { return &n }

	got, err := s.Till(ctx, 1)
	if err != nil || got.FastCash || got.Receipt != menu.TillReceiptPrint || got.NextOrderSeconds != menu.DefaultNextOrderSeconds {
		t.Fatalf("a new venue: %+v, %v", got, err)
	}
	before, err := d.Menu(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if before.TillFastCash || before.TillReceipt != menu.TillReceiptPrint || before.TillNextOrderSeconds != menu.DefaultNextOrderSeconds {
		t.Fatalf("a new venue's menu: %v %q %d", before.TillFastCash, before.TillReceipt, before.TillNextOrderSeconds)
	}

	type stored struct{ fast, receipt, seconds string } // "" is no key
	steps := []struct {
		name   string
		in     TillInput
		fast   bool
		rcpt   menu.TillReceipt
		secs   int
		stored stored
		moves  bool
	}{
		{"fast cash on", TillInput{FastCash: &yes}, true, withPay, 8, stored{"true", "", ""}, true},
		{"only when asked", TillInput{Receipt: &none}, true, none, 8, stored{"true", "none", ""}, true},
		{"twelve seconds", TillInput{NextOrderSeconds: seconds(12)}, true, none, 12, stored{"true", "none", "12"}, true},
		{"photos alone keep them", TillInput{ShowPhotos: true}, true, none, 12, stored{"true", "none", "12"}, true},
		{"the same again moves nothing", TillInput{ShowPhotos: true, FastCash: &yes, Receipt: &none, NextOrderSeconds: seconds(12)}, true, none, 12, stored{"true", "none", "12"}, false},
		{"off", TillInput{ShowPhotos: true, NextOrderSeconds: seconds(0)}, true, none, 0, stored{"true", "none", "0"}, true},
		{"the defaults again", TillInput{ShowPhotos: true, FastCash: new(bool), Receipt: &withPay, NextOrderSeconds: seconds(8)}, false, withPay, 8, stored{}, true},
	}
	version, moves := before.Version, 0
	for _, step := range steps {
		if err := s.UpdateTill(ctx, 1, step.in); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		got, err := s.Till(ctx, 1)
		if err != nil || got.FastCash != step.fast || got.Receipt != step.rcpt || got.NextOrderSeconds != step.secs {
			t.Fatalf("%s: read back %+v, %v", step.name, got, err)
		}
		m, err := d.Menu(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if m.TillFastCash != step.fast || m.TillReceipt != step.rcpt || m.TillNextOrderSeconds != step.secs {
			t.Errorf("%s: the menu says %v %q %d", step.name, m.TillFastCash, m.TillReceipt, m.TillNextOrderSeconds)
		}
		want := version
		if step.moves {
			want, moves = version+1, moves+1
		}
		if m.Version != want {
			t.Errorf("%s: the menu's version went from %d to %d, want %d", step.name, version, m.Version, want)
		}
		version = m.Version
		have := stored{
			entry(t, s, menu.SettingTillFastCash).Value,
			entry(t, s, menu.SettingTillReceipt).Value,
			entry(t, s, menu.SettingTillNextOrderSeconds).Value,
		}
		if have != step.stored {
			t.Errorf("%s: stored %+v, want %+v", step.name, have, step.stored)
		}
	}
	if len(told) != moves {
		t.Errorf("the tills were told %v, want once per change (%d)", told, moves)
	}
}

// TestTillAfterPaymentRefused: a receipt choice the till does not know, or a
// countdown it cannot run, is refused under its field, and nothing else in
// the same save is written.
func TestTillAfterPaymentRefused(t *testing.T) {
	s, d := newService(t)
	ctx := context.Background()
	s.onChange = func(int64) { t.Error("the tills were told of a refused save") }
	email := menu.TillReceipt("email")
	yes := true
	seconds := func(n int) *int { return &n }
	cases := []struct {
		name  string
		in    TillInput
		field string
		says  string
	}{
		{"an unknown receipt", TillInput{FastCash: &yes, Receipt: &email}, "receipt", "print or none"},
		{"an empty receipt", TillInput{Receipt: new(menu.TillReceipt)}, "receipt", "print or none"},
		{"two seconds", TillInput{FastCash: &yes, NextOrderSeconds: seconds(2)}, "next_order_seconds", "0 for off"},
		{"thirty one seconds", TillInput{NextOrderSeconds: seconds(31)}, "next_order_seconds", "from 3 to 30"},
		{"less than nothing", TillInput{NextOrderSeconds: seconds(-1)}, "next_order_seconds", "from 3 to 30"},
	}
	for _, tc := range cases {
		err := s.UpdateTill(ctx, 1, tc.in)
		var inv *Invalid
		if !errors.As(err, &inv) || inv.Field != tc.field || !strings.Contains(inv.Message, tc.says) {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
	if v, err := d.Queries().MenuVersion(ctx, 1); err != nil || v != 1 {
		t.Errorf("a refused save moved the menu to %d, %v", v, err)
	}
	if got, err := s.Till(ctx, 1); err != nil || got.FastCash {
		t.Errorf("a refused save turned Fast Cash on: %+v, %v", got, err)
	}
}

// TestTillAfterPaymentKeys: through the settings list each key takes only
// what the till can use, and shows its default while unset.
func TestTillAfterPaymentKeys(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	defaults := map[string]string{
		menu.SettingTillFastCash: "false", menu.SettingTillReceipt: "print", menu.SettingTillNextOrderSeconds: "8",
	}
	for key, want := range defaults {
		if e := entry(t, s, key); e.Set || e.Default != want {
			t.Errorf("a new venue's %s: %+v", key, e)
		}
	}
	cases := []struct {
		key, value string
		ok         bool
	}{
		{menu.SettingTillFastCash, "true", true},
		{menu.SettingTillFastCash, "yes", false},
		{menu.SettingTillReceipt, "none", true},
		{menu.SettingTillReceipt, "print", true},
		{menu.SettingTillReceipt, "email", false},
		{menu.SettingTillNextOrderSeconds, "0", true},
		{menu.SettingTillNextOrderSeconds, "3", true},
		{menu.SettingTillNextOrderSeconds, "30", true},
		{menu.SettingTillNextOrderSeconds, "2", false},
		{menu.SettingTillNextOrderSeconds, "31", false},
		{menu.SettingTillNextOrderSeconds, "08", false},
		{menu.SettingTillNextOrderSeconds, "eight", false},
	}
	for _, tc := range cases {
		err := s.Set(ctx, 1, map[string]string{tc.key: tc.value})
		var inv *Invalid
		if tc.ok != (err == nil) || (!tc.ok && !errors.As(err, &inv)) {
			t.Errorf("%s = %q: %v", tc.key, tc.value, err)
		}
	}
}
