package export

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// inNumberOrder is the shift's documents as an accountant ticks them off
// (EC-14, ADR-551): the invoices, then the credit notes, each in number
// order. The shift lists them by bill, so a bill opened first and paid
// last came first; GSTR-1's document summary counts each kind's numbers
// from first to last, and a register in that order shows a gap at a
// glance. The day's sales keeps the bill order, each bill's rows together
// with its moves (ADR-550).
func inNumberOrder(docs []document) []document {
	out := slices.Clone(docs)
	slices.SortStableFunc(out, func(a, b document) int {
		if a.Credit != b.Credit {
			if a.Credit {
				return 1
			}
			return -1
		}
		return compareNumbers(a.Number, b.Number)
	})
	return out
}

// compareNumbers orders two document numbers as a person reads them: runs
// of digits by their value and the rest by its text, so "INV/9" comes
// before "INV/10", whatever a series pads to, and a financial year before
// the next. Two runs of the same value put the shorter first, so the order
// is total. A series' template is the venue's, so nothing here knows where
// in a number its sequence stands: it reads a number from the left, as the
// default and the settings' hint write it (prefix, year, sequence). A template
// that puts the sequence before the year ("{prefix}/{seq}/{fy}") has a
// shift across 31 March list the new year's first invoice before the old
// year's last, and one that puts it before the prefix mixes two series;
// each is still a whole order, and no figure moves (ADR-551, 2).
func compareNumbers(a, b string) int {
	for a != "" && b != "" {
		var ra, rb string
		ra, a = leadingRun(a)
		rb, b = leadingRun(b)
		if c := compareRuns(ra, rb); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(a), len(b))
}

// leadingRun splits s after its first run of digits or of anything else.
// Digits are ASCII, so a run never cuts a character in two.
func leadingRun(s string) (run, rest string) {
	digits := isDigit(s[0])
	i := 1
	for i < len(s) && isDigit(s[i]) == digits {
		i++
	}
	return s[:i], s[i:]
}

// compareRuns compares two runs: digits by value, anything else as text. A
// run of digits against one of text is decided by their first characters,
// one a digit and one not, so every text run falls wholly above or below
// every run of digits and the order stays transitive.
func compareRuns(a, b string) int {
	if !isDigit(a[0]) || !isDigit(b[0]) {
		return strings.Compare(a, b)
	}
	va, vb := strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if c := cmp.Compare(len(va), len(vb)); c != 0 {
		return c
	}
	if c := strings.Compare(va, vb); c != 0 {
		return c
	}
	return cmp.Compare(len(a), len(b))
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

// names is who the day's sales names, by staff ID: everyone who has worked
// at the venue, as the Z-report reads them.
type names map[int64]string

// of is a person as a cell (EC-14, ADR-551): their name, typed by someone
// and so kept as text; "Staff 9" for an ID the venue has no name for, as
// the Z-report writes it; and blank for 0, no one.
func (n names) of(id int64) string {
	if id == 0 {
		return ""
	}
	if name, ok := n[id]; ok {
		return Text(name)
	}
	return fmt.Sprintf("Staff %d", id)
}
