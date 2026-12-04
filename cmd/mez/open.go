package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/config"
	"github.com/mez-pos/mez/internal/domain/id"
	"github.com/mez-pos/mez/internal/winsvc"
)

const openUsage = `mez open: open the till on this computer, starting mez if it is not running

  mez open [-fullscreen] [-wait 45s] [-config FILE]

It is what the desktop shortcut runs (ADR-366). If the server answers, the
till opens in a window of its own. If it does not, and mez is installed as
a Windows service, the service is started and the till opens once it
answers. Only when neither can be done is a message shown saying why.

On Windows, a venue made that nothing has paired with yet (a setup whose
answer was lost before the computer restarted) has this computer paired
as a till first: Windows asks for an administrator's leave to run
"mez pair", and the till opens with its code (ADR-729).
`

// openWait is how long the till waits for a started server to answer. A
// cold start on a slow disk takes a few seconds; a database being migrated
// after an upgrade can take longer.
const openWait = 45 * time.Second

// openPoll is how often the server is asked while the till waits.
const openPoll = 500 * time.Millisecond

// healthTimeout bounds one question to the server. The server is on this
// computer: an answer that takes longer is no answer.
const healthTimeout = 1500 * time.Millisecond

// eventLogHint is where a Windows service says what went wrong.
const eventLogHint = `Event Viewer, under Windows Logs, Application, source "mez", says in words why.`

// openEnv is what "mez open" does to the machine, so that the tests can
// stand in for the browser, the Service Control Manager and the clock.
type openEnv struct {
	goos string
	// healthy asks the server at base whether it is up.
	healthy func(base string) bool
	// status says whether the Windows service is installed and running.
	status func() (winsvc.Status, error)
	// start asks the Service Control Manager to start it, as this user.
	start func() error
	// elevate asks the person for an administrator's leave and starts it
	// with that, for a service this user may not start.
	elevate func() error
	// browse opens the till at url: a window of its own, or full screen.
	browse func(url string, fullscreen bool) error
	// unpaired asks the server at base whether its venue is made and no
	// device of its own has paired with it, as this computer is told
	// (ADR-729, 3). Any doubt is no.
	unpaired func(base string) bool
	// elevatePair runs "mez" with args as an administrator, which asks the
	// person: `mez pair` for this computer (ADR-729, 4). It answers once
	// the person has, with the process it started; saying no is an error.
	elevatePair func(args []string) (elevated, error)
	// pairBase is the folder of the person's own the code's folder is made
	// in, under their profile and not the system's temporary folder.
	pairBase func() (string, error)
	// alert shows the person a box they must dismiss. From a shortcut
	// there is no terminal to read an error in.
	alert func(text string)
	sleep func(time.Duration)
	now   func() time.Time
}

// runOpen is "mez open".
func runOpen(args []string, stdout io.Writer) error {
	return openCommand(args, stdout, openEnv{
		goos:    runtime.GOOS,
		healthy: serverHealthy,
		status: func() (winsvc.Status, error) {
			svc, err := winsvc.New(winsvc.Options{})
			if err != nil {
				return "", err
			}
			return svc.Status()
		},
		start: func() error {
			svc, err := winsvc.New(winsvc.Options{})
			if err != nil {
				return err
			}
			return svc.Start()
		},
		elevate:     elevateServiceStart,
		browse:      openBrowser,
		unpaired:    serverUnpaired,
		elevatePair: elevatePair,
		pairBase:    userPairBase,
		alert:       alertBox,
		sleep:       time.Sleep,
		now:         time.Now,
	})
}

// openCommand is runOpen with the machine handed in.
func openCommand(args []string, stdout io.Writer, env openEnv) error {
	var (
		fullscreen bool
		wait       time.Duration
		configPath string
	)
	set := flag.NewFlagSet("mez open", flag.ContinueOnError)
	set.SetOutput(stdout)
	set.BoolVar(&fullscreen, "fullscreen", false, "open the till full screen, with no window buttons (Alt+F4 closes it)")
	set.DurationVar(&wait, "wait", openWait, "how long to wait for a started server to answer")
	set.StringVar(&configPath, "config", "", "path to "+config.FileName+" (default: beside the binary)")
	set.Usage = func() {
		fmt.Fprint(stdout, openUsage+"\n")
		set.PrintDefaults()
	}
	if err := parseCommandFlags(set, args); err != nil {
		return err
	}
	var shared []string
	if configPath != "" {
		shared = append(shared, "-config", configPath)
	}
	cfg, err := config.LoadArgs(shared)
	if err != nil {
		return err
	}
	base, err := localURL(cfg.ListenAddr)
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}

	if env.healthy(base) {
		return env.till(base, cfg.DataDir, fullscreen, stdout)
	}
	if env.goos != "windows" {
		return fmt.Errorf("open: mez is not running at %s: start it with `mez`, or as docs/deploy.md describes", base)
	}

	status, err := env.status()
	if err != nil {
		return env.complain(fmt.Sprintf("mez is not running, and whether it is installed could not be told: %v", err))
	}
	switch status {
	case winsvc.StatusNotInstalled:
		return env.complain("mez is not running on this computer, and it is not set up to start with Windows.\n\n" +
			"Run the mez installer again to set it up. Until then, mez runs only while the window it was started in stays open.")
	case winsvc.StatusStopped:
		fmt.Fprintln(stdout, "  mez is not running. Starting it...")
		if err := env.start(); err != nil {
			if !errors.Is(err, fs.ErrPermission) {
				return env.complain(fmt.Sprintf("mez is installed, but did not start:\n\n%v\n\n%s", err, eventLogHint))
			}
			// Not this user's to start: an administrator's, with their
			// leave. Saying no leaves the till closed.
			if err := env.elevate(); err != nil {
				return env.complain("mez is installed but stopped, and starting it needs an administrator's leave.\n\n" +
					"Try the shortcut again and choose Yes, or ask whoever set this computer up to start the mez service.")
			}
		}
	}

	// Started, or starting on its own after the computer was turned on:
	// give it time before saying it failed.
	deadline := env.now().Add(wait)
	for env.now().Before(deadline) {
		env.sleep(openPoll)
		if env.healthy(base) {
			return env.till(base, cfg.DataDir, fullscreen, stdout)
		}
	}
	return env.complain(fmt.Sprintf("mez was started but is not answering at %s after %s.\n\n%s\n\n"+
		"If the port was changed in %s, open the address it names instead.", base, wait.Round(time.Second), eventLogHint, config.FileName))
}

// pairWait is how long the till waits for the code `mez pair` writes once
// the person has given leave: it opens the database and makes one code,
// which takes seconds, but a slow disk and a busy computer are given room.
const pairWait = time.Minute

// till opens the till at base. On Windows, where the venue is made and no
// device of its own has paired with it, which this computer alone is told,
// this computer is paired first by an administrator's leave, and the till
// opens at the code, which pairs it by itself (SET-41, ADR-729, 4). Anything
// short of a code opens the till as it is, at pairing, whose words say what
// to do.
func (env openEnv) till(base, dataDir string, fullscreen bool, stdout io.Writer) error {
	if env.goos == "windows" && env.unpaired(base) {
		fmt.Fprintln(stdout, "  Nothing is paired with this venue yet: pairing this computer, with an administrator's leave...")
		code, err := env.pairHere(dataDir)
		if err == nil {
			return env.browse(base+"/#code="+code, fullscreen)
		}
		fmt.Fprintf(stdout, "  This computer was not paired: %v\n", err)
	}
	return env.browse(base, fullscreen)
}

// elevated is a process started with an administrator's leave: whether it
// has ended, and with what code.
type elevated interface {
	Ended() (code int, ended bool)
	Close()
}

// pairHere runs `mez pair -first` for this computer as a till, as an
// administrator, and reads back the code it writes into a folder of this
// person's own, removed after. It stops waiting when the code is there,
// when mez pair has ended without one, or after pairWait. -first is checked
// by mez pair against the database itself: a venue paired between the
// question and the leave is given no code.
func (env openEnv) pairHere(dataDir string) (string, error) {
	base, err := env.pairBase()
	if err != nil {
		return "", fmt.Errorf("a folder for the code: %w", err)
	}
	dir, err := os.MkdirTemp(base, "pair-")
	if err != nil {
		return "", fmt.Errorf("a folder for the code: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	file := filepath.Join(dir, "code")
	args := []string{"pair", "-first", "-device-kind", string(auth.KindTerminal), "-code-file", file}
	if dataDir != "" {
		args = append(args, "-data-dir", dataDir)
	}
	child, err := env.elevatePair(args)
	if err != nil {
		return "", fmt.Errorf("an administrator's leave was not given: %w", err)
	}
	defer child.Close()
	deadline := env.now().Add(pairWait)
	for {
		code, ended := child.Ended()
		// Read after asking whether it ended: a code written just before is not missed.
		if raw, err := os.ReadFile(file); err == nil {
			norm, err := id.Normalize(strings.TrimSpace(string(raw)))
			if err != nil || len(norm) != id.PairingCodeLength {
				return "", errors.New("mez pair wrote something that is not a pairing code")
			}
			return norm[:4] + "-" + norm[4:], nil
		}
		if ended {
			return "", fmt.Errorf("mez pair ended without a code (exit %d): run mez pair in a terminal on this computer to see why", code)
		}
		if !env.now().Before(deadline) {
			return "", fmt.Errorf("mez pair wrote no code in %s", pairWait)
		}
		env.sleep(openPoll)
	}
}

// userPairBase is where the code's folder is made: the person's own
// application data, under their profile, which the system's temporary
// folder may not be (a shared C:\Temp).
func userPairBase() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	base := filepath.Join(cache, "mez")
	if err := os.MkdirAll(base, 0o700); err != nil {
		return "", err
	}
	return base, nil
}

// complain shows text to the person and answers it as the error too, for a
// terminal that is reading.
func (env openEnv) complain(text string) error {
	env.alert(text)
	return errors.New("open: " + text)
}

// serverHealthy asks the server at base for its health.
func serverHealthy(base string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), healthTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/v1/health", nil)
	if err != nil {
		return false
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close() //nolint:errcheck // nothing to do if it fails
	return res.StatusCode == http.StatusOK
}

// serverUnpaired asks the server at base, as this computer, whether its
// venue is made and no device of its own has paired with it (ADR-729, 3).
// An answer it cannot read is no.
func serverUnpaired(base string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), healthTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/v1/setup", nil)
	if err != nil {
		return false
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close() //nolint:errcheck // nothing to do if it fails
	if res.StatusCode != http.StatusOK {
		return false
	}
	var status struct {
		Unpaired bool `json:"unpaired"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&status); err != nil {
		return false
	}
	return status.Unpaired
}
