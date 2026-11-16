package order

import (
	"context"
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// TestACreditOnABillRoundedDownInCash is the audit's EC-1 through the
// service (Phase 20 Task 2a, ADR-544): three dosas (378.00) paid 100.40 by
// card, 100.40 by UPI and the rest in cash rounded to the rupee, 177.20
// paid as 177.00. One dosa goes back in cash, refunded its own total; the
// whole of what is left is refused before it takes a number, and what was
// paid goes back by amount.
func TestACreditOnABillRoundedDownInCash(t *testing.T) {
	s, d, _ := newService(t)
	ctx := context.Background()
	if _, err := d.Writer().ExecContext(ctx, `UPDATE venues SET cash_rounding_step_minor = 100 WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	m := cashier("")
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, id, dosa(3)))
	must(t)(s.TenderPayment(ctx, m, id, TenderPayment{Method: order.PaymentCard, Amount: inr(10040)}))
	res := must(t)(s.TenderPayment(ctx, m, id, TenderPayment{Method: order.PaymentUPI, Amount: inr(10040)}))
	if res.State.Totals.CashDue != inr(17700) {
		t.Fatalf("cash due %d, want 17700 for 177.20", res.State.Totals.CashDue.Minor)
	}
	must(t)(s.TenderPayment(ctx, m, id, TenderPayment{Method: order.PaymentCash, Amount: inr(17700)}))
	st := must(t)(s.Close(ctx, m, id)).State
	if st.Totals.Rounding != inr(-20) || !st.Invoiced {
		t.Fatalf("settled: rounding %d, invoiced %v", st.Totals.Rounding.Minor, st.Invoiced)
	}
	card, upi, cash := st.Tenders[0].ID, st.Tenders[1].ID, st.Tenders[2].ID

	one := order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}}}
	res = must(t)(s.Credit(ctx, cashier("cn-1"), id, IssueCredit{
		Credit: one, Reason: "one dosa was cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: cash, Amount: inr(12600)}},
	}))
	st = res.State
	if st.Status != order.StatusClosed || !st.Totals.BalanceDue.IsZero() || st.Totals.Rounding != inr(-20) || st.Tenders[2].Refunded != inr(12600) {
		t.Fatalf("after one dosa back in cash: %s, %+v", st.Status, st.Totals)
	}

	// The two dosas left come to 252.00; 251.80 is left of what was paid.
	rest := order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 2}}}
	if _, err := s.PlanCredit(ctx, 1, id, rest); !errors.Is(err, order.ErrCreditOverPaid) {
		t.Fatalf("the rest previewed: %v, want %v", err, order.ErrCreditOverPaid)
	}
	if _, err := s.Credit(ctx, cashier("cn-2"), id, IssueCredit{
		Credit: rest, Reason: "the rest was cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: card, Amount: inr(10040)}, {PaymentID: upi, Amount: inr(10040)}, {PaymentID: cash, Amount: inr(5120)}},
	}); !errors.Is(err, order.ErrCreditOverPaid) {
		t.Fatalf("the rest issued: %v, want %v", err, order.ErrCreditOverPaid)
	}

	paid := inr(10040 + 10040 + 17700 - 12600)
	res = must(t)(s.Credit(ctx, cashier("cn-3"), id, IssueCredit{
		Credit: order.CreditRequest{Amount: &paid}, Reason: "the rest was cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: card, Amount: inr(10040)}, {PaymentID: upi, Amount: inr(10040)}, {PaymentID: cash, Amount: inr(5100)}},
	}))
	st = res.State
	if !st.Totals.BalanceDue.IsZero() || !st.Totals.NetPaid.IsZero() || st.Totals.Credited != inr(37780) || st.Status != order.StatusClosed {
		t.Fatalf("after what was paid went back: %s, %+v", st.Status, st.Totals)
	}
	// The refused credit took no number: the second credit note is 000002.
	if len(st.Credits) != 2 || st.Credits[1].CreditNo != "CN/26-27/000002" {
		t.Errorf("credit notes = %+v", st.Credits)
	}
}
