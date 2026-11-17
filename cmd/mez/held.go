package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/mez-pos/mez/internal/config"
	"github.com/mez-pos/mez/internal/dirlock"
	"github.com/mez-pos/mez/internal/restore"
)

// holdDataDirFor is the data directory the server's arguments name, held
// for this process (ADR-556). The arguments are read again by each start;
// one that names another directory takes that one's lock as well.
func holdDataDirFor(args []string, opts runOptions) (*dirlock.Lock, error) {
	cfg, err := config.LoadArgs(args)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(cfg.DataDir, 0o750); err != nil {
		return nil, fmt.Errorf("creating data directory %s: %w", cfg.DataDir, err)
	}
	return holdDataDir(cfg.DataDir, opts)
}

// holdDataDir is dataDir held for this server, or the words for whoever
// started it on how to stop the one that holds it already.
func holdDataDir(dataDir string, opts runOptions) (*dirlock.Lock, error) {
	return dirlock.Take(dataDir, dirlock.Holder{Release: buildInfo().Version, Service: startedBy(opts)}, time.Now())
}

// holdForCommand is dataDir held for a command that puts another database
// in place ("restore", "go-back"), for as long as it works. Refused, it is
// restore's own refusal of a running mez, ErrStillRunning, as it was
// before the lock, said in the lock's words, which name who holds it.
func holdForCommand(dataDir, command string) (*dirlock.Lock, error) {
	held, err := dirlock.Take(dataDir, dirlock.Holder{Release: buildInfo().Version, Command: command}, time.Now())
	var refused *dirlock.HeldError
	switch {
	case errors.As(err, &refused):
		return nil, fmt.Errorf("%s: %w", command, stillRunning{refused})
	case err != nil:
		return nil, fmt.Errorf("%s: %w", command, err)
	}
	return held, nil
}

// stillRunning is the lock's refusal, found by errors.Is as
// restore.ErrStillRunning as well as dirlock.ErrHeld.
type stillRunning struct{ *dirlock.HeldError }

func (e stillRunning) Unwrap() []error { return []error{e.HeldError, restore.ErrStillRunning} }

// startedBy is what started this server, for a refused start to say how
// to stop it.
func startedBy(opts runOptions) string {
	return serviceOf(opts.system != nil, os.Getenv("INVOCATION_ID"), os.Getppid(), inContainer())
}

// serviceOf is what started a server: the Service Control Manager, which
// gives it the event log; systemd, which is its parent and names the start
// it made; a container; or a person, or something mez does not know,
// which a refused start tells to stop it by its window or its process.
// INVOCATION_ID alone is not systemd's: a terminal that is itself a
// systemd unit, as a desktop's often is, hands it to the shell in it.
func serviceOf(windowsService bool, invocation string, parent int, container bool) string {
	switch {
	case windowsService:
		return dirlock.ServiceWindows
	case invocation != "" && parent == 1:
		return dirlock.ServiceSystemd
	case container:
		return dirlock.ServiceContainer
	default:
		return ""
	}
}

// inContainer is a process in a Docker or Podman container, each of which
// leaves its mark at the root.
func inContainer() bool {
	for _, mark := range []string{"/.dockerenv", "/run/.containerenv"} {
		if _, err := os.Stat(mark); err == nil {
			return true
		}
	}
	return false
}
