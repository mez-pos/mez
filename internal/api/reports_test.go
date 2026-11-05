package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/service/reports"
)

func TestASalesReportAsCSV(t *testing.T) {
	w := newTill(t)
	rs, err := reports.New(w.db)
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithReports(rs))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)

	rec := send(w.handler, http.MethodGet, "/api/v1/reports/sales/csv?from=2026-09-01&to=2026-09-30&every=week&report=over_time", "", owner)
	var got csvResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &got) != nil {
		t.Fatalf("csv: %d %s", rec.Code, rec.Body)
	}
	if got.Filename != "sales-over_time-2026-09-01-to-2026-09-30.csv" || got.ContentType != "text/csv; charset=utf-8" {
		t.Errorf("file %q, %q", got.Filename, got.ContentType)
	}
	// The mark a spreadsheet needs to read it as UTF-8, a header, five weeks.
	text, marked := strings.CutPrefix(got.Text, byteOrderMark)
	lines := strings.Split(strings.TrimSuffix(text, "\r\n"), "\r\n")
	if !marked || len(lines) != 6 || !strings.HasPrefix(lines[0], "From,To,Bills,Gross (") {
		t.Errorf("text %q", got.Text)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("the file may be cached")
	}

	refusals := []struct {
		name, query string
		headers     map[string]string
		status      int
		code        ErrorCode
	}{
		{"no report named", "?from=2026-09-01&to=2026-09-30", owner, http.StatusBadRequest, CodeInvalidFilter},
		{"a report we do not have", "?from=2026-09-01&to=2026-09-30&report=profit", owner, http.StatusBadRequest, CodeInvalidFilter},
		{"backwards", "?from=2026-09-30&to=2026-09-01&report=items", owner, http.StatusBadRequest, CodeInvalidFilter},
		{"a cashier", "?from=2026-09-01&to=2026-09-30&report=items", w.asStaff(w.signIn(t, "2468").Token), http.StatusForbidden, CodeForbidden},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(w.handler, http.MethodGet, "/api/v1/reports/sales/csv"+tt.query, "", tt.headers)
			if rec.Code != tt.status || errorOf(t, rec).Code != tt.code {
				t.Errorf("%d %s, want %d %s", rec.Code, rec.Body, tt.status, tt.code)
			}
		})
	}
}

func TestTheSalesReportsOverHTTP(t *testing.T) {
	w := newTill(t)
	rs, err := reports.New(w.db)
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithReports(rs))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)

	rec := send(w.handler, http.MethodGet, "/api/v1/reports/sales?from=2026-09-01&to=2026-09-30&every=week", "", owner)
	var got reports.Sales
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &got) != nil {
		t.Fatalf("sales: %d %s", rec.Code, rec.Body)
	}
	if got.Every != "week" || len(got.Series) != 5 || got.Hours == nil || got.Totals.ByItem == nil {
		t.Errorf("a quiet September by week: %s", rec.Body)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("the reports may be cached")
	}

	refusals := []struct {
		name, query string
		headers     map[string]string
		status      int
		code        ErrorCode
	}{
		{"no range", "", owner, http.StatusBadRequest, CodeInvalidFilter},
		{"backwards", "?from=2026-09-30&to=2026-09-01", owner, http.StatusBadRequest, CodeInvalidFilter},
		{"by the hour", "?from=2026-09-01&to=2026-09-30&every=hour", owner, http.StatusBadRequest, CodeInvalidFilter},
		{"a cashier", "?from=2026-09-01&to=2026-09-30", w.asStaff(w.signIn(t, "2468").Token), http.StatusForbidden, CodeForbidden},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(w.handler, http.MethodGet, "/api/v1/reports/sales"+tt.query, "", tt.headers)
			if rec.Code != tt.status || errorOf(t, rec).Code != tt.code {
				t.Errorf("%d %s, want %d %s", rec.Code, rec.Body, tt.status, tt.code)
			}
		})
	}
}

func TestTheItemsReportOverHTTP(t *testing.T) {
	w := newTill(t)
	rs, err := reports.New(w.db)
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithReports(rs))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)
	const base = "/api/v1/reports/items"

	rec := send(w.handler, http.MethodGet, base+"?from=2026-09-01&to=2026-09-30", "", owner)
	var got reports.Items
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &got) != nil {
		t.Fatalf("items: %d %s", rec.Code, rec.Body)
	}
	if got.From != "2026-09-01" || got.To != "2026-09-30" || got.Currency != "INR" || got.Items == nil || got.Short || got.KeptFrom != "" {
		t.Errorf("a quiet September: %s", rec.Body)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("the report may be cached")
	}

	refusals := []struct {
		name, path string
		headers    map[string]string
		status     int
		code       ErrorCode
	}{
		{"no range", base, owner, http.StatusBadRequest, CodeInvalidFilter},
		{"backwards", base + "?from=2026-09-30&to=2026-09-01", owner, http.StatusBadRequest, CodeInvalidFilter},
		{"nobody signed in", base + "?from=2026-09-01&to=2026-09-30", nil, http.StatusUnauthorized, CodeUnauthenticated},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(w.handler, http.MethodGet, tt.path, "", tt.headers)
			if rec.Code != tt.status || errorOf(t, rec).Code != tt.code {
				t.Errorf("%d %s, want %d %s", rec.Code, rec.Body, tt.status, tt.code)
			}
		})
	}
}

func TestTodayOverHTTP(t *testing.T) {
	w := newTill(t)
	rs, err := reports.New(w.db)
	if err != nil {
		t.Fatal(err)
	}
	// Thursday 8 October 2026, 2 PM in Kolkata.
	now := time.Date(2026, 10, 8, 8, 30, 0, 0, time.UTC)
	w.rebuild(t, WithReports(rs), WithClock(func() time.Time { return now }))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)

	rec := send(w.handler, http.MethodGet, "/api/v1/reports/today", "", owner)
	var got reports.Today
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &got) != nil {
		t.Fatalf("today: %d %s", rec.Code, rec.Body)
	}
	if got.Day != "2026-10-08" || !got.At.Equal(now) || got.Before.Day != "2026-10-01" || !got.Before.At.Equal(now.AddDate(0, 0, -7)) {
		t.Errorf("today %s at %s, against %s at %s", got.Day, got.At, got.Before.Day, got.Before.At)
	}
	if got.Hours == nil || got.Payments == nil || got.ByItem == nil || got.Before.Hours == nil {
		t.Errorf("a list came as null: %s", rec.Body)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("today's figures may be cached")
	}

	cashier := w.asStaff(w.signIn(t, "2468").Token)
	if rec := send(w.handler, http.MethodGet, "/api/v1/reports/today", "", cashier); rec.Code != http.StatusForbidden {
		t.Errorf("a cashier read today's figures: %d", rec.Code)
	}
}
