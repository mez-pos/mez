package dirlock

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

// HeldError is a data directory another process holds, and who it is.
type HeldError struct {
	Dir string
	// Holder is who holds it, or nil if that could not be read, and
	// Unread then says why.
	Holder *Holder
	Unread error
	// Wanted is what was refused: empty for the server, or a command.
	Wanted string
	// Now is when it was refused, to say how long the holder has run.
	Now time.Time
	// host is this computer's name, to say whether the holder is on
	// another.
	host string
}

func (e *HeldError) Unwrap() error { return ErrHeld }

func (e *HeldError) Error() string {
	var b strings.Builder
	h := e.Holder
	switch {
	case h == nil:
		fmt.Fprintf(&b, "another mez holds this data directory, %s, and who it is could not be read (%v). ", e.Dir, e.Unread)
	case h.Command != "":
		fmt.Fprintf(&b, "`mez %s` is working on this data directory, %s: %s. ", h.Command, e.Dir, e.details())
	default:
		fmt.Fprintf(&b, "mez is already running on this data directory, %s: %s. ", e.Dir, e.details())
	}

	if e.Wanted == "" {
		b.WriteString("This one has not started, and nothing is changed")
		if h == nil || h.Command == "" {
			// The reason, for whoever meant two servers: one for each
			// till, or another port for the same venue.
			b.WriteString(": two servers on one venue's data each tell only their own screens what is sold, so a kitchen screen on one misses the orders taken on the other, and both write the venue's backup")
		}
		b.WriteString(". ")
	} else {
		fmt.Fprintf(&b, "`mez %s` has not run, and nothing is changed. ", e.Wanted)
	}

	again := "start this again"
	if e.Wanted != "" {
		again = "run this again"
	}
	switch {
	case h == nil:
		fmt.Fprintf(&b, "Stop the mez that is running on it, then %s", again)
	case h.Command != "":
		fmt.Fprintf(&b, "Wait for it to finish, then %s", again)
	default:
		fmt.Fprintf(&b, "%s, then %s", e.stop(), again)
	}
	if e.Wanted == "" {
		b.WriteString(". For a second venue on this computer, give this one a data directory and a port of its own (-data-dir, -listen-addr)")
	}
	return b.String()
}

// elsewhere reports whether the holder is on another computer, sharing
// the directory over the network. A container's name is its own and not
// a computer's.
func (e *HeldError) elsewhere() bool {
	return e.Holder.Service != ServiceContainer && e.Holder.Host != "" && e.host != "" && !strings.EqualFold(e.Holder.Host, e.host)
}

// details is the holder, as much as it wrote of itself.
func (e *HeldError) details() string {
	h := e.Holder
	process := "process " + strconv.Itoa(h.PID)
	switch {
	case h.Service == ServiceContainer && h.Host != "":
		process += " in the container " + h.Host
	case e.elsewhere():
		process += " on " + h.Host
	}
	parts := []string{process}
	if h.Release != "" {
		parts = append(parts, "mez "+h.Release)
	}
	if h.Command == "" {
		switch h.Service {
		case ServiceWindows:
			parts = append(parts, "the Windows service")
		case ServiceSystemd:
			parts = append(parts, "the systemd service")
		case ServiceContainer:
			// Said by the container's name, above.
		default:
			parts = append(parts, "run by hand")
		}
	}
	if !h.Started.IsZero() {
		parts = append(parts, "started "+ago(e.Now.Sub(h.Started)))
	}
	if h.Address != "" {
		parts = append(parts, serving(h.Address))
	}
	return strings.Join(parts, ", ")
}

// stop is how the holding server is stopped, by whoever is refused.
func (e *HeldError) stop() string {
	h := e.Holder
	switch {
	case e.elsewhere():
		return "Stop it on " + h.Host + " first"
	case h.Service == ServiceWindows:
		return "Stop it first, with `mez service stop`"
	case h.Service == ServiceSystemd:
		return "Stop it first, with `sudo systemctl stop mez`"
	case h.Service == ServiceContainer && h.Host != "":
		return "Stop its container first, with `docker compose stop` where it was started, or `docker stop " + h.Host + "` (`podman stop " + h.Host + "` under Podman)"
	case h.Service == ServiceContainer:
		return "Stop its container first, with `docker compose stop` where it was started (or `podman stop` under Podman)"
	default:
		// Double-clicked on Windows it has no window (ADR-745).
		return "Stop it first: Ctrl+C in the window it runs in, or, where it has none, end process " + strconv.Itoa(h.PID)
	}
}

// serving is a bound address as an owner reads it: a port, when the
// server answers on every address this computer has.
func serving(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "serving at " + addr
	}
	if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) {
		return "serving on port " + port
	}
	return "serving at " + addr
}

// ago is how long since, roughly, as a person says it.
func ago(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "a moment ago"
	case d < time.Hour:
		return plural(int(d/time.Minute), "minute") + " ago"
	case d < 48*time.Hour:
		return plural(int(d/time.Hour), "hour") + " ago"
	default:
		return plural(int(d/(24*time.Hour)), "day") + " ago"
	}
}

func plural(n int, unit string) string {
	if n == 1 {
		return "1 " + unit
	}
	return strconv.Itoa(n) + " " + unit + "s"
}
