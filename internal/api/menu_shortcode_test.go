package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/service/menus"
)

// TestItemShortcodesOverHTTP: a shortcode the owner saves is kept lowercase
// and reaches the editor and the till's menu, which sends the field on every
// item, "" for none (Phase 19 Task 8). A malformed code is 422 invalid_menu on
// the shortcode field; another item's is 409 shortcode_taken naming that
// item, on the same field, whether saving or bringing an item back.
func TestItemShortcodesOverHTTP(t *testing.T) {
	m := newEditorTill(t)
	coffee := m.edit(t, http.MethodPost, "/api/v1/menu/categories", `{"name":"Coffee"}`, http.StatusCreated)
	withCode := func(name, code string) string {
		body := m.itemBody(coffee, name, 6000)
		return strings.TrimSuffix(body, "}") + fmt.Sprintf(`,"shortcode":%q}`, code)
	}
	filter := m.edit(t, http.MethodPost, "/api/v1/menu/items", withCode("Filter coffee", " FC "), http.StatusCreated)
	plain := m.edit(t, http.MethodPost, "/api/v1/menu/items", m.itemBody(coffee, "Espresso", 12000), http.StatusCreated)

	if e := m.editor(t); findEditorItem(e.Items, filter).Shortcode != "fc" || findEditorItem(e.Items, plain).Shortcode != "" {
		t.Errorf("editor items = %+v", e.Items)
	}
	rec := send(m.handler, http.MethodGet, "/api/v1/menu", "", m.asDevice())
	var raw struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if len(raw.Items) != 2 {
		t.Fatalf("the till has %d items", len(raw.Items))
	}
	for _, it := range raw.Items {
		code, sent := it["shortcode"]
		want := ""
		if it["name"] == "Filter coffee" {
			want = "fc"
		}
		if !sent || code != want {
			t.Errorf("%v: shortcode %v (sent %v), want %q always sent", it["name"], code, sent, want)
		}
	}

	refusals := []struct {
		name, method, path, body string
		status                   int
		code                     ErrorCode
		message                  string
	}{
		{"only digits", http.MethodPut, fmt.Sprintf("/api/v1/menu/items/%d", plain), withCode("Espresso", "12"),
			http.StatusUnprocessableEntity, CodeInvalidMenu, menu.ShortcodeRule},
		{"a symbol", http.MethodPost, "/api/v1/menu/items", withCode("Cold coffee", "c-c"),
			http.StatusUnprocessableEntity, CodeInvalidMenu, menu.ShortcodeRule},
		{"another item's, in capitals", http.MethodPut, fmt.Sprintf("/api/v1/menu/items/%d", plain), withCode("Espresso", "FC"),
			http.StatusConflict, CodeShortcodeTaken, "fc is Filter coffee's shortcode."},
		{"another item's, on a new one", http.MethodPost, "/api/v1/menu/items", withCode("Cold coffee", "fc"),
			http.StatusConflict, CodeShortcodeTaken, "fc is Filter coffee's shortcode."},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(m.handler, tt.method, tt.path, tt.body, m.owner)
			got := errorOf(t, rec)
			if rec.Code != tt.status || got.Code != tt.code || got.Field != "shortcode" || got.Message != tt.message {
				t.Errorf("%d %+v, want %d %s on shortcode saying %q", rec.Code, got, tt.status, tt.code, tt.message)
			}
		})
	}

	t.Run("an item brought back over a code taken since", func(t *testing.T) {
		m.edit(t, http.MethodPost, fmt.Sprintf("/api/v1/menu/items/%d/retire", filter), "", http.StatusOK)
		m.edit(t, http.MethodPut, fmt.Sprintf("/api/v1/menu/items/%d", plain), withCode("Espresso", "fc"), http.StatusOK)
		rec := send(m.handler, http.MethodPost, fmt.Sprintf("/api/v1/menu/items/%d/restore", filter), "", m.owner)
		got := errorOf(t, rec)
		if rec.Code != http.StatusConflict || got.Code != CodeShortcodeTaken || got.Field != "shortcode" ||
			!strings.HasPrefix(got.Message, "fc is Espresso's shortcode now.") {
			t.Errorf("%d %+v, want 409 shortcode_taken naming Espresso", rec.Code, got)
		}
	})
}

func findEditorItem(items []menus.Item, id int64) menus.Item {
	for _, it := range items {
		if it.ID == id {
			return it
		}
	}
	return menus.Item{}
}
