package api

import (
	"net/http"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/service/settings"
)

// tillSettingsRequest is how the till draws the menu (ADR-430), whether a
// dish's photo is a band on its tile and the item dialog's quick notes, and
// what it does after a payment (Phase 19 Task 9b).
type tillSettingsRequest struct {
	ShowPhotos bool `json:"show_photos"`
	// QuickNotes left out (or null) keeps the venue's notes as they are, so
	// a client that knows only the photo switch cannot wipe them; [] is no
	// chips. Up to four, each up to 30 characters; blanks and repeats are
	// dropped.
	QuickNotes []string `json:"quick_notes,omitempty"`
	// Each of these left out (or null) keeps what the venue has, so a client
	// from before Task 9b changes none of them. FastCash is "Fast Cash";
	// Receipt is "print" or "none"; NextOrderSeconds is 0 for off, or 3 to
	// 30.
	FastCash         *bool             `json:"fast_cash,omitempty"`
	Receipt          *menu.TillReceipt `json:"receipt,omitempty"`
	NextOrderSeconds *int              `json:"next_order_seconds,omitempty"`
}

// tillSettingsResponse is the till's settings as they stand, every field
// always sent. QuickNotes is always a list: the defaults until the venue
// edits them.
type tillSettingsResponse struct {
	ShowPhotos       bool             `json:"show_photos"`
	QuickNotes       []string         `json:"quick_notes"`
	FastCash         bool             `json:"fast_cash"`
	Receipt          menu.TillReceipt `json:"receipt"`
	NextOrderSeconds int              `json:"next_order_seconds"`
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
	// The JSON decoder leaves a missing list or field nil and makes [] an
	// empty list: the service reads nil as "keep" and empty as "none".
	in := settings.TillInput{
		ShowPhotos: req.ShowPhotos, QuickNotes: req.QuickNotes,
		FastCash: req.FastCash, Receipt: req.Receipt, NextOrderSeconds: req.NextOrderSeconds,
	}
	if err := s.settings.UpdateTill(r.Context(), Meta(r).VenueID, in); err != nil {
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
	writeJSON(w, s.log, http.StatusOK, tillSettingsResponse{
		ShowPhotos: t.ShowPhotos, QuickNotes: notes,
		FastCash: t.FastCash, Receipt: t.Receipt, NextOrderSeconds: t.NextOrderSeconds,
	})
}
