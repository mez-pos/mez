package devclock

import (
	"bytes"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// pc is a PC's clock a test moves by hand.
type pc struct{ t time.Time }

func (p *pc) now() time.Time       { return p.t }
func (p *pc) wait(d time.Duration) { p.t = p.t.Add(d) }
func write(t *testing.T, path, s string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(s), 0o600); err != nil {
		t.Fatal(err)
	}
}

var start = time.Date(2026, 11, 16, 3, 0, 0, 0, time.UTC)

func TestOpenRefusesWhatIsNotAnOffset(t *testing.T) {
	tests := []struct {
		name    string
		content *string // nil: no file at all
		want    string
	}{
		{name: "no file", content: nil, want: "reading"},
		{name: "empty", content: ptr("  \n"), want: "is empty"},
		{name: "a date, not seconds", content: ptr("2026-11-17 08:00"), want: "not a whole number of seconds"},
		{name: "a fraction", content: ptr("1.5"), want: "not a whole number of seconds"},
		{name: "beyond a century", content: ptr("4000000000"), want: "more than a hundred years"},
		{name: "beyond a century, behind", content: ptr("-4000000000"), want: "more than a hundred years"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "clock.txt")
			if tt.content != nil {
				write(t, path, *tt.content)
			}
			_, err := Open(Options{Path: path})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Open: got %v, want an error saying %q", err, tt.want)
			}
		})
	}
	if _, err := Open(Options{Path: " "}); err == nil || !strings.Contains(err.Error(), EnvVar) {
		t.Fatalf("Open with no path: got %v, want it to name %s", err, EnvVar)
	}
}

func ptr(s string) *string { return &s }

// TestClockMovesAndNeverGoesBack walks one clock through a script's day:
// each step writes the file (or not), lets the PC's clock run, and reads.
func TestClockMovesAndNeverGoesBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "clock.txt")
	write(t, path, "-3600")
	p := &pc{t: start}
	var logged bytes.Buffer
	c, err := Open(Options{Path: path, Real: p.now, Log: slog.New(slog.NewTextHandler(&logged, nil))})
	if err != nil {
		t.Fatal(err)
	}

	steps := []struct {
		name  string
		file  *string // nil leaves the file as it is
		wait  time.Duration
		want  time.Time
		warns int // warnings in the log so far
	}{
		{name: "behind the PC at the start", wait: 0, want: start.Add(-time.Hour)},
		{name: "a new value is not seen before the reread", file: ptr("86400"), wait: 50 * time.Millisecond, want: start.Add(50*time.Millisecond - time.Hour)},
		{name: "and is after it", wait: 50 * time.Millisecond, want: start.Add(100*time.Millisecond + 24*time.Hour)},
		{name: "the PC's clock runs on under it", wait: time.Minute, want: start.Add(time.Minute + 100*time.Millisecond + 24*time.Hour)},
		{name: "a smaller offset is refused", file: ptr("3600"), wait: time.Second, want: start.Add(time.Minute + 1100*time.Millisecond + 24*time.Hour), warns: 1},
		{name: "and said once", wait: time.Second, want: start.Add(time.Minute + 2100*time.Millisecond + 24*time.Hour), warns: 1},
		{name: "a file halfway written keeps the clock", file: ptr(""), wait: time.Second, want: start.Add(time.Minute + 3100*time.Millisecond + 24*time.Hour), warns: 2},
		{name: "the same offset again is taken", file: ptr("86400\n"), wait: time.Second, want: start.Add(time.Minute + 4100*time.Millisecond + 24*time.Hour), warns: 2},
		{name: "forward again", file: ptr("172800"), wait: time.Second, want: start.Add(time.Minute + 5100*time.Millisecond + 48*time.Hour), warns: 2},
	}
	for _, s := range steps {
		if s.file != nil {
			write(t, path, *s.file)
		}
		p.wait(s.wait)
		if got := c.Now(); !got.Equal(s.want) {
			t.Fatalf("%s: Now() = %v, want %v", s.name, got, s.want)
		}
		if got := strings.Count(logged.String(), "level=WARN"); got != s.warns {
			t.Fatalf("%s: %d warnings, want %d:\n%s", s.name, got, s.warns, logged.String())
		}
	}
	if got, want := c.Offset(), 48*time.Hour; got != want {
		t.Fatalf("Offset() = %v, want %v", got, want)
	}
	if c.Path() != path {
		t.Fatalf("Path() = %q, want %q", c.Path(), path)
	}
}

// A PC whose own clock is set back (by the owner, or a time server) must not
// leave the file unread until it catches up.
func TestClockRereadsWhenThePCGoesBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "clock.txt")
	write(t, path, "0")
	p := &pc{t: start}
	c, err := Open(Options{Path: path, Real: p.now})
	if err != nil {
		t.Fatal(err)
	}
	write(t, path, "600")
	p.t = start.Add(-time.Hour)
	if got, want := c.Now(), start.Add(-time.Hour+10*time.Minute); !got.Equal(want) {
		t.Fatalf("Now() = %v, want %v", got, want)
	}
}

func TestServeOn(t *testing.T) {
	tests := []struct {
		addr string
		ok   bool
	}{
		{addr: "127.0.0.1:7801", ok: true},
		{addr: "127.9.9.9:7801", ok: true},
		{addr: "localhost:7801", ok: false},
		{addr: "LocalHost:7801", ok: false},
		{addr: "[::1]:7801", ok: true},
		{addr: ":7801", ok: false},
		{addr: "0.0.0.0:7801", ok: false},
		{addr: "[::]:7801", ok: false},
		{addr: "192.168.29.211:7801", ok: false},
		{addr: "mez.local:7801", ok: false},
		{addr: "127.0.0.1", ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.addr, func(t *testing.T) {
			err := ServeOn(tt.addr)
			if tt.ok && err != nil {
				t.Fatalf("ServeOn(%q) = %v, want nil", tt.addr, err)
			}
			if !tt.ok && err == nil {
				t.Fatalf("ServeOn(%q) = nil, want a refusal", tt.addr)
			}
		})
	}
	if err := ServeOn("0.0.0.0:7801"); !errors.Is(err, ErrNotLoopback) || !strings.Contains(err.Error(), EnvVar) {
		t.Fatalf("a wildcard's refusal: %v, want ErrNotLoopback naming %s", err, EnvVar)
	}
}
