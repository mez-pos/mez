package macsvc

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// The commands a Service asks, by their full paths: run with sudo, a
// command is not looked for along a PATH the person may have changed.
const (
	launchctl = "/bin/launchctl"
	dscl      = "/usr/bin/dscl"
)

// commandTimeout bounds one command. A bootout can wait for the server's
// whole stop, so it is past ExitTimeout.
const commandTimeout = ExitTimeout + 30*time.Second

// result is what a command that ran said, its output and its errors
// together, and the code it ended with.
type result struct {
	output string
	code   int
}

// failed is a command's refusal, in its own words where it gave any.
func (r result) failed(command string) error {
	out := strings.TrimSpace(r.output)
	if out == "" {
		return fmt.Errorf("%s ended with code %d", command, r.code)
	}
	return fmt.Errorf("%s ended with code %d: %s", command, r.code, out)
}

// mac is what a Service does to the machine beyond its own files. Each is a
// function so the tests can stand in for a Mac where there is none.
type mac struct {
	// run runs a command and answers what it said. An error is that it
	// could not be run at all; one that ran and refused is a code.
	run func(name string, args ...string) (result, error)
	// lchown gives a file to an account, by number: a link itself, never
	// what it points at.
	lchown func(path string, uid, gid int) error
	// sleep waits between askings of launchd whether the server has gone.
	sleep func(time.Duration)
	// reach refuses a path the account could not get to, and with run a
	// binary it could not run (reachable).
	reach func(path string, uid, gid int, run bool) error
}

// thisMac is the machine the process is on.
func thisMac() mac {
	return mac{run: runCommand, lchown: os.Lchown, sleep: time.Sleep, reach: reachable}
}

// runCommand runs name with args and waits for it, for commandTimeout at
// most.
func runCommand(name string, args ...string) (result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if ctx.Err() != nil {
		return result{}, fmt.Errorf("running %s: no answer in %s", name, commandTimeout)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return result{output: string(out), code: exit.ExitCode()}, nil
	}
	if err != nil {
		return result{}, fmt.Errorf("running %s: %w", name, err)
	}
	return result{output: string(out)}, nil
}
