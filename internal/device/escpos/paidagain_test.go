package escpos

import (
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/order"
)

// TestABillPaidAgainSaysSo (Phase 20 Task 65a): the copy a guest gets for
// a bill paid again is the invoice as issued, marked DUPLICATE, its card
// voided left off; above the payments when they were taken, and under them
// the cash rounding they added beyond the TOTAL, which is the invoice's.
// On every paper's width, each on a line of its own.
func TestABillPaidAgainSaysSo(t *testing.T) {
	r := receipt()
	r.Copy = true
	r.PaidAgain = time.Date(2026, 9, 27, 21, 5, 0, 0, issued.Location())
	r.PaidRounding = inr(-100) // the TOTAL, 12,621.00, paid again as 12,620.00 in cash rounded to the rupee
	r.Tenders = []order.Tender{
		{Method: order.PaymentCard, Amount: inr(1262100), Tip: inr(0), Reference: "AUTH 1234", Status: order.PaymentStatusVoided},
		{Method: order.PaymentCash, Amount: inr(1262000), Tip: inr(0), Status: order.PaymentStatusCaptured},
	}
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		p := laid(t, r.Layout, paper)
		p.fits(t, paper)
		p.inOrder(t, "TAX INVOICE - DUPLICATE")
		total := p.lineOf("TOTAL", true)
		again := p.lineOf("Paid again 27/09/2026 21:05", false)
		cash := p.lineOf("Paid Cash", true)
		round := p.lineOf("Round off on this payment", true)
		if total < 0 || !(total < again && again < cash && cash < round) {
			t.Errorf("%d columns: want the TOTAL, when it was paid again, the cash, then its round-off:\n%s", paper.Columns, p.text())
		}
		if strings.Contains(p.text(), "AUTH 1234") || !strings.Contains(p.lines[round].text, "-1.00") {
			t.Errorf("%d columns: the voided card printed, or the round-off is not -1.00:\n%s", paper.Columns, p.text())
		}
	}

	// Every other receipt says neither.
	plain := laid(t, receipt().Layout, Paper80).text()
	if strings.Contains(plain, "Paid again") || strings.Contains(plain, "Round off on this payment") {
		t.Errorf("a receipt not paid again says it was:\n%s", plain)
	}
}
