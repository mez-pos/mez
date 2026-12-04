package api

import (
	"net/http"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/service/firstrun"
)

// answerAgain answers a Create from the attempt that made the venue, holding
// the token it spent, as its own Create was answered: the venue, its owner,
// and a fresh code for the device it named. First run keeps the answer with
// the venue, as hashes, until a device first pairs or a day is over, so a
// restart between the two is no dead end (SET-27, SET-41, ADR-729). The
// token alone would not do: every tab opened from the setup link holds it,
// and a second tab is told the venue is set up (SET-16). The attempt is the
// tab's own. A pairing code is what `mez pair` gives anyone at this
// computer, and this caller is at it and holds the token and the attempt
// besides; anyone else is told the venue is set up. It reports whether it
// answered.
func (s *Server) answerAgain(w http.ResponseWriter, r *http.Request, attempt string) bool {
	if s.devices == nil || s.setupToken == nil {
		return false
	}
	made, ok, err := s.firstRun.Again(r.Context(), firstrun.Proof{Token: r.Header.Get(HeaderSetupToken), Attempt: attempt})
	if err != nil {
		s.internalError(w, r, "reading the answer to Create failed", err)
		return true
	}
	if !ok {
		return false
	}
	code, err := s.devices.CreatePairingCode(r.Context(), auth.NewCode{
		VenueID: made.VenueID, CreatedBy: made.OwnerID, DeviceName: made.DeviceName, DeviceKind: made.DeviceKind,
	})
	if err != nil {
		s.internalError(w, r, "a second pairing code for the venue just made failed", err)
		return true
	}
	s.log.Info("the venue just made was answered again", "request_id", RequestID(r.Context()), "venue_id", made.VenuePublicID)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, s.log, http.StatusCreated, setupResponse{
		VenueID: made.VenuePublicID, OwnerID: made.OwnerPublicID,
		PairingCode: code.Code, ExpiresAt: code.ExpiresAt.UTC(),
	})
	return true
}
