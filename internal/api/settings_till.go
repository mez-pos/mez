package api

import (
	"net/http"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/service/settings"
)

// tillSettingsRequest is how the till draws the menu (ADR-430): whether a
// dish's photo is a band on its tile.
type tillSettingsRequest struct {
	ShowPhotos bool `json:"show_photos"`
}

// tillSettingsResponse is the till's settings as they stand.
type tillSettingsResponse struct {
	tillSettingsRequest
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
	writeJSON(w, s.log, http.StatusOK, tillSettingsResponse{tillSettingsRequest(t)})
}
