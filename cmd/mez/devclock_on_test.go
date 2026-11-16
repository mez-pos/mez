//go:build devclock

package main

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/devclock"
)

// TestDevClockInASimBuild: the variable unset is the PC's clock; set, the
// clock is moved for a command and for a server on loopback, refused for a
// server anyone else could reach, and refused with the file's name when the
// file holds no offset (ADR-538).
func TestDevClockInASimBuild(t *testing.T) {
	ahead := filepath.Join(t.TempDir(), "clock.txt")
	if err := os.WriteFile(ahead, []byte("86400\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	junk := filepath.Join(t.TempDir(), "junk.txt")
	if err := os.WriteFile(junk, []byte("tomorrow"), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		file    string
		serving string
		moved   bool
		refused error  // errors.Is, when set
		says    string // in the error, when set
	}{
		{name: "unset, a command", file: "", serving: "", moved: false},
		{name: "unset, a server anywhere", file: "", serving: "0.0.0.0:7801", moved: false},
		{name: "a command", file: ahead, serving: "", moved: true},
		{name: "a server on loopback", file: ahead, serving: "127.0.0.1:7801", moved: true},
		{name: "a server on the name localhost", file: ahead, serving: "localhost:7801", refused: devclock.ErrNotLoopback},
		{name: "a server on every address", file: ahead, serving: ":7801", refused: devclock.ErrNotLoopback},
		{name: "a server on the wildcard", file: ahead, serving: "0.0.0.0:7801", refused: devclock.ErrNotLoopback},
		{name: "a server on the LAN", file: ahead, serving: "192.168.29.211:7801", refused: devclock.ErrNotLoopback},
		{name: "a file that is not seconds", file: junk, serving: "", says: junk},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(devclock.EnvVar, tt.file)
			var logged bytes.Buffer
			c, err := openClock(slog.New(slog.NewTextHandler(&logged, nil)), tt.serving)
			switch {
			case tt.refused != nil:
				if !errors.Is(err, tt.refused) {
					t.Fatalf("openClock: %v, want %v", err, tt.refused)
				}
				return
			case tt.says != "":
				if err == nil || !strings.Contains(err.Error(), tt.says) {
					t.Fatalf("openClock: %v, want an error naming %s", err, tt.says)
				}
				return
			case err != nil:
				t.Fatalf("openClock: %v", err)
			}
			lead := time.Until(c.Now())
			if tt.moved && (lead < 23*time.Hour || lead > 25*time.Hour) {
				t.Fatalf("Now() is %v ahead, want a day", lead)
			}
			if !tt.moved && (lead > time.Minute || lead < -time.Minute) {
				t.Fatalf("Now() is %v ahead, want the PC's clock", lead)
			}
			if warned := strings.Contains(logged.String(), "sim build"); warned != tt.moved {
				t.Fatalf("warned %v, want %v:\n%s", warned, tt.moved, logged.String())
			}
		})
	}
}

// TestDevClockMarksTheVersion: a sim build never reports itself as a release.
func TestDevClockMarksTheVersion(t *testing.T) {
	if v := buildInfo().Version; !strings.HasSuffix(v, "+devclock") {
		t.Fatalf("buildInfo().Version = %q, want it to end +devclock", v)
	}
}

// TestDevClockServerRefusedBeforeItBinds: the server stops at the fence with
// the reason, and the address it would have taken is never bound.
func TestDevClockServerRefusedBeforeItBinds(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "clock.txt")
	if err := os.WriteFile(file, []byte("0"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(devclock.EnvVar, file)
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, _ := net.SplitHostPort(free.Addr().String())
	_ = free.Close()
	addr := net.JoinHostPort("0.0.0.0", port)

	err = run(context.Background(), []string{"-data-dir", filepath.Join(dir, "venue"), "-listen-addr", addr, "-cloud-url", "https://cloud.invalid"}, runOptions{stdout: &bytes.Buffer{}})
	if !errors.Is(err, devclock.ErrNotLoopback) {
		t.Fatalf("run: %v, want %v", err, devclock.ErrNotLoopback)
	}
	again, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatalf("the refused server's address is not free after it: %v", err)
	}
	_ = again.Close()
}

// TestDevClockServerRefusedWithARelay: a server on loopback is still reached
// from outside through a relay, so a moved clock with one is refused before
// the port is bound (ADR-538).
func TestDevClockServerRefusedWithARelay(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "clock.txt")
	if err := os.WriteFile(file, []byte("0"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(devclock.EnvVar, file)
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := free.Addr().String()
	_ = free.Close()

	err = run(context.Background(), []string{"-data-dir", filepath.Join(dir, "venue"), "-listen-addr", addr,
		"-cloud-url", "https://cloud.invalid", "-relay-url", "wss://relay.invalid", "-relay-key", "not-a-real-key"}, runOptions{stdout: &bytes.Buffer{}})
	if !errors.Is(err, errMovedClockOutside) {
		t.Fatalf("run: %v, want %v", err, errMovedClockOutside)
	}
	again, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatalf("the refused server's address is not free after it: %v", err)
	}
	_ = again.Close()
}
