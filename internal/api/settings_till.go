package api

import (
	"net/http"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/service/settings"
)

// tillSettingsRequest is how the till draws the menu (ADR-430): whether a
// dish's photo is a band on its tile, and the item dialog's quick notes.
type tillSettingsRequest struct {
	ShowPhotos bool `json:"show_photos"`
	// QuickNotes left out (or null) keeps the venue's notes as they are, so
	// a client that knows only the photo switch cannot wipe them; [] is no
	// chips. Up to four, each up to 30 characters; blanks and repeats are
	// dropped.
	QuickNotes []string `json:"quick_notes,omitempty"`
}

// tillSettingsResponse is the till's settings as they stand. QuickNotes is
// always a list: the defaults until the venue edits them.
type tillSettingsResponse struct {
	ShowPhotos bool     `json:"show_photos"`
	QuickNotes []string `json:"quick_notes"`
}

func (s *Server) mountTillSettings(mux *http.ServeMux) {
	handle := func(pattern string, h http.HandlerFunc) {
		mux.Handle(pattern, s.requireDevice(s.requireStaff(s.requirePermission(auth.PermSettingsEdit, h))))
	}
	handle("GET /api/v1/settings/till", s.writeTillSettings)
	handle("PUT /api/v1/settings/till", s.updateTillSettings)
	mux.HandleFunc("/api/v1/settings/till", s.methodNotAllowed)
}

func (s *Server) updateTillSettings(w http.ResponseWriter, r *http.Request) {
	var req tillSettingsRequest
	if !s.decode(w, r, &req) {
		return
	}
	// The JSON decoder leaves a missing list nil and makes [] an empty one:
	// the service reads nil as "keep" and empty as "none".
	if err := s.settings.UpdateTill(r.Context(), Meta(r).VenueID, settings.TillInput(req)); err != nil {
		s.writeSettingsError(w, r, err)
		return
	}
	s.writeTillSettings(w, r)
}

// writeTillSettings answers with the till's settings as they now stand.
func (s *Server) writeTillSettings(w http.ResponseWriter, r *http.Request) {
	t, err := s.settings.Till(r.Context(), Meta(r).VenueID)
	if err != nil {
		s.writeSettingsError(w, r, err)
		return
	}
	notes := t.QuickNotes
	if notes == nil {
		notes = []string{}
	}
	writeJSON(w, s.log, http.StatusOK, tillSettingsResponse{ShowPhotos: t.ShowPhotos, QuickNotes: notes})
}
