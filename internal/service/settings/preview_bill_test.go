package settings

import (
	"context"
	"strings"
	"testing"
)

// TestThePreviewLaysOutTheBill (Phase 19 Task 15c): asked for the bill, the
// preview is the sample before payment, with no number or barcode, and with
// the UPI QR of what is due once the venue has an address, as a QR line of
// its own; at every width.
func TestThePreviewLaysOutTheBill(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	qrOf := func(p ReceiptPreview) string {
		for _, l := range p.Lines {
			if l.QR {
				return l.Text
			}
		}
		return ""
	}
	p, err := s.PreviewReceipt(ctx, 1, ReceiptInput{}, PreviewOptions{PaperMM: 80, Bill: true})
	if err != nil {
		t.Fatal(err)
	}
	text := previewText(p)
	if !strings.Contains(text, "BILL - NOT A TAX INVOICE") || strings.Contains(text, "INV/") || qrOf(p) != "" {
		t.Errorf("a bill with no UPI address:\n%s", text)
	}
	for _, l := range p.Lines {
		if l.Barcode {
			t.Error("a bill carries a barcode")
		}
	}

	if err := s.Set(ctx, 1, map[string]string{"payment.upi_address": "cafe@okbank"}); err != nil {
		t.Fatal(err)
	}
	for _, mm := range []struct{ paper, columns int }{{80, 48}, {80, 42}, {58, 32}} {
		p, err := s.PreviewReceipt(ctx, 1, ReceiptInput{}, PreviewOptions{PaperMM: mm.paper, Columns: mm.columns, Bill: true})
		if err != nil {
			t.Fatal(err)
		}
		qr := qrOf(p)
		for _, want := range []string{"upi://pay?", "pa=cafe%40okbank", "am=252.00", "tn=Order%20%230042"} {
			if !strings.Contains(qr, want) {
				t.Errorf("%dmm at %d: the QR %q has no %q", mm.paper, mm.columns, qr, want)
			}
		}
		if !strings.Contains(previewText(p), "Scan to pay by UPI") {
			t.Errorf("%dmm at %d: no words over the QR:\n%s", mm.paper, mm.columns, previewText(p))
		}
		// The QR's printed width, within the line, for the screen to draw.
		for _, l := range p.Lines {
			if l.QR && (l.QRDots <= 0 || l.QRDots > p.Dots || p.Dots != mm.columns*12+map[int]int{48: 0, 42: 8, 32: 0}[mm.columns]) {
				t.Errorf("%dmm at %d: a QR %d dots wide on a line of %d", mm.paper, mm.columns, l.QRDots, p.Dots)
			}
		}
	}
	// The invoice, as before, has none.
	if p, err = s.PreviewReceipt(ctx, 1, ReceiptInput{}, PreviewOptions{PaperMM: 80}); err != nil || qrOf(p) != "" {
		t.Errorf("the paid invoice's preview has a QR (%v)", err)
	}
}

// TestThePreviewCarriesTheEBill (Phase 19 Task 15d2a): where guests reach
// the venue from outside, the paid invoice's sample carries an e-bill QR in
// place of its barcode, as a real one does; where they cannot, the barcode;
// the bill before payment never carries it.
func TestThePreviewCarriesTheEBill(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	const app = "https://cafe.example/order/"
	codes := func(opts PreviewOptions) (qr string, barcode bool) {
		t.Helper()
		p, err := s.PreviewReceipt(ctx, 1, ReceiptInput{}, opts)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range p.Lines {
			if l.QR {
				qr = l.Text
			}
			barcode = barcode || l.Barcode
		}
		return qr, barcode
	}
	for _, mm := range []int{80, 58} {
		if qr, barcode := codes(PreviewOptions{PaperMM: mm, GuestApp: app}); qr != app+"r/"+sampleLink || barcode {
			t.Errorf("%dmm with a public address: QR %q, barcode %v", mm, qr, barcode)
		}
	}
	if qr, barcode := codes(PreviewOptions{PaperMM: 80}); qr != "" || !barcode {
		t.Errorf("with none: QR %q, barcode %v", qr, barcode)
	}
	if qr, _ := codes(PreviewOptions{PaperMM: 80, Bill: true, GuestApp: app}); strings.Contains(qr, "/r/") {
		t.Errorf("the bill before payment carries the e-bill: %q", qr)
	}
}
