package escpos

import (
	"strings"
	"testing"
	"time"
)

// TestZReportSaysTheVenueWasRestored (ADR-691): a shift a restore fell in
// says so under the head, at each width: when, that sales after the backup
// was last written are not in the report nor their cash in Expected, and
// which numbers may be on paper only; a backup of unknown time, and a
// format that could not be read, in words that still hold; a shift with no
// restore says nothing of it.
func TestZReportSaysTheVenueWasRestored(t *testing.T) {
	ist := time.FixedZone("IST", 19800)
	at := time.Date(2026, 11, 20, 17, 30, 0, 0, ist)
	for _, tc := range []struct {
		name     string
		restored []ZRestored
		want     string // the words, joined across the slip's lines
	}{
		{"the backup's time known", []ZRestored{{
			At: at, Written: at.Add(-time.Minute), InvoicesFrom: "SLC/26-27/000061", CreditsFrom: "CN/26-27/000004",
		}}, "At 20/11/2026 17:30. Sales after the backup was last written, at 20/11/2026 17:29, are not in this report, nor their cash in Expected. Bills from SLC/26-27/000061 and credit notes from CN/26-27/000004 may be on paper only: give them to the accountant."},
		{"not known, a new year", []ZRestored{{
			At: at, InvoicesFrom: "SLC/27-28/000001", InvoicesEarlier: "SLC/26-27/000060", CreditsFrom: "CN/27-28/000001",
		}}, "At 20/11/2026 17:30. Sales after the backup was last written are not in this report, nor their cash in Expected. Bills after SLC/26-27/000060 or from SLC/27-28/000001 and credit notes from CN/27-28/000001 may be on paper only: give them to the accountant."},
		{"a format that could not be read", []ZRestored{{At: at, Written: at.Add(-time.Minute)}},
			"Bills and credit notes printed before the restore may be on paper only: give them to the accountant."},
		{"no restore", nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			z := ZReport{Final: true, Number: 4, Venue: "Saffron Lane Cafe", CashExpected: inr(0), Restored: tc.restored}
			for _, paper := range []Paper{Paper80, Paper58} {
				data, err := z.Layout(paper)
				if err != nil {
					t.Fatal(err)
				}
				p := decode(t, data)
				p.fits(t, paper)
				joined := strings.Join(strings.Fields(p.text()), " ")
				if got := strings.Contains(joined, "RESTORED FROM THE BACKUP"); got != (tc.want != "") {
					t.Fatalf("on %d columns the head printed = %v:\n%s", paper.Columns, got, p.text())
				}
				if tc.want != "" && !strings.Contains(joined, tc.want) {
					t.Errorf("on %d columns:\n%s\nwant %q", paper.Columns, p.text(), tc.want)
				}
			}
		})
	}
}
