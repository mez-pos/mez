package order

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// takeaway opens what the till rings up at the counter with no table.
func takeaway(t *testing.T, s *Service) Result {
	t.Helper()
	return must(t)(s.Open(context.Background(), cashier(""), OpenOrder{Channel: order.ChannelCounter}))
}

// kinds is the types of a command's events, in order.
func kinds(res Result) []order.Type {
	out := make([]order.Type, len(res.Events))
	for i, e := range res.Events {
		out[i] = e.Type
	}
	return out
}

// sentTo is the stations a command's events sent tickets to.
func sentTo(res Result) []string {
	var out []string
	for _, e := range res.Events {
		if pl, ok := e.Payload.(order.TicketSent); ok {
			out = append(out, pl.Station)
		}
	}
	return out
}

// TestTheSettlingPaymentOfACounterSale (ADR-383): a sale rung up at the
// counter with no table is sent, paid, invoiced and closed by the payment
// that settles it, in the one command. A table's ticket and a part payment
// are left as they were.
func TestTheSettlingPaymentOfACounterSale(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		// open starts the order; send taps Send before paying.
		open   func(t *testing.T, s *Service) Result
		send   bool
		part   bool
		closed bool
		sent   []string
	}{
		{name: "never sent: the payment sends it and closes it", open: takeaway, closed: true, sent: []string{"kitchen", "bar"}},
		{name: "sent first: the payment only closes it", open: takeaway, send: true, closed: true},
		{name: "a part payment sends nothing and leaves it open", open: takeaway, part: true},
		{name: "a table's ticket paid in full stays at its table (ADR-372)", open: open},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _, _ := newService(t)
			id := tt.open(t, s).OrderID
			must(t)(s.AddLine(ctx, cashier(""), id, dosa(1)))
			res := must(t)(s.AddLine(ctx, cashier(""), id, coffee(1)))
			if tt.send {
				res = must(t)(s.Send(ctx, cashier(""), id))
			}
			amount := res.State.Totals.BalanceDue
			if tt.part {
				amount = inr(amount.Minor / 2)
			}

			paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCash, Amount: amount}))

			if got := paid.State.Status == order.StatusClosed; got != tt.closed {
				t.Fatalf("closed = %v (status %s), want %v; events %v", got, paid.State.Status, tt.closed, kinds(paid))
			}
			if got := sentTo(paid); !slices.Equal(got, tt.sent) {
				t.Errorf("sent to %v, want %v", got, tt.sent)
			}
			if !tt.closed {
				return
			}
			for _, l := range paid.State.Lines {
				if !l.Sent {
					t.Errorf("line %d (%s) never reached its station", l.ID, l.Name)
				}
			}
			got := kinds(paid)
			if !paid.State.Invoiced || got[len(got)-1] != order.TypeOrderClosed {
				t.Errorf("invoiced %v, events %v: want the close last, after the invoice", paid.State.Invoiced, got)
			}
			// Whatever was sent went before the money, so a ticket never
			// follows a closed bill.
			if i := slices.Index(got, order.TypePaymentTendered); i < 0 || slices.Contains(got[i:], order.TypeTicketSent) {
				t.Errorf("events %v: the tickets must come before the payment", got)
			}
		})
	}
}

// TestACounterSaleSendsItsDessertWithThePayment (TILL-35, ADR-509): coffee
// in course 1 and a tart in course 2, as the demo menu has them. Send takes
// the coffee and leaves the tart for a fire, which a closed order cannot
// take, so the payment that settles the sale sends the tart too: before the
// money, on a ticket of its own that names its course, with no course fired.
func TestACounterSaleSendsItsDessertWithThePayment(t *testing.T) {
	ctx := context.Background()
	coffee1 := AddLine{ItemID: 2, Name: "Filter coffee", Qty: 1, UnitPrice: inr(4000), Station: "bar", Course: 1, TaxRate: 5000, HSN: "996331"}
	tart := AddLine{ItemID: 3, Name: "Lemon tart", Qty: 1, UnitPrice: inr(19000), Station: "kitchen", Course: 2, TaxRate: 5000, HSN: "996331"}
	tests := []struct {
		name string
		send bool
		sent []string
	}{
		{name: "never sent: the coffee and the tart go with the payment", sent: []string{"bar", "kitchen"}},
		{name: "the coffee sent first: the tart goes with the payment", send: true, sent: []string{"kitchen"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _, _ := newService(t)
			id := takeaway(t, s).OrderID
			must(t)(s.AddLine(ctx, cashier(""), id, coffee1))
			res := must(t)(s.AddLine(ctx, cashier(""), id, tart))
			if tt.send {
				res = must(t)(s.Send(ctx, cashier(""), id))
				if got := sentTo(res); !slices.Equal(got, []string{"bar"}) {
					t.Fatalf("Send sent to %v: the tart should wait for its course", got)
				}
			}

			paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCash, Amount: res.State.Totals.BalanceDue}))

			if paid.State.Status != order.StatusClosed {
				t.Fatalf("status %s, events %v: want it closed", paid.State.Status, kinds(paid))
			}
			if got := sentTo(paid); !slices.Equal(got, tt.sent) {
				t.Errorf("sent to %v, want %v", got, tt.sent)
			}
			for _, l := range paid.State.Lines {
				if !l.Sent {
					t.Errorf("line %d (%s, course %d) was paid for and never sent", l.ID, l.Name, l.Course)
				}
			}
			// The tart's ticket names its course and is the kitchen's alone;
			// course 2 is sent, never fired: nobody asked for it yet.
			for _, e := range paid.Events {
				if pl, ok := e.Payload.(order.CourseFired); ok && pl.Course == 2 {
					t.Errorf("course 2 fired by the payment: %v", kinds(paid))
				}
			}
			last := paid.State.Tickets[len(paid.State.Tickets)-1]
			if last.Station != "kitchen" || len(last.LineIDs) != 1 || paid.State.Lines[len(paid.State.Lines)-1].ID != last.LineIDs[0] {
				t.Errorf("the tart's ticket = %+v", last)
			}
			got := kinds(paid)
			if i := slices.Index(got, order.TypePaymentTendered); i < 0 || slices.Contains(got[i:], order.TypeTicketSent) {
				t.Errorf("events %v: the tickets must come before the payment", got)
			}
		})
	}
}

// TestClosingACounterSaleItsPaymentClosedIsDone: New Order on a till still
// running the code from before ADR-383 closes after paying. The order is
// closed already, so the close is answered as done, and appends nothing.
func TestClosingACounterSaleItsPaymentClosedIsDone(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	id := takeaway(t, s).OrderID
	res := must(t)(s.AddLine(ctx, cashier(""), id, coffee(2)))
	paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: res.State.Totals.BalanceDue}))
	again, err := s.Close(ctx, cashier("new-order"), id)
	if err != nil {
		t.Fatalf("closing a closed order: %v, want done", err)
	}
	if again.State.Status != order.StatusClosed || len(again.Events) != 0 || again.State.LastSeq != paid.State.LastSeq {
		t.Fatalf("after the second close: status %s, %d events, last seq %d (was %d)", again.State.Status, len(again.Events), again.State.LastSeq, paid.State.LastSeq)
	}
	// A close on an order that is not settled is still refused for that.
	other := takeaway(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), other, coffee(1)))
	if _, err := s.Close(ctx, cashier(""), other); err == nil || errors.Is(err, order.ErrOrderClosed) {
		t.Fatalf("closing an unpaid order: %v, want it refused as owing", err)
	}
}

// TestClosingACounterSaleWithNothingToPaySendsIt (ADR-532): a staff meal,
// every line comped, has nothing to pay, so no payment sends it. Its close
// sends what waits first, as the payment would, then closes with no invoice.
// An emptied sale sends nothing; a sale still owing is refused and sends
// nothing either; a table's order closes as before, for Guests left.
func TestClosingACounterSaleWithNothingToPaySendsIt(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name    string
		open    func(t *testing.T, s *Service) Result
		comp    bool // every line given away: a staff meal
		remove  bool // every line taken off
		refused bool
		sent    []string
	}{
		{name: "a staff meal: the close sends it to its stations", open: takeaway, comp: true, sent: []string{"kitchen", "bar"}},
		{name: "a sale emptied by its bins: nothing to send", open: takeaway, remove: true},
		{name: "a sale still owing: refused, and nothing sent", open: takeaway, refused: true},
		{name: "a table's order comped: closed as before, nothing sent", open: open, comp: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _, _ := newService(t)
			id := tt.open(t, s).OrderID
			must(t)(s.AddLine(ctx, cashier(""), id, dosa(1)))
			res := must(t)(s.AddLine(ctx, cashier(""), id, coffee(1)))
			for _, l := range res.State.Lines {
				switch {
				case tt.comp:
					must(t)(s.CompLine(ctx, cashier(""), id, CompLine{LineID: l.ID, ReasonCode: "staff_meal", AuthorisedBy: 7}))
				case tt.remove:
					must(t)(s.RemoveLine(ctx, cashier(""), id, l.ID))
				}
			}

			closed, err := s.Close(ctx, cashier(""), id)

			if tt.refused {
				if err == nil {
					t.Fatalf("closing a sale that owes: status %s, want it refused", closed.State.Status)
				}
				after := must(t)(s.Order(ctx, 1, id))
				for _, l := range after.State.Lines {
					if l.Sent {
						t.Errorf("a refused close sent line %d (%s)", l.ID, l.Name)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("Close: %v", err)
			}
			if closed.State.Status != order.StatusClosed {
				t.Fatalf("status %s, events %v: want it closed", closed.State.Status, kinds(closed))
			}
			if got := sentTo(closed); !slices.Equal(got, tt.sent) {
				t.Errorf("sent to %v, want %v", got, tt.sent)
			}
			if len(closed.State.Invoices) != 0 {
				t.Errorf("a bill of nothing was invoiced: %+v", closed.State.Invoices)
			}
			if got := kinds(closed); got[len(got)-1] != order.TypeOrderClosed {
				t.Errorf("events %v: want the close last, after any ticket", got)
			}
		})
	}
}

// TestACounterSaleClosesAtTheRoundedCash (ADR-377, ADR-383): cash rounded
// to the venue's step settles the bill, so it closes it too.
func TestACounterSaleClosesAtTheRoundedCash(t *testing.T) {
	s, d, _ := newService(t)
	ctx := context.Background()
	if _, err := d.Writer().ExecContext(ctx, `UPDATE venues SET cash_rounding_step_minor = 50 WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	id := takeaway(t, s).OrderID
	// ₹41.23 and 5% GST is ₹43.29, off the fifty paise step.
	odd := coffee(1)
	odd.UnitPrice = inr(4123)
	res := must(t)(s.AddLine(ctx, cashier(""), id, odd))
	due := res.State.Totals.CashDue
	if due == res.State.Totals.BalanceDue {
		t.Fatalf("the balance %v is on the step: the test needs one that is not", due)
	}
	paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCash, Amount: due}))
	if paid.State.Status != order.StatusClosed {
		t.Fatalf("status %s after cash of %v, want closed", paid.State.Status, due)
	}
}

// TestAVoidedPaymentReopensACounterSaleItClosed (ADR-084): closing at the
// payment takes nothing away from putting a wrong payment right.
func TestAVoidedPaymentReopensACounterSaleItClosed(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	id := takeaway(t, s).OrderID
	res := must(t)(s.AddLine(ctx, cashier(""), id, coffee(1)))
	paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: res.State.Totals.BalanceDue}))
	voided := must(t)(s.VoidPayment(ctx, cashier(""), id, VoidPayment{PaymentID: paid.State.Tenders[0].ID, Reason: "wrong card", AuthorisedBy: 7}))
	if voided.State.Status == order.StatusClosed || voided.State.Totals.BalanceDue != res.State.Totals.BalanceDue {
		t.Fatalf("after the void: status %s, due %v, want open again and owing %v", voided.State.Status, voided.State.Totals.BalanceDue, res.State.Totals.BalanceDue)
	}
}

// TestACounterSalePaidAgainClosesItself (EC-5, ADR-571): a counter sale
// whose payment is voided reopens, and the payment that clears it again
// closes it, as the first did, without a second invoice. A part payment
// leaves it open until the rest; a table's bill stays at its table.
func TestACounterSalePaidAgainClosesItself(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name   string
		open   func(t *testing.T, s *Service) Result
		parts  int
		closed bool
	}{
		{name: "paid again in full", open: takeaway, parts: 1, closed: true},
		{name: "paid again in two parts, closed by the second", open: takeaway, parts: 2, closed: true},
		{name: "a table's bill paid again stays at its table (TILL-51)", open: open, parts: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _, _ := newService(t)
			id := tt.open(t, s).OrderID
			res := must(t)(s.AddLine(ctx, cashier(""), id, coffee(2)))
			due := res.State.Totals.BalanceDue
			paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: due}))
			if paid.State.Status != order.StatusClosed {
				// A table's bill is closed by hand, so the void reopens it as it does a counter sale's.
				must(t)(s.Close(ctx, cashier(""), id))
			}
			voided := must(t)(s.VoidPayment(ctx, cashier(""), id, VoidPayment{PaymentID: paid.State.Tenders[0].ID, Reason: "wrong card", AuthorisedBy: 7}))
			if voided.State.Status != order.StatusReopened {
				t.Fatalf("after the void: status %s, want reopened", voided.State.Status)
			}
			first := due
			if tt.parts == 2 {
				first.Minor = due.Minor / 2
				part := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCash, Amount: first}))
				if part.State.Status == order.StatusClosed {
					t.Fatalf("a part payment closed it")
				}
				first.Minor = due.Minor - first.Minor
			}
			again := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: first}))
			if closed := again.State.Status == order.StatusClosed; closed != tt.closed {
				t.Fatalf("status %s after paying again, want closed %v", again.State.Status, tt.closed)
			}
			if again.State.Totals.BalanceDue.Minor != 0 {
				t.Errorf("owes %v after paying again", again.State.Totals.BalanceDue)
			}
			if n := len(again.State.Invoices); n != 1 {
				t.Errorf("%d invoices after paying again, want the first alone", n)
			}
			if slices.Contains(kinds(again), order.TypeInvoiceIssued) {
				t.Errorf("paying again issued an invoice: %v", kinds(again))
			}
			// The till's Next order after it is done, not refused.
			if tt.closed {
				done := must(t)(s.Close(ctx, cashier(""), id))
				if done.State.Status != order.StatusClosed {
					t.Errorf("closing it after: status %s", done.State.Status)
				}
			}
		})
	}
}

// TestACounterSalePaidAgainInCash (EC-5, ADR-377): on a venue that rounds
// cash, a counter sale paid again closes at what it owes and at that rounded
// to the step, as the first payment did; neither is refused for the close.
func TestACounterSalePaidAgainInCash(t *testing.T) {
	ctx := context.Background()
	for _, rounded := range []bool{false, true} {
		name := map[bool]string{false: "what it owes", true: "rounded to the step"}[rounded]
		t.Run(name, func(t *testing.T) {
			s, d, _ := newService(t)
			if _, err := d.Writer().ExecContext(ctx, `UPDATE venues SET cash_rounding_step_minor = 50 WHERE id = 1`); err != nil {
				t.Fatal(err)
			}
			id := takeaway(t, s).OrderID
			// ₹41.23 and 5% GST is ₹43.29, off the fifty paise step.
			odd := coffee(1)
			odd.UnitPrice = inr(4123)
			res := must(t)(s.AddLine(ctx, cashier(""), id, odd))
			paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCash, Amount: res.State.Totals.CashDue}))
			voided := must(t)(s.VoidPayment(ctx, cashier(""), id, VoidPayment{PaymentID: paid.State.Tenders[0].ID, Reason: "miscounted", AuthorisedBy: 7}))
			amount := voided.State.Totals.BalanceDue
			if rounded {
				amount = voided.State.Totals.CashDue
			}
			if amount == voided.State.Totals.BalanceDue && rounded {
				t.Fatalf("the balance %v is on the step: the test needs one that is not", amount)
			}
			again := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCash, Amount: amount}))
			if again.State.Status != order.StatusClosed || again.State.Totals.BalanceDue.Minor != 0 {
				t.Errorf("paid again %v: status %s, owes %v, want closed and nothing owed", amount, again.State.Status, again.State.Totals.BalanceDue)
			}
			if n := len(again.State.Invoices); n != 1 {
				t.Errorf("%d invoices, want the first alone", n)
			}
		})
	}
}

// TestACounterSalePaidAgainWithCashKept (ADR-571): a reopened bill that
// keeps a cash payment off the step is not closed by cash at its rounded
// balance, which would leave paise owed and refuse the payment for the
// close; the payment is taken as a part, as before, and the exact rest
// closes it.
func TestACounterSalePaidAgainWithCashKept(t *testing.T) {
	s, d, _ := newService(t)
	ctx := context.Background()
	if _, err := d.Writer().ExecContext(ctx, `UPDATE venues SET cash_rounding_step_minor = 50 WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	id := takeaway(t, s).OrderID
	odd := coffee(1)
	odd.UnitPrice = inr(4123) // ₹43.29 with GST
	must(t)(s.AddLine(ctx, cashier(""), id, odd))
	must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCash, Amount: inr(1020)}))
	paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: inr(3309)}))
	if paid.State.Status != order.StatusClosed {
		t.Fatalf("status %s after the card, want closed", paid.State.Status)
	}
	voided := must(t)(s.VoidPayment(ctx, cashier(""), id, VoidPayment{PaymentID: paid.State.Tenders[1].ID, Reason: "wrong card", AuthorisedBy: 7}))
	cashDue := voided.State.Totals.CashDue
	again, err := s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCash, Amount: cashDue})
	if err != nil {
		t.Fatalf("cash at the rounded balance %v was refused: %v", cashDue, err)
	}
	if again.State.Status == order.StatusClosed {
		t.Fatalf("closed with %v owed", again.State.Totals.BalanceDue)
	}
	rest := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: again.State.Totals.BalanceDue}))
	if rest.State.Status != order.StatusClosed {
		t.Errorf("status %s after the exact rest, want closed", rest.State.Status)
	}
}
