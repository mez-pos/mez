package escpos

import (
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// cashRounded is receipt() settled in cash at a venue that rounds to fifty
// paise (ADR-377): 12,621.25 owed, 12,621.00 taken.
func cashRounded() Receipt {
	r := receipt()
	r.Prices.Total, r.Prices.Rounding = inr(1262125), inr(-25)
	r.Tenders = []order.Tender{{Method: order.PaymentCash, Amount: inr(1262100), Status: order.PaymentStatusCaptured}}
	return r
}

// TestTheRoundOffLine (Phase 19 Task 15c): a bill settled with cash
// rounding prints the rounding over the double rule, and its TOTAL is what
// was paid, so the paper adds up to the tender under it; a duplicate prints
// the same from the same snapshot; nothing rounded, no line.
func TestTheRoundOffLine(t *testing.T) {
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		for _, copy := range []bool{false, true} {
			r := cashRounded()
			r.Copy = copy
			data, err := r.Layout(paper)
			if err != nil {
				t.Fatal(err)
			}
			p := decode(t, data)
			p.fits(t, paper)
			text := p.text()
			off, rule, total := strings.Index(text, "Round off"), strings.Index(text, strings.Repeat("=", paper.Columns)), strings.Index(text, "TOTAL")
			if off < 0 || off > rule || rule > total {
				t.Errorf("%d columns: the round-off is not over the rule and the TOTAL:\n%s", paper.Columns, text)
			}
			p.has(t, "-0.25", "Rs.12,621.00", "Paid Cash")
			if strings.Contains(text, "12,621.25") {
				t.Errorf("%d columns: the unrounded total printed as well:\n%s", paper.Columns, text)
			}
		}
	}
	// Rounded up: the rounding unsigned, and the TOTAL over the total.
	up := receipt()
	up.Prices.Total, up.Prices.Rounding = inr(1262130), inr(20)
	data, err := up.Layout(Paper80)
	if err != nil {
		t.Fatal(err)
	}
	p := decode(t, data)
	p.has(t, "Round off", "0.20", "Rs.12,621.50")
	if strings.Contains(p.text(), "-0.20") {
		t.Errorf("a rounding up printed with a minus:\n%s", p.text())
	}

	data, err = receipt().Layout(Paper80)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(decode(t, data).text(), "Round off") {
		t.Error("a bill with no rounding prints a round-off line")
	}
}

// TestTheBillsUPIQR (Phase 19 Task 15c): the bill before payment carries
// its pay link as the one QR, under "Scan to pay by UPI", at every width; an
// invoice, and a bill with no link (no UPI address, not in rupees), have
// none.
func TestTheBillsUPIQR(t *testing.T) {
	const link = "upi://pay?pa=cafe%40okbank&pn=Filter%20Coffee%20House&am=12621.00&cu=INR&tn=Order%20%230042"
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		bill := receipt()
		bill.InvoiceNo, bill.Tenders, bill.PayLink = "", nil, link
		data, err := bill.Layout(paper)
		if err != nil {
			t.Fatal(err)
		}
		p := decode(t, data)
		p.fits(t, paper)
		p.has(t, "Scan to pay by UPI", "BILL - NOT A TAX INVOICE")
		if len(p.codes) != 1 || p.codes[0] != "qr:"+link {
			t.Errorf("%d columns: codes %v, want the pay link alone", paper.Columns, p.codes)
		}
	}

	plain := receipt()
	plain.InvoiceNo, plain.Tenders = "", nil
	invoice := receipt()
	invoice.PayLink = link
	for name, r := range map[string]Receipt{"a bill with no link": plain, "an invoice": invoice} {
		data, err := r.Layout(Paper80)
		if err != nil {
			t.Fatal(err)
		}
		p := decode(t, data)
		for _, c := range p.codes {
			if strings.HasPrefix(c, "qr:") {
				t.Errorf("%s has a QR: %v", name, p.codes)
			}
		}
		if strings.Contains(p.text(), "Scan to pay") {
			t.Errorf("%s asks to be scanned:\n%s", name, p.text())
		}
	}
}

// TestReplayDrawsAQRAsALine: a QR is a line of its own on the page, its
// data the text, so a preview can draw it where the printer would.
func TestReplayDrawsAQRAsALine(t *testing.T) {
	data, err := New().Line("over").Align(Center).QR("upi://pay?pa=a%40b", 6, QRMedium).Align(Left).Line("under").Bytes()
	if err != nil {
		t.Fatal(err)
	}
	page, err := Replay(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Lines) != 3 || !page.Lines[1].QR || page.Lines[1].Text != "upi://pay?pa=a%40b" || page.Lines[1].Align != Center ||
		page.Lines[0].QR || page.Lines[2].Text != "under" {
		t.Errorf("lines = %+v", page.Lines)
	}
}

// TestAQRFitsItsPaper (the review's): a pay link of any length a venue can
// make, a payee in Devanagari included, prints as a QR that fits the roll
// with its quiet zone, its module made smaller where it must be; a link no
// module would fit prints no QR, and the bill still prints.
func TestAQRFitsItsPaper(t *testing.T) {
	devanagari := strings.Repeat("%E0%A4%95", 60) // sixty letters, nine bytes each in a link
	long := "upi://pay?pa=" + strings.Repeat("a", 256) + "%40" + strings.Repeat("b", 64) + "&pn=" + devanagari + "&am=99999999.99&cu=INR&tn=" + strings.Repeat("x", 50)
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		for name, link := range map[string]string{"short": "upi://pay?pa=cafe%40okbank&am=252.00&cu=INR", "the longest": long} {
			bill := receipt()
			bill.InvoiceNo, bill.Tenders, bill.PayLink = "", nil, link
			data, err := bill.Layout(paper)
			if err != nil {
				t.Fatal(err)
			}
			page, err := Replay(data)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, l := range page.Lines {
				if !l.QR {
					continue
				}
				found = true
				if l.QRDots <= 0 || l.QRDots > paper.Dots {
					t.Errorf("%d columns, %s link of %d bytes: a QR %d dots wide on %d", paper.Columns, name, len(link), l.QRDots, paper.Dots)
				}
			}
			if !found {
				t.Errorf("%d columns: the %s link of %d bytes printed no QR", paper.Columns, name, len(link))
			}
		}
		// Past version 40 nothing fits: no QR, and the bill as before.
		bill := receipt()
		bill.InvoiceNo, bill.Tenders, bill.PayLink = "", nil, "upi://pay?pa="+strings.Repeat("a", 2400)
		data, err := bill.Layout(paper)
		if err != nil {
			t.Fatal(err)
		}
		if p := decode(t, data); len(p.codes) != 0 || strings.Contains(p.text(), "Scan to pay") || !strings.Contains(p.text(), "Pay at the counter") {
			t.Errorf("%d columns: a link too long for any QR: codes %v:\n%s", paper.Columns, p.codes, p.text())
		}
	}
}

// TestQRModules: a QR's modules across for its bytes at level M, and the
// module a layout prints it at on each paper.
func TestQRModules(t *testing.T) {
	for _, tt := range []struct{ bytes, modules int }{{14, 21}, {15, 25}, {362, 73}, {2331, 177}} {
		if got, ok := qrModules(tt.bytes); !ok || got != tt.modules {
			t.Errorf("qrModules(%d) = %d, %v; want %d", tt.bytes, got, ok, tt.modules)
		}
	}
	if _, ok := qrModules(2332); ok {
		t.Error("a QR past version 40")
	}
	short := strings.Repeat("x", 100) // version 7, 45 modules
	for _, tt := range []struct {
		paper Paper
		want  int
	}{{Paper80, 6}, {Paper80x42, 6}, {Paper58, 5}} {
		if got, ok := qrModule(tt.paper, short); !ok || got != tt.want {
			t.Errorf("%d columns: module %d, %v; want %d", tt.paper.Columns, got, ok, tt.want)
		}
	}
	if got, ok := qrModule(Paper58, strings.Repeat("x", 600)); !ok || got != 3 {
		t.Errorf("600 bytes on 58mm: module %d, %v; want 3", got, ok)
	}
}
