package escpos

import (
	"fmt"
	"strings"
	"time"
)

// What the print queue adds to a job's bytes as it sends them (EK-7,
// ADR-591). A job's bytes are fixed when it is queued, so a retry at 21:10
// prints what 19:40 would have (ADR-080); these two say what the bytes
// cannot know: that the ticket is late, or that it may have printed before.

// LateMark is what a kitchen ticket printed well after it was sent says
// under its head: "LATE: SENT 13:05, PRINTED 13:21", bold, wrapped to the
// roll, both times in the venue's zone as given, and the day it was sent
// where that is not the day it printed ("SENT 22 NOV 23:50"). It is laid
// where the head ends (LayoutMarked), and leaves the printer as it found
// it there: left aligned, single size, not bold.
func LateMark(sent, printed time.Time, columns int) []byte {
	when := sent.Format("15:04")
	if sy, sm, sd := sent.Date(); sy != printed.Year() || sm != printed.Month() || sd != printed.Day() {
		when = strings.ToUpper(sent.Format("2 Jan 15:04"))
	}
	b := &Builder{} // no reset mid-ticket
	b.Bold(true)
	for _, s := range wrap(fmt.Sprintf("LATE: SENT %s, PRINTED %s", when, printed.Format("15:04")), columns) {
		b.Line(s)
	}
	b.Bold(false)
	return b.buf.Bytes()
}

// RepeatBanner heads a job printed again after a send whose end nothing
// recorded (the server stopped mid-send, a stuck send swept): its bytes may
// have reached the printer before, so it is headed REPEAT at double size, as
// a REPRINT is, and a kitchen ticket asks to be made once. It starts with a
// reset, so a printer a cut-short send left mid-job starts clean, and the
// job's own bytes after it reset the printer again.
func RepeatBanner(kitchen bool, columns int) []byte {
	b := New()
	b.Align(Center).Bold(true).Size(2, 2).Line("REPEAT").Size(1, 1)
	asks := []string{"MAY HAVE PRINTED ALREADY"}
	if kitchen {
		asks = append(asks, "MAKE IT ONCE")
	}
	for _, ask := range asks {
		for _, s := range wrap(ask, columns) {
			b.Line(s)
		}
	}
	b.Bold(false).Align(Left)
	return b.buf.Bytes()
}

// PrintsPaper is whether data puts anything on paper: a line, a cut, a code
// or a picture. A drawer's kick alone does not, so a repeat of one is not
// headed REPEAT, which would print a banner with no cut under it. A stream
// Replay cannot read is taken to print.
func PrintsPaper(data []byte) bool {
	page, err := Replay(data)
	if err != nil {
		return true
	}
	return len(page.Lines) > 0 || len(page.Cuts) > 0 || len(page.Codes) > 0
}
