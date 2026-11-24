package stock

import (
	"context"
	"reflect"
	"testing"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/domain/stock"
)

// soldMenu reads venue 1's menu as a till does, and the two versions: the
// menu as sold and the menu as edited.
func (f fixture) soldMenu(t *testing.T) (m menu.Menu, sold, edited int64) {
	t.Helper()
	ctx := context.Background()
	m, err := f.d.Menu(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if edited, err = f.d.Queries().MenuVersion(ctx, 1); err != nil {
		t.Fatal(err)
	}
	return m, m.Version, edited
}

// A dish and a choice say what their own recipes have run out of; one set
// to sell out by itself makes them sold out; stock received brings them
// back; a retired item marks nothing (ADR-618).
func TestTheMenuSaysWhatHasRunOut(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	latte, dairy := menuOf(t, f, 1)
	beans := f.item(t, 1, "Beans", stock.Gram, 0)
	milk := f.item(t, 1, "Milk", stock.Millilitre, 0)
	cocoa := f.item(t, 1, "Cocoa", stock.Gram, 0)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(f.s.SetItemRecipe(ctx, 1, latte, []RecipePart{{beans, 18 * stock.PerUnit}, {cocoa, 2 * stock.PerUnit}}))
	must(f.s.SetModifierRecipe(ctx, 1, dairy, []RecipePart{{milk, 200 * stock.PerUnit}}))

	marks := func() (it menu.Item, md menu.Modifier) {
		t.Helper()
		m, _, _ := f.soldMenu(t)
		return m.Items[0], m.Groups[0].Modifiers[0]
	}

	it, md := marks()
	if !reflect.DeepEqual(it.RunOut, []string{"Beans", "Cocoa"}) || it.SoldOutByStock {
		t.Errorf("nothing received: Latte %v sold out %v, want both named and on sale", it.RunOut, it.SoldOutByStock)
	}
	if !reflect.DeepEqual(md.RunOut, []string{"Milk"}) || md.SoldOutByStock {
		t.Errorf("nothing received: Dairy %v sold out %v", md.RunOut, md.SoldOutByStock)
	}

	f.record(t, beans, MovementInput{Kind: stock.Received, Qty: 1000 * stock.PerUnit})
	if it, _ = marks(); !reflect.DeepEqual(it.RunOut, []string{"Cocoa"}) {
		t.Errorf("beans received: Latte has run out of %v, want Cocoa alone", it.RunOut)
	}

	must(f.s.UpdateItem(ctx, 1, milk, ItemInput{Name: "Milk", Unit: stock.Millilitre, SoldOutAtZero: true}))
	if it, md = marks(); !md.SoldOutByStock || it.SoldOutByStock {
		t.Errorf("milk set to sell out: Dairy sold out %v, Latte sold out %v; want Dairy, and Latte on sale (its milk is not needed)",
			md.SoldOutByStock, it.SoldOutByStock)
	}
	items, err := f.s.Items(ctx, 1)
	must(err)
	for _, x := range items {
		if x.ID == milk && (!x.SoldOutAtZero || !x.NoneLeft) {
			t.Errorf("the stock page's milk: %+v, want sold out at zero and none left", x)
		}
	}

	f.record(t, milk, MovementInput{Kind: stock.Received, Qty: 5000 * stock.PerUnit})
	if _, md = marks(); md.RunOut != nil || md.SoldOutByStock {
		t.Errorf("milk received: Dairy %v sold out %v, want back on sale", md.RunOut, md.SoldOutByStock)
	}

	must(f.s.UpdateItem(ctx, 1, cocoa, ItemInput{Name: "Cocoa", Unit: stock.Gram, SoldOutAtZero: true}))
	if it, _ = marks(); !it.SoldOutByStock {
		t.Error("cocoa set to sell out with none left: Latte is on sale")
	}
	must(f.s.SetItemActive(ctx, 1, cocoa, false))
	if it, _ = marks(); it.RunOut != nil || it.SoldOutByStock {
		t.Errorf("cocoa retired: Latte %v sold out %v, want nothing marked", it.RunOut, it.SoldOutByStock)
	}
}

// The menu as sold moves when an item goes to none left or comes back, and
// when a stock item or a recipe is edited; the menu as edited, which a
// price import checks, does not (ADR-618). The screens are told when it
// moves, and not when it stays.
func TestTheMenuAsSoldMovesWithWhatHasRunOut(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	latte, _ := menuOf(t, f, 1)
	told := 0
	s, err := New(f.d, clock{}, func(venueID int64) {
		if venueID == 1 {
			told++
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	beans := f.item(t, 1, "Beans", stock.Gram, 0)
	if err := s.SetItemRecipe(ctx, 1, latte, []RecipePart{{beans, 18 * stock.PerUnit}}); err != nil {
		t.Fatal(err)
	}
	_, sold, edited := f.soldMenu(t)

	tests := []struct {
		name  string
		move  MovementInput
		moves bool
	}{
		{"received from nothing", MovementInput{Kind: stock.Received, Qty: 1000 * stock.PerUnit}, true},
		{"received with some left", MovementInput{Kind: stock.Received, Qty: 500 * stock.PerUnit}, false},
		{"wasted to nothing", MovementInput{Kind: stock.Wasted, Qty: 1500 * stock.PerUnit, Reason: stock.Spilled}, true},
		{"counted as nothing, as the ledger says", MovementInput{Kind: stock.Counted, Qty: 0}, false},
		{"corrected to a gram", MovementInput{Kind: stock.Adjusted, Qty: stock.PerUnit, Note: "found a bag"}, true},
		{"corrected below", MovementInput{Kind: stock.Adjusted, Qty: -2 * stock.PerUnit, Note: "miscount"}, true},
		{"corrected, still below", MovementInput{Kind: stock.Adjusted, Qty: stock.PerUnit / 2, Note: "half"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := told
			if _, err := s.Record(ctx, 1, f.asha, beans, tt.move); err != nil {
				t.Fatal(err)
			}
			_, now, nowEdited := f.soldMenu(t)
			if (now != sold) != tt.moves || (told != before) != tt.moves {
				t.Errorf("the menu as sold %d -> %d, the screens told %d times; want it moved %v", sold, now, told-before, tt.moves)
			}
			if nowEdited != edited {
				t.Errorf("the menu as edited moved with the stock: %d -> %d", edited, nowEdited)
			}
			sold = now
		})
	}

	for _, edit := range []struct {
		name string
		do   func() error
	}{
		{"a stock item edited", func() error { return s.UpdateItem(ctx, 1, beans, ItemInput{Name: "Coffee beans", Unit: stock.Gram}) }},
		{"a recipe edited", func() error { return s.SetItemRecipe(ctx, 1, latte, nil) }},
		{"a stock item retired", func() error { return s.SetItemActive(ctx, 1, beans, false) }},
	} {
		before := told
		if err := edit.do(); err != nil {
			t.Fatalf("%s: %v", edit.name, err)
		}
		if _, now, _ := f.soldMenu(t); now == sold || told == before {
			t.Errorf("%s: the menu as sold stayed at %d, the screens told %d times", edit.name, now, told-before)
		}
		_, sold, _ = f.soldMenu(t)
	}
	if drift, err := f.d.Queries().StockLedgerDrift(ctx, 1); err != nil || len(drift) != 0 {
		t.Errorf("on hand apart from its ledger: %+v, %v", drift, err)
	}
}

// A close that sells the last of something moves the menu as sold in its
// own transaction, and one that leaves some does not; a close after a void
// that puts the stock back brings it back.
func TestASaleThatRunsSomethingOut(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	latte, _ := menuOf(t, f, 1)
	beans := f.item(t, 1, "Beans", stock.Gram, 0)
	if err := f.s.SetItemRecipe(ctx, 1, latte, []RecipePart{{beans, 18 * stock.PerUnit}}); err != nil {
		t.Fatal(err)
	}
	f.record(t, beans, MovementInput{Kind: stock.Received, Qty: 36 * stock.PerUnit})
	sell := func(orderID, lattes int64) {
		t.Helper()
		err := f.d.WriteTx(ctx, func(q *gen.Queries) error {
			return DeductSale(ctx, q, Sale{VenueID: 1, OrderID: orderID, StaffID: f.asha, Lines: []stock.SoldLine{{ItemID: latte, Qty: lattes}}, At: now})
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	_, sold, _ := f.soldMenu(t)

	sell(1, 1)
	m, after, _ := f.soldMenu(t)
	if after != sold || m.Items[0].RunOut != nil {
		t.Errorf("one latte of two: the menu as sold %d -> %d, Latte short of %v", sold, after, m.Items[0].RunOut)
	}
	sell(2, 1)
	m, after, _ = f.soldMenu(t)
	if after == sold || !reflect.DeepEqual(m.Items[0].RunOut, []string{"Beans"}) {
		t.Errorf("the last latte's beans: the menu as sold %d -> %d, Latte short of %v", sold, after, m.Items[0].RunOut)
	}
	sold = after
	sell(2, 0) // reopened, the latte voided, closed again: its beans go back
	m, after, _ = f.soldMenu(t)
	if after == sold || m.Items[0].RunOut != nil {
		t.Errorf("the beans put back: the menu as sold %d -> %d, Latte short of %v", sold, after, m.Items[0].RunOut)
	}
}

// A closing count that finds some of what had run out brings it back.
func TestAClosingCountThatFindsWhatHadRunOut(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	latte, _ := menuOf(t, f, 1)
	ice := f.flagged(t, 1, "Ice", stock.Gram)
	if err := f.s.SetItemRecipe(ctx, 1, latte, []RecipePart{{ice, 50 * stock.PerUnit}}); err != nil {
		t.Fatal(err)
	}
	shiftID := f.shift(t, 1, "shf_RUNOUT01", "open")
	_, sold, _ := f.soldMenu(t)
	if _, err := f.s.RecordClosingCount(ctx, 1, f.asha, shiftID, []ClosingCountInput{{StockItemID: ice, Qty: 800 * stock.PerUnit}}); err != nil {
		t.Fatal(err)
	}
	m, after, _ := f.soldMenu(t)
	if after == sold || m.Items[0].RunOut != nil {
		t.Errorf("ice counted at 800 g: the menu as sold %d -> %d, Latte short of %v", sold, after, m.Items[0].RunOut)
	}
}
