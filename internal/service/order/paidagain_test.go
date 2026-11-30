package order

import (
	"bytes"
	"context"
	"testing"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/service/printing"
)

// A bill paid, invoiced and closed, its payment voided after the invoice
// ("Wrong method recorded", ADR-084) and the balance taken again (Phase 20
// Task 65a, RT-18): the drawer opens for cash taken after the invoice, and
// a guest who holds the invoice's receipt gets a copy saying how it was
// paid now.

// kick is the drawer kick the receipt printer is sent (escpos.DrawerKick).
var kick = []byte{0x10, 0x14}

// paidByCard is a table's bill of 414.76 (395.00 and 5% GST) at a venue
// that rounds cash to the rupee, paid by card, invoiced as
// INV/26-27/000001 and closed, its card then voided as the wrong method:
// the order and the voided card's id.
func paidByCard(t *testing.T, s *Service, d *db.DB) int64 {
	t.Helper()
	ctx := context.Background()
	if _, err := d.Writer().ExecContext(ctx, `UPDATE venues SET cash_rounding_step_minor = 100 WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), id, AddLine{ItemID: 3, Name: "Thali", Qty: 1, UnitPrice: inr(39500), Station: "kitchen", TaxRate: 5000, HSN: "996331"}))
	paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: inr(41476), Reference: "4242"}))
	must(t)(s.Close(ctx, cashier(""), id))
	must(t)(s.VoidPayment(ctx, cashier(""), id, VoidPayment{PaymentID: paid.State.Tenders[0].ID, Reason: "wrong_method", AuthorisedBy: 7}))
	return id
}

// newest is the newest print job and its bytes.
func newest(t *testing.T, d *db.DB) (string, []byte) {
	t.Helper()
	var at int
	all := jobs(t, d)
	for i, j := range all {
		if j.ID > all[at].ID {
			at = i
		}
	}
	return all[at].Label, payload(t, d, all[at].ID)
}

func TestABillPaidAgainInCashOpensTheDrawerAndPrintsACopy(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	id := paidByCard(t, s, d)
	before := len(jobs(t, d))
	if label, _ := newest(t, d); label != "Receipt INV/26-27/000001" {
		t.Fatalf("the void printed %q", label)
	}

	// A part taken again prints nothing and opens nothing: the bill is not paid.
	must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentUPI, Amount: inr(20000)}))
	if n := len(jobs(t, d)); n != before {
		t.Fatalf("a part payment on a bill still owing queued %d jobs", n-before)
	}
	// The slip's figure is nothing while the bill owes: the part is not a round-off.
	if inv, err := s.Invoice(ctx, 1, id, invoiceSeq(t, s, id)); err != nil || !inv.PaidRounding.IsZero() {
		t.Errorf("the slip of a bill still owing says a round-off of %d (%v)", inv.PaidRounding.Minor, err)
	}
	// The rest in cash, 214.76 rounded to the rupee: the drawer, and the copy.
	paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCash, Amount: inr(21500)}))
	if inv, err := s.Invoice(ctx, 1, id, invoiceSeq(t, s, id)); err != nil || inv.PaidRounding != inr(24) {
		t.Errorf("the slip of the bill paid again says a round-off of %d, want 24, as the copy (%v)", inv.PaidRounding.Minor, err)
	}
	if !paid.State.Totals.BalanceDue.IsZero() || paid.State.Totals.Rounding != inr(24) || len(paid.State.Invoices) != 1 {
		t.Fatalf("after the rest: due %d, rounding %d, %d invoices", paid.State.Totals.BalanceDue.Minor, paid.State.Totals.Rounding.Minor, len(paid.State.Invoices))
	}
	if n := len(jobs(t, d)); n != before+1 {
		t.Fatalf("the payment that paid the bill again queued %d jobs, want one", n-before)
	}
	label, p := newest(t, d)
	if label != printing.PaidAgainLabel("INV/26-27/000001") {
		t.Errorf("the job is %q", label)
	}
	// The invoice's own number and date, as it was issued: it is the same invoice.
	for _, want := range []string{"TAX INVOICE - DUPLICATE", "INV/26-27/000001\nDate 18/09/2026 10:00", "Rs.414.76", "Paid again 18/09/2026 10:00", "Paid UPI", "200.00", "Paid Cash", "215.00", "Round off on this payment", "0.24"} {
		if !bytes.Contains(p, []byte(want)) {
			t.Errorf("no %q on the copy:\n%s", want, p)
		}
	}
	if !bytes.HasPrefix(p, kick) && !bytes.Contains(p[:16], kick) {
		t.Errorf("the copy does not open the drawer first:\n%q", p[:32])
	}
	if bytes.Contains(p, []byte("Paid Card")) {
		t.Errorf("the copy prints the voided card:\n%s", p)
	}
}

func TestABillPaidAgainByCardPrintsACopyWithNoDrawer(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	id := paidByCard(t, s, d)
	must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: inr(41476), Reference: "1881"}))
	label, p := newest(t, d)
	if label != printing.PaidAgainLabel("INV/26-27/000001") || bytes.Contains(p, kick) {
		t.Fatalf("%q, a kick %v", label, bytes.Contains(p, kick))
	}
	if !bytes.Contains(p, []byte("Paid Card 1881")) || bytes.Contains(p, []byte("4242")) || bytes.Contains(p, []byte("Round off on this payment")) {
		t.Errorf("the copy for a card taken again:\n%s", p)
	}
}

// TestABillPaidAgainWithNoReceiptOpensTheDrawerAlone: at a venue that
// prints a receipt only when asked, an invoice whose receipt never printed
// prints none when it is paid again either; cash opens the drawer, a card
// nothing.
func TestABillPaidAgainWithNoReceiptOpensTheDrawerAlone(t *testing.T) {
	for _, tt := range []struct {
		name   string
		method order.PaymentMethod
		amount int64
		drawer bool
	}{
		{"cash", order.PaymentCash, 41500, true},
		{"UPI", order.PaymentUPI, 41476, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s, d, _ := printingService(t, true)
			setSetting(t, d, menu.SettingTillReceipt, string(menu.TillReceiptNone))
			ctx := context.Background()
			id := paidByCard(t, s, d)
			before := jobs(t, d)
			must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: tt.method, Amount: inr(tt.amount)}))
			after := jobs(t, d)
			if !tt.drawer {
				if len(after) != len(before) {
					t.Fatalf("paid again by %s with no receipt: %d jobs", tt.name, len(after)-len(before))
				}
				return
			}
			label, p := newest(t, d)
			if len(after) != len(before)+1 || label != "Drawer INV/26-27/000001" || !bytes.Contains(p, kick) || bytes.Contains(p, []byte("INVOICE")) {
				t.Errorf("paid again in cash with no receipt: %d jobs, the newest %q %q", len(after)-len(before), label, p)
			}
		})
	}
}

// TestTheDrawerOpensOnlyForCashTakenNow: cash on the bill from before the
// payment was voided opened the drawer then; a card or UPI taken again
// opens nothing, though that cash is still on the bill (Phase 20 Task 65a).
func TestTheDrawerOpensOnlyForCashTakenNow(t *testing.T) {
	t.Run("cash paid with the invoice, the card beside it taken again", func(t *testing.T) {
		s, d, _ := printingService(t, true)
		ctx := context.Background()
		id := open(t, s).OrderID
		must(t)(s.AddLine(ctx, cashier(""), id, dosa(1))) // 126.00
		must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCash, Amount: inr(5000)}))
		paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: inr(7600), Reference: "4242"}))
		must(t)(s.Close(ctx, cashier(""), id))
		must(t)(s.VoidPayment(ctx, cashier(""), id, VoidPayment{PaymentID: paid.State.Tenders[1].ID, Reason: "wrong card", AuthorisedBy: 7}))
		must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: inr(7600), Reference: "1881"}))
		label, p := newest(t, d)
		if label != printing.PaidAgainLabel("INV/26-27/000001") || bytes.Contains(p, kick) {
			t.Errorf("the copy %q kicks the drawer for cash taken with the invoice: %v", label, bytes.Contains(p, kick))
		}
		if !bytes.Contains(p, []byte("Paid Cash")) || !bytes.Contains(p, []byte("Paid Card 1881")) {
			t.Errorf("the copy's payments:\n%s", p)
		}
	})
	t.Run("paid again in cash and card, the card then voided and taken by UPI", func(t *testing.T) {
		s, d, _ := printingService(t, true)
		ctx := context.Background()
		id := paidByCard(t, s, d)
		must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCash, Amount: inr(21500)}))
		again := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: inr(19976), Reference: "1881"}))
		if _, p := newest(t, d); !bytes.Contains(p, kick) {
			t.Fatal("the cash taken again did not open the drawer")
		}
		var card int64
		for _, tn := range again.State.Tenders {
			if tn.Reference == "1881" {
				card = tn.ID
			}
		}
		must(t)(s.Close(ctx, cashier(""), id))
		must(t)(s.VoidPayment(ctx, cashier(""), id, VoidPayment{PaymentID: card, Reason: "wrong_method", AuthorisedBy: 7}))
		must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentUPI, Amount: inr(19976)}))
		label, p := newest(t, d)
		if label != printing.PaidAgainLabel("INV/26-27/000001") || bytes.Contains(p, kick) {
			t.Errorf("UPI taken again: %q, a kick %v", label, bytes.Contains(p, kick))
		}
	})
}

// invoiceSeq is the seq of the order's invoice.issued, which the invoice's
// read is addressed by.
func invoiceSeq(t *testing.T, s *Service, id int64) int64 {
	t.Helper()
	res, err := s.Order(context.Background(), 1, id)
	if err != nil || len(res.State.Invoices) == 0 {
		t.Fatalf("order %d has no invoice: %v", id, err)
	}
	return res.State.Invoices[0].Seq
}
