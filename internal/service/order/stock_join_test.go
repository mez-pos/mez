package order

import (
	"reflect"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/stock"
)

// Stock is taken once for a dish carried to another bill (Phase 20 Task
// 37c, ADR-644, 12): the order that went used nothing, since nothing of it
// is sold there, and the bill that took it in used what both parties ate,
// a comped dish too, since it was made. A dish voided on the order that
// went before the join used nothing on either.
func TestStockIsTakenOnceForAJoin(t *testing.T) {
	at := time.Date(2026, 11, 25, 13, 0, 0, 0, time.UTC)
	amount := func(minor int64) money.Amount { return money.Amount{Minor: minor, Currency: "INR"} }
	fold := func(payloads ...order.Payload) order.State {
		t.Helper()
		events := make([]order.Event, len(payloads))
		for i, p := range payloads {
			events[i] = order.NewEvent(int64(i+1), at, 11, 2, p)
		}
		st, err := order.Project(events, order.Taxes{})
		if err != nil {
			t.Fatal(err)
		}
		return st
	}
	const (
		coffee = int64(1) // 10 g of powder
		dosa   = int64(2) // 150 g of batter
		oat    = int64(7) // 100 ml of oat milk
		powder = int64(31)
		batter = int64(32)
		oatMlk = int64(33)
	)
	recipes := stock.Recipes{
		Items:     map[int64][]stock.Part{coffee: {{StockItemID: powder, Qty: 10000}}, dosa: {{StockItemID: batter, Qty: 150000}}},
		Modifiers: map[int64][]stock.Part{oat: {{StockItemID: oatMlk, Qty: 100000}}},
	}
	oatCoffee := order.LineAdded{ItemID: coffee, Name: "Coffee", Qty: 2, UnitPrice: amount(12000), Station: "bar",
		Modifiers: []order.Modifier{{ModifierID: oat, Name: "Oat", Price: amount(3000)}}}
	plainCoffee := order.LineAdded{ItemID: coffee, Name: "Coffee", Qty: 1, UnitPrice: amount(12000), Station: "bar"}
	theirDosa := order.LineAdded{ItemID: dosa, Name: "Dosa", Qty: 1, UnitPrice: amount(9000), Station: "kitchen"}
	ourDosa := order.LineAdded{ItemID: dosa, Name: "Dosa", Qty: 3, UnitPrice: amount(9000), Station: "kitchen"}
	seat := func(table int64) order.OrderOpened {
		return order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", TableID: table, Covers: 2, OpenedBy: 11}
	}
	comp := order.LineComped{LineID: 3, ReasonCode: "birthday", AuthorisedBy: 3}
	voided := order.LineVoided{LineID: 4, ReasonCode: "wrong_item", AuthorisedBy: 3}

	// The order that goes: two oat coffees (2), a comped coffee (3), a dosa voided (4).
	before := fold(seat(7), oatCoffee, plainCoffee, theirDosa, comp, voided)
	went := fold(seat(7), oatCoffee, plainCoffee, theirDosa, comp, voided, order.OrderJoinedInto{Order: "ord_STAYS001", Number: 1})
	// The bill that stays: three dosas of its own, then the other order's.
	alone := fold(seat(4), ourDosa)
	stays := fold(seat(4), ourDosa,
		order.OrderTookIn{Order: "ord_GOES0001", Number: 2},
		order.LineCarried{LineAdded: oatCoffee, FromOrder: "ord_GOES0001", FromLine: 2},
		order.LineCarried{LineAdded: plainCoffee, FromOrder: "ord_GOES0001", FromLine: 3, Comp: &order.CarriedComp{ReasonCode: "birthday", AuthorisedBy: 3}},
	)

	if got := stock.Usage(soldLines(went), recipes); len(got) != 0 {
		t.Errorf("the order that went used %v, want nothing", got)
	}
	if got := stock.DishUnits(soldLines(went), recipes); len(got) != 0 {
		t.Errorf("the order that went sold %v dishes, want none", got)
	}

	use := func(item, dish int64) stock.Use { return stock.Use{StockItemID: item, ItemID: dish} }
	want := map[stock.Use]stock.Qty{
		use(batter, dosa):   450000, // three dosas; the voided one was never theirs to carry
		use(powder, coffee): 30000,  // two oat coffees and the comped one
		use(oatMlk, coffee): 200000,
	}
	got := stock.Usage(soldLines(stays), recipes)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the bill that stays used %v\n want %v", got, want)
	}

	// And it is what the two bills would have used apart: nothing lost,
	// nothing taken twice.
	apart := stock.Usage(soldLines(before), recipes)
	for u, q := range stock.Usage(soldLines(alone), recipes) {
		apart[u] += q
	}
	if !reflect.DeepEqual(got, apart) {
		t.Errorf("joined, the stock used is %v; apart it was %v", got, apart)
	}

	// Stock is taken as an order closes, by its order.closed. An order that
	// joins another's bill is closed by its join and has no such event, so
	// the moment never comes for it; the bill that took it in has.
	joinedBy := []order.Event{order.NewEvent(7, at, 11, 2, order.OrderJoinedInto{Order: "ord_STAYS001", Number: 1})}
	if closes(joinedBy) {
		t.Error("joining another's bill takes the order's stock, which is the other bill's to take")
	}
	if !closes([]order.Event{order.NewEvent(8, at, 11, 2, order.OrderClosed{ClosedBy: 11})}) {
		t.Error("an order closing does not take its stock")
	}
}
