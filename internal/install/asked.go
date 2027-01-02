package install

import (
	"slices"
	"sync"
	"time"
)

// Ask is something a page on this computer asks for that only the icon can
// do, since it takes an administrator's leave and a page cannot ask for
// that. The next start of the icon reads it. Empty is nothing.
type Ask string

// AskPair is this computer paired as a till of its own venue, when the
// browser has lost the pairing it had.
const AskPair Ask = "pair"

// Asks lists everything that can be asked for.
func Asks() []Ask { return []Ask{AskPair} }

// Valid reports whether a is something that can be asked for.
func (a Ask) Valid() bool { return slices.Contains(Asks(), a) }

// AskedFor is how long an asking is kept: long enough to find the icon and
// answer the prompt, short enough that one forgotten does not raise a
// prompt at somebody's next start.
const AskedFor = 10 * time.Minute

// Asked is what this computer was last asked for, one thing at a time. It
// is kept in memory alone, so it ends with the server. The zero value is
// nothing asked for.
type Asked struct {
	mu   sync.Mutex
	what Ask
	at   time.Time
}

// Record keeps what was asked for at now, in place of anything before it.
func (a *Asked) Record(what Ask, now time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.what, a.at = what, now
}

// Current is what is asked for at now, or nothing.
func (a *Asked) Current(now time.Time) Ask {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.what == "" || lapsed(now.Sub(a.at), now.Round(0).Sub(a.at.Round(0))) {
		return ""
	}
	return a.what
}

// lapsed reports whether an asking is past its ten minutes, by the time the
// computer has run since or by the clock on its wall. The first stops while
// a Mac sleeps, and would keep an asking overnight under a closed lid; the
// second goes back when the clock is set back.
func lapsed(ran, wall time.Duration) bool { return max(ran, wall) >= AskedFor }

// Clear ends the asking: it was done, or is not wanted.
func (a *Asked) Clear() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.what, a.at = "", time.Time{}
}
