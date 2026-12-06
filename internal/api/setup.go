package api

import (
	"context"
	"errors"
	"mime"
	"net"
	"net/http"
	"net/url"
	"runtime"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/service/firstrun"
)

// FirstRun is what the API needs to make the venue on a machine that has
// none. *firstrun.Service is the implementation.
type FirstRun interface {
	Needed(ctx context.Context) (bool, error)
	Run(ctx context.Context, answers firstrun.Answers, extras ...firstrun.Extra) (firstrun.Result, error)
	// Again is the venue a tab's Create made, while its answer is kept
	// (SET-27, SET-41, ADR-729).
	Again(ctx context.Context, p firstrun.Proof) (firstrun.Again, bool, error)
	// Unpaired is a venue made and no device of its own ever paired (ADR-729, 3).
	Unpaired(ctx context.Context) (bool, error)
}

// WithFirstRun mounts first run over HTTP (phase 12, Task 3a, ADR-266), for
// the wizard. Without it a venue is made by `mez setup` and nothing else.
func WithFirstRun(f FirstRun) Option {
	return func(s *Server) { s.firstRun = f }
}

// SetupToken is the token a browser must hold to make the venue (ADR-270).
// *firstrun.Token is the implementation.
type SetupToken interface {
	Valid(candidate string) bool
	Spend() error
}

// WithSetupToken makes first run over HTTP ask for the setup token as well
// as for a browser on this machine. cmd/mez always passes one; without it,
// being on the machine is enough, which is what the tests of the rest of
// first run are written against.
func WithSetupToken(t SetupToken) Option {
	return func(s *Server) { s.setupToken = t }
}

// HeaderSetupToken carries the setup token. A header and not a field of
// the body, so that it is never part of what a form could post, and not the
// query, so that it is never in an address or the access log.
const HeaderSetupToken = "X-Setup-Token"

// The first run error codes.
const (
	// CodeSetupLocked is first run asked for on this machine without the
	// setup token, or with one that is not it.
	CodeSetupLocked ErrorCode = "setup_locked"

	// CodeSetupNotHere is first run asked for from anywhere but a browser
	// on the server's own computer.
	CodeSetupNotHere ErrorCode = "setup_not_here"

	// CodeAlreadySetUp is first run on a machine that has its venue.
	CodeAlreadySetUp ErrorCode = "already_set_up"

	// CodeInvalidSetup is an answer first run cannot use. Field names it.
	CodeInvalidSetup ErrorCode = "invalid_setup"

	// CodeSetupNoCode is a venue that was made without its first pairing
	// code. The venue exists: `mez pair` at the machine makes the code.
	CodeSetupNoCode ErrorCode = "setup_no_code"
)

// setupLimit is what one address may spend on first run. The answers are
// hashed with argon2 before they are written, so each attempt costs the
// server real work; a person correcting a form needs a handful.
var setupLimit = limit{requests: 10, per: time.Minute}

// setupStatusResponse says whether the venue is still to be made, whether
// this caller is where it can be made from, and whether it holds what
// opens it: the setup token, sent with the question. Unpaired is a venue
// made that no device of its own has ever paired with, told to this
// computer alone: what the pair screen there says, and what the shortcut
// pairs this computer for (ADR-729, 3 and 4). System is the system the
// server runs on (runtime.GOOS: windows, darwin, linux), told to this
// computer alone as well: where setting up starts again, and how this
// computer pairs itself, are said in a Mac's own words there (ADR-738).
// Container is a server in a container (ADR-739), told to any caller on the
// venue's own network: there no browser is here, and any that holds the
// setup link may set the venue up, so every device is told how to get it.
type setupStatusResponse struct {
	Needed    bool   `json:"needed"`
	Here      bool   `json:"here"`
	Unlocked  bool   `json:"unlocked"`
	Unpaired  bool   `json:"unpaired"`
	System    string `json:"system,omitempty"`
	Container bool   `json:"container,omitempty"`
}

// setupRequest is the body of POST /api/v1/setup: the wizard's answers.
type setupRequest struct {
	Name      string `json:"name"`
	LegalName string `json:"legal_name,omitempty"`
	// Address, Phone and Email are where the venue is and how it is reached
	// (ADR-602), each optional and kept as the Venue card keeps it.
	Address         string `json:"address,omitempty"`
	Phone           string `json:"phone,omitempty"`
	Email           string `json:"email,omitempty"`
	Currency        string `json:"currency"`
	Timezone        string `json:"timezone"`
	FYStartMonth    int    `json:"fy_start_month"`
	TaxProfile      string `json:"tax_profile"`
	TaxRegistration string `json:"tax_registration,omitempty"`
	TaxPricing      string `json:"tax_pricing,omitempty"`
	// KeepGSTIN keeps a GSTIN whose check digit does not agree: the owner
	// has said their certificate prints it so (ADR-603).
	KeepGSTIN  bool            `json:"keep_gstin,omitempty"`
	OwnerName  string          `json:"owner_name"`
	OwnerPIN   string          `json:"owner_pin"`
	DeviceName string          `json:"device_name"`
	DeviceKind auth.DeviceKind `json:"device_kind"`
	// Attempt names the tab's Create, the same on each try of it: a lost
	// answer is given again to the attempt that made the venue, and not to
	// another tab opened from the same setup link (SET-27). Optional.
	Attempt string `json:"attempt,omitempty"`
}

// setupResponse is the venue that was made, the staff member to sign in
// as, and the code that pairs the first device. The PIN is not in it: the
// person who chose it is the one reading this.
type setupResponse struct {
	VenueID     string    `json:"venue_id"`
	OwnerID     string    `json:"owner_id"`
	PairingCode string    `json:"pairing_code"`
	ExpiresAt   time.Time `json:"expires_at"`
}

func (s *Server) mountSetup(mux *http.ServeMux) {
	if s.firstRun == nil {
		return
	}
	mux.HandleFunc("GET /api/v1/setup", s.setupStatus)
	mux.Handle("POST /api/v1/setup", s.limitTokenHolders(setupLimit, http.HandlerFunc(s.runSetup)))
	mux.HandleFunc("/api/v1/setup", s.methodNotAllowed)
}

// limitTokenHolders counts against lim only a caller that holds the setup
// token, which is the one whose answers are hashed (ADR-739). Every caller
// in a container arrives from its gateway's one address, and every caller
// on this machine from loopback: a limit in front of the token would be one
// any device or program there could spend for the owner. A caller without
// the token is refused by next at no cost worth limiting (a bounded body, a
// read, a SHA-256 compare), as the recovery's routes refuse it (ADR-270).
// A server with no token to ask for counts every caller, as before.
func (s *Server) limitTokenHolders(lim limit, next http.Handler) http.Handler {
	limited := s.rateLimit(lim, next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.setupToken != nil && !s.holdsSetupToken(r) {
			next.ServeHTTP(w, r)
			return
		}
		limited.ServeHTTP(w, r)
	})
}

// setupStatus answers anyone: a till on the LAN asks it too, to tell "pair
// this device" from "the venue is not made yet, go to the computer".
func (s *Server) setupStatus(w http.ResponseWriter, r *http.Request) {
	needed, err := s.firstRun.Needed(r.Context())
	if err != nil {
		s.internalError(w, r, "reading whether the venue is set up failed", err)
		return
	}
	here := s.atThisMachine(r)
	// Asked only for this computer: elsewhere whether anything has paired is no one's business.
	unpaired := false
	if here && !needed {
		if unpaired, err = s.firstRun.Unpaired(r.Context()); err != nil {
			s.internalError(w, r, "reading whether a device has paired failed", err)
			return
		}
	}
	// The system, too, only for this computer: a device on the network is
	// told to go to the computer, in words that hold on each.
	system := ""
	if here {
		system = runtime.GOOS
	}
	w.Header().Set("Cache-Control", "no-store")
	// A caller that could not make the venue is told nothing about a token
	// it sent: only one that could may ask whether its token is right.
	writeJSON(w, s.log, http.StatusOK, setupStatusResponse{
		Needed: needed, Here: here, Unlocked: s.mayAskSetup(r) && s.holdsSetupToken(r), Unpaired: unpaired, System: system,
		Container: s.cfg.Container && !relayed(r),
	})
}

// holdsSetupToken reports whether a request carries the setup token, or
// whether this server asks for none.
func (s *Server) holdsSetupToken(r *http.Request) bool {
	return s.setupToken == nil || s.setupToken.Valid(r.Header.Get(HeaderSetupToken))
}

// spendSetupToken ends the token once a venue exists.
func (s *Server) spendSetupToken(r *http.Request) {
	if s.setupToken == nil {
		return
	}
	if err := s.setupToken.Spend(); err != nil {
		// It opens nothing now either way: first run refuses a second venue.
		s.log.Warn("the setup token could not be removed", "request_id", RequestID(r.Context()), "error", err)
	}
}

// runSetup makes the venue. It is the one endpoint that writes with nobody
// signed in and no device paired, because it is what makes the first of
// each; what it has in their place is mayAskSetup and the setup token.
func (s *Server) runSetup(w http.ResponseWriter, r *http.Request) {
	if !s.mayAskSetup(r) {
		writeError(w, s.log, http.StatusForbidden, CodeSetupNotHere, s.notHereWords("The venue is set up"))
		return
	}
	// A form on another site can post text/plain here without the browser
	// asking first. It cannot post JSON.
	if media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || media != "application/json" {
		writeError(w, s.log, http.StatusUnsupportedMediaType, CodeInvalidRequest, "the body must be application/json")
		return
	}
	// Read before anything is decided by it: a body is bounded, and its
	// attempt says which tab's Create this is.
	var req setupRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, s.log, http.StatusBadRequest, CodeInvalidRequest, err.Error())
		return
	}
	// One Create at a time, from here to the venue kept: a try again that
	// arrives while the first is writing waits for it, and is then answered
	// as it was (SET-27). Create is once in a venue's life; nothing waits on
	// it but itself.
	s.creating.Lock()
	defer s.creating.Unlock()
	// Whether there is a venue is asked before the token: Create spends the
	// token, so a second tab on this machine, or a lost reply tried again,
	// holds a spent one, and is told the venue is made and to pair this
	// device, not to run the installer again (SET-16). It says no more than
	// GET /api/v1/setup says to anyone; Run asks again as it writes. The
	// attempt that made it, holding the token it spent, is answered again
	// while its answer is kept, a restart between them or not, so a lost
	// answer is not a dead end (SET-27, SET-41, ADR-729).
	needed, err := s.firstRun.Needed(r.Context())
	if err != nil {
		s.internalError(w, r, "reading whether the venue is set up failed", err)
		return
	}
	if !needed {
		if s.answerAgain(w, r, req.Attempt) {
			return
		}
		s.spendSetupToken(r)
		writeError(w, s.log, http.StatusConflict, CodeAlreadySetUp, "This venue is already set up.")
		return
	}
	// On the machine is not enough: so is every other user of it, and every
	// program (ADR-270).
	if !s.holdsSetupToken(r) {
		writeError(w, s.log, http.StatusForbidden, CodeSetupLocked, s.lockedWords("set this venue up"))
		return
	}

	answers := firstrun.Answers{
		VenueName: req.Name, LegalName: req.LegalName, Address: req.Address, Phone: req.Phone, Email: req.Email,
		Currency: req.Currency, Timezone: req.Timezone,
		FYStartMonth: req.FYStartMonth, TaxProfile: req.TaxProfile, TaxRegistration: req.TaxRegistration,
		TaxPricing: req.TaxPricing, KeepGSTIN: req.KeepGSTIN, OwnerName: req.OwnerName, OwnerPIN: req.OwnerPIN,
		DeviceName: req.DeviceName, DeviceKind: req.DeviceKind,
	}
	// Kept with the venue, for this tab alone, in case this answer does not
	// reach it: not where this server asks for no token (ADR-729).
	if s.setupToken != nil {
		answers.Proof = firstrun.Proof{Token: r.Header.Get(HeaderSetupToken), Attempt: req.Attempt}
	}
	res, err := s.firstRun.Run(r.Context(), answers, firstrun.StarterMenu)
	var invalid *firstrun.Invalid
	switch {
	case errors.As(err, &invalid):
		writeFieldError(w, s.log, http.StatusUnprocessableEntity, CodeInvalidSetup, invalid.Message, invalid.Field)
		return
	case errors.Is(err, firstrun.ErrAlreadySetUp):
		// Made between the question and the write, by another way in.
		if s.answerAgain(w, r, req.Attempt) {
			return
		}
		s.spendSetupToken(r)
		writeError(w, s.log, http.StatusConflict, CodeAlreadySetUp, "This venue is already set up.")
		return
	case errors.Is(err, firstrun.ErrNoCode):
		s.spendSetupToken(r)
		s.nameVenue(res.VenuePublicID)
		s.log.Error("first run made the venue without its pairing code",
			"request_id", RequestID(r.Context()), "venue_id", res.VenueID, "error", err)
		writeError(w, s.log, http.StatusInternalServerError, CodeSetupNoCode,
			"The venue was created, but the code to pair this device was not. Run `mez pair` on this computer.")
		return
	case err != nil:
		s.internalError(w, r, "first run failed", err)
		return
	}
	s.spendSetupToken(r)
	s.nameVenue(res.VenuePublicID) // Health names it from now on (ADR-416).
	s.log.Info("the venue was set up", "request_id", RequestID(r.Context()), "venue_id", res.VenueID, "actor_id", res.OwnerID)

	// The code pairs a device, so it is a secret for as long as it lives.
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, s.log, http.StatusCreated, setupResponse{
		VenueID: res.VenuePublicID, OwnerID: res.OwnerPublicID,
		PairingCode: res.Code.Code, ExpiresAt: res.Code.ExpiresAt.UTC(),
	})
}

// forwardingHeaders are what a proxy or a tunnel adds to say whom it is
// asking for, and forwardingPrefixes the families of them. Canonical form,
// as net/http keys a header.
var (
	forwardingHeaders  = []string{"Forwarded", "Via", "Cf-Connecting-Ip", "True-Client-Ip"}
	forwardingPrefixes = []string{"X-Forwarded-", "X-Real-"}
)

// forwarded reports whether a request says it was passed on by a proxy.
func forwarded(h http.Header) bool {
	for _, name := range forwardingHeaders {
		if len(h.Values(name)) > 0 {
			return true
		}
	}
	for name := range h {
		for _, prefix := range forwardingPrefixes {
			if strings.HasPrefix(name, prefix) {
				return true
			}
		}
	}
	return false
}

// containerLinkCommand prints the setup link in a container started from
// build/docker-compose.yml, whose service is mez and whose binary is /mez
// (ADR-739). The screens say the same (web/shared/screens/setup/system.ts).
const containerLinkCommand = "docker compose exec mez /mez setup-link"

// notHereWords is the refusal for a caller mayAskSetup turns away, doing
// what: in a container it is one through a proxy, the relay or another
// site's page, since any other browser may ask there (ADR-739).
func (s *Server) notHereWords(doing string) string {
	if s.cfg.Container {
		return doing + " from its setup link, opened straight at mez, not through a proxy or another site. Open the link " + containerLinkCommand + " prints."
	}
	return doing + " at the computer mez runs on. Open mez there."
}

// lockedWords is the refusal for a caller without the setup token, which it
// needed to do what it asked.
func (s *Server) lockedWords(todo string) string {
	if s.cfg.Container {
		return "Open the setup link " + containerLinkCommand + " prints, to " + todo + "."
	}
	return "Open mez from the installer, or from the setup link it prints when it starts, to " + todo + "."
}

// mayAskSetup reports whether a request comes from where a venue may be
// made, or brought back, by a browser that holds the setup token: a browser
// on mez's own computer (atThisMachine, ADR-266), or, in a container, a
// browser anywhere that came straight from mez's own page (ADR-739). In a
// container no browser is at loopback, since a published port arrives from
// the container's gateway, and the token alone stands for being at the
// machine: it is read from the data directory, which only someone who may
// run commands in the container can do. A server with no token to ask for
// is never a container's here: without one the gate would be open to the
// network.
func (s *Server) mayAskSetup(r *http.Request) bool {
	if s.atThisMachine(r) {
		return true
	}
	return s.cfg.Container && s.setupToken != nil && s.straightFromOurPage(r)
}

// atThisMachine reports whether a request comes from a browser on the
// server's own computer, sent to the server by its own name. It is what
// "being sat at the machine" (ADR-058) comes to over HTTP, and every part
// of it is needed (ADR-266):
//
//   - The caller's address is loopback: nothing on the LAN or beyond it.
//   - The Host it asked for is loopback too. A page on another site can
//     point its own name at 127.0.0.1 and have the browser call "itself";
//     the address is then loopback and the Host is still the site's.
//   - It came straight from our own page (straightFromOurPage).
//
// A guest's request through the relay never gets here: the tunnel puts
// every path under the guest app's mount.
//
// It is a browser's evidence and holds against a browser. A program on
// this machine, or a forwarder on it that adds no header, is let through:
// the machine is trusted, as it was by `mez setup`.
func (s *Server) atThisMachine(r *http.Request) bool {
	if ip := net.ParseIP(remoteHost(r)); ip == nil || !ip.IsLoopback() {
		return false
	}
	if !loopbackHost(r.Host) {
		return false
	}
	return s.straightFromOurPage(r)
}

// straightFromOurPage reports whether a request came to mez with nothing
// between, from a page of its own or an address typed:
//
//   - Not through the relay, whatever address the relay said the caller
//     had: one run on this machine reports loopback.
//   - Through no proxy that says it is one. A proxy on this machine, in
//     front for TLS, makes every caller in the world arrive from loopback.
//   - If the browser names the page that sent it, that page is ours. A
//     page on another site can post to mez blind, and the browser says so
//     in Origin, and in Sec-Fetch-Site where it sends that.
func (s *Server) straightFromOurPage(r *http.Request) bool {
	if relayed(r) {
		return false
	}
	if forwarded(r.Header) {
		return false
	}
	origin := r.Header.Get("Origin")
	if s.cfg.CORSEnabled() && origin == s.cfg.DevOrigin {
		return true
	}
	// "none" is an address typed or a shortcut opened, not a page.
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
		return false
	}
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	return err == nil && strings.EqualFold(u.Host, r.Host)
}

// loopbackHost reports whether a Host header names this machine by
// "localhost" or a loopback address, with or without a port.
func loopbackHost(hostport string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
