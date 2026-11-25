package zreport

import (
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// The guests a shift reports are the guests each bill had as it was
// invoiced: a count put right before the invoice is the one reported
// (Phase 20 Task 37b, ADR-644, 4), whichever shift it was put right in.
func TestTheGuestsAreTheCountAtTheInvoice(t *testing.T) {
	// An espresso at 120.00 and 5%: 126.00.
	paid := func(b *bill, no string) {
		b.line(2, "Espresso", 1, 12000, gst5)
		b.add(order.PaymentTendered{Method: order.PaymentUPI, Amount: inr(12600), Tip: inr(0), TenderedBy: 3})
		b.invoice(no)
	}
	seatedWith := func(shiftID, covers int64) *bill {
		b := &bill{t: t, shift: shiftID}
		b.as(3, order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", TableID: 4, Covers: covers, OpenedBy: 3})
		return b
	}
	tests := []struct {
		name  string
		shift int64
		bills func() []*bill
		want  int64
	}{
		{"nobody counted again", 1, func() []*bill {
			a := seatedWith(1, 2)
			paid(a, "INV/26-27/000001")
			return []*bill{a}
		}, 2},
		{"three friends arrive before the bill", 1, func() []*bill {
			a := seatedWith(1, 2)
			a.add(order.CoversChanged{From: 2, To: 5})
			paid(a, "INV/26-27/000001")
			return []*bill{a}
		}, 5},
		{"counted twice, the last stands", 1, func() []*bill {
			a := seatedWith(1, 2)
			a.add(order.CoversChanged{From: 2, To: 5})
			a.add(order.CoversChanged{From: 5, To: 4})
			paid(a, "INV/26-27/000001")
			return []*bill{a}
		}, 4},
		{"a table opened with none, counted", 1, func() []*bill {
			a := seatedWith(1, 0)
			a.add(order.CoversChanged{From: 0, To: 3})
			paid(a, "INV/26-27/000001")
			return []*bill{a}
		}, 3},
		{"counted yesterday, invoiced today", 2, func() []*bill {
			a := seatedWith(1, 2)
			a.add(order.CoversChanged{From: 2, To: 6})
			a.in(2)
			paid(a, "INV/26-27/000001")
			return []*bill{a}
		}, 6},
		{"counted and not yet invoiced: no bill, no guests", 1, func() []*bill {
			a := seatedWith(1, 2)
			a.add(order.CoversChanged{From: 2, To: 6})
			a.line(2, "Espresso", 1, 12000, gst5)
			return []*bill{a}
		}, 0},
		{"two bills, one counted again", 1, func() []*bill {
			a := seatedWith(1, 2)
			a.add(order.CoversChanged{From: 2, To: 5})
			paid(a, "INV/26-27/000001")
			b := seatedWith(1, 4)
			paid(b, "INV/26-27/000002")
			return []*bill{a, b}
		}, 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var orders [][]shift.StampedEvent
			for _, b := range tt.bills() {
				orders = append(orders, b.events)
			}
			r, err := build(t, Input{ShiftID: tt.shift, Currency: "INR", Taxes: gstCafe, Orders: orders, Categories: menu})
			if err != nil {
				t.Fatal(err)
			}
			if r.Sales.Covers != tt.want {
				t.Errorf("guests = %d, want %d", r.Sales.Covers, tt.want)
			}
		})
	}
}
