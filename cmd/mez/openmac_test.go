package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/config"
	"github.com/mez-pos/mez/internal/macsvc"
	"github.com/mez-pos/mez/internal/winsvc"
)

// TestOpenOnAMac: launchd starts mez on a Mac and only root may ask it to
// (ADR-732, 8), so the till waits for a mez that is starting and starts
// nothing, whatever launchd says. Only a Mac where nothing is set up to
// start mez is said at once.
func TestOpenOnAMac(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		machine    fakeMachine
		wantOpened bool
		wantSlept  time.Duration
		wantAsked  int
		wantAlert  []string
		wantSaid   string // printed, for a terminal
	}{
		{
			name:       "a mez that answers is opened at once, launchd not asked",
			machine:    fakeMachine{goos: "darwin", upAfter: 0},
			wantOpened: true,
		},
		{
			name:       "full screen is asked of the browser",
			args:       []string{"-fullscreen"},
			machine:    fakeMachine{goos: "darwin", upAfter: 0},
			wantOpened: true,
		},
		{
			name:       "a mez starting after the Mac was turned on is waited for",
			machine:    fakeMachine{goos: "darwin", upAfter: 6, status: winsvc.StatusRunning},
			wantOpened: true, wantSlept: 3 * time.Second, wantAsked: 1,
		},
		{
			name:       "a mez between launchd's starts is waited for",
			machine:    fakeMachine{goos: "darwin", upAfter: 4, status: statusBetweenStarts},
			wantOpened: true, wantSlept: 2 * time.Second, wantAsked: 1,
		},
		{
			name:       "launchd not answering this person is a wait, not a failure",
			machine:    fakeMachine{goos: "darwin", upAfter: 2, statusErr: errors.New("launchctl print: exit status 1")},
			wantOpened: true, wantSlept: time.Second, wantAsked: 1,
			wantSaid: "could not be told (launchctl print: exit status 1)",
		},
		{
			name:       "a mez launchd calls stopped is waited for all the same",
			machine:    fakeMachine{goos: "darwin", upAfter: 2, status: winsvc.StatusStopped},
			wantOpened: true, wantSlept: time.Second, wantAsked: 1,
		},
		{
			name:      "a mez that never answers ends the wait in what to do, and who may",
			args:      []string{"-wait", "3s"},
			machine:   fakeMachine{goos: "darwin", upAfter: -1, status: winsvc.StatusStopped},
			wantSlept: 3 * time.Second, wantAsked: 1,
			wantAlert: []string{"not answering at http://localhost:7777 after 3s", macsvc.ErrorLog, "restarting the Mac", "sudo " + macAppBinary + " service start", config.FileName},
		},
		{
			name:      "nothing set up to start mez is said at once, with no wait",
			machine:   fakeMachine{goos: "darwin", upAfter: -1, status: winsvc.StatusNotInstalled},
			wantAsked: 1,
			wantAlert: []string{"not set up to start with it", "mez installer"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := tt.machine
			var out strings.Builder
			err := openCommand(tt.args, &out, m.env())
			if tt.wantOpened != (err == nil) {
				t.Fatalf("err = %v", err)
			}
			if opened := len(m.opened) == 1 && m.opened[0] == "http://localhost:7777"; opened != tt.wantOpened {
				t.Errorf("opened %v", m.opened)
			}
			if tt.wantOpened && m.fullscreen != slices.Contains(tt.args, "-fullscreen") {
				t.Errorf("fullscreen = %v for %q", m.fullscreen, tt.args)
			}
			if !strings.Contains(out.String(), tt.wantSaid) {
				t.Errorf("printed %q, want %q in it", out.String(), tt.wantSaid)
			}
			if m.started != 0 || m.elevated != 0 {
				t.Errorf("started %d times and elevated %d: on a Mac launchd starts mez, never the till", m.started, m.elevated)
			}
			if m.slept != tt.wantSlept || m.statusAsked != tt.wantAsked {
				t.Errorf("slept %s and asked launchd %d times, want %s and %d", m.slept, m.statusAsked, tt.wantSlept, tt.wantAsked)
			}
			if len(tt.wantAlert) == 0 {
				if len(m.alerts) > 0 {
					t.Errorf("alerted: %q", m.alerts)
				}
				return
			}
			if len(m.alerts) != 1 {
				t.Fatalf("alerts = %q, want one", m.alerts)
			}
			for _, want := range tt.wantAlert {
				if !strings.Contains(m.alerts[0], want) {
					t.Errorf("alert = %q, want %q in it", m.alerts[0], want)
				}
			}
			if strings.Contains(m.alerts[0], "Event Viewer") || strings.Contains(m.alerts[0], "mez was started but") {
				t.Errorf("alert = %q: words for Windows on a Mac", m.alerts[0])
			}
		})
	}
}

// TestOpenOnAMacFromTheApp: the app's start reads nothing printed, and
// config.toml is in a data directory that is _mez's alone (ADR-732, 6). The
// settings are read around it, as on Windows (ADR-731), and every failure
// is shown in a dialog, once.
func TestOpenOnAMacFromTheApp(t *testing.T) {
	refused := &config.FileError{Path: config.MacDataDir + "/" + config.FileName, Err: fs.ErrPermission}
	t.Run("settings in _mez's folder: the till opens at the usual address", func(t *testing.T) {
		m := fakeMachine{goos: "darwin", unattended: true, upAfter: 0, loadErr: refused}
		if err := openCommand(nil, io.Discard, m.env()); err != nil {
			t.Fatalf("err = %v", err)
		}
		if len(m.opened) != 1 || m.opened[0] != "http://localhost:7777" || len(m.alerts) != 0 || m.bareLoads != 1 {
			t.Errorf("opened %v, alerts %q, read without the file %d times", m.opened, m.alerts, m.bareLoads)
		}
	})
	t.Run("not answering there is said with the file named", func(t *testing.T) {
		m := fakeMachine{goos: "darwin", unattended: true, upAfter: -1, status: winsvc.StatusRunning, loadErr: refused}
		err := openCommand([]string{"-wait", "2s"}, io.Discard, m.env())
		if err == nil || len(m.alerts) != 1 || !strings.Contains(m.alerts[0], refused.Path) || !strings.Contains(m.alerts[0], "may not read") {
			t.Errorf("err = %v, alerts = %q", err, m.alerts)
		}
	})
	t.Run("nothing set up is said in a dialog once, not twice", func(t *testing.T) {
		m := fakeMachine{goos: "darwin", unattended: true, upAfter: -1, status: winsvc.StatusNotInstalled}
		if err := openCommand(nil, io.Discard, m.env()); err == nil || len(m.alerts) != 1 {
			t.Errorf("err = %v, alerts = %q", err, m.alerts)
		}
	})
	t.Run("a flag it does not have is said in a dialog", func(t *testing.T) {
		m := fakeMachine{goos: "darwin", unattended: true}
		err := openCommand([]string{"-bogus"}, io.Discard, m.env())
		if err == nil || len(m.alerts) != 1 || !strings.Contains(m.alerts[0], "mez could not be opened") {
			t.Errorf("err = %v, alerts = %q", err, m.alerts)
		}
	})
	t.Run("in Terminal a flag it does not have is printed, with no dialog", func(t *testing.T) {
		m := fakeMachine{goos: "darwin"}
		if err := openCommand([]string{"-bogus"}, io.Discard, m.env()); err == nil || len(m.alerts) != 0 {
			t.Errorf("err = %v, alerts = %q", err, m.alerts)
		}
	})
}

// TestMacBrowserCommands: Chrome, then Edge, each as a window of its own and
// started anew so that one already running is handed the till; then the
// address alone, for the default browser (ADR-732, 8).
func TestMacBrowserCommands(t *testing.T) {
	const url = "http://localhost:7777"
	tests := []struct {
		name       string
		fullscreen bool
		want       [][]string
	}{
		{"a window of its own", false, [][]string{
			{"-n", "-b", "com.google.Chrome", "--args", "--app=" + url, "--start-maximized"},
			{"-n", "-b", "com.microsoft.edgemac", "--args", "--app=" + url, "--start-maximized"},
			{url},
		}},
		{"full screen", true, [][]string{
			{"-n", "-b", "com.google.Chrome", "--args", "--app=" + url, "--kiosk"},
			{"-n", "-b", "com.microsoft.edgemac", "--args", "--app=" + url, "--kiosk", "--edge-kiosk-type=fullscreen"},
			{url},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := macBrowserCommands(url, tt.fullscreen)
			if !slices.EqualFunc(got, tt.want, slices.Equal[[]string]) {
				t.Errorf("macBrowserCommands =\n %q\nwant\n %q", got, tt.want)
			}
		})
	}
}

// TestOpenOnMacTriesEachInTurn: open(1) refuses a browser that is not
// installed, and the next is tried; the first that opens is the last asked.
// open(1) not answering ends the tries: the browser slow to start may yet
// open the till, and a second would open it twice.
func TestOpenOnMacTriesEachInTurn(t *testing.T) {
	const url = "http://localhost:7777"
	refused := fmt.Errorf("%w: exit status 1: Unable to find application", errNotOpened)
	slow := errors.New("open(1) did not answer in 30s")
	tests := []struct {
		name    string
		answers []error // open(1)'s answers in turn; past them it opens
		want    string
		wantErr error
	}{
		{"Chrome is there", nil, macChrome, nil},
		{"no Chrome: Edge", []error{refused}, macEdge, nil},
		{"neither: the default browser", []error{refused, refused}, url, nil},
		{"nothing opens it: the last refusal is said", []error{refused, refused, refused}, url, refused},
		{"Chrome slow to start: no other browser is tried", []error{slow}, macChrome, slow},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var asked [][]string
			err := openOnMac(url, false, func(args []string) error {
				asked = append(asked, args)
				if len(asked) <= len(tt.answers) {
					return tt.answers[len(asked)-1]
				}
				return nil
			})
			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil) != (err == nil) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			last := asked[len(asked)-1]
			if !slices.Contains(last, tt.want) {
				t.Errorf("last asked %q, want %s in it", last, tt.want)
			}
		})
	}
}

// TestMacAlertArgsKeepTheTextOutOfTheScript: what the dialog says is the
// script's argument, so quotes, backslashes and AppleScript in it are only
// words.
func TestMacAlertArgsKeepTheTextOutOfTheScript(t *testing.T) {
	text := `mez could not be opened: "C:\x" " & (do shell script "id") & "`
	args := macAlertArgs(text)
	if args[len(args)-1] != text {
		t.Fatalf("last argument = %q, want the text as it is", args[len(args)-1])
	}
	for i, a := range args[:len(args)-1] {
		if strings.Contains(a, "do shell script") || strings.Contains(a, "could not be opened") {
			t.Errorf("argument %d, %q, carries the text into the script", i, a)
		}
		if i%2 == 0 && a != "-e" {
			t.Errorf("argument %d is %q, want -e before each line of the script", i, a)
		}
	}
	if !strings.Contains(strings.Join(args, "\n"), "(item 1 of argv)") {
		t.Errorf("the script does not read its argument: %q", args)
	}
	// A text starting with a dash would be read by osascript as its option.
	args = macAlertArgs("-e do shell script")
	if last := args[len(args)-1]; strings.HasPrefix(last, "-") || !strings.HasSuffix(last, "-e do shell script") {
		t.Errorf("last argument = %q, want the text kept and no dash first", last)
	}
}
