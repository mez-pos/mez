package escpos

import (
	"testing"
	"time"
)

// TestACreditNoteGivesItsInvoicesDate (Phase 20 Task 64, CGST Rule 53
// (1A)(g)): the note names its invoice by its number and the date it was
// issued, on one line where it fits and the date under the number where it
// does not, never "of" parted from the date; at every paper's width.
func TestACreditNoteGivesItsInvoicesDate(t *testing.T) {
	c := creditNote()
	c.AgainstInvoiceAt = time.Date(2026, 9, 23, 21, 40, 0, 0, issued.Location()) // two days before the note
	for _, tt := range []struct {
		paper Paper
		lines []string
	}{
		{Paper80, []string{"Against invoice INV/26-27/000042 of 23/09/2026"}},
		{Paper80x42, []string{"Against invoice INV/26-27/000042", "of 23/09/2026"}},
		{Paper58, []string{"Against invoice INV/26-27/000042", "of 23/09/2026"}},
	} {
		p := laid(t, c.Layout, tt.paper)
		p.fits(t, tt.paper)
		p.inOrder(t, append(append([]string{"CREDIT NOTE"}, tt.lines...), "Reason: one dosa was cold")...)
		for _, l := range tt.lines {
			if p.lineOf(l, false) < 0 {
				t.Errorf("%d columns: no line %q", tt.paper.Columns, l)
			}
		}
		// The note's own date is the note's: 25/09, its invoice's 23/09.
		p.has(t, "25/09/2026 13:05")
	}

	// Issued the same day, the date is still given.
	c.AgainstInvoiceAt = issued.Add(-time.Hour)
	laid(t, c.Layout, Paper80).has(t, "Against invoice INV/26-27/000042 of 25/09/2026")

	// With no date to give, the number alone, as before.
	c.AgainstInvoiceAt = time.Time{}
	for _, paper := range []Paper{Paper80, Paper58} {
		p := laid(t, c.Layout, paper)
		if p.lineOf("Against invoice INV/26-27/000042", false) < 0 || p.lineOf("of ", true) >= 0 {
			t.Errorf("%d columns, a note with no invoice date:\n%s", paper.Columns, p.text())
		}
	}
}
