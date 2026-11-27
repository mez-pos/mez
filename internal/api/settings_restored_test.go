package api

import (
	"context"
	"encoding/json"
	"net/http"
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
