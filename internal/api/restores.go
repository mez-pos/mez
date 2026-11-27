package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/service/settings"
)

// CodeRestoreNotFound is a restore the venue has no record of.
const CodeRestoreNotFound ErrorCode = "restore_not_found"

// restoredSeriesResponse is one series a restore closed and the one it
// started in its place (ADR-688).
type restoredSeriesResponse struct {
	ClosedSeries string `json:"closed_series"`
	ClosedPrefix string `json:"closed_prefix"`
	// LastNo is the closed series' last number in the backup; empty where it
	// had issued none.
	LastNo string `json:"last_no"`
	// LostFrom is where the numbers that may be on paper begin, its next
	// number in the restore's financial year; LostEarlier its last in a year
	// before, where they may run on from it too. Each left out where none.
	LostFrom    string `json:"lost_from,omitempty"`
	LostEarlier string `json:"lost_earlier,omitempty"`
	Series      string `json:"series"`
	Prefix      string `json:"prefix"`
}

// restoreResponse is one time the venue was brought back from its backup
// (Phase 20 Task 42a2b, ADR-690).
type restoreResponse struct {
	ID         int64     `json:"id"`
	RestoredAt time.Time `json:"restored_at"`
	// BackupWrittenAt is when the backup was last written; left out where it
	// is not known.
	BackupWrittenAt *time.Time             `json:"backup_written_at,omitempty"`
	Invoices        restoredSeriesResponse `json:"invoices"`
	Credits         restoredSeriesResponse `json:"credits"`
	// TemplateReset: the number format was set to Template, as the old one
	// could not tell a new number from an old.
	TemplateReset bool   `json:"template_reset"`
	Template      string `json:"template"`
	// OpenAgain is when the closed series may be used again: the first
	// moment of the financial year after the restore's (ADR-689).
	OpenAgain time.Time `json:"open_again"`
	// ReadAt is when someone at the venue read it; left out until then.
	ReadAt *time.Time `json:"read_at,omitempty"`
}

// restoresResponse is every restore of the venue, the latest first.
type restoresResponse struct {
	Restores []restoreResponse `json:"restores"`
}

func (s *Server) mountRestores(mux *http.ServeMux) {
	handle := func(pattern string, h http.HandlerFunc) {
		mux.Handle(pattern, s.requireDevice(s.requireStaff(s.requirePermission(auth.PermSettingsEdit, h))))
	}
	handle("GET /api/v1/restores", s.readRestores)
	handle("POST /api/v1/restores/{id}/read", s.markRestoreRead)
	mux.HandleFunc("/api/v1/restores", s.methodNotAllowed)
	mux.HandleFunc("/api/v1/restores/{id}/read", s.methodNotAllowed)
}

func (s *Server) readRestores(w http.ResponseWriter, r *http.Request) {
	s.writeRestores(w, r)
}

// markRestoreRead records that the restore has been read, and answers with
// the restores as they now stand.
func (s *Server) markRestoreRead(w http.ResponseWriter, r *http.Request) {
	id, ok := s.pathID(w, r, "id")
	if !ok {
		return
	}
	if err := s.settings.MarkRestoreRead(r.Context(), Meta(r).VenueID, id); errors.Is(err, settings.ErrNoRestore) {
		writeError(w, s.log, http.StatusNotFound, CodeRestoreNotFound, "No such restore.")
		return
	} else if err != nil {
		s.writeSettingsError(w, r, err)
		return
	}
	s.writeRestores(w, r)
}

func (s *Server) writeRestores(w http.ResponseWriter, r *http.Request) {
	list, err := s.settings.Restores(r.Context(), Meta(r).VenueID)
	if err != nil {
		s.writeSettingsError(w, r, err)
		return
	}
	out := restoresResponse{Restores: make([]restoreResponse, 0, len(list))}
	for _, x := range list {
		out.Restores = append(out.Restores, restoreResponseOf(x))
	}
	writeJSON(w, s.log, http.StatusOK, out)
}

func restoreResponseOf(x settings.Restore) restoreResponse {
	series := func(s settings.RestoredSeries) restoredSeriesResponse {
		return restoredSeriesResponse{
			ClosedSeries: s.ClosedSeries, ClosedPrefix: s.ClosedPrefix, LastNo: s.LastNo,
			LostFrom: s.LostFrom, LostEarlier: s.LostEarlier, Series: s.Series, Prefix: s.Prefix,
		}
	}
	out := restoreResponse{
		ID: x.ID, RestoredAt: x.RestoredAt, Invoices: series(x.Invoices), Credits: series(x.Credits),
		TemplateReset: x.TemplateReset, Template: x.Template, OpenAgain: x.OpenAgain, ReadAt: x.ReadAt,
	}
	if !x.BackupWrittenAt.IsZero() {
		at := x.BackupWrittenAt
		out.BackupWrittenAt = &at
	}
	return out
}
