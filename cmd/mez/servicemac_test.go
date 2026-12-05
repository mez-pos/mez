package main

import (
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/config"
	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/macsvc"
	"github.com/mez-pos/mez/internal/winsvc"
)

// macBinary is the binary inside the app, as the package installs it.
const macBinary = "/Applications/mez.app/Contents/MacOS/mez"

// fakeMacEnv is a Mac with ctl as its launchd, the person at it root.
// described is filled with what the daemon was described as. The data
// directory the flags name is defaultData unless they name one.
func fakeMacEnv(t *testing.T, ctl *fakeControl, described *macsvc.Options, defaultData string) serviceEnv {
	t.Helper()
	env := fakeEnv(t, ctl, nil)
	env.goos = "darwin"
	env.check = func(args []string) (string, error) {
		if dir := flagValue(args, "data-dir"); dir != "" {
			return dir, nil
		}
		return defaultData, nil
	}
	env.control = func(winsvc.Options) (serviceControl, error) {
		t.Error("Windows' service manager was asked, on a Mac")
		return ctl, nil
	}
	env.root = func() bool { return true }
	env.executable = func() (string, error) { return macBinary, nil }
	env.daemon = func(o macsvc.Options) serviceControl {
		if described != nil {
			*described = o
		}
		return ctl
	}
	return env
}

func TestMacServiceActions(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		status    winsvc.Status
		wantCalls []string
		wantOut   string
		wantErr   string
	}{
		{"status of a running daemon", []string{"status"}, winsvc.StatusRunning, nil, "The mez service is running.", ""},
		{"status with none installed", []string{"status"}, winsvc.StatusNotInstalled, nil, "is not installed", ""},
		// Where to look is the data directory's, not Windows' event log.
		{"start", []string{"start"}, winsvc.StatusStopped, []string{"start"}, "launchd.log", ""},
		{"start when running asks nothing", []string{"start"}, winsvc.StatusRunning, nil, "already running", ""},
		{"start with none installed says sudo", []string{"start"}, winsvc.StatusNotInstalled, nil, "", "run `sudo mez service install` first"},
		{"stop", []string{"stop"}, winsvc.StatusRunning, []string{"stop"}, "is stopped", ""},
		{"uninstall stops a running daemon first", []string{"uninstall"}, winsvc.StatusRunning, []string{"stop", "uninstall"}, "data is untouched", ""},
		{"uninstall a stopped daemon", []string{"uninstall"}, winsvc.StatusStopped, []string{"uninstall"}, "is removed", ""},
		// A server that cannot start is between starts at most moments:
		// a stop must unload it, or launchd starts it again for ever and an
		// upgrade's install is refused.
		{"status between starts says where to look", []string{"status"}, statusBetweenStarts, nil, "launchd.log", ""},
		{"stop between starts unloads it", []string{"stop"}, statusBetweenStarts, []string{"stop"}, "is stopped", ""},
		{"start between starts starts it now", []string{"start"}, statusBetweenStarts, []string{"start"}, "is starting", ""},
		{"uninstall between starts stops it first", []string{"uninstall"}, statusBetweenStarts, []string{"stop", "uninstall"}, "is removed", ""},
		{"an argument too many", []string{"stop", "now"}, winsvc.StatusRunning, nil, "", `unexpected argument "now"`},
		// launchd runs the binary as it is: there is no service run.
		{"run is Windows' alone", []string{"run"}, winsvc.StatusRunning, nil, "", "launchd starts mez itself"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctl := &fakeControl{status: tt.status}
			var out strings.Builder

			err := serviceCommand(tt.args, &out, fakeMacEnv(t, ctl, nil, t.TempDir()))

			if tt.wantErr == "" && err != nil {
				t.Fatalf("err = %v, want none", err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Fatalf("err = %v, want %q in it", err, tt.wantErr)
			}
			if !slices.Equal(ctl.calls, tt.wantCalls) {
				t.Errorf("launchd was asked %v, want %v", ctl.calls, tt.wantCalls)
			}
			if !strings.Contains(out.String(), tt.wantOut) {
				t.Errorf("printed %q, want %q in it", out.String(), tt.wantOut)
			}
		})
	}
}

// TestMacServiceNeedsRoot: every action but status is refused to anyone but
// root, in words that say sudo, before launchd or the account is touched.
// launchctl's own refusal is "Operation not permitted" and no more.
func TestMacServiceNeedsRoot(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"install", []string{"install"}},
		{"install with flags", []string{"install", "-listen-addr", ":8080"}},
		{"uninstall", []string{"uninstall"}},
		{"start", []string{"start"}},
		{"stop", []string{"stop"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctl := &fakeControl{status: winsvc.StatusStopped}
			env := fakeMacEnv(t, ctl, nil, t.TempDir())
			env.root = func() bool { return false }
			described := false
			env.daemon = func(macsvc.Options) serviceControl { described = true; return ctl }
			var out strings.Builder

			err := serviceCommand(tt.args, &out, env)

			var refused *refusal
			if !errors.As(err, &refused) {
				t.Fatalf("err = %v, want a refusal", err)
			}
			if !strings.Contains(err.Error(), "sudo") || !strings.Contains(err.Error(), "only root") {
				t.Errorf("err = %q, want it to say only root may, and sudo", err)
			}
			if described || len(ctl.calls) > 0 {
				t.Errorf("launchd was asked %v (described %v), want nothing", ctl.calls, described)
			}
		})
	}
}

// TestMacServiceStatusIsAnyones: a person who is not root may ask.
func TestMacServiceStatusIsAnyones(t *testing.T) {
	env := fakeMacEnv(t, &fakeControl{status: winsvc.StatusRunning}, nil, t.TempDir())
	env.root = func() bool { return false }
	var out strings.Builder

	if err := serviceCommand([]string{"status"}, &out, env); err != nil {
		t.Fatalf("status: %v", err)
	}
	if !strings.Contains(out.String(), "running") {
		t.Errorf("printed %q, want it running", out.String())
	}
}

// TestMacServiceInstall: the daemon runs this binary with the flags given,
// their paths in full, and the data directory said in full whether or not
// a flag named it.
func TestMacServiceInstall(t *testing.T) {
	cwd := t.TempDir()
	appData := filepath.Join(t.TempDir(), "Application Support", "mez")
	// The file the app reads when none is named, given to the account so
	// the server can read it.
	appConfig := config.DefaultFile(filepath.Dir(macBinary), "darwin")

	tests := []struct {
		name        string
		args        []string
		defaultData string
		wantArgs    []string
		wantData    string
		wantConfig  string
	}{
		{
			// The package's own: the binary inside the app, its data in
			// the Library (ADR-732, 6), said in the plist all the same.
			name:        "nothing given",
			args:        []string{"install"},
			defaultData: appData,
			wantArgs:    []string{"-data-dir", appData},
			wantData:    appData,
			wantConfig:  appConfig,
		},
		{
			// A bare binary's default is ./data: in full, or launchd would
			// look for it inside itself.
			name:        "a bare binary's default",
			args:        []string{"install"},
			defaultData: "data",
			wantArgs:    []string{"-data-dir", filepath.Join(cwd, "data")},
			wantData:    filepath.Join(cwd, "data"),
			wantConfig:  appConfig,
		},
		{
			name:        "a data directory given, not in full",
			args:        []string{"install", "-data-dir", "venue"},
			defaultData: appData,
			wantArgs:    []string{"-data-dir", filepath.Join(cwd, "venue")},
			wantData:    filepath.Join(cwd, "venue"),
			wantConfig:  appConfig,
		},
		{
			name:        "flags of its own and a config file",
			args:        []string{"install", "-listen-addr", ":8080", "--config=mez.toml"},
			defaultData: appData,
			wantArgs:    []string{"-listen-addr", ":8080", "-config", filepath.Join(cwd, "mez.toml"), "-data-dir", appData},
			wantData:    appData,
			wantConfig:  filepath.Join(cwd, "mez.toml"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctl := &fakeControl{status: winsvc.StatusNotInstalled}
			var described macsvc.Options
			env := fakeMacEnv(t, ctl, &described, tt.defaultData)
			env.cwd = cwd
			var out strings.Builder

			if err := serviceCommand(tt.args, &out, env); err != nil {
				t.Fatalf("install: %v", err)
			}

			if described.Program != macBinary {
				t.Errorf("the daemon runs %q, want %q", described.Program, macBinary)
			}
			if !slices.Equal(described.Arguments, tt.wantArgs) {
				t.Errorf("the daemon starts with %q, want %q", described.Arguments, tt.wantArgs)
			}
			if described.DataDir != tt.wantData {
				t.Errorf("the data directory given is %q, want %q", described.DataDir, tt.wantData)
			}
			if described.ConfigFile != tt.wantConfig {
				t.Errorf("the config file given is %q, want %q", described.ConfigFile, tt.wantConfig)
			}
			if !slices.Equal(ctl.calls, []string{"install"}) {
				t.Errorf("launchd was asked %v, want only install", ctl.calls)
			}
			for _, want := range []string{"running as _mez", tt.wantData, "sudo mez service start"} {
				if !strings.Contains(out.String(), want) {
					t.Errorf("printed %q, want %q in it", out.String(), want)
				}
			}
		})
	}
}

// TestMacServiceInstallRefuses: each install that is turned away, in words
// for a Mac.
func TestMacServiceInstallRefuses(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		fail      error
		wantErr   string
		wantUsage bool
	}{
		{
			// It runs as an account of its own, never root (ADR-732, 5).
			name:      "an account asked for",
			args:      []string{"install", "-user", "root"},
			wantErr:   "-user is for Windows",
			wantUsage: true,
		},
		{
			name:      "a flag with no value",
			args:      []string{"install", "-data-dir"},
			wantErr:   "-data-dir needs a value",
			wantUsage: true,
		},
		{
			name:    "a daemon running",
			args:    []string{"install"},
			fail:    fmt.Errorf("installing the service: %w", macsvc.ErrLoaded),
			wantErr: "stop it first with sudo mez service stop",
		},
		{
			name:    "a refusal of the Mac's own",
			args:    []string{"install"},
			fail:    errors.New("installing the service: making /Groups/_mez: dscl -create ended with code 40"),
			wantErr: "making /Groups/_mez",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctl := &fakeControl{status: winsvc.StatusNotInstalled, fail: tt.fail}
			var out strings.Builder

			err := serviceCommand(tt.args, &out, fakeMacEnv(t, ctl, nil, t.TempDir()))

			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %v, want %q in it", err, tt.wantErr)
			}
			if !tt.wantUsage {
				return
			}
			var usage *usageError
			if !errors.As(err, &usage) {
				t.Fatalf("err = %v, want a usage error", err)
			}
			if usage.usage != macInstallUsage {
				t.Errorf("usage = %q, want the Mac's, %q, with no -user in it", usage.usage, macInstallUsage)
			}
			if len(ctl.calls) > 0 {
				t.Errorf("launchd was asked %v, want nothing", ctl.calls)
			}
		})
	}
}

// TestMacServiceHelp: -h on a Mac is the Mac's: launchd, the account, sudo.
func TestMacServiceHelp(t *testing.T) {
	var out strings.Builder

	err := serviceCommand([]string{"-h"}, &out, fakeMacEnv(t, &fakeControl{}, nil, t.TempDir()))

	if !errors.Is(err, flag.ErrHelp) {
		t.Errorf("-h: err = %v, want flag.ErrHelp", err)
	}
	for _, want := range []string{"starts with the Mac", "_mez", "sudo"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("-h printed %q, want %q in it", out.String(), want)
		}
	}
	if strings.Contains(out.String(), "Administrator") || strings.Contains(out.String(), "-user") {
		t.Errorf("-h printed %q: Windows' words, on a Mac", out.String())
	}
}

func TestAsServiceStatus(t *testing.T) {
	tests := []struct {
		mac     macsvc.Status
		want    winsvc.Status
		wantErr bool
	}{
		{macsvc.StatusRunning, winsvc.StatusRunning, false},
		{macsvc.StatusWaiting, statusBetweenStarts, false},
		{macsvc.StatusStopped, winsvc.StatusStopped, false},
		{macsvc.StatusNotInstalled, winsvc.StatusNotInstalled, false},
		{"spawn scheduled", "", true},
	}

	for _, tt := range tests {
		t.Run(string(tt.mac), func(t *testing.T) {
			got, err := asServiceStatus(tt.mac)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, want an error: %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("status = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestTheVenueFileIsTheDatabase: a Mac's install tells a folder that holds
// a venue by the database's name, which macsvc keeps without importing db.
func TestTheVenueFileIsTheDatabase(t *testing.T) {
	if macsvc.VenueFile != db.FileName {
		t.Errorf("macsvc.VenueFile = %q, want the database's name, %q", macsvc.VenueFile, db.FileName)
	}
}
