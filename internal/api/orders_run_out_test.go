package api

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// runOutMenu is the pricing menu with what has run out marked on it
// (ADR-618): the dosa sold out by its stock, the coffee's oat milk sold
// out as a choice, its dairy short of milk but still on sale, and the
// dosa's coconut chutney sold out.
func runOutMenu(m *tillMenu, now time.Time) {
	stockPricingMenu(m, now)
	gst := tax.RateFromBP(500)
	m.stock(menu.Item{
		ID: coffeeID, Name: "Filter coffee", Price: inr(4000), HSN: "996331", TaxRate: gst,
		Station: "bar", Course: 1, Groups: []int64{milkGroup}, RunOut: []string{"Coffee powder"},
	}, menu.ModifierGroup{ID: milkGroup, Name: "Milk", MinSelect: 1, MaxSelect: 1, Modifiers: []menu.Modifier{
		{ID: dairyID, Name: "Dairy", Price: inr(0), RunOut: []string{"Milk"}},
		{ID: oatID, Name: "Oat", Price: inr(5000), RunOut: []string{"Oat milk"}, SoldOutByStock: true},
	}})
}

// TestATillsLineOfWhatHasRunOut: a dish sold out by its stock is refused as
// a sold-out dish is, a choice sold out by its stock says which choice and
// that another will do, and a dish or choice that is only short still
// rings.
func TestATillsLineOfWhatHasRunOut(t *testing.T) {
	r := newRegister(t)
	now := time.Now()
	runOutMenu(r.menu, now)
	gst := tax.RateFromBP(500)
	r.menu.stock(menu.Item{
		ID: dosaID, Name: "Masala dosa", Price: inr(12000), HSN: "996331", TaxRate: gst,
		Station: "kitchen", Course: 1, RunOut: []string{"Dosa batter"}, SoldOutByStock: true,
	})
	id := r.openOrder(t)

	tests := []struct {
		name   string
		body   string
		status int
		code   ErrorCode
		words  string
	}{
		{"a dish sold out by its stock", `{"item_id":7,"qty":1}`, http.StatusConflict, CodeDishUnavailable, "Masala dosa is sold out."},
		{"a choice sold out by its stock", `{"item_id":8,"qty":1,"modifiers":[{"modifier_id":82}]}`, http.StatusConflict, CodeChoicesInvalid,
			"Oat has run out, so it cannot go on Filter coffee. Choose another."},
		{"short of milk, not set to sell out", `{"item_id":8,"qty":1,"modifiers":[{"modifier_id":81}]}`, http.StatusOK, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", tt.body)
			if status != tt.status || apiErr.Code != tt.code || !strings.Contains(apiErr.Message, tt.words) {
				t.Errorf("%d %s %q, want %d %s %q", status, apiErr.Code, apiErr.Message, tt.status, tt.code, tt.words)
			}
		})
	}
}

// TestALineWhoseChoiceHasRunOutSinceItWasRung: a line already on the bill
// keeps a choice that has since run out when another of its choices
// changes, and cannot be changed to one that has.
func TestALineWhoseChoiceHasRunOutSinceItWasRung(t *testing.T) {
	r := newRegister(t)
	now := time.Now()
	stockPricingMenu(r.menu, now)
	id := r.openOrder(t)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", `{"item_id":7,"qty":1,"modifiers":[{"modifier_id":71}]}`) // line 2, coconut
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", `{"item_id":7,"qty":1,"modifiers":[{"modifier_id":72}]}`) // line 3, sambar

	gst := tax.RateFromBP(500)
	r.menu.stock(menu.Item{
		ID: dosaID, Name: "Masala dosa", Price: inr(12000), HSN: "996331", TaxRate: gst,
		Station: "kitchen", Course: 1, Groups: []int64{chutneyGroup},
	}, menu.ModifierGroup{ID: chutneyGroup, Name: "Chutney", MinSelect: 0, MaxSelect: 2, Modifiers: []menu.Modifier{
		{ID: coconutID, Name: "Coconut", Price: inr(0), RunOut: []string{"Coconut"}, SoldOutByStock: true},
		{ID: sambarID, Name: "Extra sambar", Price: inr(2000)},
	}})
	const coconut = `{"modifier_id":71,"name":"Coconut","price":{"minor":0,"currency":"INR"}}`
	const sambar = `{"modifier_id":72,"name":"Extra sambar","price":{"minor":2000,"currency":"INR"}}`

	res := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines/2/modifiers", `{"from":[`+coconut+`],"to":[{"modifier_id":71},{"modifier_id":72}]}`)
	if l := res.Order.Lines[0]; len(l.Modifiers) != 2 || l.Gross != inr(14000) {
		t.Errorf("the coconut line given sambar as well: %+v", l)
	}
	status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+id+"/lines/3/modifiers", `{"from":[`+sambar+`],"to":[{"modifier_id":71}]}`)
	if status != http.StatusConflict || apiErr.Code != CodeChoicesInvalid || !strings.Contains(apiErr.Message, "Coconut has run out") {
		t.Errorf("the sambar line changed to coconut: %d %s %q", status, apiErr.Code, apiErr.Message)
	}
}

// The menu a till reads names what each dish and choice has run out of;
// the guest's says only whether a dish or a choice can be had.
func TestTheMenuOnTheWireSaysWhatHasRunOut(t *testing.T) {
	m := newTillMenu()
	runOutMenu(m, time.Now())
	m.stock(menu.Item{ID: dosaID, Name: "Masala dosa", Price: inr(12000), Station: "kitchen", RunOut: []string{"Dosa batter"}, SoldOutByStock: true})
	whole, _ := m.Menu(context.Background(), 1)

	till := toMenuResponse(whole)
	item := func(id int64) menuItemResponse {
		for _, it := range till.Items {
			if it.ID == id {
				return it
			}
		}
		t.Fatalf("no item %d", id)
		return menuItemResponse{}
	}
	if c := item(coffeeID); !reflect.DeepEqual(c.RunOut, []string{"Coffee powder"}) || c.SoldOutByStock {
		t.Errorf("the till's coffee: %v, sold out %v", c.RunOut, c.SoldOutByStock)
	}
	if d := item(dosaID); !d.SoldOutByStock {
		t.Errorf("the till's dosa is not sold out by its stock: %+v", d)
	}
	var milk modifierGroupResponse
	for _, g := range till.ModifierGroups {
		if g.ID == milkGroup {
			milk = g
		}
	}
	if oat := milk.Modifiers[1]; !reflect.DeepEqual(oat.RunOut, []string{"Oat milk"}) || !oat.SoldOutByStock {
		t.Errorf("the till's oat: %+v", oat)
	}

	guest := toGuestMenuResponse(whole, time.Now(), false)
	for _, it := range guest.Items {
		if want := it.ID == dosaID || it.ID == vadaID; it.SoldOut != want {
			t.Errorf("the guest's %s sold out %v, want %v", it.Name, it.SoldOut, want)
		}
	}
	for _, g := range guest.ModifierGroups {
		for _, md := range g.Modifiers {
			if md.RunOut != nil {
				t.Errorf("the guest is told what %s ran out of: %v", md.Name, md.RunOut)
			}
			if md.ID == oatID && !md.SoldOutByStock {
				t.Error("the guest's oat is on sale")
			}
		}
	}
	if !reflect.DeepEqual(milk.Modifiers[1].RunOut, []string{"Oat milk"}) {
		t.Error("the guest's menu took the names off the till's")
	}
}
