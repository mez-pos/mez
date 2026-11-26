package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/domain/export"
	svcshift "github.com/mez-pos/mez/internal/service/shift"
)

// Exports is what the API needs of a shift's export files (ADR-104).
// *shift.Service is the implementation.
type Exports interface {
	Exports(ctx context.Context, venueID, shiftID int64) ([]svcshift.ExportFile, error)
	Export(ctx context.Context, venueID, id int64) (svcshift.ExportBody, error)
	MonthRegister(ctx context.Context, venueID int64, month string) (svcshift.MonthExport, error)
	MonthHSN(ctx context.Context, venueID int64, month string) (svcshift.MonthExport, error)
	MonthB2C(ctx context.Context, venueID int64, month string) (svcshift.MonthExport, error)
}

// CodeExportNotFound is the export error code.
const CodeExportNotFound ErrorCode = "export_not_found"

// CodeInvalidMonth is a month's register asked for a month that is not one.
const CodeInvalidMonth ErrorCode = "invalid_month"

// CodeNotGST is a GSTR-1 summary asked of a venue not under regular GST (ADR-680).
const CodeNotGST ErrorCode = "not_gst"

// monthExportResponse is a file built for a month (ADR-672): its name and
// CSV text, read as a stored export is.
type monthExportResponse struct {
	Month       string `json:"month"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Text        string `json:"text"`
}

type exportFileResponse struct {
	ID        int64               `json:"id"`
	Kind      svcshift.ExportKind `json:"kind"`
	Filename  string              `json:"filename"`
	Size      int64               `json:"size"`
	CreatedAt time.Time           `json:"created_at"`
}

type exportsResponse struct {
	Files []exportFileResponse `json:"files"`
}

// exportResponse is a file and its CSV text. It is JSON, not the file
// itself, so the back office reads it with the same signed-in client as
// everything else and saves it as the file.
type exportResponse struct {
	exportFileResponse
	ShiftID     int64  `json:"shift_id"`
	ContentType string `json:"content_type"`
	Text        string `json:"text"`
}

func (s *Server) mountExports(mux *http.ServeMux) {
	if s.devices == nil || s.staff == nil || s.exports == nil {
		return
	}
	handle := func(pattern string, h http.HandlerFunc) {
		mux.Handle(pattern, s.requireDevice(s.requireStaff(s.requirePermission(auth.PermReportsView, h))))
	}
	handle("GET /api/v1/shift/{id}/exports", s.listExports)
	handle("GET /api/v1/exports/{id}", s.oneExport)
	handle("GET /api/v1/exports/tax-register/{month}", s.monthRegister)
	handle("GET /api/v1/exports/hsn-summary/{month}", s.monthHSN)
	handle("GET /api/v1/exports/b2c-summary/{month}", s.monthB2C)
}

// monthRegister answers a month's tax register, every invoice and credit
// note issued in it on the venue's clock (EB-16, ADR-672).
func (s *Server) monthRegister(w http.ResponseWriter, r *http.Request) {
	f, err := s.exports.MonthRegister(r.Context(), Meta(r).VenueID, r.PathValue("month"))
	s.writeMonthExport(w, r, f, err)
}

// monthHSN is a month's HSN summary, GSTR-1's Table 12 (ADR-680).
func (s *Server) monthHSN(w http.ResponseWriter, r *http.Request) {
	f, err := s.exports.MonthHSN(r.Context(), Meta(r).VenueID, r.PathValue("month"))
	s.writeMonthExport(w, r, f, err)
}

// monthB2C is a month's B2C summary, GSTR-1's Table 7 (ADR-681).
func (s *Server) monthB2C(w http.ResponseWriter, r *http.Request) {
	f, err := s.exports.MonthB2C(r.Context(), Meta(r).VenueID, r.PathValue("month"))
	s.writeMonthExport(w, r, f, err)
}

func (s *Server) writeMonthExport(w http.ResponseWriter, r *http.Request, f svcshift.MonthExport, err error) {
	if errors.Is(err, export.ErrNotGST) {
		writeError(w, s.log, http.StatusConflict, CodeNotGST, "This is for a venue registered for regular GST, which files GSTR-1.")
		return
	}
	if errors.Is(err, svcshift.ErrInvalidMonth) {
		writeFieldError(w, s.log, http.StatusBadRequest, CodeInvalidMonth, "Pick a month, as 2026-11.", "month")
		return
	}
	if err != nil {
		s.writeZError(w, r, err)
		return
	}
	writeJSON(w, s.log, http.StatusOK, monthExportResponse{Month: f.Month, Filename: f.Filename, ContentType: "text/csv; charset=utf-8", Text: f.Text})
}

func (s *Server) listExports(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}
	files, err := s.exports.Exports(r.Context(), Meta(r).VenueID, id)
	if err != nil {
		s.writeZError(w, r, err)
		return
	}
	out := exportsResponse{Files: make([]exportFileResponse, len(files))}
	for i, f := range files {
		out.Files[i] = toExportFile(f)
	}
	writeJSON(w, s.log, http.StatusOK, out)
}

func (s *Server) oneExport(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}
	f, err := s.exports.Export(r.Context(), Meta(r).VenueID, id)
	if errors.Is(err, svcshift.ErrExportNotFound) {
		writeError(w, s.log, http.StatusNotFound, CodeExportNotFound, "No such export.")
		return
	}
	if err != nil {
		s.writeZError(w, r, err)
		return
	}
	writeJSON(w, s.log, http.StatusOK, exportResponse{
		exportFileResponse: toExportFile(f.ExportFile), ShiftID: f.ShiftID, ContentType: "text/csv; charset=utf-8", Text: f.Text,
	})
}

func toExportFile(f svcshift.ExportFile) exportFileResponse {
	return exportFileResponse{ID: f.ID, Kind: f.Kind, Filename: f.Filename, Size: f.Size, CreatedAt: f.CreatedAt.UTC()}
}
