package audit

import (
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/order"
)

// A comp, a void and a discount on an order that then joined another's bill
// are still said whole (Phase 20 Task 37c, ADR-647, 2): the dish, how many
// and what it was worth. The comped dish is on the other bill now and no
// longer among this order's lines, and the owner's list reads the order as
// it stands, so it has to look where the dish went from.
func TestAnEntryStillNamesADishThatWentToAnotherBill(t *testing.T) {
	at := time.Date(2026, 10, 1, 13, 0, 0, 0, time.UTC)
	payloads := []order.Payload{
		order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", TableID: 7, Covers: 2, OpenedBy: 11},
		order.LineAdded{ItemID: 1, Name: "Brownie", Qty: 2, UnitPrice: inr(9000), Station: "kitchen"},                               // 2: comped, goes
		order.LineAdded{ItemID: 2, Name: "Chai", Qty: 1, UnitPrice: inr(3000), Station: "bar"},                                      // 3: voided, stays
		order.LineAdded{ItemID: 3, Name: "Dosa", Qty: 1, UnitPrice: inr(12000), Station: "kitchen"},                                 // 4: discounted, goes
		order.LineComped{LineID: 2, ReasonCode: "birthday", AuthorisedBy: 3},                                                        // 5
		order.LineVoided{LineID: 3, ReasonCode: "wrong_item", AuthorisedBy: 3},                                                      // 6
		order.DiscountApplied{Scope: order.ScopeLine, LineID: 4, Kind: order.DiscountPercent, BasisPoints: 1000, Reason: "regular"}, // 7
		order.DiscountRemoved{Seq: 7, Reason: "entered_in_error", AuthorisedBy: 3},                                                  // 8
	}
	fold := func(ps []order.Payload) order.State {
		t.Helper()
		events := make([]order.Event, len(ps))
		for i, p := range ps {
			events[i] = order.NewEvent(int64(i+1), at, 11, 2, p)
		}
		st, err := order.Project(events, order.Taxes{})
		if err != nil {
			t.Fatal(err)
		}
		return st
	}
	before := fold(payloads)
	joined := fold(append(payloads, order.OrderJoinedInto{Order: "ord_STAYS001", Number: 142}))
	if len(joined.Lines) != 1 || len(joined.Moved) != 2 {
		t.Fatalf("the joined order has %d lines and %d moved, want the voided chai and two that went", len(joined.Lines), len(joined.Moved))
	}

	rows := []struct {
		name    string
		row     gen.AuditEventsRow
		item    string
		qty     int64
		amount  int64
		present bool // an amount is said at all
	}{
		{"the comp of a dish that went", gen.AuditEventsRow{ID: 1, Seq: 5, Type: "line.comped", Payload: `{"line_id":2,"reason_code":"birthday","authorised_by":3}`, ActorID: 11, At: at}, "Brownie", 2, 18000, true},
		{"the void of a dish that stayed", gen.AuditEventsRow{ID: 2, Seq: 6, Type: "line.voided", Payload: `{"line_id":3,"reason_code":"wrong_item","authorised_by":3}`, ActorID: 11, At: at}, "Chai", 1, 3000, true},
		{"the discount on a dish that went", gen.AuditEventsRow{ID: 3, Seq: 7, Type: "discount.applied", Payload: `{"scope":"line","line_id":4,"kind":"pct","basis_points":1000,"reason":"regular"}`, ActorID: 11, At: at}, "Dosa", 1, 0, true},
	}
	for _, tt := range rows {
		t.Run(tt.name, func(t *testing.T) {
			// As it read before the join, and as it reads after: the same dish.
			for when, st := range map[string]order.State{"before the join": before, "after it": joined} {
				e, err := entryOf(tt.row, st, people{})
				if err != nil {
					t.Fatal(err)
				}
				if e.Item != tt.item || e.Qty != tt.qty {
					t.Errorf("%s: %q x %d, want %q x %d", when, e.Item, e.Qty, tt.item, tt.qty)
				}
				if (e.Amount != nil) != tt.present {
					t.Fatalf("%s: amount = %v", when, e.Amount)
				}
				if e.Amount.Minor != tt.amount {
					t.Errorf("%s: worth %d, want %d", when, e.Amount.Minor, tt.amount)
				}
			}
		})
	}
}
