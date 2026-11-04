package order

import (
	"context"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/device/escpos"
	"github.com/mez-pos/mez/internal/domain/order"
)

// TestAReceiptIsLaidOutAtItsPrintersLine (Phase 19 Task 15b2): a venue
// whose receipt printer is 80mm at 42 characters gets its receipt laid out
// at 42: every line fits, and its rules are 42 wide.
func TestAReceiptIsLaidOutAtItsPrintersLine(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	if _, err := d.Writer().ExecContext(ctx, `UPDATE printers SET paper_mm = 80, line_columns = 42 WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	m := cashier("")
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, id, dosa(1)))
	must(t)(s.TenderPayment(ctx, m, id, TenderPayment{Method: order.PaymentCash, Amount: inr(12600)}))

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
	rule := false
	for _, l := range page.Lines {
		room := escpos.Paper80x42.Columns
		if l.Font == escpos.FontB {
			room = escpos.Paper80x42.FontBColumns
		}
		if len(l.Text)*l.Width > room {
			t.Errorf("%q is wider than 42 columns", l.Text)
		}
		rule = rule || l.Text == strings.Repeat("-", 42)
	}
	if !rule {
		t.Errorf("no rule of 42 on the receipt")
	}
}
