package order

import (
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/tax"
)

// A choice may take money off a line; the line may not come below zero
// (ADR-546, EC-3). Before, the projection refused any modifier below zero, so
// "No fries, less 20" was taken by the editor and could never be rung.

// sandwich is a 220 rupee sandwich with the choices given.
func sandwich(qty int64, mods ...Modifier) LineAdded {
	l := item("Paneer Tikka Sandwich", qty, 22000)
	l.Modifiers = mods
	return l
}

var (
	noFries     = Modifier{ModifierID: 31, Name: "No fries", Price: inr(-2000)}
	cheeseSlice = Modifier{ModifierID: 32, Name: "Cheese slice", Price: inr(4000)}
	noPaneer    = Modifier{ModifierID: 33, Name: "No paneer", Price: inr(-6000), Kind: ModifierRemoval}
)

func TestAChoiceTakesMoneyOff(t *testing.T) {
	tests := []struct {
		name      string
		line      LineAdded
		wantGross int64
	}{
		{"no fries, less 20", sandwich(1, noFries), 20000},
		{"three of them", sandwich(3, noFries), 60000},
		{"a removal that costs less", sandwich(1, noPaneer), 16000},
		{"one that adds and one that takes off", sandwich(1, cheeseSlice, noFries), 24000},
		{"two that take off", sandwich(2, noFries, noPaneer), 28000},
		{"to exactly nothing", LineAdded{ItemID: 1, Name: "Chutney", Qty: 1, UnitPrice: inr(2000), Course: 1, Station: "bar",
			Modifiers: []Modifier{{ModifierID: 34, Name: "Left out", Price: inr(-2000)}}}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := mustProject(t, opened(), tt.line)
			l := s.Lines[0]
			if l.Gross.Minor != tt.wantGross || l.Net.Minor != tt.wantGross {
				t.Errorf("gross %d, net %d, want %d", l.Gross.Minor, l.Net.Minor, tt.wantGross)
			}
			if s.Totals.Total.Minor != tt.wantGross || s.Totals.BalanceDue.Minor != tt.wantGross {
				t.Errorf("total %d, balance %d, want %d", s.Totals.Total.Minor, s.Totals.BalanceDue.Minor, tt.wantGross)
			}
		})
	}
}

func TestALineBelowZeroIsRefused(t *testing.T) {
	chutney := func(qty int64, mods ...Modifier) LineAdded {
		return LineAdded{ItemID: 2, Name: "Chutney", Qty: qty, UnitPrice: inr(2000), Course: 1, Station: "bar", Modifiers: mods}
	}
	tooMuch := Modifier{ModifierID: 35, Name: "Left out", Price: inr(-2001)}
	tests := []struct {
		name     string
		payloads []Payload
	}{
		{"a paisa below nothing", []Payload{opened(), chutney(1, tooMuch)}},
		{"more of them is still below", []Payload{opened(), chutney(3, tooMuch)}},
		{"two that take off more than the dish", []Payload{opened(), sandwich(1, noFries, noPaneer, Modifier{ModifierID: 36, Name: "No bread", Price: inr(-14001)})}},
		{"changed to choices below nothing", []Payload{opened(), sandwich(1),
			LineModified{LineID: 2, To: []Modifier{noPaneer, {ModifierID: 37, Name: "Half", Price: inr(-16001)}}}}},
		{"changed again, from a choice that takes off", []Payload{opened(), sandwich(1, noFries),
			LineModified{LineID: 2, From: []Modifier{noFries}, To: []Modifier{noFries, {ModifierID: 37, Name: "Half", Price: inr(-20001)}}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Project(stream(tt.payloads...), untaxed)
			if !errors.Is(err, ErrLineBelowZero) {
				t.Fatalf("err = %v, want ErrLineBelowZero", err)
			}
			var pe *ProjectionError
			if !errors.As(err, &pe) || pe.Seq != int64(len(tt.payloads)) {
				t.Errorf("err = %v, want it at seq %d", err, len(tt.payloads))
			}
		})
	}
}

// TestAChangeOfChoicesPricesTheLineAgain: a line's choices changed before
// the kitchen has it take money off and put it back.
func TestAChangeOfChoicesPricesTheLineAgain(t *testing.T) {
	s := mustProject(t, opened(), sandwich(2),
		LineModified{LineID: 2, To: []Modifier{noFries}},
	)
	if got := s.Lines[0].Gross.Minor; got != 40000 {
		t.Errorf("two with no fries come to %d, want 400.00", got)
	}
	s = mustProject(t, opened(), sandwich(2),
		LineModified{LineID: 2, To: []Modifier{noFries}},
		LineModified{LineID: 2, From: []Modifier{noFries}, To: []Modifier{cheeseSlice}},
	)
	if got := s.Lines[0].Gross.Minor; got != 52000 {
		t.Errorf("two with a cheese slice come to %d, want 520.00", got)
	}
}

// TestALineWithAChoiceThatTakesOffIsCredited: an invoiced line with "No
// fries" credits by units and by amount, each note even, to its invoice's
// components exactly (ADR-546 with ADR-545).
func TestALineWithAChoiceThatTakesOffIsCredited(t *testing.T) {
	withChoice := dish18("Paneer Tikka Sandwich", 3, 22000)
	withChoice.Modifiers = []Modifier{noFries}
	for _, pricing := range []tax.Pricing{tax.Exclusive, tax.Inclusive} {
		t.Run(string(pricing), func(t *testing.T) {
			bill := paidBill(gstCafe(pricing), withChoice, dish("Filter coffee", 1, 4000))
			if s := projectTaxed(t, gstCafe(pricing), bill...); s.Lines[0].Gross.Minor != 60000 {
				t.Fatalf("three with no fries come to %d, want 600.00", s.Lines[0].Gross.Minor)
			}
			creditAll(t, "a unit, an amount, the rest", gstCafe(pricing), bill, []CreditRequest{units(2, 1), amountOf(15000), units(3, 1)}, false)
		})
	}
}

// TestAChoiceThatTakesOffIsTaxedOnWhatIsLeft: a 220 sandwich with no fries
// is taxed, and discounted, exactly as a 200 one is, inside tax and outside.
func TestAChoiceThatTakesOffIsTaxedOnWhatIsLeft(t *testing.T) {
	withChoice := dish("Paneer Tikka Sandwich", 3, 22000)
	withChoice.Modifiers = []Modifier{noFries}
	plain := dish("Paneer Tikka Sandwich", 3, 20000)
	for _, pricing := range []tax.Pricing{tax.Exclusive, tax.Inclusive} {
		t.Run(string(pricing), func(t *testing.T) {
			a := projectTaxed(t, gstCafe(pricing), opened(), withChoice, pct(ScopeLine, 2, 1000))
			b := projectTaxed(t, gstCafe(pricing), opened(), plain, pct(ScopeLine, 2, 1000))
			if a.Totals != b.Totals {
				t.Errorf("with no fries\n got: %+v\nwant: %+v", a.Totals, b.Totals)
			}
			if a.Lines[0].Tax != b.Lines[0].Tax || a.Lines[0].Due != b.Lines[0].Due {
				t.Errorf("line tax %v due %v, want tax %v due %v", a.Lines[0].Tax, a.Lines[0].Due, b.Lines[0].Tax, b.Lines[0].Due)
			}
			if a.Totals.Tax.Minor == 0 {
				t.Errorf("no tax on %+v", a.Totals)
			}
		})
	}
}
