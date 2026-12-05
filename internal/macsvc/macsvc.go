package macsvc

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// What the daemon is called. Label is launchd's key for it and its plist's
// name, so it is not to change once a venue has installed one: a renamed
// daemon is a second daemon on the same port.
const (
	Label = "com.mezpos.mez"
	// PlistPath is where launchd reads the daemon from at every start of
	// the Mac.
	PlistPath = "/Library/LaunchDaemons/" + Label + ".plist"
	// Account is who the server runs as: an account of its own, with no
	// password, no shell and no home, never root (ADR-732, 5).
	Account = "_mez"
	// LogDir is root's folder for what launchd keeps of the server, and
	// ErrorLog the file in it: what the server said on its standard error,
	// its last words before its own log is open, and a crash. Not in the
	// data directory, which is the account's: there a server not to be
	// trusted could leave a link for launchd to follow (ADR-734, 2).
	LogDir   = "/Library/Logs/mez"
	ErrorLog = LogDir + "/launchd.log"
	// VenueFile is the venue's database, by which a folder that holds a
	// venue is told (db.FileName).
	VenueFile = "mez.db"
)

// ExitTimeout is how long launchd waits, once it has asked the server to
// stop, before it kills it. The server drains its requests and then closes
// its subsystems, each within ten seconds; launchd's own twenty is less than
// both.
const ExitTimeout = 30 * time.Second

// The daemon as launchctl names it: in the system's domain, the one loaded
// before anyone signs in.
const (
	domain = "system"
	target = domain + "/" + Label
)

// launchctl's codes, as it is documented and reported to answer them. Not
// seen on a Mac here (ADR-734): Task 5's runner is the first that asks.
const (
	// codeNotFound is a daemon launchd does not have.
	codeNotFound = 113
	// codeInProgress is a bootout that answered before the server was gone.
	codeInProgress = 36
)

// stopPoll is how often a stop asks whether the server has gone; stopSlack
// how long past ExitTimeout it goes on asking; and refusedGrace how long it
// asks after a bootout that was refused, in case it went all the same.
const (
	stopPoll     = 500 * time.Millisecond
	stopSlack    = 10 * time.Second
	refusedGrace = 2 * time.Second
)

// Status is what launchd says of the daemon.
type Status string

// The states a person can act on.
const (
	StatusRunning Status = "running"
	// StatusWaiting is loaded and between starts: launchd starts it again
	// within seconds. A server that cannot start is here between each
	// try, so it is not "stopped": a stop must still unload it.
	StatusWaiting      Status = "waiting to be started again"
	StatusStopped      Status = "stopped"
	StatusNotInstalled Status = "not installed"
)

// ErrLoaded is an install asked while launchd has the daemon loaded. A
// plist written under a loaded daemon is read at the Mac's next start, not
// now, so the change would show days later with nobody to connect it.
var ErrLoaded = errors.New("the daemon is loaded: it must be stopped before it is installed again")

// Options is what the daemon is installed as. Only Install reads it.
type Options struct {
	// Program is the binary launchd starts, its path in full.
	Program string
	// Arguments are the server's flags it is started with, their paths in
	// full: launchd starts it in the data directory, not where install
	// was typed.
	Arguments []string
	// DataDir is the venue's data directory, in full: made if it is not
	// there, and given to Account with everything in it.
	DataDir string
	// ConfigFile is the config.toml the server will read, or "": given to
	// Account so the server can read it.
	ConfigFile string
}

// Service is the daemon as launchd knows it.
type Service struct {
	opts     Options
	plist    string
	errorLog string
	mac      mac
}

// New describes the daemon. It touches nothing: installing, starting and
// asking are the methods, and each but Status needs root.
func New(o Options) *Service {
	return &Service{opts: o, plist: PlistPath, errorLog: ErrorLog, mac: thisMac()}
}

// loadState is launchd's word for the daemon.
type loadState int

const (
	notLoaded loadState = iota
	loaded
	running
)

// state asks launchd for the daemon. Anyone may ask.
func (s *Service) state() (loadState, error) {
	r, err := s.mac.run(launchctl, "print", target)
	if err != nil {
		return notLoaded, err
	}
	switch {
	case r.code == 0:
		return printedState(r.output)
	case r.code == codeNotFound, strings.Contains(r.output, "Could not find service"):
		return notLoaded, nil
	}
	return notLoaded, r.failed("launchctl print")
}

// printedState reads launchctl print's own line for the daemon, its first
// "state = ": "running" while the server is up, "not running" between
// starts. Where there is none, a "pid = " is a server up. Where there is
// neither the words have changed, and that is said rather than guessed.
func printedState(out string) (loadState, error) {
	pid := false
	for line := range strings.Lines(out) {
		text := strings.TrimSpace(line)
		if state, ok := strings.CutPrefix(text, "state = "); ok {
			if state == "running" {
				return running, nil
			}
			return loaded, nil
		}
		pid = pid || strings.HasPrefix(text, "pid = ")
	}
	if pid {
		return running, nil
	}
	return notLoaded, errors.New("launchctl print said nothing of whether the daemon is running")
}

// Status reports whether the daemon is installed and running. A daemon
// loaded with its plist since taken away is still installed: it holds the
// port until it is stopped.
func (s *Service) Status() (Status, error) {
	st, err := s.state()
	if err != nil {
		return "", fmt.Errorf("asking after the service: %w", err)
	}
	switch st {
	case running:
		return StatusRunning, nil
	case loaded:
		return StatusWaiting, nil
	}
	if _, err := os.Stat(s.plist); errors.Is(err, fs.ErrNotExist) {
		return StatusNotInstalled, nil
	} else if err != nil {
		return "", fmt.Errorf("asking after the service: %w", err)
	}
	return StatusStopped, nil
}

// Start loads the daemon, which starts the server, or starts a loaded one
// that is between starts. It returns once launchd has been asked, not once
// the server is listening.
func (s *Service) Start() error {
	st, err := s.state()
	if err != nil {
		return fmt.Errorf("starting the service: %w", err)
	}
	switch st {
	case running:
		return nil
	case loaded:
		return s.ask("starting the service", "kickstart", target)
	}
	// A daemon disabled by hand (launchctl disable) is refused by bootstrap,
	// and is not loaded at the Mac's start whatever its plist says.
	if err := s.ask("starting the service", "enable", target); err != nil {
		return err
	}
	return s.ask("starting the service", "bootstrap", domain, s.plist)
}

// Stop unloads the daemon and waits for the server to be gone. Not a kill:
// with KeepAlive launchd would start a killed server again at once. Its
// plist stays, so it is loaded again at the Mac's next start, as a stopped
// Windows service starts again with Windows.
func (s *Service) Stop() error {
	st, err := s.state()
	if err != nil {
		return fmt.Errorf("stopping the service: %w", err)
	}
	if st == notLoaded {
		return nil
	}
	r, err := s.mac.run(launchctl, "bootout", target)
	if err != nil {
		return fmt.Errorf("stopping the service: %w", err)
	}
	return s.waitGone(r)
}

// waitGone asks launchd until it no longer has the daemon. A bootout that
// answered early is waited for up to its ExitTimeout and some; one that was
// refused, for a moment, in case it went all the same, and then its words
// are said.
func (s *Service) waitGone(bootout result) error {
	early := bootout.code == 0 || bootout.code == codeInProgress
	limit := ExitTimeout + stopSlack
	if !early {
		limit = refusedGrace
	}
	for waited := time.Duration(0); ; waited += stopPoll {
		st, err := s.state()
		if err != nil {
			return fmt.Errorf("stopping the service: %w", err)
		}
		if st == notLoaded {
			return nil
		}
		if waited >= limit && !early {
			return fmt.Errorf("stopping the service: %w", bootout.failed("launchctl bootout"))
		}
		if waited >= limit {
			return fmt.Errorf("stopping the service: launchd still had it %s after it was asked to stop", waited)
		}
		s.mac.sleep(stopPoll)
	}
}

// Install makes the account, the data directory and the log ready and
// writes the plist last, so a Mac that loads it at its next start finds the
// rest there; a refusal before it leaves no plist. It does not start the
// server: Start does, or the Mac's next start. An installed daemon that is
// stopped is installed over, which is an upgrade (ADR-732, 10).
func (s *Service) Install() error {
	if err := s.install(); err != nil {
		return fmt.Errorf("installing the service: %w", err)
	}
	return nil
}

func (s *Service) install() error {
	if err := s.opts.check(); err != nil {
		return err
	}
	st, err := s.state()
	if err != nil {
		return err
	}
	if st != notLoaded {
		return ErrLoaded
	}
	uid, gid, err := s.account()
	if err != nil {
		return err
	}
	if err := s.reachable(uid, gid); err != nil {
		return err
	}
	if err := s.giveData(uid, gid); err != nil {
		return err
	}
	if err := s.giveLog(uid, gid); err != nil {
		return err
	}
	// Disabled by hand once, a daemon is not loaded at the Mac's start
	// whatever its plist says.
	if err := s.ask("enabling it", "enable", target); err != nil {
		return err
	}
	return s.writePlist()
}

// check refuses what launchd would refuse at every start, out of sight.
func (o Options) check() error {
	for _, p := range []struct{ what, path string }{
		{"the binary", o.Program},
		{"the data directory", o.DataDir},
	} {
		if !filepath.IsAbs(p.path) {
			return fmt.Errorf("%s is not a path in full: %q", p.what, p.path)
		}
	}
	return nil
}

// reachable refuses a binary, a data directory or a config.toml the
// account could not get to: launchd would start the server and see it
// fail every ten seconds, with nothing said at the install.
func (s *Service) reachable(uid, gid int) error {
	if err := s.mac.reach(s.opts.Program, uid, gid, true); err != nil {
		return err
	}
	if err := s.mac.reach(s.opts.DataDir, uid, gid, false); err != nil {
		return err
	}
	if s.opts.ConfigFile == "" {
		return nil
	}
	return s.mac.reach(s.opts.ConfigFile, uid, gid, false)
}

// writePlist writes the daemon's plist where launchd reads it: whole or not
// at all, since one cut short by a power cut is a daemon launchd will not
// load at the next start; root's and written by no one else, or launchd
// refuses it.
func (s *Service) writePlist() (err error) {
	f, err := os.CreateTemp(filepath.Dir(s.plist), "."+Label+".*.tmp")
	if err != nil {
		return fmt.Errorf("writing %s: %w", s.plist, err)
	}
	tmp := f.Name()
	defer func() {
		if err != nil {
			_ = os.Remove(tmp)
		}
	}()
	_, err = f.Write(plist(s.opts, s.errorLog))
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = s.mac.lchown(tmp, 0, 0)
	}
	if err == nil {
		err = os.Chmod(tmp, 0o644)
	}
	if err == nil {
		err = os.Rename(tmp, s.plist)
	}
	if err != nil {
		return fmt.Errorf("writing %s: %w", s.plist, err)
	}
	return nil
}

// Uninstall stops the daemon and takes its plist away. The data stays, and
// so does the account, which owns it: the uninstaller's to remove, when it
// is told twice (ADR-732, 10).
func (s *Service) Uninstall() error {
	if err := s.Stop(); err != nil {
		return fmt.Errorf("uninstalling the service: %w", err)
	}
	if err := os.Remove(s.plist); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("uninstalling the service: %w", err)
	}
	return nil
}

// ask has launchctl do one thing, its refusal an error.
func (s *Service) ask(doing string, args ...string) error {
	r, err := s.mac.run(launchctl, args...)
	if err == nil && r.code != 0 {
		err = r.failed("launchctl " + args[0])
	}
	if err != nil {
		return fmt.Errorf("%s: %w", doing, err)
	}
	return nil
}
