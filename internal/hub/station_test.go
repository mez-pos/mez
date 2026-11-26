package hub

import (
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// TestStationOfWhatAJoinBrings: a dish and a ticket carried from another
// party's order name the station they arrive at, as one rung up or sent
// does, so that station's board draws them at once (ADR-649). The events
// that name none are carried to the boards by the stream's own list.
func TestStationOfWhatAJoinBrings(t *testing.T) {
	tests := []struct {
		p    order.Payload
		want string
	}{
		{order.TicketCarried{Station: "bar", LineIDs: []int64{5}, FromOrder: "ord_GOES0001", FromSeq: 3}, "bar"},
		{order.LineCarried{LineAdded: order.LineAdded{Name: "Dosa", Qty: 1, Station: "kitchen"}, FromOrder: "ord_GOES0001", FromLine: 2}, "kitchen"},
		{order.TicketSent{Station: "bar", LineIDs: []int64{2}}, "bar"},
		{order.OrderTookIn{Order: "ord_GOES0001"}, ""},
		{order.OrderJoinedInto{Order: "ord_STAYS001"}, ""},
	}
	for _, tt := range tests {
		if got := stationOf(order.Event{Type: tt.p.EventType(), Payload: tt.p}); got != tt.want {
			t.Errorf("stationOf(%s) = %q, want %q", tt.p.EventType(), got, tt.want)
		}
	}
}
