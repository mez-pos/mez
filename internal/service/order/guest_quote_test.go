package order

import (
	"context"
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/domain/order"
)

// TestQuoteRoundIsWhatPlacingItAsks: the cart priced before it is placed is
// what the round asks or adds once it is, at a table with no ticket and at
// one whose bill has a discount on it, where a cart priced on its own would
// be wrong by the discount.
func TestQuoteRoundIsWhatPlacingItAsks(t *testing.T) {
	tests := []struct {
		name string
		seat bool
		want order.Rise
	}{
		// 560.00 of dishes and 5% GST on top (newService's venue).
		{"a table with no ticket", false, order.Rise{Dishes: inr(56000), Discount: inr(0), Tax: inr(2800), Total: inr(58800)}},
		// The 10% off the bill reaches the round's dishes: 56.00 of 560.00,
		// and the tax is on the 504.00 left.
		{"a seated table with 10% off its bill", true, order.Rise{Dishes: inr(56000), Discount: inr(5600), Tax: inr(2520), Total: inr(52920)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newPrepayWorld(t, true, PayFirst)
			ctx := context.Background()
			if tt.seat {
				opened := must(t)(w.s.Open(ctx, cashier(""), OpenOrder{Channel: order.ChannelCounter, TableID: 4, Covers: 2}))
				must(t)(w.s.AddLine(ctx, cashier(""), opened.OrderID, dosa(1)))
				must(t)(w.s.ApplyDiscount(ctx, cashier(""), opened.OrderID, ApplyDiscount{
					Scope: order.ScopeOrder, Kind: order.DiscountPercent, BasisPoints: 1000, Reason: "regular",
				}))
			}
			cart := w.g.twoOatAndABrownie(4)
			got, err := w.s.QuoteRound(ctx, 1, 4, cart.Picks, "")
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("quote = %+v, want %+v", got, tt.want)
			}
			// Nothing was placed: no round, and the bill is as it was.
			if n := orderCount(t, w.d); n != map[bool]int{false: 0, true: 1}[tt.seat] {
				t.Errorf("%d orders after a quote", n)
			}
			round, err := party(t, w.s).PlaceRound(ctx, guest("k1"), cart)
			if err != nil {
				t.Fatal(err)
			}
			if round.Due != got.Total {
				t.Errorf("the round asks %v, the cart said %v", round.Due, got.Total)
			}
		})
	}
}

// TestQuoteRoundToCollect: no table, so a ticket of its own, which is what
// an order to collect asks to be paid.
func TestQuoteRoundToCollect(t *testing.T) {
	w := newPrepayWorld(t, true, PayFirst)
	got, err := w.s.QuoteRound(context.Background(), 1, 0, w.g.twoOatAndABrownie(0).Picks, "")
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != inr(58800) || got.Tax != inr(2800) {
		t.Errorf("quote = %+v, want 588.00 with 28.00 of tax", got)
	}
}

// TestQuoteRoundOnABillThatIsDone: a bill paid in full gives way to a new
// one when the next round is placed (ADR-372), so the cart is priced as a
// ticket of its own, and placing it agrees.
func TestQuoteRoundOnABillThatIsDone(t *testing.T) {
	w := newPrepayWorld(t, true, PayFirst)
	ctx := context.Background()
	opened := must(t)(w.s.Open(ctx, cashier(""), OpenOrder{Channel: order.ChannelCounter, TableID: 4, Covers: 2}))
	must(t)(w.s.AddLine(ctx, cashier(""), opened.OrderID, dosa(1)))
	must(t)(w.s.ApplyDiscount(ctx, cashier(""), opened.OrderID, ApplyDiscount{
		Scope: order.ScopeOrder, Kind: order.DiscountPercent, BasisPoints: 1000, Reason: "regular",
	}))
	// 120.00 less 10%, with 5% on top: 113.40, paid, and so invoiced.
	must(t)(w.s.TenderPayment(ctx, cashier(""), opened.OrderID, TenderPayment{Method: order.PaymentCash, Amount: inr(11340)}))
	got, err := w.s.QuoteRound(ctx, 1, 4, w.g.twoOatAndABrownie(4).Picks, "")
	if err != nil || got != (order.Rise{Dishes: inr(56000), Discount: inr(0), Tax: inr(2800), Total: inr(58800)}) {
		t.Fatalf("quote = %+v, %v; want 588.00 with no discount: the paid bill's is not the next one's", got, err)
	}
	round, err := party(t, w.s).PlaceRound(ctx, guest("k1"), w.g.twoOatAndABrownie(4))
	if err != nil || round.Due != got.Total {
		t.Errorf("the round asks %v (%v), the cart said %v", round.Due, err, got.Total)
	}
}

// TestQuoteRoundOnABillThatTakesNoMore: a bill on hold takes no round, so
// the cart is refused as the round is, and no price is shown for it.
func TestQuoteRoundOnABillThatTakesNoMore(t *testing.T) {
	w := newPrepayWorld(t, true, PayFirst)
	ctx := context.Background()
	opened := must(t)(w.s.Open(ctx, cashier(""), OpenOrder{Channel: order.ChannelCounter, TableID: 4, Covers: 2}))
	must(t)(w.s.AddLine(ctx, cashier(""), opened.OrderID, dosa(1)))
	must(t)(w.s.Hold(ctx, cashier(""), opened.OrderID))
	if _, err := w.s.QuoteRound(ctx, 1, 4, w.g.twoOatAndABrownie(4).Picks, ""); !errors.Is(err, ErrTableBusy) {
		t.Errorf("quote on a bill on hold: err = %v, want %v", err, ErrTableBusy)
	}
	if _, err := party(t, w.s).PlaceRound(ctx, guest("k1"), w.g.twoOatAndABrownie(4)); !errors.Is(err, ErrTableBusy) {
		t.Errorf("placing it: err = %v, want %v as the quote said", err, ErrTableBusy)
	}
}

func TestQuoteRoundRefuses(t *testing.T) {
	w := newPrepayWorld(t, true, PayFirst)
	tooMany := make([]menu.Pick, MaxRoundLines+1)
	for i := range tooMany {
		tooMany[i] = menu.Pick{ItemID: w.g.brownie, Qty: 1}
	}
	tests := []struct {
		name    string
		venue   int64
		table   int64
		picks   []menu.Pick
		wantErr error
	}{
		{"nothing in it", 1, 4, nil, ErrInvalidCommand},
		{"more lines than a round takes", 1, 4, tooMany, ErrInvalidCommand},
		{"no venue", 0, 4, []menu.Pick{{ItemID: w.g.brownie, Qty: 1}}, ErrInvalidCommand},
		{"a dish not on the menu", 1, 4, []menu.Pick{{ItemID: 999, Qty: 1}}, menu.ErrNoSuchItem},
		{"a flat white with no milk", 1, 4, []menu.Pick{{ItemID: w.g.white, Qty: 1}}, menu.ErrChoices},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := w.s.QuoteRound(context.Background(), tt.venue, tt.table, tt.picks, "")
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

// TestQuoteRoundReadsTheBillOnlyForItsParty: where guests pay at the end, a
// sticker's code says nothing of the party's bill (ADR-262). A phone with
// no session, or one that is not good, has the cart priced as a bill of its
// own, whatever the bill holds or how it stands; a phone bound to the bill
// has it priced on it, discount and all.
func TestQuoteRoundReadsTheBillOnlyForItsParty(t *testing.T) {
	s, d, _ := newService(t)
	g := seedGuestMenu(t, d)
	ctx := context.Background()
	id := open(t, s).OrderID // table 4
	must(t)(s.AddLine(ctx, cashier(""), id, dosa(1)))
	must(t)(s.ApplyDiscount(ctx, cashier(""), id, ApplyDiscount{
		Scope: order.ScopeOrder, Kind: order.DiscountPercent, BasisPoints: 1000, Reason: "regular",
	}))
	picks := g.twoOatAndABrownie(4).Picks
	alone := order.Rise{Dishes: inr(56000), Discount: inr(0), Tax: inr(2800), Total: inr(58800)}
	onTheBill := order.Rise{Dishes: inr(56000), Discount: inr(5600), Tax: inr(2520), Total: inr(52920)}
	bound := boundSession(t, s, 1, 4)

	quote := func(session string) (order.Rise, error) { return s.QuoteRound(ctx, 1, 4, picks, session) }
	for name, tc := range map[string]struct {
		session string
		want    order.Rise
	}{
		"no session":        {"", alone},
		"not a session":     {"nonsense", alone},
		"bound to the bill": {bound, onTheBill},
	} {
		if got, err := quote(tc.session); err != nil || got != tc.want {
			t.Errorf("%s: quote = %+v, %v; want %+v", name, got, err, tc.want)
		}
	}

	// On hold: the party is told the table takes no order; anyone else is
	// answered as before, the bill's state no business of theirs.
	must(t)(s.Hold(ctx, cashier(""), id))
	if got, err := quote(""); err != nil || got != alone {
		t.Errorf("no session, the bill on hold: quote = %+v, %v; want %+v", got, err, alone)
	}
	if _, err := quote(bound); !errors.Is(err, ErrTableBusy) {
		t.Errorf("bound, the bill on hold: err = %v, want %v", err, ErrTableBusy)
	}
}
