package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// A dish's packing (ADR-627, ADR-628): the till says which dish and how
// many, the server rings it from the menu with the dish's packing, and the
// order prices it in on a takeaway and never at a table.

const coldCoffeeID = 21

// stockPackedMenu is a cold coffee at 120.00 and 5% GST, 10.00 to pack, and
// a tea with no packing.
func stockPackedMenu(m *tillMenu) {
	m.stopEcho()
	gst := tax.RateFromBP(500)
	m.stock(menu.Item{ID: coldCoffeeID, Name: "Cold coffee", Price: inr(12000), Packing: inr(1000), HSN: "996331", TaxRate: gst, Station: "bar", Course: 1})
	m.stock(menu.Item{ID: 22, Name: "Tea", Price: inr(4000), Packing: inr(0), HSN: "996331", TaxRate: gst, Station: "bar", Course: 1})
}

func (r *register) openTakeaway(t *testing.T) string {
	t.Helper()
	status, res, apiErr := r.call(t, http.MethodPost, "/api/v1/orders", `{"channel":"counter","service":"takeaway"}`)
	if status != http.StatusCreated {
		t.Fatalf("open a takeaway: %d %+v", status, apiErr)
	}
	return res.Order.ID
}

func TestATakeawayIsRungAtItsTakeawayPriceOverHTTP(t *testing.T) {
	r := newRegister(t)
	stockPackedMenu(r.menu)
	twoCoffees := fmt.Sprintf(`{"item_id":%d,"qty":2}`, coldCoffeeID)

	t.Run("a takeaway", func(t *testing.T) {
		id := r.openTakeaway(t)
		res := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", twoCoffees)
		l := res.Order.Lines[0]
		if l.UnitPrice != inr(12000) || l.Packing != inr(1000) || l.Gross != inr(26000) {
			t.Errorf("line: unit %+v, packing %+v, gross %+v; want 120.00, 10.00 and 260.00", l.UnitPrice, l.Packing, l.Gross)
		}
		tot := res.Order.Totals
		if tot.Packing != inr(2000) || tot.Tax != inr(1300) || tot.Total != inr(27300) {
			t.Errorf("totals: packing %+v, tax %+v, total %+v; want 20.00, 13.00 and 273.00", tot.Packing, tot.Tax, tot.Total)
		}
		added, ok := res.Events[0].Payload.(order.LineAdded)
		if !ok || added.Packing != inr(1000) || added.UnitPrice != inr(12000) {
			t.Errorf("line.added = %+v", res.Events[0].Payload)
		}

		// The settling payment's invoice says the price a unit was sold at.
		paid := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/payments", `{"method":"card","amount":{"minor":27300,"currency":"INR"}}`)
		var issued *order.InvoiceIssued
		for _, e := range paid.Events {
			if p, ok := e.Payload.(order.InvoiceIssued); ok {
				issued = &p
			}
		}
		if issued == nil || issued.Prices == nil || len(issued.Prices.Lines) != 1 {
			t.Fatalf("the settling payment's events: %+v", paid.Events)
		}
		if il := issued.Prices.Lines[0]; il.UnitPrice != inr(12000) || il.Packing != inr(1000) || il.Gross != inr(26000) {
			t.Errorf("the invoice's line: %+v", il)
		}
	})

	t.Run("at a table", func(t *testing.T) {
		id := r.openOrder(t)
		res := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", twoCoffees)
		if l := res.Order.Lines[0]; l.Gross != inr(24000) || !l.Packing.IsZero() {
			t.Errorf("line: gross %+v, packing %+v; want 240.00 and none", l.Gross, l.Packing)
		}
		if tot := res.Order.Totals; !tot.Packing.IsZero() || tot.Total != inr(25200) {
			t.Errorf("totals: packing %+v, total %+v; want none and 252.00", tot.Packing, tot.Total)
		}
		// The line still carries the dish's packing; the order's answer says none is in its price.
		if added, ok := res.Events[0].Payload.(order.LineAdded); !ok || added.Packing != inr(1000) {
			t.Errorf("line.added = %+v", res.Events[0].Payload)
		}
		raw, err := json.Marshal(res.Order)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), `"packing"`) {
			t.Errorf("a dine-in order answers no packing: %s", raw)
		}
	})

	t.Run("a takeaway that sits down", func(t *testing.T) {
		id := r.openTakeaway(t)
		r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", twoCoffees)
		res := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/table", `{"from":0,"to":7}`)
		if l := res.Order.Lines[0]; l.Gross != inr(24000) || !l.Packing.IsZero() || !res.Order.Totals.Packing.IsZero() {
			t.Errorf("seated: gross %+v, packing %+v, bill packing %+v", l.Gross, l.Packing, res.Order.Totals.Packing)
		}
	})

	t.Run("a dish with no packing", func(t *testing.T) {
		id := r.openTakeaway(t)
		res := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines", `{"item_id":22,"qty":1}`)
		raw, err := json.Marshal(res)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), `"packing"`) || res.Order.Totals.Total != inr(4200) {
			t.Errorf("no packing anywhere, and 42.00: %s", raw)
		}
	})

	t.Run("a till cannot say the packing", func(t *testing.T) {
		id := r.openTakeaway(t)
		res := r.ok(t, http.MethodPost, "/api/v1/orders/"+id+"/lines",
			fmt.Sprintf(`{"item_id":%d,"qty":1,"packing":{"minor":0,"currency":"INR"},"unit_price":{"minor":12000,"currency":"INR"}}`, coldCoffeeID))
		if l := res.Order.Lines[0]; l.Packing != inr(1000) || l.Gross != inr(13000) {
			t.Errorf("the menu's packing, whatever was sent: %+v", l)
		}
	})
}

// TestTheMenuAnswersADishsPacking: the till's menu carries a dish's packing,
// absent where it has none.
func TestTheMenuAnswersADishsPacking(t *testing.T) {
	r := newRegister(t)
	stockPackedMenu(r.menu)
	rec := send(r.handler, http.MethodGet, "/api/v1/menu", "", r.asDevice())
	var raw struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &raw) != nil || len(raw.Items) != 2 {
		t.Fatalf("menu: %d %s", rec.Code, rec.Body)
	}
	for _, it := range raw.Items {
		packing, sent := it["packing"]
		if string(it["name"]) == `"Cold coffee"` {
			if string(packing) != `{"minor":1000,"currency":"INR"}` {
				t.Errorf("cold coffee's packing = %s", packing)
			}
		} else if sent {
			t.Errorf("%s has no packing and answers %s", it["name"], packing)
		}
	}
}

// TestADishsPackingOverHTTP: the owner saves a dish's packing, the editor and
// the till's menu answer it, a save that leaves it out clears it, and one
// that cannot be is refused on its own field.
func TestADishsPackingOverHTTP(t *testing.T) {
	m := newEditorTill(t)
	drinks := m.edit(t, http.MethodPost, "/api/v1/menu/categories", `{"name":"Drinks"}`, http.StatusCreated)
	withPacking := func(name string, price int64, packing string) string {
		return strings.TrimSuffix(m.itemBody(drinks, name, price), "}") + `,"packing":` + packing + `}`
	}
	coffee := m.edit(t, http.MethodPost, "/api/v1/menu/items", withPacking("Cold coffee", 12000, `{"minor":1000,"currency":"INR"}`), http.StatusCreated)
	tea := m.edit(t, http.MethodPost, "/api/v1/menu/items", m.itemBody(drinks, "Tea", 4000), http.StatusCreated)

	e := m.editor(t)
	if got := findEditorItem(e.Items, coffee).Packing; got != inr(1000) {
		t.Errorf("the editor's cold coffee: packing %+v", got)
	}
	if got := findEditorItem(e.Items, tea).Packing; !got.IsZero() {
		t.Errorf("the editor's tea: packing %+v", got)
	}

	// The till's menu, read from the database: what a ring copies.
	rec := send(m.handler, http.MethodGet, "/api/v1/menu", "", m.asDevice())
	var till menuResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &till); err != nil {
		t.Fatal(err)
	}
	for _, it := range till.Items {
		want := inr(0)
		if it.ID == coffee {
			want = inr(1000)
		}
		if it.Packing.Minor != want.Minor {
			t.Errorf("the till's %s: packing %+v, want %d", it.Name, it.Packing, want.Minor)
		}
	}
	live, err := m.db.Menu(t.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	line, err := live.Ring(menu.Pick{ItemID: coffee, Qty: 1}, time.Now())
	if err != nil || line.Packing != inr(1000) {
		t.Errorf("rung from the stored menu: %+v, %v", line.Packing, err)
	}

	// A save is the whole dish: left out, the packing is gone.
	m.edit(t, http.MethodPut, fmt.Sprintf("/api/v1/menu/items/%d", coffee), m.itemBody(drinks, "Cold coffee", 12000), http.StatusOK)
	if got := findEditorItem(m.editor(t).Items, coffee).Packing; !got.IsZero() {
		t.Errorf("after a save with none: packing %+v", got)
	}
	m.edit(t, http.MethodPut, fmt.Sprintf("/api/v1/menu/items/%d", coffee), withPacking("Cold coffee", 12000, `{"minor":1500,"currency":"INR"}`), http.StatusOK)
	if got := findEditorItem(m.editor(t).Items, coffee).Packing; got != inr(1500) {
		t.Errorf("after a save with 15.00: packing %+v", got)
	}

	refusals := []struct {
		name, packing, says string
	}{
		{"below zero", `{"minor":-100,"currency":"INR"}`, "zero or more"},
		{"in another currency", `{"minor":100,"currency":"USD"}`, "INR"},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(m.handler, http.MethodPut, fmt.Sprintf("/api/v1/menu/items/%d", coffee), withPacking("Cold coffee", 12000, tt.packing), m.owner)
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("%d %s, want 422", rec.Code, rec.Body)
			}
			apiErr := errorOf(t, rec)
			if apiErr.Code != CodeInvalidMenu || apiErr.Field != "packing" || !strings.Contains(apiErr.Message, tt.says) {
				t.Errorf("refusal = %+v, want invalid_menu on packing saying %q", apiErr, tt.says)
			}
		})
	}
	if got := findEditorItem(m.editor(t).Items, coffee).Packing; got != inr(1500) {
		t.Errorf("a refused save changed the packing: %+v", got)
	}
}
