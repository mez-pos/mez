package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestHealthTellsAWatchdogAndNoMore (EO-21, ADR-703): on the venue's network
// health says it is up, since when and how long, and its checks; through the
// relay, that it is up and its checks. Neither says which build it is.
func TestHealthTellsAWatchdogAndNoMore(t *testing.T) {
	start := time.Date(2026, 9, 17, 9, 0, 0, 0, time.UTC)
	clock := &stoppedClock{at: start}

	s := newTestServer(t, testConfig(), WithClock(clock.now))
	clock.advance(90 * time.Second)

	resp := get(t, s, "/api/v1/health")

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusOK)
	}
	if got := resp.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("content-type = %q, want JSON", got)
	}

	var body healthResponse
	decode(t, resp, &body)
	equal(t, "status", body.Status, "ok")
	if body.StartedAt == nil || !body.StartedAt.Equal(start) {
		t.Errorf("started_at = %v, want %v", body.StartedAt, start)
	}
	if body.UptimeSeconds == nil || *body.UptimeSeconds != 90 {
		t.Errorf("uptime_seconds = %v, want 90", body.UptimeSeconds)
	}

	relayedReq := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	relayedReq.Header.Add(HeaderVia, ViaRelay)
	for _, tt := range []struct {
		name string
		resp *httptest.ResponseRecorder
		keys []string
	}{
		{"on the venue's network", get(t, s, "/api/v1/health"), []string{"status", "started_at", "uptime_seconds", "checks"}},
		{"through the relay", do(t, s, relayedReq), []string{"status", "checks"}},
	} {
		var raw map[string]json.RawMessage
		decode(t, tt.resp, &raw)
		if len(raw) != len(tt.keys) {
			t.Errorf("%s: keys %v, want %v", tt.name, keysOf(raw), tt.keys)
		}
		for _, key := range tt.keys {
			if _, ok := raw[key]; !ok {
				t.Errorf("%s: no %q in %v", tt.name, key, keysOf(raw))
			}
		}
	}
}

// TestHealthReportsTheDatabaseCheck covers the check Phase 02 made real. The
// server is given a function rather than a database so that this package keeps
// knowing nothing about storage, and so that a hung database cannot be
// something this endpoint waits on.
func TestHealthReportsTheDatabaseCheck(t *testing.T) {
	tests := []struct {
		name  string
		check func() string
		want  string
	}{
		{name: "healthy", check: func() string { return CheckOK }, want: CheckOK},
		{name: "failing", check: func() string { return CheckFailing }, want: CheckFailing},
		{name: "not wired up", check: nil, want: CheckUnknown},

		// A check that answers with something outside the vocabulary is a bug
		// in the caller. The endpoint publishes a fixed set of words, and
		// leaking an unknown one would break a dashboard that switches on it.
		{name: "nonsense", check: func() string { return "probably fine" }, want: CheckUnknown},
		{name: "empty", check: func() string { return "" }, want: CheckUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := []Option{}
			if tt.check != nil {
				opts = append(opts, WithDBCheck(tt.check))
			}

			resp := get(t, newTestServer(t, testConfig(), opts...), "/api/v1/health")

			var body healthResponse
			decode(t, resp, &body)

			equal(t, "checks.db", body.Checks.DB, tt.want)
		})
	}
}

// TestHealthChecksAreUnknownForNow pins the contract the dashboard is written
// against: a check nothing on this server answers (here none is wired) says
// it does not know rather than claim to be fine.
func TestHealthChecksAreUnknownForNow(t *testing.T) {
	resp := get(t, newTestServer(t, testConfig()), "/api/v1/health")

	var body healthResponse
	decode(t, resp, &body)

	for _, tt := range []struct {
		name string
		got  string
	}{
		{"db", body.Checks.DB},
		{"disk", body.Checks.Disk},
		{"printer", body.Checks.Printer},
		{"tunnel", body.Checks.Tunnel},
	} {
		if tt.got != CheckUnknown {
			t.Errorf("checks.%s = %q, want %q", tt.name, tt.got, CheckUnknown)
		}
	}
}

// TestHealthFieldsAreSnakeCase: 03-conventions.md fixes the wire format, and
// the frontend types are generated from these structs. Asserting the decoded Go
// struct would pass whatever the tags said, so this reads the raw keys.
func TestHealthFieldsAreSnakeCase(t *testing.T) {
	resp := get(t, newTestServer(t, testConfig()), "/api/v1/health")

	var raw map[string]json.RawMessage
	decode(t, resp, &raw)

	for _, key := range []string{"status", "started_at", "uptime_seconds", "checks"} {
		if _, ok := raw[key]; !ok {
			t.Errorf("response has no %q: keys are %v", key, keysOf(raw))
		}
	}
}

// TestHealthStartsWithStatusOK holds the first bytes of the answer: the
// tablet app knows the PC is mez again by a 200 that starts with them
// (android-app's Probe.MEZ_HEALTH, ADR-413), whatever follows.
func TestHealthStartsWithStatusOK(t *testing.T) {
	resp := get(t, newTestServer(t, testConfig()), "/api/v1/health")

	if body := resp.Body.String(); !strings.HasPrefix(body, `{"status":"ok"`) {
		t.Errorf("health answers %q, want it to start with {\"status\":\"ok\"", body)
	}
}

// TestHealthDoesNotTouchSubsystems is a design assertion in test form: health is
// asked precisely when something is already hanging, so it must answer from
// memory. The proof here is that it answers with no dependencies wired at all.
func TestHealthAnswersWithNothingWired(t *testing.T) {
	resp := get(t, newTestServer(t, testConfig()), "/api/v1/health")
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusOK)
	}
}

func decode(t *testing.T, resp *httptest.ResponseRecorder, into any) {
	t.Helper()
	if err := json.Unmarshal(resp.Body.Bytes(), into); err != nil {
		t.Fatalf("decoding %q: %v", resp.Body.String(), err)
	}
}

func keysOf(m map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// TestHealthSaysWhichVenue: a tablet that finds a mez at a new address asks
// it which venue it serves before carrying its pairing there (ADR-416). The
// venue's network is told; a request through the relay is not.
func TestHealthSaysWhichVenue(t *testing.T) {
	tests := []struct {
		name string
		opts []Option
		via  []string // X-Mez-Via, as the tunnel sets it
		want string
	}{
		{name: "on the venue's network", opts: []Option{WithVenue("ven_7K3M9Q")}, want: "ven_7K3M9Q"},
		{name: "through the relay", opts: []Option{WithVenue("ven_7K3M9Q")}, via: []string{ViaRelay}, want: ""},
		// relayed() counts any claim to have come that way, and so does health.
		{name: "saying anything of the relay", opts: []Option{WithVenue("ven_7K3M9Q")}, via: []string{"lan", "relay"}, want: ""},
		{name: "no venue yet", want: ""},
		{name: "an empty name names none", opts: []Option{WithVenue("ven_7K3M9Q"), WithVenue("")}, want: "ven_7K3M9Q"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
			for _, v := range tt.via {
				r.Header.Add(HeaderVia, v)
			}
			resp := do(t, newTestServer(t, testConfig(), tt.opts...), r)

			var body map[string]any
			decode(t, resp, &body)
			got, present := body["venue"]
			if tt.want == "" {
				if present {
					t.Errorf("venue = %v, want none", got)
				}
				return
			}
			if got != tt.want {
				t.Errorf("venue = %v, want %q", got, tt.want)
			}
		})
	}
}

// TestHealthSaysWhetherTheVenueIsBackedUp (ADR-660): the backup is one of
// health's checks, in its three words, and unknown on a server with none.
func TestHealthSaysWhetherTheVenueIsBackedUp(t *testing.T) {
	read := func(t *testing.T, opts ...Option) string {
		t.Helper()
		var body healthResponse
		decode(t, get(t, newTestServer(t, testConfig(), opts...), "/api/v1/health"), &body)
		equal(t, "status", body.Status, "ok")
		return body.Checks.Backup
	}
	if got := read(t); got != CheckUnknown {
		t.Errorf("with no backup to ask: %q, want unknown", got)
	}
	for _, word := range []string{CheckOK, CheckFailing, CheckUnknown} {
		if got := read(t, WithBackupCheck(func() string { return word })); got != word {
			t.Errorf("a backup that is %s read as %q", word, got)
		}
	}
	// A word outside health's vocabulary is not passed on.
	if got := read(t, WithBackupCheck(func() string { return "off" })); got != CheckUnknown {
		t.Errorf("a word that is not health's read as %q, want unknown", got)
	}
}

// TestHealthSaysTheDiskAndThePrinter (EO-11, ADR-702): the disk and the
// printer are health's checks in its three words, from what the server was
// given to read; unknown with nothing given, and a word not health's is not
// passed on.
func TestHealthSaysTheDiskAndThePrinter(t *testing.T) {
	read := func(t *testing.T, opts ...Option) healthChecks {
		t.Helper()
		var body healthResponse
		decode(t, get(t, newTestServer(t, testConfig(), opts...), "/api/v1/health"), &body)
		equal(t, "status", body.Status, "ok")
		return body.Checks
	}
	if got := read(t); got.Disk != CheckUnknown || got.Printer != CheckUnknown {
		t.Errorf("with nothing to read: disk %q, printer %q, want unknown", got.Disk, got.Printer)
	}
	for _, word := range []string{CheckOK, CheckFailing, CheckUnknown} {
		said := func() string { return word }
		if got := read(t, WithDiskCheck(said)); got.Disk != word || got.Printer != CheckUnknown {
			t.Errorf("a disk that is %s: disk %q, printer %q", word, got.Disk, got.Printer)
		}
		if got := read(t, WithPrinterCheck(said)); got.Printer != word || got.Disk != CheckUnknown {
			t.Errorf("a printer that is %s: printer %q, disk %q", word, got.Printer, got.Disk)
		}
	}
	notHealths := func() string { return "low" }
	if got := read(t, WithDiskCheck(notHealths), WithPrinterCheck(notHealths)); got.Disk != CheckUnknown || got.Printer != CheckUnknown {
		t.Errorf("a word that is not health's: disk %q, printer %q, want unknown", got.Disk, got.Printer)
	}
}
