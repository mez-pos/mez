package escpos

import (
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
)

// ZMove is one cash movement as the Z-report lists it (RT-19, Phase 20 Task
// 66): which way, when, how much, what it was for, who moved it and who
// allowed it. The screen's report says the same in the same words
// (`moveLines` in web/shared/zreport), the time on each one's own clock.
type ZMove struct {
	Out       bool
	At        time.Time    // in the venue's zone
	Amount    money.Amount // as moved, more than nothing
	Reason    string       // what it was for, as typed at the till
	By        string       // who moved it
	AllowedBy string       // whose PIN allowed it; "" where none is recorded
	// Self is whether the one who moved it allowed it, by who they are and
	// not by name: two staff may share one.
	Self bool
}

// moveHead is a movement's first line: "Out at 10:12".
func moveHead(m ZMove) string {
	way := "In at "
	if m.Out {
		way = "Out at "
	}
	return way + m.At.Format("15:04")
}

// moveWho says who moved it and who allowed it: "By Meera Iyer, allowed by
// Arjun Mehta"; "By and allowed by Arjun Mehta" where one person did both,
// a manager on their own PIN; "By Meera Iyer" where no one is recorded.
func moveWho(m ZMove) string {
	switch {
	case m.AllowedBy == "":
		return "By " + m.By
	case m.Self:
		return "By and allowed by " + m.By
	}
	return "By " + m.By + ", allowed by " + m.AllowedBy
}

// movesSection prints each cash in and out under its own heading, after the
// drawer whose sums they make: the line and its amount (out below zero, as
// "Cash out" prints), then what it was for and who, indented under it. None
// on a day with none, and on a report issued before they were kept.
func (z ZReport) movesSection(b *Builder, w int) {
	if len(z.Moves) == 0 {
		return
	}
	section(b, "CASH IN AND OUT", w)
	for _, m := range z.Moves {
		amount := m.Amount
		if m.Out {
			amount = negate(amount)
		}
		total(b, moveHead(m), amount, w)
		for _, text := range []string{m.Reason, moveWho(m)} {
			for _, s := range wrap(text, w-2) {
				b.Line("  " + s)
			}
		}
	}
}
