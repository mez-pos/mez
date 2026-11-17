package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// A choice that takes money off is rung at the till; one that takes the dish
// below nothing is refused in words the cashier can act on (ADR-546, EC-3).

const (
	sandwichID = 30
	sideGroup  = 300
	noFriesID  = 301
	halfID     = 302
)

// stockSandwich puts a 220 sandwich on the till's menu at price, with "No
// fries" at -20 and "Half" at -250 in an optional group.
func stockSandwich(m *tillMenu, price int64) {
	m.stock(menu.Item{
		ID: sandwichID, Name: "Paneer Tikka Sandwich", Price: inr(price), HSN: "996331", TaxRate: tax.RateFromBP(500),
		Station: "kitchen", Course: 1, Groups: []int64{sideGroup},
	}, menu.ModifierGroup{ID: sideGroup, Name: "Swap the side", MinSelect: 0, MaxSelect: 1, Modifiers: []menu.Modifier{
		{ID: noFriesID, Name: "No fries", Price: inr(-2000)},
		{ID: halfID, Name: "Half", Price: inr(-25000)},
	}})
}

func TestAChoiceThatTakesOffOverHTTP(t *testing.T) {
	r := newRegister(t)
	r.menu.stopEcho()
	stockSandwich(r.menu, 22000)
	id := r.openOrder(t)

	res := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", `{"item_id":30,"qty":2,"modifiers":[{"modifier_id":301}]}`)
	l := res.Order.Lines[0]
	want := order.Modifier{ModifierID: noFriesID, Name: "No fries", Price: inr(-2000)}
	if len(l.Modifiers) != 1 || l.Modifiers[0] != want || l.Gross != inr(40000) {
		t.Fatalf("two with no fries = %+v", l)
	}

	status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", `{"item_id":30,"qty":1,"modifiers":[{"modifier_id":302}]}`)
	if status != http.StatusUnprocessableEntity || apiErr.Code != CodeLineBelowZero {
		t.Fatalf("a half sandwich at -30: %d %s (%s), want 422 %s", status, apiErr.Code, apiErr.Message, CodeLineBelowZero)
	}
	if !strings.Contains(apiErr.Message, "Paneer Tikka Sandwich below nothing") {
		t.Errorf("message %q does not name the dish", apiErr.Message)
	}

	// Changed to it, the same.
	path := "/api/v1/orders/" + id + "/lines/2/modifiers"
	from := `{"modifier_id":301,"name":"No fries","price":{"minor":-2000,"currency":"INR"}}`
	status, _, apiErr = r.call(t, http.MethodPost, path, `{"from":[`+from+`],"to":[{"modifier_id":302}]}`)
	if status != http.StatusUnprocessableEntity || apiErr.Code != CodeLineBelowZero {
		t.Fatalf("changed to half: %d %s (%s), want 422 %s", status, apiErr.Code, apiErr.Message, CodeLineBelowZero)
	}

	if read := r.read(t, id); len(read.Lines) != 1 || read.Lines[0].Gross != inr(40000) {
		t.Errorf("after the refusals the bill is %+v", read.Lines)
	}
}

// TestALineRungBeforeAPriceDropKeepsItsOwnPrice: the review's case. A line
// rung at 300 can take "Half" at -250 after the menu drops the dish to 220,
// where a new line could not: it is held to its own price, not the menu's.
func TestALineRungBeforeAPriceDropKeepsItsOwnPrice(t *testing.T) {
	r := newRegister(t)
	r.menu.stopEcho()
	stockSandwich(r.menu, 30000)
	id := r.openOrder(t)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", `{"item_id":30,"qty":1}`) // line 2, at 300
	stockSandwich(r.menu, 22000)

	res := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines/2/modifiers", `{"from":[],"to":[{"modifier_id":302}]}`)
	if l := res.Order.Lines[0]; l.UnitPrice != inr(30000) || l.Gross != inr(5000) {
		t.Errorf("a half sandwich rung at 300 = %+v, want 50.00", l)
	}
	status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", `{"item_id":30,"qty":1,"modifiers":[{"modifier_id":302}]}`)
	if status != http.StatusUnprocessableEntity || apiErr.Code != CodeLineBelowZero {
		t.Errorf("a new half sandwich at 220: %d %s, want 422 %s", status, apiErr.Code, CodeLineBelowZero)
	}
}

// TestALineRungBeforeAPriceRiseIsHeldToItsOwnPrice: the menu rings choices
// at the dish's price now, and the projection holds them to the line's own,
// so a line rung at 220 cannot take a choice that only a dish at 300 can
// carry.
func TestALineRungBeforeAPriceRiseIsHeldToItsOwnPrice(t *testing.T) {
	r := newRegister(t)
	r.menu.stopEcho()
	stockSandwich(r.menu, 22000)
	id := r.openOrder(t)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", `{"item_id":30,"qty":1}`) // line 2, at 220
	stockSandwich(r.menu, 30000)

	status, _, apiErr := r.call(t, http.MethodPost, "/api/v1/orders/"+id+"/lines/2/modifiers", `{"from":[],"to":[{"modifier_id":302}]}`)
	if status != http.StatusUnprocessableEntity || apiErr.Code != CodeLineBelowZero {
		t.Fatalf("%d %s (%s), want 422 %s", status, apiErr.Code, apiErr.Message, CodeLineBelowZero)
	}
}
