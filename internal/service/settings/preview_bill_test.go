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
	p, err := s.PreviewReceipt(ctx, 1, ReceiptInput{}, 80, 0, true)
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
		p, err := s.PreviewReceipt(ctx, 1, ReceiptInput{}, mm.paper, mm.columns, true)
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
	if p, err = s.PreviewReceipt(ctx, 1, ReceiptInput{}, 80, 0, false); err != nil || qrOf(p) != "" {
		t.Errorf("the paid invoice's preview has a QR (%v)", err)
	}
}
