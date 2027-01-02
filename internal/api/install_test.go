package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/install"
)

const (
	installPath = "/api/v1/install"
	askPath     = "/api/v1/install/ask"
	askToPair   = `{"for":"pair"}`
)

func installOf(t *testing.T, rec *httptest.ResponseRecorder) installResponse {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: status %d, body %s", installPath, rec.Code, rec.Body)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	var out installResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("install: %v", err)
	}
	return out
}

// TestInstallTellsThisComputerWhatItIs: from a new install to a venue
// something has paired with, what the icon is told at each.
func TestInstallTellsThisComputerWhatItIs(t *testing.T) {
	h, _, _, token, _ := lockedServer(t)
	icon := atTheTill()
	is := func(when string, want installResponse) {
		t.Helper()
		if got := installOf(t, from(h, icon, http.MethodGet, installPath, "")); got != want {
			t.Errorf("%s: %+v, want %+v", when, got, want)
		}
	}
	is("a new install", installResponse{Kind: install.Unset, Needed: true})
	made := createdBy(t, h, icon.with(HeaderSetupToken, token), setupBody)
	is("made, nothing paired", installResponse{Kind: install.Venue, Unpaired: true})
	pairOK(t, h, made.PairingCode)
	is("paired", installResponse{Kind: install.Venue})
}

// TestInstallIsThisComputersAlone: anyone else is answered as though there
// were no such endpoint, whatever they ask of it, and changes nothing.
func TestInstallIsThisComputersAlone(t *testing.T) {
	h, _, _, token, _ := lockedServer(t)
	createdBy(t, h, atTheTill().with(HeaderSetupToken, token), setupBody)

	strangers := []struct {
		name string
		who  caller
	}{
		{"a tablet", caller{remote: "192.168.1.23:40112", host: "192.168.1.10:7777"}},
		{"a tablet asking for localhost", caller{remote: "192.168.1.23:40112", host: "localhost:7777"}},
		{"this computer by its address", caller{remote: "192.168.1.10:51000", host: "192.168.1.10:7777"}},
		{"a site whose name points at 127.0.0.1", caller{remote: "127.0.0.1:51000", host: "evil.example:7777"}},
		{"another site's page", atTheTill().with("Origin", "https://evil.example")},
		{"another site's page, as the browser marks it", atTheTill().with("Sec-Fetch-Site", "cross-site")},
		{"another port's page", atTheTill().with("Origin", "http://localhost:8080")},
		{"through a proxy on this computer", atTheTill().with("X-Forwarded-For", "203.0.113.9")},
	}
	asks := []struct{ method, path, body string }{
		{http.MethodGet, installPath, ""},
		{http.MethodPut, installPath, ""},
		{http.MethodPost, askPath, askToPair},
		{http.MethodDelete, askPath, ""},
		{http.MethodGet, askPath, ""},
	}
	nowhere := from(h, atTheTill(), http.MethodGet, "/api/v1/nothing-here", "").Body.String()
	for _, tt := range strangers {
		t.Run(tt.name, func(t *testing.T) {
			for _, a := range asks {
				rec := from(h, tt.who, a.method, a.path, a.body)
				if rec.Code != http.StatusNotFound || rec.Body.String() != nowhere {
					t.Errorf("%s %s: status %d, body %s, want 404 as for no such endpoint", a.method, a.path, rec.Code, rec.Body)
				}
			}
			if got := installOf(t, from(h, atTheTill(), http.MethodGet, installPath, "")); got.Asked != "" {
				t.Errorf("a stranger's asking was kept: %+v", got)
			}
		})
	}

	// Nor can a stranger take back what this computer asked for.
	if rec := from(h, atTheTill(), http.MethodPost, askPath, askToPair); rec.Code != http.StatusNoContent {
		t.Fatalf("ask: status %d, body %s", rec.Code, rec.Body)
	}
	for _, tt := range strangers {
		from(h, tt.who, http.MethodDelete, askPath, "")
	}
	if got := installOf(t, from(h, atTheTill(), http.MethodGet, installPath, "")); got.Asked != install.AskPair {
		t.Errorf("a stranger cleared what was asked for: %+v", got)
	}
}

// TestInstallIsNotReachedFromAway: a relay on this computer arrives from
// loopback, and the gate refuses it before the route is asked.
func TestInstallIsNotReachedFromAway(t *testing.T) {
	h, _, _, token, _ := lockedServer(t)
	createdBy(t, h, atTheTill().with(HeaderSetupToken, token), setupBody)
	away := atTheTill().with(HeaderVia, ViaRelay)
	for _, a := range []struct{ method, path, body string }{
		{http.MethodGet, installPath, ""}, {http.MethodPost, askPath, askToPair}, {http.MethodDelete, askPath, ""},
	} {
		rec := from(h, away, a.method, a.path, a.body)
		if rec.Code != http.StatusForbidden || errorOf(t, rec).Code != CodeRemoteNotAllowed {
			t.Errorf("%s %s: status %d, body %s, want 403 %s", a.method, a.path, rec.Code, rec.Body, CodeRemoteNotAllowed)
		}
	}
	if got := installOf(t, from(h, atTheTill(), http.MethodGet, installPath, "")); got.Asked != "" {
		t.Errorf("asked for from away: %+v", got)
	}
}

// TestAskingToPairThisComputer: asked, read back, kept for ten minutes, and
// gone when it is taken back.
func TestAskingToPairThisComputer(t *testing.T) {
	now := time.Date(2027, 1, 2, 9, 0, 0, 0, time.UTC)
	h, _, _, token, _ := lockedServer(t, WithClock(func() time.Time { return now }))
	page := atTheTill().with("Origin", "http://localhost:7777").with("Sec-Fetch-Site", "same-origin")
	icon := atTheTill()
	createdBy(t, h, icon.with(HeaderSetupToken, token), setupBody)

	ask := func() {
		t.Helper()
		if rec := from(h, page, http.MethodPost, askPath, askToPair); rec.Code != http.StatusNoContent {
			t.Fatalf("ask: status %d, body %s", rec.Code, rec.Body)
		}
	}
	asked := func(when string, want install.Ask) {
		t.Helper()
		if got := installOf(t, from(h, icon, http.MethodGet, installPath, "")).Asked; got != want {
			t.Errorf("%s: asked %q, want %q", when, got, want)
		}
	}

	asked("before", "")
	// A charset after the type is JSON all the same.
	if rec := from(h, page.with("Content-Type", "application/json; charset=utf-8"), http.MethodPost, askPath, askToPair); rec.Code != http.StatusNoContent {
		t.Fatalf("ask with a charset: status %d, body %s", rec.Code, rec.Body)
	}
	asked("after", install.AskPair)
	now = now.Add(install.AskedFor - time.Second)
	asked("a second before ten minutes", install.AskPair)
	now = now.Add(time.Second)
	asked("at ten minutes", "")

	ask()
	now = now.Add(9 * time.Minute)
	ask()
	now = now.Add(9 * time.Minute)
	asked("nine minutes after a second asking", install.AskPair)

	// Taken back, and taking back nothing is not an error: the icon clears
	// what it has done whether or not ten minutes did it first.
	for range 2 {
		if rec := from(h, icon, http.MethodDelete, askPath, ""); rec.Code != http.StatusNoContent {
			t.Fatalf("clear: status %d, body %s", rec.Code, rec.Body)
		}
		asked("cleared", "")
	}
}

func TestAskRefusals(t *testing.T) {
	tests := []struct {
		name   string
		who    caller
		body   string
		venue  bool
		status int
		code   ErrorCode
		field  string
	}{
		{"no venue to pair with", atTheTill(), askToPair, false, http.StatusConflict, CodeNotSetUp, ""},
		{"a form's text/plain", atTheTill().with("Content-Type", "text/plain"), askToPair, true, http.StatusUnsupportedMediaType, CodeInvalidRequest, ""},
		{"no body", atTheTill().with("Content-Type", "application/json"), "", true, http.StatusBadRequest, CodeInvalidRequest, ""},
		{"a field it does not take", atTheTill(), `{"for":"pair","code":"x"}`, true, http.StatusBadRequest, CodeInvalidRequest, ""},
		{"nothing asked for", atTheTill(), `{}`, true, http.StatusUnprocessableEntity, CodeInvalidRequest, "for"},
		{"something nobody may ask for", atTheTill(), `{"for":"unpair"}`, true, http.StatusUnprocessableEntity, CodeInvalidRequest, "for"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, _, _, token, _ := lockedServer(t)
			if tt.venue {
				createdBy(t, h, atTheTill().with(HeaderSetupToken, token), setupBody)
			}
			rec := from(h, tt.who, http.MethodPost, askPath, tt.body)
			if rec.Code != tt.status {
				t.Fatalf("status %d, body %s, want %d", rec.Code, rec.Body, tt.status)
			}
			if got := errorOf(t, rec); got.Code != tt.code || got.Field != tt.field || got.Message == "" {
				t.Errorf("error = %+v, want %s on %q", got, tt.code, tt.field)
			}
			if got := installOf(t, from(h, atTheTill(), http.MethodGet, installPath, "")); got.Asked != "" {
				t.Errorf("a refused asking was kept: %+v", got)
			}
		})
	}
}

func TestInstallRoutes(t *testing.T) {
	t.Run("another method, at this computer", func(t *testing.T) {
		h, _, _, _, _ := lockedServer(t)
		for _, a := range []struct{ method, path string }{{http.MethodPut, installPath}, {http.MethodGet, askPath}} {
			rec := from(h, atTheTill(), a.method, a.path, "")
			if rec.Code != http.StatusMethodNotAllowed || errorOf(t, rec).Code != CodeMethodNotAllowed {
				t.Errorf("%s %s: status %d, body %s", a.method, a.path, rec.Code, rec.Body)
			}
		}
	})
	t.Run("a server built without first run has no such endpoint", func(t *testing.T) {
		h := newTestServer(t, testConfig()).Handler()
		if rec := from(h, atTheTill(), http.MethodGet, installPath, ""); rec.Code != http.StatusNotFound {
			t.Errorf("status %d, want 404", rec.Code)
		}
	})
	t.Run("in a container no browser is at this computer", func(t *testing.T) {
		cfg := testConfig()
		cfg.Container = true
		h, _, _, token, _ := lockedServerWith(t, cfg, nil)
		rec := from(h, throughDocker().with(HeaderSetupToken, token), http.MethodGet, installPath, "")
		if rec.Code != http.StatusNotFound {
			t.Errorf("status %d, body %s, want 404", rec.Code, rec.Body)
		}
	})
}

// TestInstallFailures: what went wrong inside is for the log, not the caller.
func TestInstallFailures(t *testing.T) {
	disk := errors.New("disk I/O error at C:\\ProgramData\\mez")
	tests := []struct {
		name         string
		first        brokenFirstRun
		method, path string
		body         string
	}{
		{"whether there is a venue cannot be read", brokenFirstRun{needed: disk}, http.MethodGet, installPath, ""},
		{"whether a device has paired cannot be read", brokenFirstRun{made: true, unpaired: disk}, http.MethodGet, installPath, ""},
		{"whether there is a venue cannot be read for an asking", brokenFirstRun{needed: disk}, http.MethodPost, askPath, askToPair},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestServer(t, testConfig(), WithFirstRun(tt.first)).Handler()
			rec := from(h, atTheTill(), tt.method, tt.path, tt.body)
			if rec.Code != http.StatusInternalServerError || errorOf(t, rec).Code != CodeInternal {
				t.Errorf("status %d, body %s, want 500 %s", rec.Code, rec.Body, CodeInternal)
			}
			if strings.Contains(rec.Body.String(), "ProgramData") {
				t.Errorf("the response says where the data is: %s", rec.Body)
			}
		})
	}
}
