package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/mez-pos/mez/internal/config"
	"github.com/mez-pos/mez/internal/macsvc"
	"github.com/mez-pos/mez/internal/winsvc"
)

// macInstallUsage is install's short form on a Mac, which has no -user.
const macInstallUsage = "mez service install [server flags]"

const macServiceUsage = `mez service: run mez as a daemon that starts with the Mac

  mez service install [server flags]
        install the daemon: launchd starts it with the Mac, before anyone
        signs in, and again whenever it ends. The server flags (-data-dir,
        -config, -listen-addr ...) are the ones mez itself takes, and the
        daemon starts with them. It runs as ` + macsvc.Account + `, an account of its
        own, made if it is not there and given the data directory.
  mez service uninstall   stop the daemon and remove it; the data stays
  mez service start       start it now
  mez service stop        stop it, letting requests in flight finish
  mez service status      say whether it is installed and running

install, uninstall, start and stop need sudo in front of them.
`

// statusBetweenStarts is a daemon launchd has loaded and starts again
// within seconds: a server that cannot start is here between each try. Not
// "stopped", so a stop still unloads it, and an upgrade's stop and install
// go through (ADR-734, 4).
const statusBetweenStarts winsvc.Status = "between starts: launchd starts it again within seconds, and if it keeps ending, why is in " + macsvc.ErrorLog

var macWords = serviceWords{
	starting: "  The mez service is starting. If the till does not open, what mez said is in " +
		macsvc.ErrorLog + " and in logs in its data directory, " + config.MacDataDir + " for the app.",
	install: "sudo mez service install",
	// A refusal is never an administrator's terminal there: anyone not
	// root was turned away before launchd was asked.
	refused: func(err error) error { return err },
}

// macServiceCommand is `mez service` on a Mac: the server as a LaunchDaemon
// under an account of its own (ADR-732, 4 and 5; ADR-734).
func macServiceCommand(action string, rest []string, stdout io.Writer, env serviceEnv) error {
	if action == "run" {
		return serviceUsageError(`unknown action "run": on a Mac launchd starts mez itself`)
	}
	// Anyone may ask after it. The rest changes what the Mac starts, and
	// launchctl's own refusal says "Operation not permitted" and no more.
	if action != "status" && !env.root() {
		return &refusal{command: "mez service " + action, reason: "only root may change what the Mac starts: run it again with sudo in front of it"}
	}
	if action == "install" {
		return installMacService(rest, stdout, env)
	}
	if len(rest) > 0 {
		return &usageError{command: "mez service " + action, problem: fmt.Sprintf("unexpected argument %q: it takes nothing after it", rest[0]), help: "mez service -h"}
	}
	return controlService(action, env.daemon(macsvc.Options{}), stdout, macWords)
}

// installMacService installs the daemon to start the server with the flags
// given, the data directory said in full among them.
func installMacService(args []string, stdout io.Writer, env serviceEnv) error {
	user, server, err := installArgs(args, env.cwd)
	if err != nil {
		return macUsage(err)
	}
	if user != "" {
		return &usageError{command: "mez service install", problem: "-user is for Windows: on a Mac the service runs as " + macsvc.Account + ", an account of its own", usage: macInstallUsage, help: "mez service -h"}
	}
	dataDir, err := checkServerFlags(server, stdout, env)
	if err != nil {
		return macUsage(err)
	}
	// launchd starts the server in its data directory: one not said in
	// full would be looked for again inside itself.
	if !filepath.IsAbs(dataDir) {
		dataDir = filepath.Join(env.cwd, dataDir)
	}
	program, err := env.executable()
	if err != nil {
		return fmt.Errorf("service install: finding this binary: %w", err)
	}

	// The file the server will read, named or not, is given to the
	// account: left root's and shut, it would fail every start.
	configFile := flagValue(server, "config")
	if configFile == "" {
		configFile = config.DefaultFile(filepath.Dir(program), env.goos)
	}

	svc := env.daemon(macsvc.Options{
		Program:    program,
		Arguments:  withDataDir(server, dataDir),
		DataDir:    dataDir,
		ConfigFile: configFile,
	})
	if err := svc.Install(); err != nil {
		if errors.Is(err, macsvc.ErrLoaded) {
			return &refusal{command: "mez service install", reason: "the mez service is running: stop it first with sudo mez service stop, then install it again", err: err}
		}
		return err
	}
	fmt.Fprintf(stdout, "  The mez service is installed, running as %s, with its data in %s.\n", macsvc.Account, dataDir)
	fmt.Fprintln(stdout, "  It starts with the Mac. Start it now with: sudo mez service start")
	return nil
}

// withDataDir is the server's flags with the data directory added in full
// when they do not name one: the default, or a bare binary's ./data.
func withDataDir(server []string, dataDir string) []string {
	if flagValue(server, "data-dir") != "" {
		return server
	}
	return append(slices.Clone(server), "-data-dir", dataDir)
}

// flagValue is the value installArgs gave the flag name, which it always
// writes as "-name" and its value apart, or "".
func flagValue(server []string, name string) string {
	for i := 0; i+1 < len(server); i++ {
		if server[i] == "-"+name {
			return server[i+1]
		}
	}
	return ""
}

// macUsage gives a usage error from install the Mac's short form.
func macUsage(err error) error {
	var usage *usageError
	if errors.As(err, &usage) && usage.command == "mez service install" {
		usage.usage = macInstallUsage
	}
	return err
}

// thisBinary is the running binary, a link to it followed: the daemon runs
// the one inside mez.app, not a link in /usr/local/bin a person may take
// away.
func thisBinary() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

// macDaemon is the Mac's daemon as `mez service` drives it, its states said
// as Windows' are.
type macDaemon struct{ *macsvc.Service }

func (d macDaemon) Status() (winsvc.Status, error) {
	st, err := d.Service.Status()
	if err != nil {
		return "", err
	}
	return asServiceStatus(st)
}

// asServiceStatus is launchd's state as controlService reads one. A state
// it has no word for is an error, not a guess.
func asServiceStatus(st macsvc.Status) (winsvc.Status, error) {
	switch st {
	case macsvc.StatusRunning:
		return winsvc.StatusRunning, nil
	case macsvc.StatusWaiting:
		return statusBetweenStarts, nil
	case macsvc.StatusStopped:
		return winsvc.StatusStopped, nil
	case macsvc.StatusNotInstalled:
		return winsvc.StatusNotInstalled, nil
	}
	return "", fmt.Errorf("asking after the service: launchd's state %q is not one mez knows", st)
}
