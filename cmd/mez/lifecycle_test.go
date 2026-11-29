package main

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/api"
	"github.com/mez-pos/mez/internal/backup"
	"github.com/mez-pos/mez/internal/config"
	"github.com/mez-pos/mez/internal/device/printq"
	"github.com/mez-pos/mez/internal/relay"
	"github.com/mez-pos/mez/internal/tunnel"
	"github.com/mez-pos/mez/web"
)

// TestShutdownRunsInReverse is the whole contract. The logger is opened first
// and has to close last, and a database handle opened after it must be gone
// before it.
func TestShutdownRunsInReverse(t *testing.T) {
	var order []string

	var s stack
	for _, name := range []string{"logging", "database", "print queue"} {
		s.push(name, func(context.Context) error {
			order = append(order, name)
			return nil
		})
	}

	if err := s.shutdown(context.Background(), quietLogger()); err != nil {
		t.Fatalf("shutdown: %v", err)
	}

	want := []string{"print queue", "database", "logging"}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Errorf("closed %v, want %v", order, want)
	}
}

// TestShutdownContinuesPastFailure covers the case that actually costs
// something: one subsystem refusing to close must not strand the ones below it,
// because the next thing that happens on that machine is the operator starting
// the binary again and finding the port or the database still held.
func TestShutdownContinuesPastFailure(t *testing.T) {
	broken := errors.New("printer is wedged")
	closed := map[string]bool{}

	var s stack
	s.push("logging", func(context.Context) error {
		closed["logging"] = true
		return nil
	})
	s.push("print queue", func(context.Context) error { return broken })

	err := s.shutdown(context.Background(), quietLogger())

	if !errors.Is(err, broken) {
		t.Errorf("error = %v, want it to wrap %v", err, broken)
	}
	if !strings.Contains(err.Error(), "closing print queue") {
		t.Errorf("error = %q, want it to name the subsystem", err)
	}
	if !closed["logging"] {
		t.Error("logging was not closed: one failure stranded the subsystem below it")
	}
}

// TestShutdownJoinsEveryFailure keeps a second broken subsystem from hiding
// behind the first in the log a support call will be reading.
func TestShutdownJoinsEveryFailure(t *testing.T) {
	first, second := errors.New("db busy"), errors.New("printer wedged")

	var s stack
	s.push("database", func(context.Context) error { return first })
	s.push("print queue", func(context.Context) error { return second })

	err := s.shutdown(context.Background(), quietLogger())

	if !errors.Is(err, first) || !errors.Is(err, second) {
		t.Errorf("error = %v, want it to wrap both %v and %v", err, first, second)
	}
}

// TestShutdownOfNothingSucceeds: a startup that fails before anything starts
// still unwinds through here.
func TestShutdownOfNothingSucceeds(t *testing.T) {
	var s stack
	if err := s.shutdown(context.Background(), quietLogger()); err != nil {
		t.Errorf("shutdown: %v", err)
	}
}

// TestShutdownPassesItsDeadline proves the deadline reaches the subsystems,
// which is what lets a close that talks to hardware give up rather than hang
// the restart.
func TestShutdownPassesItsDeadline(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var seen error
	var s stack
	s.push("print queue", func(ctx context.Context) error {
		seen = ctx.Err()
		return nil
	})

	if err := s.shutdown(ctx, quietLogger()); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	if !errors.Is(seen, context.Canceled) {
		t.Errorf("subsystem saw ctx.Err() = %v, want context.Canceled", seen)
	}
}

func quietLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// TestTunnelStatus: the tunnel client's states in the API's words. A venue
// with no relay has no client and is off, which is not a fault.
func TestTunnelStatus(t *testing.T) {
	if got := tunnelStatus(nil); got.State != api.TunnelOff || !got.Since.IsZero() {
		t.Errorf("no relay configured: %+v, want off", got)
	}

	idle, err := tunnel.New(tunnel.Options{
		RelayURL: "wss://relay.example",
		Key:      "mzr_cafe.0123456789ab.sig",
		Handler:  http.NotFoundHandler(),
		Mount:    web.MountGuest,
		Log:      slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := tunnelStatus(idle); got.State != api.TunnelStopped || got.Since.IsZero() || got.BackOffice {
		t.Errorf("a client not started: %+v, want stopped, with when", got)
	}

	// The setting is carried through, whatever the line is doing (ADR-306).
	open, err := tunnel.New(tunnel.Options{
		RelayURL:   "wss://relay.example",
		Key:        "mzr_cafe.0123456789ab.remote.sig",
		Handler:    http.NotFoundHandler(),
		Mount:      web.MountGuest,
		BackOffice: true,
		Log:        slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := tunnelStatus(open); !got.BackOffice {
		t.Errorf("remote_backoffice on: %+v, want BackOffice", got)
	}

	tests := []struct {
		in   tunnel.State
		want api.TunnelState
	}{
		{tunnel.StateConnecting, api.TunnelConnecting},
		{tunnel.StateConnected, api.TunnelConnected},
		{tunnel.StateWaiting, api.TunnelWaiting},
		{tunnel.StateRefused, api.TunnelRefused},
		{tunnel.StateNotEntitled, api.TunnelNotEntitled},
		{tunnel.StateReplaced, api.TunnelReplaced},
		{tunnel.StateStopped, api.TunnelStopped},
		{tunnel.State("a state added later and not mapped"), api.TunnelStopped},
	}
	for _, tt := range tests {
		if got := translateTunnelState(tt.in); got != tt.want {
			t.Errorf("translateTunnelState(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

// TestRemoteNeedsRelay: asking for the back office from outside with no
// relay to carry it stops the start, since the setting would do nothing and
// the owner would believe it did (ADR-019, ADR-306).
func TestRemoteNeedsRelay(t *testing.T) {
	tests := []struct {
		name    string
		cfg     config.Config
		wantErr bool
	}{
		{"neither", config.Config{}, false},
		{"a relay and no remote", config.Config{RelayURL: "wss://relay.example"}, false},
		{"both", config.Config{RelayURL: "wss://relay.example", RemoteBackoffice: true}, false},
		{"remote and no relay", config.Config{RemoteBackoffice: true}, true},
	}
	for _, tt := range tests {
		err := remoteNeedsRelay(tt.cfg)
		if (err != nil) != tt.wantErr {
			t.Errorf("%s: remoteNeedsRelay = %v", tt.name, err)
		}
		if err != nil && (!strings.Contains(err.Error(), "remote_backoffice") || !strings.Contains(err.Error(), "relay_url")) {
			t.Errorf("%s: the error does not name both settings: %v", tt.name, err)
		}
	}
}

// TestTheRelayMarkIsOneName: the tunnel writes the mark and the API reads
// it, and neither package may import the other, so each has the name. If
// they ever differed, every relayed request would be taken for one from the
// venue's own network and held to no rule at all (ADR-307, ADR-308).
func TestTheRelayMarkIsOneName(t *testing.T) {
	if api.HeaderVia != tunnel.HeaderVia || api.ViaRelay != tunnel.ViaRelay {
		t.Fatalf("the API reads %q: %q, the tunnel writes %q: %q",
			api.HeaderVia, api.ViaRelay, tunnel.HeaderVia, tunnel.ViaRelay)
	}
}

// carriedTo is the relay's entitlements for one test: every venue is carried
// until then.
type carriedTo struct{ paid, until time.Time }

// The newest release the relay names, as mez Cloud would (ADR-659).
const (
	newestTag  = "v0.2.0-beta.5"
	newestPage = "https://github.com/mez-pos/mez/releases/tag/v0.2.0-beta.5"
)

func (c carriedTo) Entitled(context.Context, string) (relay.Entitlement, error) {
	return relay.Entitlement{Until: c.until, PaidUntil: c.paid, Remote: true, State: "active", NewestVersion: newestTag, NewestURL: newestPage}, nil
}

// TestTunnelStatusSaysWhatTheRelayTold: from a real relay, through the real
// client, to what the API is handed: where the venue stands (ADR-316), and
// the newest release it named (ADR-659).
func TestTunnelStatusSaysWhatTheRelayTold(t *testing.T) {
	const secret = "0123456789abcdef0123456789abcdef"
	paid := time.Date(2030, 11, 12, 0, 0, 0, 0, time.UTC)
	keys, err := relay.NewKeys(secret, nil)
	if err != nil {
		t.Fatal(err)
	}
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv, err := relay.New(relay.Options{Keys: keys, Log: quiet, Entitlements: carriedTo{paid: paid, until: paid.AddDate(0, 0, 7)}})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() { srv.Close(); ts.Close() })
	key, err := keys.Issue(rand.Reader, "cafe", false)
	if err != nil {
		t.Fatal(err)
	}

	client, err := tunnel.New(tunnel.Options{RelayURL: ts.URL, Key: key, Handler: http.NotFoundHandler(), Mount: web.MountGuest, Log: quiet})
	if err != nil {
		t.Fatal(err)
	}
	client.Start()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = client.Close(ctx)
	})

	deadline := time.Now().Add(10 * time.Second)
	for tunnelStatus(client).Cloud == nil {
		if time.Now().After(deadline) {
			t.Fatalf("the relay's word never reached the status: %+v", tunnelStatus(client))
		}
		time.Sleep(5 * time.Millisecond)
	}
	got := tunnelStatus(client)
	c := got.Cloud
	if got.State != api.TunnelConnected || c.State != "active" || !c.PaidUntil.Equal(paid) || !c.Until.Equal(paid.AddDate(0, 0, 7)) || c.BackOffice {
		t.Errorf("status %+v, cloud %+v; want active, paid to %v, and no back office on a guests-only key", got, c, paid)
	}
	if c.NewestVersion != newestTag || c.NewestURL != newestPage {
		t.Errorf("the newest release reached the API as %q at %q, want %q at %q", c.NewestVersion, c.NewestURL, newestTag, newestPage)
	}
}

// TestTheBackupInHealthsWords (ADR-660): every state the backup has reads
// as one of health's three words, and a venue with no backup set is not
// passed off as well or as unknown.
func TestTheBackupInHealthsWords(t *testing.T) {
	want := map[backup.State]string{
		backup.StateOK:       api.CheckOK,
		backup.StateOff:      api.CheckFailing,
		backup.StateFailing:  api.CheckFailing,
		backup.StateStarting: api.CheckUnknown,
	}
	for _, state := range backup.States() {
		word, ok := want[state]
		if !ok {
			t.Errorf("the backup's state %q has no word in health: say what it is there", state)
			continue
		}
		if got := translateBackupState(state); got != word {
			t.Errorf("translateBackupState(%q) = %q, want %q", state, got, word)
		}
	}
	if got := translateBackupState("a state from a later mez"); got != api.CheckUnknown {
		t.Errorf("a state this build does not know read as %q, want unknown", got)
	}
}

// TestThePrintersInHealthsWords (ADR-702): each word the print queue has of
// its printers is health's own, and a word this build does not know is not
// passed off as well.
func TestThePrintersInHealthsWords(t *testing.T) {
	want := map[printq.Standing]string{
		printq.StandingOK:      api.CheckOK,
		printq.StandingFailing: api.CheckFailing,
		printq.StandingUnknown: api.CheckUnknown,
	}
	for standing, word := range want {
		if got := translatePrinterStanding(standing); got != word {
			t.Errorf("translatePrinterStanding(%q) = %q, want %q", standing, got, word)
		}
	}
	if got := translatePrinterStanding("a word from a later mez"); got != api.CheckUnknown {
		t.Errorf("a word this build does not know read as %q, want unknown", got)
	}
}
