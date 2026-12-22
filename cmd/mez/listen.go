package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"syscall"
	"time"
)

// How long the server waits for an address of this computer's that it does
// not have yet, and how often it tries. A Windows service starts before the
// network is up, and a listen_addr naming the wifi's own address cannot be
// bound until it is (ADR-366); two minutes outlasts any DHCP lease that is
// coming at all.
const (
	listenPatience = 2 * time.Minute
	listenPause    = 2 * time.Second
)

// portPause is how often a port that is taken is tried again, where it is
// waited for at all (portPatience, by system).
const portPause = 100 * time.Millisecond

// listenAlone binds addr with the port kept to this program, where the
// system lets another program share it otherwise (keepPort, ADR-746).
func listenAlone(addr string) (net.Listener, error) {
	lc := net.ListenConfig{Control: keepPort}
	return lc.Listen(context.Background(), "tcp", addr)
}

// bindPatiently binds addr. An address this computer does not have yet is
// waited for, up to patience. A port that is taken is waited for only as
// long as held, which is short and by system: a port kept to one program is
// not always free the moment its last holder lets go, and the last holder is
// most often this server, stopping to start again. Anything else, and a port
// still taken after that, is refused, since waiting would not mend it.
func bindPatiently(ctx context.Context, log *slog.Logger, addr string, patience, pause, held time.Duration) (net.Listener, error) {
	start := time.Now()
	// The port's wait is counted from when it is first found taken: after a
	// wait for the network it has not begun.
	var takenAt time.Time
	said := false
	for {
		l, err := listenAlone(addr)
		if err == nil {
			return l, nil
		}
		if portTaken(err) && takenAt.IsZero() {
			takenAt = time.Now()
		}
		wait := pause
		switch {
		case addrNotAvailable(err) && time.Since(start) < patience:
			if !said {
				// Once at Warn, which reaches the event log, and no more:
				// a line every two seconds for two minutes says nothing new.
				log.Warn("the listen address is not on this computer yet: waiting for the network", "listen_addr", addr, "error", err)
				said = true
			}
		case portTaken(err) && time.Since(takenAt) < held:
			wait = portPause
		case portTaken(err):
			return nil, fmt.Errorf("listening on %s: another program on this computer has the port, or the system keeps it for something else: %w", addr, err)
		default:
			return nil, fmt.Errorf("listening on %s: %w", addr, err)
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("listening on %s: %w", addr, ctx.Err())
		case <-time.After(wait):
		}
	}
}

// wsaAddrNotAvailable is Winsock's EADDRNOTAVAIL, "the requested address is
// not valid in its context". Go's syscall names EADDRNOTAVAIL on Windows
// too, but as a number of its own that no bind ever answers with.
const wsaAddrNotAvailable syscall.Errno = 10049

// Winsock's two answers for a port another socket has: WSAEADDRINUSE, "only
// one usage of each socket address", and WSAEACCES, "forbidden by its access
// permissions", which is the answer when the other socket keeps the port to
// itself, and for a port Windows has set aside.
const (
	wsaAddrInUse syscall.Errno = 10048
	wsaAccess    syscall.Errno = 10013
)

// portTaken reports whether a bind failed because the port is not free.
func portTaken(err error) bool {
	var errno syscall.Errno
	return errors.As(err, &errno) && (errno == syscall.EADDRINUSE || errno == wsaAddrInUse || errno == wsaAccess)
}

// addrNotAvailable reports whether a bind failed because the address is not
// one of this computer's.
func addrNotAvailable(err error) bool {
	var errno syscall.Errno
	return errors.As(err, &errno) && (errno == syscall.EADDRNOTAVAIL || errno == wsaAddrNotAvailable)
}
