package main

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/mez-pos/mez/internal/config"
	"github.com/mez-pos/mez/internal/macsvc"
	"github.com/mez-pos/mez/internal/winsvc"
)

// `mez open` on a Mac (ADR-732, 8; ADR-735). What only a Mac can run, open(1),
// osascript and the terminal's question, is in open_darwin.go; what it is
// asked to do is here, built and tested on every system.

// macAppBinary is the server's binary inside the app the package installs
// (ADR-732, 3): what an administrator runs by hand, mez being on no Mac's
// PATH.
const macAppBinary = "/Applications/mez.app/Contents/MacOS/mez"

// macNotSetUp is a Mac where mez is not running and no daemon is set up to
// start it: the package was never installed, or was removed.
const macNotSetUp = "mez is not running on this Mac, and it is not set up to start with it.\n\n" +
	"Run the mez installer again to set it up. Until then, mez does not start by itself."

// macDownHint is what can be done about a daemon not answering. launchd
// starts it when the Mac is turned on and again each time it ends, so one
// that keeps ending says why in its logs, and one stopped by hand is
// started again by a restart or by an administrator. launchd's log is in a
// folder of root's that anyone may read; the server's own are in the data
// directory, which is _mez's alone (ADR-732, 6).
const macDownHint = "The Mac starts mez when it is turned on, and again each time it stops. " +
	"If it keeps stopping, why is in " + macsvc.ErrorLog + ", and an administrator can read more in the logs in " +
	config.MacDataDir + ".\n\n" +
	"If it was stopped by hand, restarting the Mac starts it again, or an administrator can, in Terminal:\n" +
	"sudo " + macAppBinary + " service start"

// awaitDaemon is a Mac's mez not answering (ADR-732, 8). launchd starts the
// daemon when the Mac is turned on and again whenever it ends, and only
// root may ask it to: the till starts nothing, and waits for one that is
// starting. Only a Mac with no daemon set up is said at once, which takes
// launchd's "not found" and no plist both, the plist being a file anyone
// may look for. A question launchd does not answer is a wait, not a
// failure, and so is a daemon it calls stopped (ADR-735, 2), though a
// runner has since seen launchd answer a person who is not root, truly
// (ADR-737): saying "stopped" at once is the owner's to choose.
func (env openEnv) awaitDaemon(stdout io.Writer) error {
	status, err := env.status()
	switch {
	case err != nil:
		fmt.Fprintf(stdout, "  Whether mez is set up to start with this Mac could not be told (%v). Waiting for it...\n", err)
	case status == winsvc.StatusNotInstalled:
		return env.complain(macNotSetUp)
	default:
		fmt.Fprintln(stdout, "  mez is not answering yet. Waiting for it...")
	}
	return nil
}

// Chrome and Edge by their bundle identifiers, so that they are found
// wherever they are installed: Chrome, the one a Mac most likely has, then
// Edge (ADR-732, 8). Safari has no window of its own to give the till.
const (
	macChrome = "com.google.Chrome"
	macEdge   = "com.microsoft.edgemac"
)

var macBrowsers = []string{macChrome, macEdge}

// macBrowserCommands are the arguments to open(1) tried in turn to open the
// till at url: each browser as an app window, then the address alone, for
// the default browser. -n starts the browser anew even when it is running:
// the new one hands its arguments to the one running and ends, where
// without -n a running browser is only brought forward and the till never
// opens. Full screen is kiosk mode, which Edge is told the kind of, as on
// Windows.
func macBrowserCommands(url string, fullscreen bool) [][]string {
	cmds := make([][]string, 0, len(macBrowsers)+1)
	for _, id := range macBrowsers {
		args := []string{"-n", "-b", id, "--args", "--app=" + url, "--start-maximized"}
		if fullscreen {
			args = []string{"-n", "-b", id, "--args", "--app=" + url, "--kiosk"}
			if id == macEdge {
				args = append(args, "--edge-kiosk-type=fullscreen")
			}
		}
		cmds = append(cmds, args)
	}
	return append(cmds, []string{url})
}

// errNotOpened is open(1) refusing a command line, as it does a browser
// that is not installed: the next is tried. Any other failure, open(1) not
// answering in time among them, ends the tries, since a browser slow to
// start may yet open the till, and a second would open it twice.
var errNotOpened = errors.New("open(1) refused it")

// openOnMac opens the till at url with the first of macBrowserCommands
// that open(1), run by run, carries out.
func openOnMac(url string, fullscreen bool, run func(args []string) error) error {
	var err error
	for _, args := range macBrowserCommands(url, fullscreen) {
		if err = run(args); err == nil || !errors.Is(err, errNotOpened) {
			break
		}
	}
	if err != nil {
		return fmt.Errorf("open: the till at %s was not opened in a browser: %w", url, err)
	}
	return nil
}

// macAlertArgs are osascript's arguments for a dialog that says text and
// waits for the person's OK (ADR-732, 8). The text is the script's
// argument, never written into it, so nothing in it is read as
// AppleScript; and it never starts with a dash, which osascript would read
// as its own option. "--" before it would say the same only if osascript
// takes it as getopt does, which is not known (ADR-735). activate brings
// the dialog in front of the browser.
func macAlertArgs(text string) []string {
	if strings.HasPrefix(text, "-") {
		text = "mez: " + text
	}
	return []string{
		"-e", "on run argv",
		"-e", "activate",
		"-e", `display alert "mez" message (item 1 of argv) as warning buttons {"OK"} default button "OK"`,
		"-e", "end run",
		text,
	}
}
