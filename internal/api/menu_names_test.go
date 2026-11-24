package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// TestMenuNamesInUseOverHTTP: a category or item whose name reads as one in
// use is 409 name_in_use on the name field, naming the other; sent with
// same_name it is saved (Task 29c1, ADR-606).
func TestMenuNamesInUseOverHTTP(t *testing.T) {
	m := newEditorTill(t)
	hot := m.edit(t, http.MethodPost, "/api/v1/menu/categories", `{"name":"Hot coffee"}`, http.StatusCreated)
	iced := m.edit(t, http.MethodPost, "/api/v1/menu/categories", `{"name":"Iced coffee"}`, http.StatusCreated)
	m.edit(t, http.MethodPost, "/api/v1/menu/items", m.itemBody(hot, "Latte", 18000), http.StatusCreated)
	kept := func(body string) string { return strings.TrimSuffix(body, "}") + `,"same_name":true}` }

	const categoryWords = "There is already a category called Hot coffee. On the till the two would read the same."
	const itemWords = "Hot coffee already has an item called Latte. Tickets and bills print the name alone, so the two would read the same."
	refusals := []struct {
		name, method, path, body, message string
	}{
		{"a new category", http.MethodPost, "/api/v1/menu/categories", `{"name":"hot  COFFEE"}`, categoryWords},
		{"a category renamed", http.MethodPut, fmt.Sprintf("/api/v1/menu/categories/%d", iced), `{"name":"Hot coffee"}`, categoryWords},
		{"a new item in another category", http.MethodPost, "/api/v1/menu/items", m.itemBody(iced, "latte", 19000), itemWords},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(m.handler, tt.method, tt.path, tt.body, m.owner)
			got := errorOf(t, rec)
			if rec.Code != http.StatusConflict || got.Code != CodeNameInUse || got.Field != "name" || got.Message != tt.message {
				t.Errorf("%d %+v, want 409 name_in_use on name saying %q", rec.Code, got, tt.message)
			}
		})
	}

	m.edit(t, http.MethodPost, "/api/v1/menu/categories", `{"name":"Hot coffee","same_name":true}`, http.StatusCreated)
	m.edit(t, http.MethodPost, "/api/v1/menu/items", kept(m.itemBody(iced, "Latte", 19000)), http.StatusCreated)
	if got := len(m.editor(t).Categories); got != 3 {
		t.Errorf("%d categories, want 3 with the one kept", got)
	}
}
