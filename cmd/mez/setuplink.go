package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"time"

	"github.com/mez-pos/mez/internal/config"
	"github.com/mez-pos/mez/internal/dirlock"
	"github.com/mez-pos/mez/internal/logging"
	"github.com/mez-pos/mez/internal/service/firstrun"
)

// runSetupLink is `mez setup-link`: the address that opens mez in a browser
// on this machine, with the setup token in it while the venue is still to
// be made (ADR-270).
//
// It prints one line and nothing else, because the installer reads it and
// opens what it says. Being able to run it is the proof the token stands
// for: it reads a file only an administrator and the service's account can.
// With a venue already there, or a server that has not started yet, there
// is no token and the address is the plain one.
func runSetupLink(args []string, stdout io.Writer) error {
	var dataDir string
	set := flag.NewFlagSet("mez setup-link", flag.ContinueOnError)
	set.SetOutput(stdout)
	set.StringVar(&dataDir, "data-dir", "", "directory holding the database (default: as the server resolves it)")
	if err := parseCommandFlags(set, args); err != nil {
		return err
	}
	var shared []string
	if dataDir != "" {
		shared = append(shared, "-data-dir", dataDir)
	}
	cfg, err := config.LoadArgs(shared)
	if err != nil {
		return err
	}
	addr, err := serverAddr(cfg)
	if err != nil {
		return fmt.Errorf("setup-link: %w", err)
	}
	base, err := localURL(addr)
	if err != nil {
		return fmt.Errorf("setup-link: %w", err)
	}
	token, err := firstrun.ReadToken(cfg.DataDir)
	switch {
	case errors.Is(err, firstrun.ErrNoToken):
		fmt.Fprintln(stdout, base)
	case err != nil:
		return fmt.Errorf("setup-link: %w", err)
	default:
		fmt.Fprintln(stdout, firstrun.SetupLink(base, token))
	}
	return nil
}

// serverAddr is where the server for cfg's data directory serves: the
// address a running one wrote in the directory's lock, which is the port it
// was given by flag as well, or, with none running, the one config.toml and
// the environment give. This command takes no -listen-addr of its own, and
// printed 7777 for a server started on 8080 (ES-7).
func serverAddr(cfg config.Config) (string, error) {
	addr, err := dirlock.Address(cfg.DataDir)
	switch {
	case errors.Is(err, fs.ErrPermission):
		// An account that may not read the lock, a member of the
		// service's group on Linux, is told the settings' port, as it was
		// before the lock was read; the token's own read says the rest.
		return cfg.ListenAddr, nil
	case err != nil:
		return "", err
	case addr == "":
		return cfg.ListenAddr, nil
	}
	return addr, nil
}

// localURL is where a browser on this machine opens a server listening on
// listenAddr. It is always localhost: the wizard is refused at any other
// name (ADR-266).
func localURL(listenAddr string) (string, error) {
	_, port, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return "", fmt.Errorf("listen address %q: %w", listenAddr, err)
	}
	if port == "80" {
		return "http://localhost", nil
	}
	return "http://" + net.JoinHostPort("localhost", port), nil
}

// tillAddress is where the server listening there opens on this computer:
// the till, or the setup link while there is no venue yet (ADR-745).
func tillAddress(listening, dataDir string, setupNeeded bool) (string, error) {
	base, err := localURL(listening)
	if err != nil || !setupNeeded {
		return base, err
	}
	token, err := firstrun.ReadToken(dataDir)
	if err != nil {
		return "", fmt.Errorf("reading the setup link: %w", err)
	}
	return firstrun.SetupLink(base, token), nil
}

// setupTokenFor is the setup token in dataDir, for a browser about to open
// base: only where the server at base is the one that holds dataDir now, as
// its lock says. What answers on the port may be another program, started
// by any account of this computer while mez was not running, saying that no
// venue is made to be handed the token (ADR-270, ADR-745).
func setupTokenFor(base, dataDir string) (string, error) {
	token, err := firstrun.ReadToken(dataDir)
	if err != nil {
		return "", err
	}
	// Taken to ask, not read: a server killed leaves its record behind.
	held, err := dirlock.Take(dataDir, dirlock.Holder{Command: "open"}, time.Now())
	if err == nil {
		_ = held.Release()
		return "", errNotServedHere
	}
	var refused *dirlock.HeldError
	if !errors.As(err, &refused) {
		return "", err
	}
	if refused.Holder == nil || refused.Holder.Address == "" {
		return "", errNotServedHere
	}
	if at, err := localURL(refused.Holder.Address); err != nil || at != base {
		return "", errNotServedHere
	}
	return token, nil
}

// errNotServedHere is an address the data directory's own server is not at.
var errNotServedHere = errors.New("the server holding this data directory does not serve there")

// announceSetupLink tells the person who started the server in a terminal
// where to set the venue up. Only a terminal: under a service there is
// nobody reading, and written to a file or a container's log the token
// would be kept where the data directory's permissions do not reach.
// listening is the address the server bound, its port as it is.
func announceSetupLink(stdout io.Writer, listening, dataDir string, token *firstrun.Token) {
	if !logging.IsTerminal(stdout) {
		return
	}
	base, err := localURL(listening)
	if err != nil {
		return
	}
	value, err := firstrun.ReadToken(dataDir)
	if err != nil || !token.Valid(value) {
		return
	}
	fmt.Fprintf(stdout, "\nThis machine has no venue yet. To set it up, open this in a browser on this computer:\n\n  %s\n\n", firstrun.SetupLink(base, value))
}
