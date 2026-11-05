package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/domain/export"
	"github.com/mez-pos/mez/internal/domain/report"
	"github.com/mez-pos/mez/internal/service/reports"
)

// Reports is what the API needs from the range reports (phase 10, Task 5a,
// ADR-118). *reports.Service is the implementation.
type Reports interface {
	Sales(ctx context.Context, venueID int64, q reports.Query) (reports.Sales, error)
	SalesTable(ctx context.Context, venueID int64, q reports.Query, sheet report.Sheet) (export.Table, error)
	Items(ctx context.Context, venueID int64, q reports.Query) (reports.Items, error)
	Today(ctx context.Context, venueID int64, now time.Time) (reports.Today, error)
}

// WithReports mounts the range reports. It needs WithDevices and WithStaff,
// and reports.view.
func WithReports(r Reports) Option {
	return func(s *Server) { s.reports = r }
}

func (s *Server) mountReports(mux *http.ServeMux) {
	if s.devices == nil || s.staff == nil || s.reports == nil {
		return
	}
	mux.Handle("GET /api/v1/reports/sales", s.requireDevice(s.requireStaff(s.requirePermission(auth.PermReportsView, http.HandlerFunc(s.readSales)))))
	mux.Handle("GET /api/v1/reports/items", s.requireDevice(s.requireStaff(s.requirePermission(auth.PermReportsView, http.HandlerFunc(s.readItems)))))
	mux.Handle("GET /api/v1/reports/sales/csv", s.requireDevice(s.requireStaff(s.requirePermission(auth.PermReportsView, http.HandlerFunc(s.readSalesCSV)))))
	mux.Handle("GET /api/v1/reports/today", s.requireDevice(s.requireStaff(s.requirePermission(auth.PermReportsView, http.HandlerFunc(s.readToday)))))
}

// readSales answers ?from=2026-10-01&to=2026-10-07, both trading days and
// required, with an optional every of day (the default), week or month.
// The reports are aggregates, bounded by the menu, the staff and the days
// asked for rather than by trade, so they come whole, not in pages
// (ADR-118).
func (s *Server) readSales(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := s.reports.Sales(r.Context(), Meta(r).VenueID, reports.Query{
		From: q.Get("from"), To: q.Get("to"), Every: report.Every(q.Get("every")),
	})
	switch {
	case errors.Is(err, reports.ErrBadRange):
		writeError(w, s.log, http.StatusBadRequest, CodeInvalidFilter, err.Error())
	case err != nil:
		s.internalError(w, r, "reading the sales reports failed", err)
	default:
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, s.log, http.StatusOK, res)
	}
}

// readToday answers today so far beside the same weekday last week at the
// same time of day, as of the server's clock: the dashboard's figures
// (Phase 19 Task 17b, ADR-471). It takes nothing: the venue's day, its
// zone and the moment are all the server's.
func (s *Server) readToday(w http.ResponseWriter, r *http.Request) {
	res, err := s.reports.Today(r.Context(), Meta(r).VenueID, s.now())
	if err != nil {
		s.internalError(w, r, "reading today's figures failed", err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, s.log, http.StatusOK, res)
}

// readItems answers ?from=2026-10-01&to=2026-10-07, both trading days and
// required, with each item sold in them beside what it cost to make and
// its margin (rebuild Task 16d3, ADR-189). Bounded by the menu, so whole.
func (s *Server) readItems(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	res, err := s.reports.Items(r.Context(), Meta(r).VenueID, reports.Query{From: q.Get("from"), To: q.Get("to"), Every: report.Month})
	switch {
	case errors.Is(err, reports.ErrBadRange):
		writeError(w, s.log, http.StatusBadRequest, CodeInvalidFilter, err.Error())
	case err != nil:
		s.internalError(w, r, "reading the items report failed", err)
	default:
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, s.log, http.StatusOK, res)
	}
}

// readSalesCSV answers the same range as readSales with one of its reports
// as a CSV file: ?report= names it (summary, over_time, items, categories,
// channels, staff, payments, taxes or hours).
func (s *Server) readSalesCSV(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	sheet := report.Sheet(q.Get("report"))
	t, err := s.reports.SalesTable(r.Context(), Meta(r).VenueID, reports.Query{
		From: q.Get("from"), To: q.Get("to"), Every: report.Every(q.Get("every")),
	}, sheet)
	switch {
	case errors.Is(err, reports.ErrNoSheet):
		writeFieldError(w, s.log, http.StatusBadRequest, CodeInvalidFilter, err.Error(), "report")
	case errors.Is(err, reports.ErrBadRange):
		writeError(w, s.log, http.StatusBadRequest, CodeInvalidFilter, err.Error())
	case err != nil:
		s.internalError(w, r, "reading a sales report as CSV failed", err)
	default:
		// The range was read, so from and to are days and safe in a name.
		s.writeCSV(w, r, "sales-"+string(sheet)+"-"+q.Get("from")+"-to-"+q.Get("to")+".csv", t)
	}
}
