// Package devclock is the simulation's clock: the PC's, moved by a number of
// seconds kept in a file (ADR-538).
//
// Only a binary built with the devclock tag imports it, through
// cmd/mez/devclock_on.go. A release never does, and a test in cmd/mez fails
// if a file without the tag starts to. The package itself carries no tag so
// that the plain `go test ./...` keeps it honest.
//
// The file is best written whole: a new file renamed over the old one, or a
// single write of the few bytes it holds. A read that catches a write
// halfway takes what it found if that moves the clock forward (the final
// value, being larger still, follows within RereadEvery) and refuses it if
// it would move the clock back, saying so in the log.
package devclock

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// EnvVar names the file. Every command of a sim binary reads it, so that the
// server, `mez setup` and `mez pair` agree on the time.
const EnvVar = "MEZ_DEV_CLOCK_FILE"

// RereadEvery is how often the file is looked at again. A script that moves
// the clock waits this long before it counts on the server having seen it.
const RereadEvery = 100 * time.Millisecond

// maxOffset keeps the seconds inside what a time.Duration holds (about 292
// years) with room to spare. A simulation needs days, not centuries.
const maxOffset = 100 * 365 * 24 * time.Hour

// ErrNotLoopback is a moved clock asked to serve where another device could
// reach it.
var ErrNotLoopback = errors.New("a moved clock is served on this computer only")

// Options says where the clock is kept and how to read it.
type Options struct {
	// Path is the file of seconds ahead of the PC's clock.
	Path string
	// Real is the PC's clock. Nil is time.Now.
	Real func() time.Time
	// Every is how often the file is read again. Zero is RereadEvery.
	Every time.Duration
	// Log is told when the file is refused or cannot be read. Nil discards.
	Log *slog.Logger
}

// Clock is the PC's clock plus the offset in the file. It never goes back:
// an offset smaller than the one it holds is refused and said once.
type Clock struct {
	path  string
	real  func() time.Time
	every time.Duration
	log   *slog.Logger

	mu        sync.Mutex
	offset    time.Duration
	readAt    time.Time
	refused   string // the last value refused, so it is said once
	unreadErr string // the last read error, so it is said once
}

// Open reads the file once, and fails if it is not there or does not hold a
// whole number of seconds: a simulation that thinks it moved the clock and
// did not would check a day against the wrong date.
func Open(o Options) (*Clock, error) {
	if strings.TrimSpace(o.Path) == "" {
		return nil, fmt.Errorf("devclock: %s is empty", EnvVar)
	}
	c := &Clock{path: o.Path, real: o.Real, every: o.Every, log: o.Log}
	if c.real == nil {
		c.real = time.Now
	}
	if c.every <= 0 {
		c.every = RereadEvery
	}
	if c.log == nil {
		c.log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	offset, _, err := readOffset(c.path)
	if err != nil {
		return nil, err
	}
	c.offset = offset
	c.readAt = c.real()
	return c, nil
}

// Now is the PC's clock moved by the file.
func (c *Clock) Now() time.Time {
	real := c.real()
	c.mu.Lock()
	defer c.mu.Unlock()
	if real.Sub(c.readAt) >= c.every || real.Before(c.readAt) {
		c.readAt = real
		c.reread()
	}
	return real.Add(c.offset)
}

// Offset is how far ahead of the PC's clock the venue is now.
func (c *Clock) Offset() time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.offset
}

// Path is the file the clock is read from.
func (c *Clock) Path() string { return c.path }

// reread takes a new offset from the file if it moves the clock forward or
// leaves it where it is. Called with mu held.
func (c *Clock) reread() {
	offset, raw, err := readOffset(c.path)
	if err != nil {
		// Halfway through a script writing it, the file can be empty for a
		// moment. The clock stays where it was; a lasting fault is said once.
		if msg := err.Error(); msg != c.unreadErr {
			c.unreadErr = msg
			c.log.Warn("the moved clock's file cannot be read: the clock stays where it was", "error", err, "offset", c.offset.String())
		}
		return
	}
	c.unreadErr = ""
	if offset < c.offset {
		if raw != c.refused {
			c.refused = raw
			c.log.Warn("the moved clock does not go back: the file's offset is refused", "file", c.path, "refused", offset.String(), "offset", c.offset.String())
		}
		return
	}
	c.refused = ""
	c.offset = offset
}

// readOffset reads whole seconds from path. raw is the text as found, for
// saying a refusal once.
func readOffset(path string) (time.Duration, string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, "", fmt.Errorf("devclock: reading %s: %w", path, err)
	}
	raw := strings.TrimSpace(string(b))
	if raw == "" {
		return 0, "", fmt.Errorf("devclock: %s is empty: it holds the seconds the clock is ahead, such as 86400", path)
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, raw, fmt.Errorf("devclock: %s holds %q, not a whole number of seconds", path, raw)
	}
	if limit := int64(maxOffset / time.Second); n > limit || n < -limit {
		return 0, raw, fmt.Errorf("devclock: %s holds %d seconds, more than a hundred years", path, n)
	}
	return time.Duration(n) * time.Second, raw, nil
}

// ServeOn checks that addr, a server's listen address, can only be reached
// from this computer: a loopback address, written as one. The wildcard
// (":7801", "0.0.0.0:7801"), a LAN address and any name are refused, the
// name localhost too, since what a name means is the hosts file's to say.
func ServeOn(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("devclock: listen address %q is not host:port: %w", addr, err)
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	if host == "" {
		host = "every address"
	}
	return fmt.Errorf("%w: listen_addr %q listens on %s; use 127.0.0.1:<port>, or unset %s", ErrNotLoopback, addr, host, EnvVar)
}
