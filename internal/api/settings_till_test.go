package api

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/mez-pos/mez/internal/service/settings"
)

// TestTillSettingsOverHTTP: the owner turns "Show photos on the till" on,
// and the till's menu carries it under a new version, so a till holding the
// old one reads it again (ADR-430). A cashier can neither read nor change it.
func TestTillSettingsOverHTTP(t *testing.T) {
	w := newTill(t)
	svc, err := settings.New(settings.Options{DB: w.db})
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithSettings(svc), WithMenus(w.db))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)

	call := func(method, body string) tillSettingsResponse {
		t.Helper()
		rec := send(w.handler, method, "/api/v1/settings/till", body, owner)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", method, rec.Code, rec.Body)
		}
		var out tillSettingsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s: %v: %s", method, err, rec.Body)
		}
		return out
	}
	menuOf := func() (menuResponse, string) {
		t.Helper()
		rec := send(w.handler, http.MethodGet, "/api/v1/menu", "", w.asDevice())
		if rec.Code != http.StatusOK {
			t.Fatalf("the menu: %d %s", rec.Code, rec.Body)
		}
		var m menuResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
			t.Fatal(err)
		}
		return m, rec.Header().Get("ETag")
	}

	before, etag := menuOf()
	if out := call(http.MethodGet, ""); out.ShowPhotos || before.TillPhotos {
		t.Fatalf("a new venue shows photos: %+v, menu %v", out, before.TillPhotos)
	}
	if out := call(http.MethodPut, `{"show_photos":true}`); !out.ShowPhotos {
		t.Fatalf("saving: %+v", out)
	}
	after, newTag := menuOf()
	if !after.TillPhotos || after.Version != before.Version+1 || newTag == etag {
		t.Errorf("after turning it on the menu is version %d (was %d), photos %v, ETag %q (was %q)",
			after.Version, before.Version, after.TillPhotos, newTag, etag)
	}

	t.Run("a cashier cannot read or change it", func(t *testing.T) {
		cashier := w.asStaff(w.signIn(t, "2468").Token)
		for _, method := range []string{http.MethodGet, http.MethodPut} {
			if rec := send(w.handler, method, "/api/v1/settings/till", `{"show_photos":false}`, cashier); rec.Code != http.StatusForbidden {
				t.Errorf("%s: %d", method, rec.Code)
			}
		}
	})
	if rec := send(w.handler, http.MethodDelete, "/api/v1/settings/till", "", owner); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("DELETE: %d", rec.Code)
	}
	if rec := send(w.handler, http.MethodPut, "/api/v1/settings/till", `{"show_photos":"yes"}`, owner); rec.Code != http.StatusBadRequest {
		t.Errorf("a string for the flag: %d %s", rec.Code, rec.Body)
	}
}
