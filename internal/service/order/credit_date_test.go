package order

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/order"
)

// TestACreditNoteKeepsItsInvoicesDate (Phase 20 Task 64, CGST Rule 53
// (1A)(g)): a credit note issued days after its invoice carries the time
// the invoice was issued, its event's, and reads the same back from the
// database; the note's own time is the day it was issued.
func TestACreditNoteKeepsItsInvoicesDate(t *testing.T) {
	s, d, _ := newService(t)
	ctx := context.Background()
	id, closed := splitBill(t, s)
	if got := closed.Invoices[0].IssuedAt; !got.Equal(now) {
		t.Fatalf("the invoice was issued at %v, want %v", got, now)
	}

	twoDays := now.Add(48 * time.Hour)
	later, err := New(Options{DB: d, Clock: clockAt(twoDays)})
	if err != nil {
		t.Fatal(err)
	}
	one := order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}}}
	res := must(t)(later.Credit(ctx, cashier("refund-days"), id, IssueCredit{
		Credit: one, Reason: "one dosa was cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: closed.Tenders[1].ID, Amount: inr(12600)}},
	}))
	cn := res.Events[0].Payload.(order.CreditNoteIssued)
	if !cn.AgainstInvoiceAt.Equal(now) || !res.Events[0].At.Equal(twoDays) {
		t.Errorf("the note, issued at %v, says its invoice was issued at %v; want %v and %v", res.Events[0].At, cn.AgainstInvoiceAt, twoDays, now)
	}

	// Read back from what was stored, its invoice's event and its own.
	back, err := later.Order(ctx, 1, id)
	if err != nil {
		t.Fatal(err)
	}
	if c := back.State.Credits; len(c) != 1 || !c[0].AgainstInvoiceAt.Equal(now) {
		t.Errorf("the stored note's invoice date = %+v, want %v", c, now)
	}
	if got := back.State.Invoices[0].IssuedAt; !got.Equal(now) {
		t.Errorf("the stored invoice was issued at %v, want %v", got, now)
	}
}

// TestACreditNotesPaperGivesItsInvoicesDate: the note printed two days
// after its invoice says the invoice's date, on the venue's clock, under
// its number on the counter's 58mm paper, and its own date as its own.
func TestACreditNotesPaperGivesItsInvoicesDate(t *testing.T) {
	_, d, w := printingService(t, true)
	s, err := New(Options{DB: d, Clock: fixedClock{}, Prints: w})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	id, closed := splitBill(t, s)
	later, err := New(Options{DB: d, Clock: clockAt(now.Add(48 * time.Hour)), Prints: w})
	if err != nil {
		t.Fatal(err)
	}
	one := order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}}}
	must(t)(later.Credit(ctx, cashier("refund-paper"), id, IssueCredit{
		Credit: one, Reason: "one dosa was cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: closed.Tenders[1].ID, Amount: inr(12600)}},
	}))
	var newest int64
	for _, j := range jobs(t, d) {
		newest = max(newest, j.ID)
	}
	p := string(payload(t, d, newest))
	for _, want := range []string{"CREDIT NOTE", "Date 20/09/2026 10:00\n", "Against invoice INV/26-27/000001\nof 18/09/2026\n"} {
		if !strings.Contains(p, want) {
			t.Errorf("no %q on the credit note's paper:\n%s", want, p)
		}
	}
}
