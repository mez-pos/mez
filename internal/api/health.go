package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/domain/release"
)

// WithVenue names the venue this server serves, by its public id, for health
// to tell the venue's network (ADR-416). A tablet that finds a mez at a new
// address carries its pairing there only if that mez names the same venue.
// Empty before a venue is made; first run over HTTP names it as it makes it.
func WithVenue(publicID string) Option {
	return func(s *Server) { s.nameVenue(publicID) }
}

// nameVenue keeps the venue health names; an empty id names none.
func (s *Server) nameVenue(publicID string) {
	if publicID != "" {
		s.venue.Store(&publicID)
	}
}

// venueID is the venue health names, or "" before there is one.
func (s *Server) venueID() string {
	if v := s.venue.Load(); v != nil {
		return *v
	}
	return ""
}

// Check results. A check no subsystem answers is unknown. The tunnel stays
// unknown on a venue with no relay: there is nothing to fail. The disk is the
// one the database is on, failing short of the room it needs; the printer is
// failing while a printer did not take its last send this run, and unknown
// until one is sent to (ADR-702).
const (
	CheckOK      = "ok"
	CheckFailing = "failing"
	CheckUnknown = "unknown"
)

// BuildInfo is what the binary knows about itself, which /api/v1/version
// tells a paired device (ADR-703). Phase 01 Task 5 stamps
// Commit and BuildDate through ldflags; until then they are empty and omitted.
type BuildInfo struct {
	Version   string
	Commit    string
	BuildDate string
}

// healthChecks is a struct rather than a map so the shape is fixed: Phase 04
// generates TypeScript from these types, and a map generates Record<string,
// string>, which tells a caller nothing about what it can expect.
type healthChecks struct {
	DB string `json:"db"`
	// Disk is the disk the database is on (ADR-702): ok while it has the
	// room the database needs (a gigabyte, or twice the database where
	// that is more), failing with less or where it cannot be read, unknown
	// on a system it is not read on and on a server given no check.
	Disk string `json:"disk"`
	// Printer is the print queue's last word (ADR-702): ok while every
	// printer sent to since mez started took its last job (the bytes went,
	// to it or its spooler, without an error, which is what a job's done
	// means), failing while one did not, unknown until one is sent to. A
	// printer retired or given another address, or whose waiting jobs were
	// all let go, says nothing until it is sent to again.
	Printer string `json:"printer"`
	Tunnel  string `json:"tunnel"`
	// Backup is whether what the venue sells is being copied somewhere
	// else (ADR-660): ok while it is; failing while it is not, which is a
	// backup that cannot reach its destination and a venue with none set
	// alike, since the answer to "is this venue backed up" is the same;
	// unknown while it is starting, and on a server with no backup to have.
	Backup string `json:"backup"`
}

type healthResponse struct {
	// Status answers "is this process serving", which is the question a
	// watchdog asks. It is not a claim about the subsystems: those are in
	// checks, and an unknown check does not make the server unhealthy.
	Status string `json:"status"`

	// Venue is the venue's public id, for a tablet to know it has found its
	// own PC (ADR-416). Not told through the relay: nobody away needs it.
	Venue string `json:"venue,omitempty"`

	// StartedAt and UptimeSeconds are when this process started and how
	// long it has run, for a watchdog on the venue's network to see a
	// restart a status of ok hides; not told through the relay (ADR-703).
	StartedAt     *time.Time `json:"started_at,omitempty"`
	UptimeSeconds *int64     `json:"uptime_seconds,omitempty"`

	Checks healthChecks `json:"checks"`
}

// versionResponse is GET /api/v1/version: which build this is, and a newer
// release where the relay named one, for a paired device's screens (the
// till's foot, the back office's Settings and Needs attention). Health
// told it to anyone until ADR-703; which build a venue runs says which
// faults it has, and is no stranger's to read.
type versionResponse struct {
	Version   string `json:"version"`
	Commit    string `json:"commit,omitempty"`
	BuildDate string `json:"build_date,omitempty"`

	// Newer is a release of mez newer than this one, where the relay named
	// one (ADR-659); absent otherwise, and always on a venue with no relay,
	// since mez asks nobody by itself.
	Newer *newerRelease `json:"newer,omitempty"`
}

// newerRelease is a release of mez newer than the one answering: its
// version as a release names it, without its v ("0.2.0-beta.5"), and its
// page, https, where what changed is said and its installer is; absent
// where the relay gave none that may be shown.
type newerRelease struct {
	Version string `json:"version"`
	URL     string `json:"url,omitempty"`
}

// newer is the release the relay last named, where it is newer than this
// build (ADR-659). It reads the tunnel's standing, which it already holds,
// and nothing else: a relay that is off said nothing this run, and a line
// that is down leaves what it last said true.
func (s *Server) newer() *newerRelease {
	st := s.tunnelStatus()
	if st.State == TunnelOff || st.Cloud == nil || !release.Newer(s.build.Version, st.Cloud.NewestVersion) {
		return nil
	}
	v, _ := release.Parse(st.Cloud.NewestVersion)
	return &newerRelease{Version: v.String(), URL: safeLink(strings.TrimSpace(st.Cloud.NewestURL))}
}

// health reports liveness and the state of each subsystem, to anyone, and
// on the venue's own network which venue and since when (ADR-703): what a
// tablet and a watchdog need, and nothing a stranger could use. Which build
// this is goes to a paired device (version).
//
// It must not touch the database or the printer. A health endpoint that does
// real work is one more thing that can hang, and the thing asking is usually
// asking because something already has.
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	out := healthResponse{
		Status: "ok",
		Checks: healthChecks{
			DB:      check(s.dbCheck),
			Disk:    check(s.diskCheck),
			Printer: check(s.printerCheck),
			Tunnel:  s.tunnelCheck(),
			Backup:  check(s.backupCheck),
		},
	}
	if !relayed(r) {
		started := s.started.UTC()
		// Seconds, not a duration string: a dashboard graphs a number.
		uptime := int64(s.now().Sub(s.started).Seconds())
		out.Venue, out.StartedAt, out.UptimeSeconds = s.venueID(), &started, &uptime
	}
	writeJSON(w, s.log, http.StatusOK, out)
}

// version says which build this is to a paired device, and a newer
// release where the relay named one. Like health it reads only what the
// server holds in memory.
func (s *Server) version(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, s.log, http.StatusOK, versionResponse{
		Version: s.build.Version, Commit: s.build.Commit, BuildDate: s.build.BuildDate, Newer: s.newer(),
	})
}

// check reads one subsystem's status, treating an absent check and an answer
// outside the vocabulary the same way: unknown.
//
// The three Check constants are the whole published vocabulary, and a
// dashboard switches on them. Letting an unexpected word through would be a
// silent change to the API contract, so it is clamped here rather than trusted
// from whatever wired the check up.
func check(status func() string) string {
	if status == nil {
		return CheckUnknown
	}

	switch got := status(); got {
	case CheckOK, CheckFailing, CheckUnknown:
		return got
	default:
		return CheckUnknown
	}
}
