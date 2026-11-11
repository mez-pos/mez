package order

import (
	"context"
	"testing"
)

// TestUnsentAtAStation (BO-56, ADR-534): the dishes on open orders still to
// go to a station, which retiring it would send nowhere. A dessert held for
// its course counts; a dish sent, voided, at another station, or on a closed
// order does not.
func TestUnsentAtAStation(t *testing.T) {
	ctx := context.Background()
	s, _, _ := newService(t)
	coffee1 := AddLine{ItemID: 2, Name: "Filter coffee", Qty: 1, UnitPrice: inr(4000), Station: "bar", Course: 1, TaxRate: 5000, HSN: "996331"}
	tart := AddLine{ItemID: 3, Name: "Lemon tart", Qty: 1, UnitPrice: inr(19000), Station: "kitchen", Course: 2, TaxRate: 5000, HSN: "996331"}

	held := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), held, coffee1))
	must(t)(s.AddLine(ctx, cashier(""), held, tart))
	must(t)(s.Send(ctx, cashier(""), held))

	voided := open(t, s).OrderID
	line := must(t)(s.AddLine(ctx, cashier(""), voided, dosa(1))).State.Lines[0].ID
	must(t)(s.RemoveLine(ctx, cashier(""), voided, line))

	for _, tt := range []struct {
		station string
		want    int
	}{{"kitchen", 1}, {"bar", 0}, {"juice", 0}} {
		got, err := s.UnsentAt(ctx, 1, tt.station)
		if err != nil || got != tt.want {
			t.Errorf("UnsentAt(%q) = %d, %v; want %d", tt.station, got, err, tt.want)
		}
	}
}
