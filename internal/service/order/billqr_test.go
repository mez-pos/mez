package order

import (
	"context"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/device/escpos"
	"github.com/mez-pos/mez/internal/domain/order"
)

// newestReceipt is the newest receipt-printer job's paper, replayed.
func newestReceipt(t *testing.T, d *db.DB) escpos.Page {
	t.Helper()
	var newest int64
	for _, j := range jobs(t, d) {
		if j.Kind == "receipt" {
			newest = max(newest, j.ID)
		}
	}
	page, err := escpos.Replay(payload(t, d, newest))
	if err != nil {
		t.Fatal(err)
	}
	return page
}

func qrOf(p escpos.Page) string {
	for _, c := range p.Codes {
		if after, ok := strings.CutPrefix(c, "qr:"); ok {
			return after
		}
	}
	return ""
}

// TestTheBillCarriesItsUPIQR (Phase 19 Task 15c): at a venue with a UPI
// address, the bill printed before payment carries a QR of what is due,
// noted with the order's number; part-paid, of what is left. With no
// address there is none.
func TestTheBillCarriesItsUPIQR(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	m := cashier("")
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, id, dosa(1)))
	must(t)(s.PrintBill(ctx, cashier("bill-1"), id))
	if qr := qrOf(newestReceipt(t, d)); qr != "" {
		t.Errorf("a bill at a venue with no UPI address has a QR: %s", qr)
	}

	if err := d.WriteTx(ctx, func(q *gen.Queries) error {
		return q.SetSetting(ctx, gen.SetSettingParams{VenueID: 1, Key: SettingUPIAddress, Value: "cafe@okbank", UpdatedAt: now})
	}); err != nil {
		t.Fatal(err)
	}
	must(t)(s.PrintBill(ctx, cashier("bill-2"), id))
	qr := qrOf(newestReceipt(t, d))
	for _, want := range []string{"upi://pay?", "pa=cafe%40okbank", "am=126.00", "cu=INR", "tn=Order%20%230001"} {
		if !strings.Contains(qr, want) {
			t.Errorf("the bill's QR %q has no %q", qr, want)
		}
	}

	must(t)(s.TenderPayment(ctx, m, id, TenderPayment{Method: order.PaymentCard, Amount: inr(5000)}))
	must(t)(s.PrintBill(ctx, cashier("bill-3"), id))
	if qr := qrOf(newestReceipt(t, d)); !strings.Contains(qr, "am=76.00") {
		t.Errorf("a part-paid bill's QR %q is not for the 76.00 left", qr)
	}
}

// TestACashRoundedReceiptPrintsItsRoundOff (Phase 19 Task 15c, ADR-377's
// owed row): settled in cash at a venue rounding to fifty paise, the receipt
// prints the rounding and a TOTAL of what was paid.
func TestACashRoundedReceiptPrintsItsRoundOff(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	if _, err := d.Writer().ExecContext(ctx, `UPDATE venues SET cash_rounding_step_minor = 50 WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	m := cashier("")
	id := open(t, s).OrderID
	tea := AddLine{ItemID: 3, Name: "Cutting chai", Qty: 1, UnitPrice: inr(1005), Station: "bar", TaxRate: 5000, HSN: "996331"}
	res := must(t)(s.AddLine(ctx, m, id, tea))
	due, cash := res.State.Totals.BalanceDue, res.State.Totals.CashDue
	if due == cash {
		t.Fatalf("the fixture's %v is already on the step", due)
	}
	must(t)(s.TenderPayment(ctx, m, id, TenderPayment{Method: order.PaymentCash, Amount: cash}))
	var text strings.Builder
	for _, l := range newestReceipt(t, d).Lines {
		text.WriteString(l.Text + "\n")
	}
	rounding := cash.Minor - due.Minor
	for _, want := range []string{"Round off", "-0.05", "TOTAL", "Rs.10.50", "Paid Cash"} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("no %q (rounding %d) on:\n%s", want, rounding, text.String())
		}
	}
}

// TestAGuestReceiptAddsUpAsPaid (Phase 19 Task 15c): a table's bill settled
// in cash at a venue rounding to fifty paise reads, on the guest's phone,
// as the printed receipt does: the rounding, and a total of what was paid.
// Nothing rounded, the rounding is a zero in rupees.
func TestAGuestReceiptAddsUpAsPaid(t *testing.T) {
	s, d, _ := newService(t)
	ctx := context.Background()
	m := cashier("")
	plain := settled(t, s)
	got, err := s.Receipt(ctx, 1, 4, plain.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Rounding != inr(0) || got.Total != inr(21000) {
		t.Errorf("unrounded: rounding %+v, total %+v", got.Rounding, got.Total)
	}

	if _, err := d.Writer().ExecContext(ctx, `UPDATE venues SET cash_rounding_step_minor = 50 WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	id := open(t, s).OrderID
	tea := AddLine{ItemID: 3, Name: "Cutting chai", Qty: 1, UnitPrice: inr(1005), Station: "bar", TaxRate: 5000, HSN: "996331"}
	res := must(t)(s.AddLine(ctx, m, id, tea))
	cash := res.State.Totals.CashDue
	paid := must(t)(s.TenderPayment(ctx, m, id, TenderPayment{Method: order.PaymentCash, Amount: cash}))
	got, err = s.Receipt(ctx, 1, 4, paid.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Rounding != inr(-5) || got.Total != cash || got.Total != inr(1050) {
		t.Errorf("rounded: rounding %+v, total %+v, want -0.05 and the 10.50 paid", got.Rounding, got.Total)
	}
}

// TestAnInvoicesReceiptCarriesItsEBill (Phase 19 Task 15d2a): where guests
// reach the venue from outside, a paid bill's receipt carries one QR, its
// own invoice's e-bill address, and no barcode; a duplicate printed later
// carries the same; where they cannot, the barcode as before.
func TestAnInvoicesReceiptCarriesItsEBill(t *testing.T) {
	_, d, w := printingService(t, true)
	app := ""
	s, err := New(Options{DB: d, Clock: fixedClock{}, Prints: w, GuestApp: func() string { return app }})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	m := cashier("")

	plain := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, plain, dosa(1)))
	must(t)(s.TenderPayment(ctx, m, plain, TenderPayment{Method: order.PaymentCash, Amount: inr(12600)}))
	page := newestReceipt(t, d)
	if len(page.Codes) != 1 || !strings.HasPrefix(page.Codes[0], "barcode:INV/") {
		t.Errorf("with no public address: codes %v, want the barcode", page.Codes)
	}

	app = "https://nofiltr.mezpos.com/order/"
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, id, dosa(1)))
	paid := must(t)(s.TenderPayment(ctx, m, id, TenderPayment{Method: order.PaymentCash, Amount: inr(12600)}))
	inv := paid.State.Invoices[0]
	link, err := s.EBillLink(ctx, 1, inv.InvoiceNo)
	if err != nil || link == "" {
		t.Fatalf("the link: %q, %v", link, err)
	}
	want := "qr:https://nofiltr.mezpos.com/order/r/" + link
	if page := newestReceipt(t, d); len(page.Codes) != 1 || page.Codes[0] != want {
		t.Errorf("the receipt's codes %v, want %s alone", page.Codes, want)
	}
	must(t)(s.Reprint(ctx, m, id, ReprintInvoice{InvoiceSeq: inv.Seq, Reason: "guest asked", AuthorisedBy: 7}))
	if page := newestReceipt(t, d); len(page.Codes) != 1 || page.Codes[0] != want {
		t.Errorf("the duplicate's codes %v, want %s alone", page.Codes, want)
	}
}
