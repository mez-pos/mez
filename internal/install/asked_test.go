package install

import (
	"testing"
	"time"
)

// TestAskedLastsTenMinutes: what was asked for is there until ten minutes
// are up, and not a second less or more.
func TestAskedLastsTenMinutes(t *testing.T) {
	at := time.Date(2027, 1, 2, 9, 0, 0, 0, time.UTC)
	tests := []struct {
		name  string
		after time.Duration
		want  Ask
	}{
		{"at once", 0, AskPair},
		{"a second before ten minutes", 10*time.Minute - time.Second, AskPair},
		{"at ten minutes", 10 * time.Minute, ""},
		{"an hour on", time.Hour, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var a Asked
			a.Record(AskPair, at)
			if got := a.Current(at.Add(tt.after)); got != tt.want {
				t.Errorf("Current after %s = %q, want %q", tt.after, got, tt.want)
			}
		})
	}
}

// TestAskedLapsesByEitherClock: a computer asleep runs no time and its wall
// clock goes on; a clock set back does the other. Either ends an asking.
func TestAskedLapsesByEitherClock(t *testing.T) {
	tests := []struct {
		name      string
		ran, wall time.Duration
		want      bool
	}{
		{"both under", 9 * time.Minute, 9 * time.Minute, false},
		{"asleep overnight", time.Minute, 12 * time.Hour, true},
		{"the clock set back an hour", 10 * time.Minute, -50 * time.Minute, true},
		{"the clock set back, under ten minutes", 9 * time.Minute, -51 * time.Minute, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := lapsed(tt.ran, tt.wall); got != tt.want {
				t.Errorf("lapsed(%s, %s) = %v, want %v", tt.ran, tt.wall, got, tt.want)
			}
		})
	}
}

func TestAskedIsOneAtATime(t *testing.T) {
	at := time.Date(2027, 1, 2, 9, 0, 0, 0, time.UTC)
	var a Asked
	if got := a.Current(at); got != "" {
		t.Errorf("nothing asked for, and Current = %q", got)
	}

	// A second asking replaces the first, its ten minutes its own.
	a.Record(AskPair, at)
	a.Record(AskPair, at.Add(9*time.Minute))
	if got := a.Current(at.Add(18 * time.Minute)); got != AskPair {
		t.Errorf("nine minutes after the second asking = %q, want %q", got, AskPair)
	}

	a.Clear()
	if got := a.Current(at.Add(9 * time.Minute)); got != "" {
		t.Errorf("cleared, and Current = %q", got)
	}
}

func TestAskValid(t *testing.T) {
	for _, a := range Asks() {
		if !a.Valid() {
			t.Errorf("%q is one of Asks and not valid", a)
		}
	}
	for _, a := range []Ask{"", "PAIR", "unpair"} {
		if a.Valid() {
			t.Errorf("%q is valid", a)
		}
	}
}
