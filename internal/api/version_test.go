package api

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"testing"
)

// versionOf asks GET /api/v1/version of a server of the given build, with
// the till's paired terminal or with nothing.
func (w *till) versionOf(t *testing.T, build BuildInfo, header map[string]string, opts ...Option) (int, map[string]json.RawMessage, versionResponse) {
	t.Helper()
	all := append([]Option{WithDevices(w.devices), WithStaff(w.staff)}, opts...)
	srv := New(testConfig(), slog.New(slog.NewTextHandler(io.Discard, nil)), build, all...)
	rec := send(srv.Handler(), http.MethodGet, "/api/v1/version", "", header)
	var raw map[string]json.RawMessage
	var body versionResponse
	if rec.Code == http.StatusOK {
		decode(t, rec, &raw)
		decode(t, rec, &body)
	}
	return rec.Code, raw, body
}

// TestTheVersionIsAPairedDevicesToRead (EO-21, ADR-703): which build this
// is, told to a device the venue paired and to nobody else; commit and
// build date left out until a build stamps them.
func TestTheVersionIsAPairedDevicesToRead(t *testing.T) {
	w := newTill(t)
	stamped := BuildInfo{Version: "1.2.3", Commit: "abc123", BuildDate: "2026-09-17T21:53:14+05:30"}
	status, _, body := w.versionOf(t, stamped, w.asDevice())
	if status != http.StatusOK || body.Version != "1.2.3" || body.Commit != "abc123" || body.BuildDate != stamped.BuildDate || body.Newer != nil {
		t.Fatalf("a paired device: %d %+v", status, body)
	}
	if status, _, _ := w.versionOf(t, stamped, nil); status != http.StatusUnauthorized {
		t.Errorf("no device: %d, want 401", status)
	}
	if status, _, _ := w.versionOf(t, stamped, bearerOf("nfd_"+"notapairing")); status != http.StatusUnauthorized {
		t.Errorf("a device token never made: %d, want 401", status)
	}
	_, raw, _ := w.versionOf(t, BuildInfo{Version: "dev"}, w.asDevice())
	for _, key := range []string{"commit", "build_date"} {
		if _, ok := raw[key]; ok {
			t.Errorf("an unstamped build says %q, want it left out", key)
		}
	}
	rec := send(w.handler, http.MethodPost, "/api/v1/version", "", w.asDevice())
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST: %d, want 405", rec.Code)
	}
}

// TestTheVersionSaysANewerMezIsOut (ADR-659, moved from health by ADR-703):
// where the relay named a release newer than this build, the version says
// it, its page only if https. Nothing where it is not newer, where it
// cannot be read, where no relay said anything, and with no relay at all:
// mez asks nobody by itself.
func TestTheVersionSaysANewerMezIsOut(t *testing.T) {
	w := newTill(t)
	page := "https://github.com/mez-pos/mez/releases/tag/v1.3.0"
	newer := func(t *testing.T, version string, opts ...Option) *newerRelease {
		t.Helper()
		status, _, body := w.versionOf(t, BuildInfo{Version: version}, w.asDevice(), opts...)
		if status != http.StatusOK {
			t.Fatalf("status %d", status)
		}
		equal(t, "version", body.Version, version)
		return body.Newer
	}
	told := func(state TunnelState, c *TunnelCloud) Option {
		return WithTunnel(func() TunnelStatus { return TunnelStatus{State: state, Cloud: c} })
	}

	got := newer(t, "1.2.3", told(TunnelConnected, &TunnelCloud{NewestVersion: "v1.3.0", NewestURL: page}))
	if got == nil || got.Version != "1.3.0" || got.URL != page {
		t.Errorf("a newer release: %+v", got)
	}
	// Told while connected, and still so with the line down: it is still out.
	if got := newer(t, "1.2.3", told(TunnelWaiting, &TunnelCloud{NewestVersion: "1.2.4"})); got == nil || got.Version != "1.2.4" || got.URL != "" {
		t.Errorf("with the line down: %+v", got)
	}

	tests := []struct {
		name string
		opt  Option
	}{
		{"no relay", nil},
		{"a relay off", told(TunnelOff, &TunnelCloud{NewestVersion: "v1.3.0"})},
		{"a relay that said nothing", told(TunnelConnected, nil)},
		{"a relay that named no release", told(TunnelConnected, &TunnelCloud{})},
		{"the release this is", told(TunnelConnected, &TunnelCloud{NewestVersion: "v1.2.3"})},
		{"an older one", told(TunnelConnected, &TunnelCloud{NewestVersion: "v1.2.2"})},
		{"a beta of this one", told(TunnelConnected, &TunnelCloud{NewestVersion: "v1.2.3-beta.9"})},
		{"words, not a version", told(TunnelConnected, &TunnelCloud{NewestVersion: "<b>new</b>"})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var opts []Option
			if tt.opt != nil {
				opts = append(opts, tt.opt)
			}
			if got := newer(t, "1.2.3", opts...); got != nil {
				t.Errorf("said %+v", got)
			}
		})
	}

	for _, bad := range []string{"javascript:alert(1)", "http://github.com/mez-pos/mez/releases", "https://user@github.com/", "/releases"} {
		if got := newer(t, "1.2.3", told(TunnelConnected, &TunnelCloud{NewestVersion: "v1.3.0", NewestURL: bad})); got == nil || got.URL != "" {
			t.Errorf("%q shown as %+v", bad, got)
		}
	}

	// A build between releases is told of the next one, and not of its own tag.
	if got := newer(t, "v1.2.3-151-gf584a5fe-dirty", told(TunnelConnected, &TunnelCloud{NewestVersion: "v1.2.3"})); got != nil {
		t.Errorf("a build after its tag told of the tag: %+v", got)
	}
	if got := newer(t, "dev", told(TunnelConnected, &TunnelCloud{NewestVersion: "v1.3.0"})); got != nil {
		t.Errorf("a build of no version told: %+v", got)
	}
}
