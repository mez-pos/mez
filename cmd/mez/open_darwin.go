//go:build darwin

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

// openerTimeout bounds open(1), which answers once the browser is started.
// A dialog has none: it waits for the person, as Windows' box does.
const openerTimeout = 30 * time.Second

// openBrowser opens the till at url: a window of its own in Chrome or Edge,
// the default browser where neither is installed (ADR-732, 8).
func openBrowser(url string, fullscreen bool) error {
	return openOnMac(url, fullscreen, runOpener)
}

// runOpener runs open(1) with args. A refusal, as for a browser not
// installed, is errNotOpened with what open(1) said; open(1) not answering
// in time is not, so that no second browser is tried behind a slow one.
func runOpener(args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), openerTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/usr/bin/open", args...).CombinedOutput()
	if ctx.Err() != nil {
		return fmt.Errorf("open(1) did not answer in %s", openerTimeout)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return fmt.Errorf("%w: %v: %s", errNotOpened, err, strings.TrimSpace(string(out)))
	}
	return err
}

// alertBox shows text in a dialog the person must dismiss. A dialog that
// cannot be shown (no one signed in at the screen) leaves the error printed,
// as it always is.
func alertBox(text string) {
	cmd := exec.Command("/usr/bin/osascript", macAlertArgs(text)...)
	cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
	_ = cmd.Run()
}

// noConsole reports whether nobody reads what this process prints: its
// errors go to no terminal, as when the app runs it, which macOS starts
// with what it prints thrown away. A failure is then a dialog (ADR-731).
func noConsole() bool {
	_, err := unix.IoctlGetTermios(int(os.Stderr.Fd()), unix.TIOCGETA)
	return err != nil
}
