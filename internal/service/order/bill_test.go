package order

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/device/printq"
	"github.com/mez-pos/mez/internal/domain/order"
)

// TestABillPrintsBeforePayment: Print on the till appends bill.printed with
// the bill as it stands, and the receipt printer gets "BILL - NOT A TAX
// INVOICE" with the order's number and no invoice number, no drawer kick, in
// the same command (ADR-434). A replay prints nothing more; another press
// prints another copy. An order with nothing on it, or one already invoiced,
// is refused.
func TestABillPrintsBeforePayment(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	id := open(t, s).OrderID

	if _, err := s.PrintBill(ctx, cashier("empty"), id); !errors.Is(err, order.ErrNothingToBill) {
		t.Fatalf("a bill for nothing: %v", err)
	}

	must(t)(s.AddLine(ctx, cashier(""), id, dosa(1)))
	must(t)(s.AddLine(ctx, cashier(""), id, coffee(1)))
	res := must(t)(s.PrintBill(ctx, cashier("bill-1"), id))
	bill, ok := res.Events[0].Payload.(order.BillPrinted)
	if !ok || bill.Prices.Total != res.State.Totals.Total || len(bill.Prices.Lines) != 2 || len(bill.TaxSnapshot) == 0 {
		t.Fatalf("the event = %+v", res.Events[0].Payload)
	}
	if res.State.BillsPrinted != 1 {
		t.Errorf("BillsPrinted = %d", res.State.BillsPrinted)
	}

	got := jobs(t, d)
	if len(got) != 1 || got[0].Label != "Bill #0001" || got[0].PrinterID.Int64 != 1 || got[0].Kind != "receipt" || got[0].State != "queued" {
		t.Fatalf("the bill's job = %+v", got)
	}
	p := payload(t, d, got[0].ID)
	for _, want := range []string{"BILL - NOT A TAX INVOICE", "  1 Masala dosa", "#0001"} {
		if !bytes.Contains(p, []byte(want)) {
			t.Errorf("the bill has no %q:\n%q", want, p)
		}
	}
	if bytes.Contains(p, []byte("INV/")) || bytes.Contains(p, []byte{0x10, 0x14}) {
		t.Error("the bill carries an invoice number or kicks the drawer")
	}

	// The same press again is a replay; a new press is another copy.
	must(t)(s.PrintBill(ctx, cashier("bill-1"), id))
	if n := len(jobs(t, d)); n != 1 {
		t.Errorf("a replayed print queued %d jobs", n)
	}
	must(t)(s.PrintBill(ctx, cashier("bill-2"), id))
	if n := len(jobs(t, d)); n != 2 {
		t.Errorf("a second press queued %d jobs, want 2", n)
	}

	// Part paid, the bill says what was paid and what is left.
	part := must(t)(s.TenderPayment(ctx, cashier("part"), id, TenderPayment{Method: order.PaymentCard, Amount: inr(5000)}))
	must(t)(s.PrintBill(ctx, cashier("bill-part"), id))
	partBill := payload(t, d, jobs(t, d)[0].ID) // newest first
	for _, want := range []string{"BILL - NOT A TAX INVOICE", "Paid Card", "Balance due"} {
		if !bytes.Contains(partBill, []byte(want)) {
			t.Errorf("the part-paid bill has no %q:\n%q", want, partBill)
		}
	}

	// Paid in full, the invoice is the paper: no bill.
	must(t)(s.TenderPayment(ctx, cashier("pay"), id, TenderPayment{Method: order.PaymentCard, Amount: part.State.Totals.BalanceDue}))
	if _, err := s.PrintBill(ctx, cashier("bill-3"), id); !errors.Is(err, order.ErrAlreadyInvoiced) {
		t.Errorf("a bill after the invoice: %v", err)
	}
}

// TestABillNeedsAReceiptPrinter: a bill is only paper. With no receipt
// printer it is refused, and nothing is recorded: the order's history must
// not say a bill was printed when none was (ADR-434).
func TestABillNeedsAReceiptPrinter(t *testing.T) {
	s, d, _ := printingService(t, false)
	ctx := context.Background()
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), id, dosa(1)))

	if _, err := s.PrintBill(ctx, cashier("bill"), id); !errors.Is(err, printq.ErrStillNoPrinter) {
		t.Fatalf("a bill with no receipt printer: %v", err)
	}
	if n := len(jobs(t, d)); n != 0 {
		t.Errorf("%d jobs queued with no receipt printer", n)
	}
	res := must(t)(s.AddLine(ctx, cashier(""), id, coffee(1)))
	if res.State.BillsPrinted != 0 {
		t.Errorf("BillsPrinted = %d after a refused bill", res.State.BillsPrinted)
	}
}
