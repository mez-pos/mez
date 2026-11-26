package shift

import (
	"reflect"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/zreport"
)

// TestZChanges (EB-12, ADR-670): a correction lists every money figure it
// changed against the report it corrects, in the report's order, a group
// on one side alone as from or to nothing, and nothing that did not move.
func TestZChanges(t *testing.T) {
	group := func(key, name string, minor int64) zreport.Group {
		return zreport.Group{Key: key, Name: name, Total: inr(minor)}
	}
	was := zreport.Report{
		Currency: "INR",
		Sales:    zreport.Sales{Gross: inr(80000), Net: inr(80000), Total: inr(84000)},
		ByCategory: []zreport.Group{
			group("cat_1", "Coffee", 65000), group("cat_2", "Cakes", 15000),
		},
		ByStaff:  []zreport.Group{group("stf_1", "Ravi", 84000)},
		Payments: []zreport.Payment{{Method: order.PaymentCash, Net: inr(84000)}},
		Tips:     inr(1000),
	}
	now := was
	now.ByCategory = []zreport.Group{group("cat_1", "Coffee", 50000), group("cat_3", "Desserts", 30000)}
	now.Tips = inr(1500)

	got := zChanges(was, now)
	want := []ZChange{
		{Kind: "category", Name: "Coffee", Was: inr(65000), Now: inr(50000)},
		{Kind: "category", Name: "Desserts", Was: inr(0), Now: inr(30000)},
		{Kind: "category", Name: "Cakes", Was: inr(15000), Now: inr(0)},
		{Kind: "tips", Was: inr(1000), Now: inr(1500)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("changes =\n%+v\nwant\n%+v", got, want)
	}

	// The sales figures, a method paid, and a report that moved nothing.
	more := was
	more.Sales.Total = inr(84500)
	more.Payments = []zreport.Payment{{Method: order.PaymentCash, Net: inr(84000)}, {Method: order.PaymentUPI, Net: inr(500)}}
	got = zChanges(was, more)
	want = []ZChange{
		{Kind: "sales", Name: "total", Was: inr(84000), Now: inr(84500)},
		{Kind: "payment", Name: "upi", Was: inr(0), Now: inr(500)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("changes =\n%+v\nwant\n%+v", got, want)
	}
	if got := zChanges(was, was); len(got) != 0 {
		t.Errorf("a report against itself: %+v", got)
	}
}
