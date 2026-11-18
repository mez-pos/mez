package zreport

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// build is Build, with Sums held to it: every report the package's tests
// build is also built from its orders' sums in parts, added, and finished,
// and must come out the same in every field (Phase 20 Task 14b, ADR-563).
func build(t *testing.T, in Input) (Report, error) {
	t.Helper()
	r, err := Build(in)
	keys := func(se shift.StampedEvent) []string {
		if se.ShiftID == in.ShiftID {
			return []string{"shift"}
		}
		return nil
	}
	holdSums(t, in, keys, map[string]Report{"shift": r}, err)
	return r, err
}

// buildEach is BuildEach, with Sums held to every report it gives.
func buildEach(t *testing.T, in Input, want []string, keys Keys) (map[string]Report, error) {
	t.Helper()
	reports, err := BuildEach(in, want, keys)
	holdSums(t, in, keys, reports, err)
	return reports, err
}

// holdSums builds want's reports again from in's orders split in two, every
// way that keeps them in order and once taking every other order, each part
// summed alone, stored as JSON and read back, the two added either way
// round and finished. A whole that is refused must be refused in parts.
func holdSums(t *testing.T, in Input, keys Keys, want map[string]Report, wantErr error) {
	t.Helper()
	n := len(in.Orders)
	ids := in.IDs
	if ids == nil {
		ids = make([]int64, n)
		for i := range ids {
			ids[i] = int64(i + 1)
		}
	}
	var splits [][2][]int
	for k := 0; k <= n; k++ {
		splits = append(splits, [2][]int{span(0, k), span(k, n)})
	}
	if n > 2 {
		var even, odd []int
		for i := range n {
			if i%2 == 0 {
				even = append(even, i)
			} else {
				odd = append(odd, i)
			}
		}
		splits = append(splits, [2][]int{even, odd})
	}
	for _, sp := range splits {
		a, errA := SumEach(part(in, ids, sp[0]), keys)
		b, errB := SumEach(part(in, ids, sp[1]), keys)
		if wantErr != nil {
			if errA == nil && errB == nil {
				t.Errorf("Build refused (%v), but its parts %v and %v were summed", wantErr, sp[0], sp[1])
			}
			continue
		}
		if errA != nil || errB != nil {
			t.Fatalf("parts %v and %v: %v, %v", sp[0], sp[1], errA, errB)
		}
		for k, w := range want {
			x, y := stored(t, a, k, in.Currency), stored(t, b, k, in.Currency)
			for _, pair := range [][2]Sums{{x, y}, {y, x}} {
				xBefore, yBefore := asJSON(t, pair[0]), asJSON(t, pair[1])
				sum, err := pair[0].Add(pair[1])
				if err != nil {
					t.Fatal(err)
				}
				if asJSON(t, pair[0]) != xBefore || asJSON(t, pair[1]) != yBefore {
					t.Fatalf("report %q: Add changed what it added", k)
				}
				got, err := Finish(sum, in.Categories)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, w) {
					t.Fatalf("report %q from parts %v and %v:\n got %s\nwant %s", k, sp[0], sp[1], asJSON(t, got), asJSON(t, w))
				}
				if again, err := Finish(sum, in.Categories); err != nil || !reflect.DeepEqual(again, got) {
					t.Fatalf("report %q finished twice came out different: %v", k, err)
				}
			}
		}
	}
}

func span(from, to int) []int {
	out := []int{}
	for i := from; i < to; i++ {
		out = append(out, i)
	}
	return out
}

// part is in with only the orders at places, each with its ID.
func part(in Input, ids []int64, places []int) Input {
	p := in
	p.Orders, p.IDs = [][]shift.StampedEvent{}, []int64{}
	for _, i := range places {
		p.Orders = append(p.Orders, in.Orders[i])
		p.IDs = append(p.IDs, ids[i])
	}
	return p
}

// stored is the sums under key, or none, as they come back from JSON.
func stored(t *testing.T, sums map[string]Sums, key, currency string) Sums {
	t.Helper()
	s, ok := sums[key]
	if !ok {
		var err error
		if s, err = NewSums(currency); err != nil {
			t.Fatal(err)
		}
	}
	var back Sums
	if err := json.Unmarshal([]byte(asJSON(t, s)), &back); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back, s) {
		t.Fatalf("sums under %q do not come back from JSON as they went:\n got %s\nwant %s", key, asJSON(t, back), asJSON(t, s))
	}
	return back
}

func asJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// An item renamed between two bills is reported under the name on the
// first order with it, however the orders were summed and added.
func TestSumsNameAGroupByItsFirstOrder(t *testing.T) {
	sold := func(name, no string) []shift.StampedEvent {
		b := newBill(t, 1, order.ChannelCounter, 3)
		b.line(2, name, 1, 12000, gst5)
		b.pay(order.PaymentCard, 12600)
		b.invoice(no)
		return b.events
	}
	in := Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Categories: menu,
		Orders: [][]shift.StampedEvent{sold("Espresso", "INV/26-27/000001"), sold("Espresso, double", "INV/26-27/000002")},
		IDs:    []int64{40, 41}}
	r, err := build(t, in)
	if err != nil {
		t.Fatal(err)
	}
	if got := r.ByItem[0].Name; got != "Espresso" || r.ByItem[0].Qty != 2 {
		t.Errorf("the item is %q x %d, want Espresso x 2", got, r.ByItem[0].Qty)
	}

	// The later order summed first, the earlier added to it: the same name.
	later, err := SumEach(part(in, in.IDs, []int{1}), func(shift.StampedEvent) []string { return []string{"k"} })
	if err != nil {
		t.Fatal(err)
	}
	earlier, err := SumEach(part(in, in.IDs, []int{0}), func(shift.StampedEvent) []string { return []string{"k"} })
	if err != nil {
		t.Fatal(err)
	}
	sum, err := later["k"].Add(earlier["k"])
	if err != nil {
		t.Fatal(err)
	}
	if g := sum.Items["2"]; g.Name != "Espresso" || g.First != 40 {
		t.Errorf("added, the item is %q from order %d, want Espresso from 40", g.Name, g.First)
	}

	// Given out of the order of their IDs, the lower ID's name all the same.
	backwards := in
	backwards.Orders = [][]shift.StampedEvent{in.Orders[1], in.Orders[0]}
	backwards.IDs = []int64{41, 40}
	r, err = build(t, backwards)
	if err != nil {
		t.Fatal(err)
	}
	if got := r.ByItem[0].Name; got != "Espresso" {
		t.Errorf("orders out of order: the item is %q, want Espresso", got)
	}

	// The same order's sums twice are not two orders.
	if _, err := earlier["k"].Add(earlier["k"]); err == nil {
		t.Error("an order's sums were added to themselves")
	}
}

// A menu that gives two categories one ID still names the group the same
// each time: by the item met first.
func TestFinishNamesACategoryTheSameEachTime(t *testing.T) {
	b := newBill(t, 1, order.ChannelCounter, 3)
	b.line(1, "Croissant", 1, 10000, gst5)
	b.line(2, "Espresso", 1, 12000, gst5)
	b.pay(order.PaymentCard, 23100)
	b.invoice("INV/26-27/000001")
	twoInOne := map[int64]Category{1: {ID: 5, Name: "Bakery"}, 2: {ID: 5, Name: "Coffee"}}
	sums, err := SumEach(Input{Currency: "INR", Taxes: gstCafe, Orders: [][]shift.StampedEvent{b.events}},
		func(shift.StampedEvent) []string { return []string{"k"} })
	if err != nil {
		t.Fatal(err)
	}
	for range 50 {
		r, err := Finish(sums["k"], twoInOne)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.ByCategory) != 1 || r.ByCategory[0].Name != "Bakery" || r.ByCategory[0].Qty != 2 {
			t.Fatalf("categories %+v, want one, Bakery x 2", r.ByCategory)
		}
	}
}

// A tip taken before a report and voided in it, beside the same tip taken
// in it on another bill, comes to nothing for that person: dropped from
// TipsBy only when the two are together, as Build drops it.
func TestSumsDropATipperOnlyWhenTheWholeComesToNothing(t *testing.T) {
	voided := newBill(t, 1, order.ChannelCounter, 3)
	voided.line(2, "Espresso", 1, 12000, gst5)
	id := voided.as(3, order.PaymentTendered{Method: order.PaymentCash, Amount: inr(12600), Tip: inr(1500), TenderedBy: 3})
	voided.in(2).as(2, order.PaymentVoided{PaymentID: id, Reason: "wrong bill", AuthorisedBy: 2})
	tipped := newBill(t, 2, order.ChannelCounter, 3)
	tipped.line(2, "Espresso", 1, 12000, gst5)
	tipped.as(3, order.PaymentTendered{Method: order.PaymentCard, Amount: inr(12600), Tip: inr(1500), TenderedBy: 3})
	tipped.invoice("INV/26-27/000001")

	r, err := build(t, Input{ShiftID: 2, Currency: "INR", Taxes: gstCafe, Categories: menu,
		Orders: [][]shift.StampedEvent{voided.events, tipped.events}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.TipsBy) != 0 || !r.Tips.IsZero() {
		t.Errorf("tips %s by %+v, want nothing by nobody", r.Tips, r.TipsBy)
	}
}

func TestSumsRefuseWhatDoesNotAdd(t *testing.T) {
	inr, err := NewSums("INR")
	if err != nil {
		t.Fatal(err)
	}
	gbp, err := NewSums("GBP")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := inr.Add(gbp); err == nil {
		t.Error("rupees and pounds were added")
	}
	if _, err := NewSums("inr"); err == nil {
		t.Error("sums in a currency that is not one were made")
	}
	big := inr
	big.Tips = money.Amount{Minor: 1 << 62, Currency: "INR"}
	if _, err := big.Add(big); !errors.Is(err, money.ErrOverflow) {
		t.Errorf("adding past what a rupee figure holds: %v", err)
	}
	odd := inr
	odd.Items = map[string]GroupSums{"espresso": {Name: "Espresso", Gross: inr.Tips, Discounts: inr.Tips, Tax: inr.Tips, Total: inr.Tips}}
	if _, err := Finish(odd, menu); err == nil {
		t.Error("sums with an item under a key that is no item's ID were finished")
	}
	if _, err := Finish(Sums{Currency: "inr"}, menu); err == nil {
		t.Error("sums in a currency that is not one were finished")
	}
	if _, err := SumEach(Input{Currency: "INR", Orders: [][]shift.StampedEvent{nil}, IDs: []int64{1, 2}}, nil); err == nil {
		t.Error("two IDs for one order were taken")
	}
}

// The sums of no orders finish to the empty report Build gives, every list
// there and empty.
func TestNewSumsFinishToTheEmptyReport(t *testing.T) {
	s, err := NewSums("INR")
	if err != nil {
		t.Fatal(err)
	}
	got, err := Finish(s, menu)
	if err != nil {
		t.Fatal(err)
	}
	want, err := build(t, Input{ShiftID: 1, Currency: "INR"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s\nwant %s", asJSON(t, got), asJSON(t, want))
	}
	if asJSON(t, got.ByItem) != "[]" || asJSON(t, got.Payments) != "[]" || asJSON(t, got.TipsBy) != "[]" {
		t.Errorf("an empty report's lists are not empty lists: %s", asJSON(t, got))
	}
}
