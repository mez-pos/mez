package kitchen

import "fmt"

// Timing is when a station's ticket asks for attention (Phase 19 Task 13c1,
// ADR-447): Waiting from WarnMinutes after it was sent, Late from
// LateMinutes. Each station keeps its own: a coffee is late long before a
// biryani is.
type Timing struct {
	WarnMinutes int64
	LateMinutes int64
}

// MaxTimingMinutes is the latest a station may call a ticket late: four
// hours, past which a ticket on the board is forgotten, not slow.
const MaxTimingMinutes = 240

var (
	// KitchenTiming is a station's to start with: Waiting at 8 minutes,
	// Late at 15.
	KitchenTiming = Timing{WarnMinutes: 8, LateMinutes: 15}
	// BarTiming is a bar's: a drink waits 3 minutes, and is late at 6.
	BarTiming = Timing{WarnMinutes: 3, LateMinutes: 6}
)

// DefaultTiming is a new station's timing: the bar's for the station coded
// "bar", as the demo and a setup's first stations are; the kitchen's for
// any other, which its owner sets on the stations card.
func DefaultTiming(code string) Timing {
	if code == "bar" {
		return BarTiming
	}
	return KitchenTiming
}

// TimingProblem is why a timing cannot be kept, and which of its two it is
// about: "warn_minutes" or "late_minutes".
type TimingProblem struct {
	Field   string
	Message string
}

func (p *TimingProblem) Error() string { return p.Field + ": " + p.Message }

// Check reports whether t can be kept: Waiting from a minute on, Late after
// Waiting, and Late within MaxTimingMinutes.
func (t Timing) Check() *TimingProblem {
	switch {
	case t.WarnMinutes < 1:
		return &TimingProblem{"warn_minutes", "Waiting starts at 1 minute or more."}
	case t.LateMinutes <= t.WarnMinutes:
		return &TimingProblem{"late_minutes", fmt.Sprintf("Late comes after Waiting: more than %d minutes.", t.WarnMinutes)}
	case t.LateMinutes > MaxTimingMinutes:
		return &TimingProblem{"late_minutes", fmt.Sprintf("Late is %d minutes at most.", MaxTimingMinutes)}
	}
	return nil
}
