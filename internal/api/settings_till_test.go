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

// TestTillQuickNotesOverHTTP: the item dialog's quick notes travel with the
// menu as till_quick_notes, the defaults until the owner edits them. A PUT
// without quick_notes (or with null) keeps them, [] clears them, and both
// answers carry a list, never null. Too many or too long is refused under
// the field (Phase 19 Task 7).
func TestTillQuickNotesOverHTTP(t *testing.T) {
	w := newTill(t)
	svc, err := settings.New(settings.Options{DB: w.db})
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithSettings(svc), WithMenus(w.db))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)

	// raw is an answer's quick_notes as sent, so null and [] differ.
	raw := func(body []byte, key string) string {
		t.Helper()
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(body, &fields); err != nil {
			t.Fatalf("%v: %s", err, body)
		}
		return string(fields[key])
	}
	put := func(body string) string {
		t.Helper()
		rec := send(w.handler, http.MethodPut, "/api/v1/settings/till", body, owner)
		if rec.Code != http.StatusOK {
			t.Fatalf("PUT %s: %d %s", body, rec.Code, rec.Body)
		}
		return raw(rec.Body.Bytes(), "quick_notes")
	}
	menuNotes := func() (string, int64) {
		t.Helper()
		rec := send(w.handler, http.MethodGet, "/api/v1/menu", "", w.asDevice())
		if rec.Code != http.StatusOK {
			t.Fatalf("the menu: %d %s", rec.Code, rec.Body)
		}
		var m menuResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
			t.Fatal(err)
		}
		return raw(rec.Body.Bytes(), "till_quick_notes"), m.Version
	}

	const defaults = `["Extra chilli","Less spicy","No onion","Pack to go"]`
	rec := send(w.handler, http.MethodGet, "/api/v1/settings/till", "", owner)
	if got := raw(rec.Body.Bytes(), "quick_notes"); rec.Code != http.StatusOK || got != defaults {
		t.Fatalf("a new venue: %d %s", rec.Code, rec.Body)
	}
	notes, version := menuNotes()
	if notes != defaults {
		t.Fatalf("a new venue's menu offers %s", notes)
	}

	steps := []struct {
		name, body, want string
		moves            bool
	}{
		{"its own", `{"show_photos":false,"quick_notes":[" Jain ","","Less oil","less oil"]}`, `["Jain","Less oil"]`, true},
		{"photos alone keep them", `{"show_photos":true}`, `["Jain","Less oil"]`, true},
		{"null keeps them", `{"show_photos":true,"quick_notes":null}`, `["Jain","Less oil"]`, false},
		{"[] is none", `{"show_photos":true,"quick_notes":[]}`, `[]`, true},
		{"left out keeps none", `{"show_photos":false}`, `[]`, true},
	}
	for _, step := range steps {
		if got := put(step.body); got != step.want {
			t.Errorf("%s: answered %s, want %s", step.name, got, step.want)
		}
		notes, now := menuNotes()
		if notes != step.want {
			t.Errorf("%s: the menu offers %s, want %s", step.name, notes, step.want)
		}
		if moved := now != version; moved != step.moves {
			t.Errorf("%s: the menu went from version %d to %d", step.name, version, now)
		}
		version = now
	}

	refusals := []struct{ name, body string }{
		{"five", `{"show_photos":false,"quick_notes":["a","b","c","d","e"]}`},
		{"thirty one characters", `{"show_photos":false,"quick_notes":["abcdefghijklmnopqrstuvwxyz12345"]}`},
	}
	for _, r := range refusals {
		rec := send(w.handler, http.MethodPut, "/api/v1/settings/till", r.body, owner)
		if apiErr := errorOf(t, rec); rec.Code != http.StatusUnprocessableEntity || apiErr.Code != CodeInvalidSetting || apiErr.Field != "quick_notes" {
			t.Errorf("%s: %d %s", r.name, rec.Code, rec.Body)
		}
	}
	if rec := send(w.handler, http.MethodPut, "/api/v1/settings/till", `{"show_photos":false,"quick_notes":"No onion"}`, owner); rec.Code != http.StatusBadRequest {
		t.Errorf("a string for the list: %d %s", rec.Code, rec.Body)
	}
	if _, now := menuNotes(); now != version {
		t.Errorf("a refused save moved the menu from %d to %d", version, now)
	}
}

// TestTillAfterPaymentOverHTTP: what the till does after a payment travels
// with the menu as till_fast_cash, till_receipt and till_next_order_seconds,
// always sent, with the defaults until the owner chooses (Phase 19 Task 9b).
// A PUT that leaves a field out, or sends null, keeps it, so a back office
// from before Task 9b changes none of them; a value the till cannot use is
// refused under its field.
func TestTillAfterPaymentOverHTTP(t *testing.T) {
	w := newTill(t)
	svc, err := settings.New(settings.Options{DB: w.db})
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithSettings(svc), WithMenus(w.db))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)

	// fields is the three as sent, raw, so a missing field shows as "".
	fields := func(body []byte, keys ...string) string {
		t.Helper()
		var all map[string]json.RawMessage
		if err := json.Unmarshal(body, &all); err != nil {
			t.Fatalf("%v: %s", err, body)
		}
		out := ""
		for _, k := range keys {
			out += string(all[k]) + " "
		}
		return out
	}
	menuNow := func() (string, int64) {
		t.Helper()
		rec := send(w.handler, http.MethodGet, "/api/v1/menu", "", w.asDevice())
		if rec.Code != http.StatusOK {
			t.Fatalf("the menu: %d %s", rec.Code, rec.Body)
		}
		var m menuResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
			t.Fatal(err)
		}
		return fields(rec.Body.Bytes(), "till_fast_cash", "till_receipt", "till_next_order_seconds"), m.Version
	}
	settingsNow := func(body []byte) string {
		t.Helper()
		return fields(body, "fast_cash", "receipt", "next_order_seconds")
	}

	const defaults = `false "print" 8 `
	rec := send(w.handler, http.MethodGet, "/api/v1/settings/till", "", owner)
	if got := settingsNow(rec.Body.Bytes()); rec.Code != http.StatusOK || got != defaults {
		t.Fatalf("a new venue: %d %s", rec.Code, rec.Body)
	}
	got, version := menuNow()
	if got != defaults {
		t.Fatalf("a new venue's menu: %s", got)
	}

	steps := []struct {
		name, body, want string
		moves            bool
	}{
		{"all three", `{"show_photos":false,"fast_cash":true,"receipt":"none","next_order_seconds":0}`, `true "none" 0 `, true},
		{"left out keeps them", `{"show_photos":false}`, `true "none" 0 `, false},
		{"null keeps them", `{"show_photos":false,"fast_cash":null,"receipt":null,"next_order_seconds":null}`, `true "none" 0 `, false},
		{"one alone", `{"show_photos":false,"next_order_seconds":12}`, `true "none" 12 `, true},
		{"back to the defaults", `{"show_photos":false,"fast_cash":false,"receipt":"print","next_order_seconds":8}`, defaults, true},
	}
	for _, step := range steps {
		rec := send(w.handler, http.MethodPut, "/api/v1/settings/till", step.body, owner)
		if rec.Code != http.StatusOK || settingsNow(rec.Body.Bytes()) != step.want {
			t.Errorf("%s: %d %s, want %s", step.name, rec.Code, rec.Body, step.want)
		}
		got, now := menuNow()
		if got != step.want {
			t.Errorf("%s: the menu says %s, want %s", step.name, got, step.want)
		}
		if moved := now != version; moved != step.moves {
			t.Errorf("%s: the menu went from version %d to %d", step.name, version, now)
		}
		version = now
	}

	refusals := []struct{ name, body, field string }{
		{"an unknown receipt", `{"show_photos":false,"receipt":"email"}`, "receipt"},
		{"two seconds", `{"show_photos":false,"next_order_seconds":2}`, "next_order_seconds"},
		{"thirty one seconds", `{"show_photos":false,"next_order_seconds":31}`, "next_order_seconds"},
	}
	for _, r := range refusals {
		rec := send(w.handler, http.MethodPut, "/api/v1/settings/till", r.body, owner)
		if apiErr := errorOf(t, rec); rec.Code != http.StatusUnprocessableEntity || apiErr.Code != CodeInvalidSetting || apiErr.Field != r.field {
			t.Errorf("%s: %d %s", r.name, rec.Code, rec.Body)
		}
	}
	if rec := send(w.handler, http.MethodPut, "/api/v1/settings/till", `{"show_photos":false,"fast_cash":"yes"}`, owner); rec.Code != http.StatusBadRequest {
		t.Errorf("a string for the switch: %d %s", rec.Code, rec.Body)
	}
	if _, now := menuNow(); now != version {
		t.Errorf("a refused save moved the menu from %d to %d", version, now)
	}
}
