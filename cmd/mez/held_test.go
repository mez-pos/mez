package main

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/dirlock"
)

// TestOneServerToADataDirectory: a second server on a data directory one
// already holds is refused before it touches anything there, and says
// which holds it and how to stop it (ADR-556). Stopped, the first lets it
// go.
func TestOneServerToADataDirectory(t *testing.T) {
	dataDir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	first := serverArgs(t, dataDir)
	done := make(chan error, 1)
	go func() { done <- runUntilStopped(ctx, first, runOptions{stdout: io.Discard}) }()
	waitForLog(t, dataDir, "listening", done)

	second := serverArgs(t, dataDir)
	secondAddr := second[3]
	for _, start := range []struct {
		name string
		run  func() error
	}{
		{"the process", func() error { return runUntilStopped(context.Background(), second, runOptions{stdout: io.Discard}) }},
		{"one start of it", func() error { return run(context.Background(), second, runOptions{stdout: io.Discard}) }},
	} {
		err := start.run()
		var held *dirlock.HeldError
		if !errors.As(err, &held) {
			t.Fatalf("%s, beside a server: %v, want a HeldError", start.name, err)
		}
		for _, want := range []string{
			"mez is already running on this data directory, " + dataDir,
			"process " + strconv.Itoa(os.Getpid()), "run by hand", "serving at " + first[3],
			"This one has not started, and nothing is changed",
			"Stop it first: Ctrl+C in the window it runs in",
		} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: the words want %q:\n%s", start.name, want, err)
			}
		}
	}
	// Nothing touched: one start in the log, and the second's port never
	// bound.
	if n := strings.Count(readLog(t, dataDir), "msg=starting"); n != 1 {
		t.Errorf("the log has %d starts, want the first's alone:\n%s", n, readLog(t, dataDir))
	}
	if probe, err := net.Listen("tcp", secondAddr); err != nil {
		t.Errorf("the refused start's port is held: %v", err)
	} else {
		_ = probe.Close()
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("the first server: %v", err)
		}
	case <-time.After(shutdownTimeout + 5*time.Second):
		t.Fatal("the first server did not stop")
	}

	// Stopped, the directory is the next one's.
	again, err := dirlock.Take(dataDir, dirlock.Holder{}, time.Now())
	if err != nil {
		t.Fatalf("after the server stopped: %v", err)
	}
	if err := again.Release(); err != nil {
		t.Fatal(err)
	}
}

type quietSystemLog struct{}

func (quietSystemLog) Error(...any) error   { return nil }
func (quietSystemLog) Warning(...any) error { return nil }
func (quietSystemLog) Info(...any) error    { return nil }

func TestServiceOf(t *testing.T) {
	tests := []struct {
		name       string
		windows    bool
		invocation string
		parent     int
		container  bool
		want       string
	}{
		{"the Service Control Manager", true, "", 900, false, dirlock.ServiceWindows},
		{"systemd, its parent, naming its start", false, "0123abcd", 1, false, dirlock.ServiceSystemd},
		// A shell in a terminal that is a systemd unit has the variable,
		// and is not systemd's child.
		{"a person in a terminal systemd started", false, "0123abcd", 4242, false, ""},
		{"a container", false, "", 0, true, dirlock.ServiceContainer},
		{"a person", false, "", 4242, false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := serviceOf(tt.windows, tt.invocation, tt.parent, tt.container); got != tt.want {
				t.Errorf("serviceOf = %q, want %q", got, tt.want)
			}
		})
	}
	// Under the Service Control Manager, whatever else is so.
	if got := startedBy(runOptions{system: quietSystemLog{}}); got != dirlock.ServiceWindows {
		t.Errorf("startedBy with the event log = %q, want %q", got, dirlock.ServiceWindows)
	}
}
