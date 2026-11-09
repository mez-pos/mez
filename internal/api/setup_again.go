package api

import (
	"crypto/subtle"
	"net/http"
	"sync"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/service/firstrun"
)

// lastMade is the venue this server's Create made, the setup token and the
// attempt that made it, and the device it was for, kept for as long as the
// venue's first pairing code lives (SET-27). It is what lets a tab whose
// answer to Create was lost be answered again: Create spent the token, so
// without it that tab is told the venue is set up and sent to pair with a
// code nobody has. The token alone would not do: every tab opened from the
// setup link holds it, and a second tab is told the venue is set up
// (SET-16). The attempt is the tab's own.
//
// Nothing is kept across a restart, nothing where the server asks for no
// token or the wizard names no attempt, and nothing of a venue made any
// other way (`mez setup`).
type lastMade struct {
	mu         sync.Mutex
	token      string
	attempt    string
	until      time.Time
	result     firstrun.Result
	deviceName string
	deviceKind auth.DeviceKind
}

// minAttempt is the shortest attempt kept or answered: the wizard's are 32
// hex characters, and one a caller could guess would make its holder's
// answer one too.
const minAttempt = 32

// madeAgain is what a second answer needs: the venue and its owner, and the
// device its code is for.
type madeAgain struct {
	result     firstrun.Result
	deviceName string
	deviceKind auth.DeviceKind
}

// keep remembers the venue Create just made with token, for attempt.
func (l *lastMade) keep(token, attempt string, res firstrun.Result, deviceName string, deviceKind auth.DeviceKind) {
	if token == "" || len(attempt) < minAttempt {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.token, l.attempt, l.until = token, attempt, res.Code.ExpiresAt
	l.result, l.deviceName, l.deviceKind = res, deviceName, deviceKind
}

// heldBy is the venue made with token by attempt, if it was, and if its
// first code would still be alive at now.
func (l *lastMade) heldBy(token, attempt string, now time.Time) (madeAgain, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.token != "" && !now.Before(l.until) {
		// Its time is over: nothing of it is kept longer than it is used.
		l.token, l.attempt, l.until = "", "", time.Time{}
		l.result, l.deviceName, l.deviceKind = firstrun.Result{}, "", ""
	}
	if l.token == "" || token == "" || len(attempt) < minAttempt {
		return madeAgain{}, false
	}
	same := subtle.ConstantTimeCompare([]byte(l.token), []byte(token)) & subtle.ConstantTimeCompare([]byte(l.attempt), []byte(attempt))
	if same != 1 {
		return madeAgain{}, false
	}
	return madeAgain{result: l.result, deviceName: l.deviceName, deviceKind: l.deviceKind}, true
}

// answerAgain answers a Create from the attempt that made the venue, holding
// the token it spent, as its own Create was answered: the venue, its owner,
// and a fresh code for the device it named, while the first code would
// still be alive. A pairing code is what `mez pair` gives anyone at this
// computer, and this caller is at it and holds the token and the attempt
// besides; anyone else is told the venue is set up. It reports whether it
// answered.
func (s *Server) answerAgain(w http.ResponseWriter, r *http.Request, attempt string) bool {
	if s.devices == nil {
		return false
	}
	made, ok := s.made.heldBy(r.Header.Get(HeaderSetupToken), attempt, s.now())
	if !ok {
		return false
	}
	code, err := s.devices.CreatePairingCode(r.Context(), auth.NewCode{
		VenueID: made.result.VenueID, CreatedBy: made.result.OwnerID, DeviceName: made.deviceName, DeviceKind: made.deviceKind,
	})
	if err != nil {
		s.internalError(w, r, "a second pairing code for the venue just made failed", err)
		return true
	}
	s.log.Info("the venue just made was answered again", "request_id", RequestID(r.Context()), "venue_id", made.result.VenuePublicID)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, s.log, http.StatusCreated, setupResponse{
		VenueID: made.result.VenuePublicID, OwnerID: made.result.OwnerPublicID,
		PairingCode: code.Code, ExpiresAt: code.ExpiresAt.UTC(),
	})
	return true
}
