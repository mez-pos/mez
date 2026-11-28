package order

import (
	"context"
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/domain/order"
)

// roundedDosas is the audit's EC-1 bill through the service (Phase 20 Task
// 2a, ADR-544): three dosas (378.00) paid 100.40 by card, 100.40 by UPI and
// the rest in cash rounded to the rupee, 177.20 paid as 177.00, closed and
// invoiced. It answers the order and its card, UPI and cash payments.
func roundedDosas(t *testing.T) (*Service, *db.DB, int64, [3]int64) {
	t.Helper()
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
	return s, d, id, [3]int64{st.Tenders[0].ID, st.Tenders[1].ID, st.Tenders[2].ID}
}

// TestACreditOnABillRoundedDownInCash: one dosa goes back in cash, refunded
// its own total (ADR-544); then the rest, which takes the bill to nothing,
// books the round-off back and gives back what is left of what was paid
// (ADR-695). The register keeps each note's value.
func TestACreditOnABillRoundedDownInCash(t *testing.T) {
	s, d, id, paid := roundedDosas(t)
	card, upi, cash := paid[0], paid[1], paid[2]
	ctx := context.Background()

	one := order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}}}
	st := must(t)(s.Credit(ctx, cashier("cn-1"), id, IssueCredit{
		Credit: one, Reason: "one dosa was cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: cash, Amount: inr(12600)}},
	})).State
	if st.Status != order.StatusClosed || !st.Totals.BalanceDue.IsZero() || st.Totals.Rounding != inr(-20) || st.Tenders[2].Refunded != inr(12600) {
		t.Fatalf("after one dosa back in cash: %s, %+v", st.Status, st.Totals)
	}

	// The two dosas left come to 252.00; 251.80 is left of what was paid.
	rest := order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 2}}}
	p, err := s.PlanCredit(ctx, 1, id, rest)
	if err != nil {
		t.Fatalf("the rest previewed: %v", err)
	}
	if p.Total != inr(25200) || p.RoundOff != inr(-20) || p.RoundedTotal() != inr(25180) {
		t.Fatalf("the rest previewed: total %d, round-off %d, back %d", p.Total.Minor, p.RoundOff.Minor, p.RoundedTotal().Minor)
	}
	// Its Total alone is not what goes back.
	if _, err := s.Credit(ctx, cashier("cn-2"), id, IssueCredit{
		Credit: rest, Reason: "the rest was cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: card, Amount: inr(10040)}, {PaymentID: upi, Amount: inr(10040)}, {PaymentID: cash, Amount: inr(5120)}},
	}); !errors.Is(err, ErrRefundsMismatch) {
		t.Fatalf("the rest refunded by its Total: %v, want %v", err, ErrRefundsMismatch)
	}
	st = must(t)(s.Credit(ctx, cashier("cn-3"), id, IssueCredit{
		Credit: rest, Reason: "the rest was cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: card, Amount: inr(10040)}, {PaymentID: upi, Amount: inr(10040)}, {PaymentID: cash, Amount: inr(5100)}},
	})).State
	if !st.Totals.BalanceDue.IsZero() || !st.Totals.NetPaid.IsZero() || st.Totals.Credited != inr(37780) || st.Status != order.StatusClosed {
		t.Fatalf("after the rest: %s, %+v", st.Status, st.Totals)
	}
	// The refused credit took no number: the second credit note is 000002,
	// and it booked the round-off back.
	if len(st.Credits) != 2 || st.Credits[1].CreditNo != "CN/26-27/000002" || st.Credits[1].RoundOff != inr(-20) {
		t.Errorf("credit notes = %+v", st.Credits)
	}
	if got := registered(t, d, "CN/26-27/000002"); got != 25200 {
		t.Errorf("the register keeps the rest at %d, want 25200, its value", got)
	}
	if got := registered(t, d, "CN/26-27/000001"); got != 12600 {
		t.Errorf("the register keeps the dosa at %d, want 12600", got)
	}
}

// TestTheRestOfABillWhosePaymentsAreBack is a bill given back by amount the
// way the till asked before: all that was paid is back, and 20 paise of the
// bill are left to credit. The rest books them and the round-off back, and
// names no payment, there being nothing to give back.
func TestTheRestOfABillWhosePaymentsAreBack(t *testing.T) {
	s, d, id, paid := roundedDosas(t)
	ctx := context.Background()
	all := inr(10040 + 10040 + 17700)
	must(t)(s.Credit(ctx, cashier("cn-1"), id, IssueCredit{
		Credit: order.CreditRequest{Amount: &all}, Reason: "cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: paid[0], Amount: inr(10040)}, {PaymentID: paid[1], Amount: inr(10040)}, {PaymentID: paid[2], Amount: inr(17700)}},
	}))
	twenty := inr(20)
	rest := order.CreditRequest{Amount: &twenty}
	// A refund of anything is more than it gives back.
	if _, err := s.Credit(ctx, cashier("cn-2"), id, IssueCredit{
		Credit: rest, Reason: "cold", AuthorisedBy: 7, Refunds: []RefundPart{{PaymentID: paid[2], Amount: inr(20)}},
	}); !errors.Is(err, ErrRefundsMismatch) {
		t.Fatalf("the rest refunded: %v, want %v", err, ErrRefundsMismatch)
	}
	st := must(t)(s.Credit(ctx, cashier("cn-3"), id, IssueCredit{Credit: rest, Reason: "cold", AuthorisedBy: 7})).State
	if !st.Totals.BalanceDue.IsZero() || st.Totals.Credited != all || len(st.Credits) != 2 || st.Credits[1].RoundOff != inr(-20) || len(st.Refunds) != 3 {
		t.Errorf("after the rest: %+v, credits %+v, refunds %d", st.Totals, st.Credits, len(st.Refunds))
	}
	// The register keeps its value: it gives nothing back, and is recorded all the same.
	if got := registered(t, d, "CN/26-27/000002"); got != 20 {
		t.Errorf("the register keeps the rest at %d, want 20", got)
	}
	// A part credit with no payment named is refused as before.
	if err := checkRefunds(nil, inr(1)); !errors.Is(err, ErrRefundsMismatch) {
		t.Errorf("a credit of a paisa with no payment: %v, want %v", err, ErrRefundsMismatch)
	}
}

// registered is a credit note's total in the register.
func registered(t *testing.T, d *db.DB, creditNo string) int64 {
	t.Helper()
	var total int64
	if err := d.Writer().QueryRowContext(context.Background(), `SELECT total_minor FROM credit_notes WHERE credit_no = ?`, creditNo).Scan(&total); err != nil {
		t.Fatalf("credit note %s in the register: %v", creditNo, err)
	}
	return total
}
