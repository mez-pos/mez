package escpos

import (
	"bytes"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// cashHanded is cashRounded() paid with notes: 12,621.00 taken, tip on top,
// received handed over.
func cashHanded(tip, received int64) Receipt {
	r := cashRounded()
	r.Tenders[0].Tip, r.Tenders[0].Received = inr(tip), inr(received)
	return r
}

// TestTheCashReceivedAndTheChange (ADR-624): a cash payment that gave
// change prints the notes handed over and the change under it, after its
// tip, at every width and on a duplicate alike.
func TestTheCashReceivedAndTheChange(t *testing.T) {
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		for _, dup := range []bool{false, true} {
			r := cashHanded(5000, 1300000)
			r.Copy = dup
			data, err := r.Layout(paper)
			if err != nil {
				t.Fatal(err)
			}
			p := decode(t, data)
			p.fits(t, paper)
			p.has(t, "Paid Cash", "Tip, apart from the bill", "Cash received", "13,000.00", "Change", "329.00")
			text := p.text()
			at := func(s string) int { return strings.Index(text, s) }
			if !(at("TOTAL") < at("Paid Cash") && at("Paid Cash") < at("Tip, apart") && at("Tip, apart") < at("Cash received") && at("Cash received") < at("  Change")) {
				t.Errorf("%d columns: not the payment, its tip, the notes, then the change:\n%s", paper.Columns, text)
			}
		}
	}
}

// TestEachCashPaymentSaysItsOwnChange: a bill paid in two lots of cash
// prints the notes and the change under the one that gave change only.
func TestEachCashPaymentSaysItsOwnChange(t *testing.T) {
	r := receipt()
	r.Prices.Total, r.Prices.Rounding = inr(1262125), inr(-25)
	r.Tenders = []order.Tender{
		{ID: 5, Method: order.PaymentCash, Amount: inr(600000), Tip: inr(0), Received: inr(700000), Status: order.PaymentStatusCaptured},
		{ID: 6, Method: order.PaymentCash, Amount: inr(662100), Tip: inr(0), Received: inr(662100), Status: order.PaymentStatusCaptured},
	}
	data, err := r.Layout(Paper80)
	if err != nil {
		t.Fatal(err)
	}
	text := decode(t, data).text()
	if strings.Count(text, "Cash received") != 1 || strings.Count(text, "  Change") != 1 || !strings.Contains(text, "1,000.00") {
		t.Errorf("want one payment's notes and change, 1,000.00:\n%s", text)
	}
}

// TestAWideFigureStillFits: there is no most for the notes, so the largest
// the till's pad keys (a crore less a paisa) and a figure only the API could
// send both print inside the roll, the change with them.
func TestAWideFigureStillFits(t *testing.T) {
	for _, received := range []int64{999_999_999, 9_000_000_000_000_000} {
		for _, paper := range []Paper{Paper58, Paper80} {
			data, err := cashHanded(0, received).Layout(paper)
			if err != nil {
				t.Fatal(err)
			}
			p := decode(t, data)
			p.fits(t, paper)
			p.has(t, "Cash received", "Change")
		}
	}
}

// TestExactCashPrintsAsItAlwaysDid: notes that were exactly the payment and
// its tip, and a payment that does not say what was handed over, print the
// same paper, byte for byte, as a receipt from before ADR-624.
func TestExactCashPrintsAsItAlwaysDid(t *testing.T) {
	for _, tip := range []int64{0, 5000} {
		before, err := cashHanded(tip, 0).Layout(Paper80)
		if err != nil {
			t.Fatal(err)
		}
		exact, err := cashHanded(tip, 1262100+tip).Layout(Paper80)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(before, exact) {
			t.Errorf("tip %d: exact cash printed otherwise:\n%s\nwant\n%s", tip, decode(t, exact).text(), decode(t, before).text())
		}
		if text := decode(t, before).text(); strings.Contains(text, "Cash received") || strings.Contains(text, "Change") {
			t.Errorf("tip %d: a payment that does not say printed notes or change:\n%s", tip, text)
		}
	}
}
