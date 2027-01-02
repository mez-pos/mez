package api

import (
	"mime"
	"net/http"

	"github.com/mez-pos/mez/internal/install"
)

// CodeNotSetUp is something asked of a venue on a computer that has none yet.
// It is not CodeNoVenue, which tells a paired device to wait for its venue.
const CodeNotSetUp ErrorCode = "not_set_up"

// installResponse is what this computer is told of its own mez (Phase 22):
// what "mez open" goes by. Needed and Unpaired are as GET /api/v1/setup
// tells them. Asked is what a page here asked the icon for, while it is kept.
type installResponse struct {
	Kind     install.Kind `json:"kind"`
	Needed   bool         `json:"needed"`
	Unpaired bool         `json:"unpaired"`
	Asked    install.Ask  `json:"asked,omitempty"`
}

// installAskRequest is the body of POST /api/v1/install/ask.
type installAskRequest struct {
	For install.Ask `json:"for"`
}

// mountInstall adds this computer's own routes. They are not in
// remoteRoutes, so the relay's gate refuses them, and each is behind
// atThisComputer besides.
func (s *Server) mountInstall(mux *http.ServeMux) {
	if s.firstRun == nil {
		return
	}
	mux.Handle("GET /api/v1/install", s.atThisComputer(s.installStatus))
	mux.Handle("/api/v1/install", s.atThisComputer(s.methodNotAllowed))
	mux.Handle("POST /api/v1/install/ask", s.atThisComputer(s.askInstall))
	mux.Handle("DELETE /api/v1/install/ask", s.atThisComputer(s.clearAsk))
	mux.Handle("/api/v1/install/ask", s.atThisComputer(s.methodNotAllowed))
}

// atThisComputer lets through a browser or a program on this computer
// (atThisMachine, ADR-266) and answers anyone else as it would any endpoint
// that is not there: what this computer is asked to do is no one else's to
// know of.
func (s *Server) atThisComputer(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.atThisMachine(r) {
			s.notFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		next(w, r)
	})
}

func (s *Server) installStatus(w http.ResponseWriter, r *http.Request) {
	needed, err := s.firstRun.Needed(r.Context())
	if err != nil {
		s.internalError(w, r, "reading whether the venue is set up failed", err)
		return
	}
	if needed {
		writeJSON(w, s.log, http.StatusOK, installResponse{Kind: install.Unset, Needed: true})
		return
	}
	unpaired, err := s.firstRun.Unpaired(r.Context())
	if err != nil {
		s.internalError(w, r, "reading whether a device has paired failed", err)
		return
	}
	writeJSON(w, s.log, http.StatusOK, installResponse{
		Kind: install.Venue, Unpaired: unpaired, Asked: s.asked.Current(s.now()),
	})
}

// askInstall keeps what a page here asks the icon for. Any program on this
// computer can ask, and all an asking does is have the icon raise the
// system's own prompt at its next start: it opens nothing itself.
func (s *Server) askInstall(w http.ResponseWriter, r *http.Request) {
	// A form on another site can post text/plain here without the browser
	// asking first. It cannot post JSON.
	if media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || media != "application/json" {
		writeError(w, s.log, http.StatusUnsupportedMediaType, CodeInvalidRequest, "the body must be application/json")
		return
	}
	var req installAskRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, s.log, http.StatusBadRequest, CodeInvalidRequest, err.Error())
		return
	}
	if !req.For.Valid() {
		writeFieldError(w, s.log, http.StatusUnprocessableEntity, CodeInvalidRequest, "for is pair", "for")
		return
	}
	needed, err := s.firstRun.Needed(r.Context())
	if err != nil {
		s.internalError(w, r, "reading whether the venue is set up failed", err)
		return
	}
	if needed {
		writeError(w, s.log, http.StatusConflict, CodeNotSetUp, "There is no venue on this computer yet. Set it up first.")
		return
	}
	s.asked.Record(req.For, s.now())
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) clearAsk(w http.ResponseWriter, _ *http.Request) {
	s.asked.Clear()
	w.WriteHeader(http.StatusNoContent)
}
