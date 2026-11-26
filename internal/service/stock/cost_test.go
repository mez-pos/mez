package stock

import (
	"context"
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/stock"
)

func inr(minor int64) money.Amount { return money.Amount{Minor: minor, Currency: "INR"} }

// unitCosts is the cost kept on each of an item's movements, oldest first.
func (f fixture) unitCosts(t *testing.T, itemID int64) []int64 {
	t.Helper()
	rows, err := f.d.Writer().QueryContext(context.Background(), `SELECT unit_cost FROM stock_movements WHERE stock_item_id = ? ORDER BY id`, itemID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var c int64
		if err := rows.Scan(&c); err != nil {
			t.Fatal(err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func (f fixture) costOf(t *testing.T, itemID int64) money.Amount {
	t.Helper()
	items, err := f.s.Items(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range items {
		if it.ID == itemID {
			return it.Cost
		}
	}
	t.Fatalf("no item %d", itemID)
	return money.Amount{}
}

func TestAnItemsCost(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	// With none given it is not known, and still in the venue's currency.
	beans := f.item(t, 1, "Beans", stock.Gram, 0)
	if got := f.costOf(t, beans); got != inr(0) {
		t.Errorf("a cost not given is %+v, want 0 INR", got)
	}
	milk, err := f.s.CreateItem(ctx, 1, ItemInput{Name: "Milk", Unit: stock.Millilitre, Cost: inr(6000)})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.costOf(t, milk); got != inr(6000) {
		t.Errorf("milk costs %+v, want 60.00 a litre", got)
	}
	if err := f.s.UpdateItem(ctx, 1, milk, ItemInput{Name: "Milk", Unit: stock.Millilitre, Cost: inr(6400)}); err != nil {
		t.Fatal(err)
	}
	if got := f.costOf(t, milk); got != inr(6400) {
		t.Errorf("milk now costs %+v, want 64.00", got)
	}
	// Left out of an edit, it is not known again: the form sends it whole.
	if err := f.s.UpdateItem(ctx, 1, milk, ItemInput{Name: "Milk", Unit: stock.Millilitre}); err != nil {
		t.Fatal(err)
	}
	if got := f.costOf(t, milk); got != inr(0) {
		t.Errorf("milk now costs %+v, want not known", got)
	}
	if c, err := f.s.Currency(ctx, 1); err != nil || c != "INR" {
		t.Errorf("currency %q, %v", c, err)
	}

	refusals := []struct {
		name string
		cost money.Amount
	}{
		{"below zero", inr(-1)},
		{"too large", inr(stock.MaxCost + 1)},
		{"another currency", money.Amount{Minor: 100, Currency: "USD"}},
		{"another currency, nothing", money.Amount{Currency: "USD"}},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			var inv *Invalid
			_, err := f.s.CreateItem(ctx, 1, ItemInput{Name: "Sugar " + tt.name, Unit: stock.Gram, Cost: tt.cost})
			if !errors.As(err, &inv) || inv.Field != "cost" {
				t.Errorf("create: err = %v, want the cost refused", err)
			}
			err = f.s.UpdateItem(ctx, 1, beans, ItemInput{Name: "Beans", Unit: stock.Gram, Cost: tt.cost})
			if !errors.As(err, &inv) || inv.Field != "cost" {
				t.Errorf("update: err = %v, want the cost refused", err)
			}
		})
	}
}

// A movement keeps the cost as it was when it was written; a later change
// of cost touches none of them.
func TestAMovementKeepsItsCost(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	milk, err := f.s.CreateItem(ctx, 1, ItemInput{Name: "Milk", Unit: stock.Millilitre, Cost: inr(6000)})
	if err != nil {
		t.Fatal(err)
	}
	record := func(in MovementInput) {
		t.Helper()
		if _, err := f.s.Record(ctx, 1, f.asha, milk, in); err != nil {
			t.Fatal(err)
		}
	}
	record(MovementInput{Kind: stock.Received, Qty: 5000 * stock.PerUnit})
	if err := f.s.UpdateItem(ctx, 1, milk, ItemInput{Name: "Milk", Unit: stock.Millilitre, Cost: inr(6400)}); err != nil {
		t.Fatal(err)
	}
	record(MovementInput{Kind: stock.Counted, Qty: 4500 * stock.PerUnit})
	if err := f.s.UpdateItem(ctx, 1, milk, ItemInput{Name: "Milk", Unit: stock.Millilitre}); err != nil {
		t.Fatal(err)
	}
	record(MovementInput{Kind: stock.Wasted, Qty: 100 * stock.PerUnit, Reason: stock.Spilled})

	got := f.unitCosts(t, milk)
	want := []int64{6000, 6400, 0}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("unit costs %v, want %v", got, want)
	}
}

// Stock received at a cost makes that its cost from then on, and the
// movement carries it; one received with no cost leaves it as it was (EB-17,
// Phase 20 Task 49b, ADR-675). Cost follows what is bought.
func TestReceivingTakesACost(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	milk, err := f.s.CreateItem(ctx, 1, ItemInput{Name: "Milk", Unit: stock.Millilitre, Cost: inr(6000)})
	if err != nil {
		t.Fatal(err)
	}
	cost := func(c money.Amount) *money.Amount { return &c }
	steps := []struct {
		name     string
		in       MovementInput
		wantCost money.Amount // the item's after
		wantUnit money.Amount // what the movement was written at, and what Record says
	}{
		{"at a new cost", MovementInput{Kind: stock.Received, Qty: 5000 * stock.PerUnit, Cost: cost(inr(6400))}, inr(6400), inr(6400)},
		{"with no cost", MovementInput{Kind: stock.Received, Qty: 1000 * stock.PerUnit}, inr(6400), inr(6400)},
		{"at a cost of nothing, which keeps it", MovementInput{Kind: stock.Received, Qty: 1000 * stock.PerUnit, Cost: cost(inr(0))}, inr(6400), inr(6400)},
		{"at the same cost", MovementInput{Kind: stock.Received, Qty: 1000 * stock.PerUnit, Cost: cost(inr(6400))}, inr(6400), inr(6400)},
		{"cheaper", MovementInput{Kind: stock.Received, Qty: 1000 * stock.PerUnit, Cost: cost(inr(5850))}, inr(5850), inr(5850)},
	}
	for i, tt := range steps {
		r, err := f.s.Record(ctx, 1, f.asha, milk, tt.in)
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if got := f.costOf(t, milk); got != tt.wantCost {
			t.Errorf("%s: the item costs %+v, want %+v", tt.name, got, tt.wantCost)
		}
		if r.UnitCost != tt.wantUnit {
			t.Errorf("%s: recorded at %+v, want %+v", tt.name, r.UnitCost, tt.wantUnit)
		}
		if got := f.unitCosts(t, milk)[i]; got != tt.wantUnit.Minor {
			t.Errorf("%s: the movement keeps %d, want %d", tt.name, got, tt.wantUnit.Minor)
		}
	}
	// A count after it is valued at the cost received, as any movement is.
	f.record(t, milk, MovementInput{Kind: stock.Counted, Qty: 8000 * stock.PerUnit})
	if got := f.unitCosts(t, milk)[5]; got != 5850 {
		t.Errorf("a count after it keeps %d, want 5850", got)
	}
	// The history says what each was received at.
	moves, _, err := f.s.Movements(ctx, 1, milk, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if moves[1].Kind != stock.Received || moves[1].UnitCost != inr(5850) || moves[5].UnitCost != inr(6400) {
		t.Errorf("history %+v and %+v, want received at 58.50 and 64.00", moves[1], moves[5])
	}

	refusals := []struct {
		name string
		in   MovementInput
	}{
		{"below zero", MovementInput{Kind: stock.Received, Qty: stock.PerUnit, Cost: cost(inr(-1))}},
		{"too large", MovementInput{Kind: stock.Received, Qty: stock.PerUnit, Cost: cost(inr(stock.MaxCost + 1))}},
		{"another currency", MovementInput{Kind: stock.Received, Qty: stock.PerUnit, Cost: cost(money.Amount{Minor: 100, Currency: "USD"})}},
		{"on a write-off", MovementInput{Kind: stock.Wasted, Qty: stock.PerUnit, Reason: stock.Spilled, Cost: cost(inr(100))}},
		{"on a count", MovementInput{Kind: stock.Counted, Qty: stock.PerUnit, Cost: cost(inr(100))}},
	}
	// A good cost with an amount refused is refused whole: the cost is not taken.
	if _, err := f.s.Record(ctx, 1, f.asha, milk, MovementInput{Kind: stock.Received, Qty: 0, Cost: cost(inr(9900))}); fieldOf(err) != "qty" {
		t.Errorf("no amount, with a cost: err = %v, want the amount refused", err)
	}
	before := len(f.unitCosts(t, milk))
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := f.s.Record(ctx, 1, f.asha, milk, tt.in); fieldOf(err) != "cost" {
				t.Errorf("err = %v, want the cost refused", err)
			}
		})
	}
	if got := f.costOf(t, milk); got != inr(5850) {
		t.Errorf("after the refusals the item costs %+v, want 58.50 still", got)
	}
	if got := len(f.unitCosts(t, milk)); got != before {
		t.Errorf("%d movements after the refusals, want %d: none written", got, before)
	}

	// A retired ingredient takes no delivery, and so no cost.
	if err := f.s.SetItemActive(ctx, 1, milk, false); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.Record(ctx, 1, f.asha, milk, MovementInput{Kind: stock.Received, Qty: stock.PerUnit, Cost: cost(inr(9900))}); !errors.Is(err, ErrRetired) {
		t.Errorf("retired: err = %v, want ErrRetired", err)
	}
	if got := f.costOf(t, milk); got != inr(5850) {
		t.Errorf("a retired ingredient's delivery moved its cost to %+v", got)
	}
}
