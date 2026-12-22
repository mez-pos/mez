package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/config"
	"github.com/mez-pos/mez/internal/dirlock"
	"github.com/mez-pos/mez/internal/service/firstrun"
	"github.com/mez-pos/mez/internal/winsvc"
)

// fakeMachine is a Windows computer as "mez open" sees it: a server that
// answers after so many questions, a service in some state, and a browser.
type fakeMachine struct {
	goos string
	// upAfter is how many health questions go unanswered before the
	// server is up; -1 is never.
	upAfter  int
	asked    int
	status   winsvc.Status
	startErr error
	elevErr  error
	// statusErr is the service, or launchd, not answering; statusAsked
	// counts the questions.
	statusErr   error
	statusAsked int

	// unpaired is a venue made that nothing has paired with (ADR-729, 4).
	// mez pair, run with leave, writes code after codeAfter polls of the
	// till waiting for it (-1 is never), or is refused with pairErr; it
	// ends with exitCode after exitAfter polls (0 is not until the till
	// stops waiting). base is the folder the code's folder is made in.
	unpaired bool
	// needed is no venue made yet, and token the setup token, empty for a
	// person who may not read it.
	needed    bool
	token     string
	pairErr   error
	codeAfter int
	code      string
	exitAfter int
	exitCode  int
	base      string

	// unattended is a shortcut's start: nobody reads what is printed.
	unattended bool
	// loadErr is what reading config.toml answers this person, if not the
	// settings; bareLoads counts the settings read without the file.
	loadErr   error
	bareLoads int

	started, elevated int
	opened            []string
	fullscreen        bool
	alerts            []string
	slept             time.Duration
	clock             time.Time
	pairs             [][]string
	polls             int
	codeFile          string
	closed            int
}

// fakeChild is mez pair started with leave, ending as its machine says.
type fakeChild struct{ m *fakeMachine }

func (c fakeChild) Ended() (int, bool) {
	if c.m.exitAfter > 0 && c.m.polls >= c.m.exitAfter {
		return c.m.exitCode, true
	}
	return 0, false
}

func (c fakeChild) Close() { c.m.closed++ }

// writeCode is mez pair, run with leave, writing its code where it was told,
// once the till has waited long enough for it.
func (m *fakeMachine) writeCode() {
	if m.codeFile == "" || m.codeAfter < 0 || m.polls < m.codeAfter {
		return
	}
	code := m.code
	if code == "" {
		code = "ABCD-2345"
	}
	_ = os.WriteFile(m.codeFile, []byte(code+"\n"), 0o600)
	m.codeFile = ""
}

func (m *fakeMachine) env() openEnv {
	m.clock = time.Date(2026, 10, 24, 9, 0, 0, 0, time.UTC)
	return openEnv{
		unattended: m.unattended,
		load: func(args []string) (config.Config, error) {
			if m.loadErr != nil {
				return config.Config{}, m.loadErr
			}
			return config.LoadArgs(args)
		},
		loadBare: func(args []string) (config.Config, error) {
			m.bareLoads++
			return config.LoadArgsWithoutFile(args)
		},
		venue: func(string) venueState { return venueState{Needed: m.needed, Unpaired: m.unpaired} },
		setupToken: func(string, string) (string, error) {
			if m.token == "" {
				return "", firstrun.ErrNoToken
			}
			return m.token, nil
		},
		elevatePair: func(args []string) (elevated, error) {
			m.pairs = append(m.pairs, args)
			if m.pairErr != nil {
				return nil, m.pairErr
			}
			for i, a := range args {
				if a == "-code-file" && i+1 < len(args) {
					m.codeFile = args[i+1]
				}
			}
			m.writeCode()
			return fakeChild{m}, nil
		},
		pairBase: func() (string, error) {
			if m.base == "" {
				return "", errors.New("no folder for the code")
			}
			return m.base, nil
		},
		goos: m.goos,
		healthy: func(string) bool {
			m.asked++
			return m.upAfter >= 0 && m.asked > m.upAfter
		},
		status: func() (winsvc.Status, error) {
			m.statusAsked++
			return m.status, m.statusErr
		},
		start: func() error {
			m.started++
			return m.startErr
		},
		elevate: func() error {
			m.elevated++
			return m.elevErr
		},
		browse: func(url string, fullscreen bool) error {
			m.opened = append(m.opened, url)
			m.fullscreen = fullscreen
			return nil
		},
		alert: func(text string) { m.alerts = append(m.alerts, text) },
		sleep: func(d time.Duration) {
			m.slept += d
			m.clock = m.clock.Add(d)
			if len(m.pairs) > 0 {
				m.polls++
				m.writeCode()
			}
		},
		now: func() time.Time { return m.clock },
	}
}

func TestOpen(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		machine     fakeMachine
		wantOpened  int
		wantStarts  int
		wantElevate int
		wantAlert   string
		wantErr     string
	}{
		{
			name:       "a server that answers is opened at once, in a window of its own",
			machine:    fakeMachine{goos: "windows", upAfter: 0, status: winsvc.StatusRunning},
			wantOpened: 1,
		},
		{
			name:       "full screen is asked for",
			args:       []string{"-fullscreen"},
			machine:    fakeMachine{goos: "windows", upAfter: 0, status: winsvc.StatusRunning},
			wantOpened: 1,
		},
		{
			name:       "a stopped service is started and the till waits for it",
			machine:    fakeMachine{goos: "windows", upAfter: 4, status: winsvc.StatusStopped},
			wantOpened: 1,
			wantStarts: 1,
		},
		{
			name:       "a service still starting after the computer was turned on is waited for, not started again",
			machine:    fakeMachine{goos: "windows", upAfter: 6, status: winsvc.StatusRunning},
			wantOpened: 1,
		},
		{
			name:        "a service this user may not start is started with an administrator's leave",
			machine:     fakeMachine{goos: "windows", upAfter: 3, status: winsvc.StatusStopped, startErr: fs.ErrPermission},
			wantOpened:  1,
			wantStarts:  1,
			wantElevate: 1,
		},
		{
			name:        "leave refused leaves the till closed, and says so",
			machine:     fakeMachine{goos: "windows", upAfter: -1, status: winsvc.StatusStopped, startErr: fs.ErrPermission, elevErr: errors.New("cancelled")},
			wantStarts:  1,
			wantElevate: 1,
			wantAlert:   "needs an administrator's leave",
			wantErr:     "needs an administrator's leave",
		},
		{
			name:       "a service that will not start says why, and where Windows says more",
			machine:    fakeMachine{goos: "windows", upAfter: -1, status: winsvc.StatusStopped, startErr: errors.New("the account cannot log on")},
			wantStarts: 1,
			wantAlert:  "did not start:\n\nthe account cannot log on\n\nEvent Viewer",
			wantErr:    "did not start",
		},
		{
			name:      "no service at all is a message, not a browser on an error page",
			machine:   fakeMachine{goos: "windows", upAfter: -1, status: winsvc.StatusNotInstalled},
			wantAlert: "not set up to start with Windows",
			wantErr:   "not set up to start with Windows",
		},
		{
			name:       "a started server that never answers is given up on after the wait",
			args:       []string{"-wait", "3s"},
			machine:    fakeMachine{goos: "windows", upAfter: -1, status: winsvc.StatusStopped},
			wantStarts: 1,
			wantAlert:  "not answering at http://localhost:7777 after 3s",
			wantErr:    "not answering",
		},
		{
			name:    "on another system a server that is down is an error, with no service to start",
			machine: fakeMachine{goos: "linux", upAfter: -1, status: winsvc.StatusNotInstalled},
			wantErr: "mez is not running at http://localhost:7777",
		},
		{
			name:    "a stray argument is refused",
			args:    []string{"now"},
			machine: fakeMachine{goos: "windows", upAfter: 0},
			wantErr: `unexpected argument "now"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := tt.machine
			err := openCommand(tt.args, io.Discard, m.env())
			if tt.wantErr == "" && err != nil {
				t.Fatalf("err = %v", err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Fatalf("err = %v, want %q", err, tt.wantErr)
			}
			if len(m.opened) != tt.wantOpened {
				t.Errorf("opened %v, want %d", m.opened, tt.wantOpened)
			}
			for _, url := range m.opened {
				if url != "http://localhost:7777" {
					t.Errorf("opened %q", url)
				}
			}
			if m.started != tt.wantStarts || m.elevated != tt.wantElevate {
				t.Errorf("started %d times and elevated %d, want %d and %d", m.started, m.elevated, tt.wantStarts, tt.wantElevate)
			}
			switch {
			case tt.wantAlert == "" && len(m.alerts) > 0:
				t.Errorf("alerted: %q", m.alerts)
			case tt.wantAlert != "" && (len(m.alerts) != 1 || !strings.Contains(m.alerts[0], tt.wantAlert)):
				t.Errorf("alerts = %q, want one with %q", m.alerts, tt.wantAlert)
			}
			wantFull := len(tt.args) > 0 && tt.args[0] == "-fullscreen"
			if len(m.opened) > 0 && m.fullscreen != wantFull {
				t.Errorf("fullscreen = %v", m.fullscreen)
			}
		})
	}
}

// TestOpenFromAShortcutNeverFailsUnseen: a shortcut's console is let go of
// at once, so a failure only printed is a double-click that does nothing
// (ADR-731). Every failure there is shown in a box, once; in a terminal it is
// printed as before, with no box.
func TestOpenFromAShortcutNeverFailsUnseen(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "no-such.toml")
	tests := []struct {
		name       string
		args       []string
		machine    fakeMachine
		wantAlerts int
		wantAlert  string
	}{
		{"settings that cannot be read are said in a box", []string{"-config", missing}, fakeMachine{goos: "windows", unattended: true}, 1, "mez could not be opened"},
		{"a flag it does not have is said in a box", []string{"-bogus"}, fakeMachine{goos: "windows", unattended: true}, 1, "mez could not be opened"},
		{"what a box already said is not said twice", nil, fakeMachine{goos: "windows", unattended: true, upAfter: -1, status: winsvc.StatusNotInstalled}, 1, "not set up to start with Windows"},
		{"in a terminal the failure is printed, with no box", []string{"-config", missing}, fakeMachine{goos: "windows"}, 0, ""},
		{"-h is an answer, not a failure", []string{"-h"}, fakeMachine{goos: "windows", unattended: true}, 0, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := tt.machine
			err := openCommand(tt.args, io.Discard, m.env())
			if err == nil {
				t.Fatal("no error")
			}
			if len(m.alerts) != tt.wantAlerts {
				t.Fatalf("alerts = %q, want %d", m.alerts, tt.wantAlerts)
			}
			if tt.wantAlert != "" && !strings.Contains(m.alerts[0], tt.wantAlert) {
				t.Errorf("alert = %q, want %q in it", m.alerts[0], tt.wantAlert)
			}
			if len(m.opened) != 0 {
				t.Errorf("opened %v", m.opened)
			}
		})
	}
}

// TestOpenWithSettingsThisPersonMayNotRead: config.toml holds the venue's
// keys and is left to administrators and the service (ADR-259), so the person
// at the till, whose shortcut this is, is refused it. The till is opened all
// the same, at the address mez has unless the file says otherwise, and a
// server that does not answer there is said with the file named (ADR-731).
func TestOpenWithSettingsThisPersonMayNotRead(t *testing.T) {
	refused := &config.FileError{Path: `C:\Program Files\mez\config.toml`, Err: fs.ErrPermission}
	t.Run("the till opens at the usual address", func(t *testing.T) {
		m := fakeMachine{goos: "windows", unattended: true, upAfter: 0, status: winsvc.StatusRunning, loadErr: refused}
		if err := openCommand(nil, io.Discard, m.env()); err != nil {
			t.Fatalf("err = %v", err)
		}
		if len(m.opened) != 1 || m.opened[0] != "http://localhost:7777" || len(m.alerts) != 0 || m.bareLoads != 1 {
			t.Errorf("opened %v, alerts %q, read without the file %d times", m.opened, m.alerts, m.bareLoads)
		}
	})
	t.Run("a server not answering there is said with the file named", func(t *testing.T) {
		m := fakeMachine{goos: "windows", unattended: true, upAfter: -1, status: winsvc.StatusRunning, loadErr: refused}
		err := openCommand([]string{"-wait", "2s"}, io.Discard, m.env())
		if err == nil || len(m.alerts) != 1 || !strings.Contains(m.alerts[0], refused.Path) || !strings.Contains(m.alerts[0], "may not read") {
			t.Errorf("err = %v, alerts = %q", err, m.alerts)
		}
	})
	t.Run("this computer is not paired at an address that is only the usual one", func(t *testing.T) {
		m := fakeMachine{goos: "windows", upAfter: 0, status: winsvc.StatusRunning, loadErr: refused, unpaired: true, base: t.TempDir()}
		if err := openCommand(nil, io.Discard, m.env()); err != nil {
			t.Fatalf("err = %v", err)
		}
		if len(m.pairs) != 0 || len(m.opened) != 1 || m.opened[0] != "http://localhost:7777" {
			t.Errorf("mez pair was run %d times, and %v was opened: a code goes only to a server the settings name", len(m.pairs), m.opened)
		}
	})
	t.Run("a file named with -config and refused is a failure: the person chose it", func(t *testing.T) {
		m := fakeMachine{goos: "windows", unattended: true, upAfter: 0, status: winsvc.StatusRunning, loadErr: refused}
		err := openCommand([]string{"-config", refused.Path}, io.Discard, m.env())
		if err == nil || len(m.opened) != 0 || len(m.alerts) != 1 || m.bareLoads != 0 {
			t.Errorf("err = %v, opened %v, alerts %q", err, m.opened, m.alerts)
		}
	})
	t.Run("a file refused for what is in it is a failure, as it is to the server", func(t *testing.T) {
		m := fakeMachine{goos: "windows", unattended: true, upAfter: 0, loadErr: &config.FileError{Path: refused.Path, Line: 3, Err: errors.New("unknown key")}}
		err := openCommand(nil, io.Discard, m.env())
		if err == nil || len(m.opened) != 0 || len(m.alerts) != 1 || m.bareLoads != 0 {
			t.Errorf("err = %v, opened %v, alerts %q", err, m.opened, m.alerts)
		}
	})
}

// TestOpenPairsAVenueNothingHasPairedWith: the shortcut, finding the venue
// made and nothing paired with it, pairs this computer as a till with an
// administrator's leave and opens the till at the code, which pairs it by
// itself (SET-41, ADR-729, 4). Anything short of a code opens the till as
// it is, at pairing, whose words say what to do; and a venue paired, or
// another system, is opened as before, no leave asked.
func TestOpenPairsAVenueNothingHasPairedWith(t *testing.T) {
	const base, atCode = "http://localhost:7777", "http://localhost:7777/#code=ABCD-2345"
	tests := []struct {
		name      string
		machine   fakeMachine
		wantURL   string
		wantPairs int
		wantSlept time.Duration
	}{
		{"made and unpaired: paired with leave, opened at the code", fakeMachine{goos: "windows", upAfter: 0, status: winsvc.StatusRunning, unpaired: true}, atCode, 1, 0},
		{"a stopped service started, then paired", fakeMachine{goos: "windows", upAfter: 4, status: winsvc.StatusStopped, unpaired: true}, atCode, 1, 2 * time.Second},
		{"a code written late is waited for", fakeMachine{goos: "windows", upAfter: 0, status: winsvc.StatusRunning, unpaired: true, codeAfter: 6}, atCode, 1, 3 * time.Second},
		{"leave refused: opened at pairing", fakeMachine{goos: "windows", upAfter: 0, status: winsvc.StatusRunning, unpaired: true, pairErr: errors.New("The operation was canceled by the user.")}, base, 1, 0},
		{"no code within the wait: opened at pairing", fakeMachine{goos: "windows", upAfter: 0, status: winsvc.StatusRunning, unpaired: true, codeAfter: -1}, base, 1, pairWait},
		{"something that is not a code: opened at pairing", fakeMachine{goos: "windows", upAfter: 0, status: winsvc.StatusRunning, unpaired: true, code: "Error: no venue"}, base, 1, 0},
		{"mez pair ended without a code: opened at pairing at once, not after the wait", fakeMachine{goos: "windows", upAfter: 0, status: winsvc.StatusRunning, unpaired: true, codeAfter: -1, exitAfter: 2, exitCode: 1}, base, 1, time.Second},
		{"a code in small letters is opened as the server reads it", fakeMachine{goos: "windows", upAfter: 0, status: winsvc.StatusRunning, unpaired: true, code: "abcd-2345"}, atCode, 1, 0},
		{"a venue paired: opened as before, no leave asked", fakeMachine{goos: "windows", upAfter: 0, status: winsvc.StatusRunning}, base, 0, 0},
		{"another system: no leave asked", fakeMachine{goos: "linux", upAfter: 0, unpaired: true}, base, 0, 0},
		{"a Mac: opened at pairing, no leave asked", fakeMachine{goos: "darwin", upAfter: 0, unpaired: true}, base, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := tt.machine
			m.base = t.TempDir()
			if err := openCommand(nil, io.Discard, m.env()); err != nil {
				t.Fatalf("err = %v", err)
			}
			if len(m.opened) != 1 || m.opened[0] != tt.wantURL {
				t.Errorf("opened %v, want %s", m.opened, tt.wantURL)
			}
			if len(m.pairs) != tt.wantPairs {
				t.Fatalf("asked leave for mez pair %d times, want %d", len(m.pairs), tt.wantPairs)
			}
			if m.slept != tt.wantSlept {
				t.Errorf("slept %s, want %s", m.slept, tt.wantSlept)
			}
			if len(m.alerts) > 0 {
				t.Errorf("alerted: %q", m.alerts)
			}
			if tt.wantPairs == 0 {
				return
			}
			// mez pair -first for this computer, a till, the data folder mez open reads,
			// its code to a file in a folder of its own under the base, removed after.
			args := m.pairs[0]
			if !strings.HasPrefix(strings.Join(args, " "), "pair -first -device-kind terminal -code-file ") {
				t.Errorf("mez %s", strings.Join(args, " "))
			}
			cfg, err := config.LoadArgs(nil)
			if err != nil {
				t.Fatal(err)
			}
			if at := slices.Index(args, "-data-dir"); at < 0 || args[at+1] != cfg.DataDir {
				t.Errorf("mez %s: want -data-dir %s", strings.Join(args, " "), cfg.DataDir)
			}
			file := args[slices.Index(args, "-code-file")+1]
			if filepath.Dir(filepath.Dir(file)) != m.base {
				t.Errorf("the code's file %s is not in a folder of its own under %s", file, m.base)
			}
			if _, err := os.Stat(filepath.Dir(file)); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("the code's folder %s is left: %v", filepath.Dir(file), err)
			}
			if m.pairErr == nil && m.closed != 1 {
				t.Errorf("mez pair's process let go of %d times, want once", m.closed)
			}
		})
	}
}

// TestOpenGoesToSetupWhileThereIsNoVenue: the wizard starts from its link
// alone, and a mez double-clicked a second time before the venue is made has
// printed it nowhere (ADR-745). For who may read the token; with config.toml
// unread the server at the usual address is not known to be this venue's, and
// is not given it (ADR-731). Off Windows every account reads a browser's
// command line, so the token is not put on one (ADR-270).
func TestOpenGoesToSetupWhileThereIsNoVenue(t *testing.T) {
	token := strings.Repeat("ab", 16)
	unread := &config.FileError{Path: `C:\ProgramData\mez\config.toml`, Err: fs.ErrPermission}
	tests := []struct {
		name    string
		machine fakeMachine
		want    string
	}{
		{"on Windows", fakeMachine{goos: "windows", needed: true, token: token}, firstrun.SetupLink("http://localhost:7777", token)},
		{"on Linux", fakeMachine{goos: "linux", needed: true, token: token}, "http://localhost:7777"},
		{"on a Mac", fakeMachine{goos: "darwin", needed: true, token: token}, "http://localhost:7777"},
		{"a token this person may not read", fakeMachine{goos: "windows", needed: true}, "http://localhost:7777"},
		{"a venue made in a terminal, its token not yet gone", fakeMachine{goos: "windows", token: token}, "http://localhost:7777"},
		{"settings this person may not read", fakeMachine{goos: "windows", needed: true, token: token, loadErr: unread}, "http://localhost:7777"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := tt.machine
			if err := openCommand(nil, io.Discard, m.env()); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(m.opened, []string{tt.want}) {
				t.Errorf("opened %v, want %s", m.opened, tt.want)
			}
		})
	}
}

// TestOpenWaitsNoLongerThanAsked: the wait is the flag's, and the polls are
// half a second apart, so a server up in two seconds is opened in two.
func TestOpenWaitsNoLongerThanAsked(t *testing.T) {
	m := fakeMachine{goos: "windows", upAfter: 4, status: winsvc.StatusRunning}
	if err := openCommand([]string{"-wait", "10s"}, io.Discard, m.env()); err != nil {
		t.Fatal(err)
	}
	if m.slept != 2*time.Second {
		t.Errorf("slept %s, want 2s", m.slept)
	}
	m = fakeMachine{goos: "windows", upAfter: -1, status: winsvc.StatusRunning}
	_ = openCommand([]string{"-wait", "2s"}, io.Discard, m.env())
	if m.slept != 2*time.Second {
		t.Errorf("slept %s for a 2s wait", m.slept)
	}
}

// TestASecondClickWaitsForTheFirst: a mez double-clicked while the one before
// it is still starting is refused the data directory, and opens that one's
// till once it answers (ADR-745). A restore at work there is not waited for,
// and one that never answers is said, not opened.
func TestASecondClickWaitsForTheFirst(t *testing.T) {
	held := func(h *dirlock.Holder) error {
		return fmt.Errorf("starting: %w", &dirlock.HeldError{Dir: "data", Holder: h, Now: time.Now()})
	}
	tests := []struct {
		name    string
		refused error
		upAfter int
		want    bool
		slept   time.Duration
	}{
		{"still starting", held(&dirlock.Holder{PID: 7}), 6, true, 3 * time.Second},
		{"up by now", held(&dirlock.Holder{PID: 7}), 0, true, 0},
		{"who holds it cannot be read", held(nil), 2, true, time.Second},
		{"never answers", held(&dirlock.Holder{PID: 7}), -1, false, openWait},
		{"a restore", held(&dirlock.Holder{PID: 7, Command: "restore"}), 0, false, 0},
		{"refused for something else", errors.New("the port is taken"), 0, false, 0},
		{"stopped, not refused", nil, 0, false, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var asked int
			var slept time.Duration
			healthy := func() bool {
				asked++
				return tt.upAfter >= 0 && asked > tt.upAfter
			}
			got := holderAnswers(tt.refused, healthy, func(d time.Duration) { slept += d })
			if got != tt.want || slept != tt.slept {
				t.Errorf("opened %v after %s, want %v after %s", got, slept, tt.want, tt.slept)
			}
		})
	}
}

func TestOpenHelp(t *testing.T) {
	var out strings.Builder
	m := fakeMachine{}
	err := openCommand([]string{"-h"}, &out, m.env())
	if !errors.Is(err, flag.ErrHelp) || !strings.Contains(out.String(), "mez open") {
		t.Fatalf("err = %v, out = %q", err, out.String())
	}
}
