package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/service/restored"
	"github.com/mez-pos/mez/internal/service/settings"
)

// TestASeriesARestoreClosedOverHTTP (ADR-689): after a restore, a save or a
// preview that goes back to the old prefix is refused 409 series_closed,
// under the prefix, in the words the card shows.
func TestASeriesARestoreClosedOverHTTP(t *testing.T) {
	w := newTill(t)
	svc, err := settings.New(settings.Options{DB: w.db})
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithSettings(svc))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)
	now := time.Now()
	if _, err := restored.NewSeries(context.Background(), w.db, now, restored.From{Generation: "g", Written: now.Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}

	rec := send(w.handler, http.MethodGet, "/api/v1/settings/numbering", "", owner)
	var n numberingResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &n); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("read: %d %s", rec.Code, rec.Body)
	}
	if n.InvoiceSeries == "INV" || n.InvoicePrefix == "INV" {
		t.Fatalf("not restored: %+v", n)
	}
	back := n.numberingRequest
	back.InvoicePrefix = "INV"
	body, err := json.Marshal(back)
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range []struct{ method, path string }{
		{http.MethodPut, "/api/v1/settings/numbering"},
		{http.MethodPost, "/api/v1/settings/numbering/preview"},
	} {
		rec := send(w.handler, call.method, call.path, string(body), owner)
		if rec.Code != http.StatusConflict {
			t.Fatalf("%s: %d %s", call.path, rec.Code, rec.Body)
		}
		got := errorOf(t, rec)
		if got.Code != CodeSeriesClosed || got.Field != "invoice_prefix" || got.Message == "" {
			t.Errorf("%s: %+v", call.path, got)
		}
	}
}

// TestRestoresOverHTTP (ADR-690): the owner reads the venue's restore, its
// old series' last numbers and its new ones, and marks it read; a cashier
// may do neither; a restore that is not is 404; a wrong method is 405.
func TestRestoresOverHTTP(t *testing.T) {
	w := newTill(t)
	svc, err := settings.New(settings.Options{DB: w.db})
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithSettings(svc))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)
	cashier := w.asStaff(w.signIn(t, "2468").Token)

	read := func(rec *httptest.ResponseRecorder) restoresResponse {
		t.Helper()
		var out restoresResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		return out
	}
	rec := send(w.handler, http.MethodGet, "/api/v1/restores", "", owner)
	if got := read(rec); len(got.Restores) != 0 {
		t.Fatalf("before any restore: %+v", got)
	}

	now := time.Now().UTC().Truncate(time.Second)
	if _, err := restored.NewSeries(context.Background(), w.db, now, restored.From{Generation: "g", Written: now.Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	rec = send(w.handler, http.MethodGet, "/api/v1/restores", "", owner)
	got := read(rec)
	if len(got.Restores) != 1 {
		t.Fatalf("%+v", got)
	}
	r := got.Restores[0]
	if !r.RestoredAt.Equal(now) || r.BackupWrittenAt == nil || !r.BackupWrittenAt.Equal(now.Add(-time.Minute)) || r.ReadAt != nil ||
		r.Invoices.ClosedSeries != "INV" || r.Invoices.Series == "INV" || r.Invoices.Prefix == "" || r.Credits.ClosedSeries != "CN" || r.Template == "" {
		t.Errorf("the restore: %+v", r)
	}

	path := fmt.Sprintf("/api/v1/restores/%d/read", r.ID)
	if rec := send(w.handler, http.MethodPost, path, "", cashier); rec.Code != http.StatusForbidden {
		t.Errorf("a cashier marking it read: %d", rec.Code)
	}
	if rec := send(w.handler, http.MethodGet, "/api/v1/restores", "", cashier); rec.Code != http.StatusForbidden {
		t.Errorf("a cashier reading it: %d", rec.Code)
	}
	rec = send(w.handler, http.MethodPost, path, "", owner)
	if got := read(rec); got.Restores[0].ReadAt == nil {
		t.Errorf("marked read: %+v", got)
	}
	rec = send(w.handler, http.MethodPost, fmt.Sprintf("/api/v1/restores/%d/read", r.ID+1), "", owner)
	if rec.Code != http.StatusNotFound || errorOf(t, rec).Code != CodeRestoreNotFound {
		t.Errorf("a restore that is not: %d %s", rec.Code, rec.Body)
	}
	if rec := send(w.handler, http.MethodGet, path, "", owner); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET on read: %d", rec.Code)
	}
	if rec := send(w.handler, http.MethodPost, "/api/v1/restores", "", owner); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST on the list: %d", rec.Code)
	}

	// Restored again from a backup whose time is not known: the field is
	// left out, not the year 1; the latest first, the first still read.
	if _, err := restored.NewSeries(context.Background(), w.db, now.Add(time.Hour), restored.From{}); err != nil {
		t.Fatal(err)
	}
	rec = send(w.handler, http.MethodGet, "/api/v1/restores", "", owner)
	var raw struct {
		Restores []map[string]any `json:"restores"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil || len(raw.Restores) != 2 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	latest := raw.Restores[0]
	if _, ok := latest["backup_written_at"]; ok {
		t.Errorf("an unknown backup time was sent: %v", latest["backup_written_at"])
	}
	if _, ok := latest["read_at"]; ok || latest["open_again"] == nil {
		t.Errorf("the latest restore: %v", latest)
	}
	if invoices, _ := latest["invoices"].(map[string]any); invoices["lost_from"] == nil || invoices["lost_from"] == "" {
		t.Errorf("where its lost numbers begin: %v", latest["invoices"])
	}
	if _, ok := raw.Restores[1]["read_at"]; !ok {
		t.Errorf("the first restore is no longer read: %v", raw.Restores[1])
	}
}
