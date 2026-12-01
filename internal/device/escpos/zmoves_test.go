package escpos

import (
	"strings"
	"testing"
	"time"
)

// TestTheZReportListsEachCashMove (RT-19, Phase 20 Task 66): under the
// drawer whose sums they make, each cash in and out on its own: which way
// and when with its amount, what it was for, who moved it and who allowed
// it. On every paper's width, in the screen's words.
func TestTheZReportListsEachCashMove(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 11, 18, h, m, 0, 0, issued.Location()) }
	z := ZReport{
		Final: true, Number: 6, Venue: "Saffron Lane Cafe", CashFloat: new(inr(200000)), CashIn: inr(50000), CashOut: inr(12050),
		CashExpected: inr(237950),
		Moves: []ZMove{
			{At: at(9, 5), Amount: inr(50000), Reason: "Change from the bank: ten fifties", By: "Meera Iyer", AllowedBy: "Arjun Mehta"},
			{Out: true, At: at(14, 40), Amount: inr(12050), Reason: "Milk from the corner shop", By: "Arjun Mehta", AllowedBy: "Arjun Mehta", Self: true},
		},
	}
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		p := laid(t, z.Layout, paper)
		p.inOrder(t, "CASH DRAWER", "CASH IN AND OUT")
		in, out := p.lineOf("In at 09:05", true), p.lineOf("Out at 14:40", true)
		if in < 0 || out < in || !strings.HasSuffix(p.lines[in].text, "500.00") || !strings.HasSuffix(p.lines[out].text, "-120.50") {
			t.Fatalf("%d columns: want In at 09:05 500.00, then Out at 14:40 -120.50:\n%s", paper.Columns, p.text())
		}
		// What each was for and who, under its own line, whole however it wraps.
		under := func(from, to int) string {
			var words []string
			for _, l := range p.lines[from+1 : to] {
				words = append(words, strings.TrimSpace(l.text))
			}
			return strings.Join(words, " ")
		}
		end := p.lineOf(strings.Repeat("=", paper.Columns), false)
		if got := under(in, out); got != "Change from the bank: ten fifties By Meera Iyer, allowed by Arjun Mehta" {
			t.Errorf("%d columns: under the cash in: %q", paper.Columns, got)
		}
		if got := under(out, end); got != "Milk from the corner shop By and allowed by Arjun Mehta" {
			t.Errorf("%d columns: under the cash out: %q", paper.Columns, got)
		}
	}

	// A report issued before the movements were kept prints its two sums
	// alone, as it did; so does a day with none.
	z.Moves = nil
	if p := laid(t, z.Layout, Paper80); strings.Contains(p.text(), "CASH IN AND OUT") {
		t.Errorf("a heading with nothing under it:\n%s", p.text())
	}
}

// TestWhoMovedCash: the words for who moved cash and who allowed it, the
// screen's (moveLines) word for word. One person is one person by who they
// are, not by name: two staff called Priya are two (a review's MEDIUM).
func TestWhoMovedCash(t *testing.T) {
	for _, tt := range []struct {
		m    ZMove
		want string
	}{
		{ZMove{By: "Meera Iyer", AllowedBy: "Arjun Mehta"}, "By Meera Iyer, allowed by Arjun Mehta"},
		{ZMove{By: "Arjun Mehta", AllowedBy: "Arjun Mehta", Self: true}, "By and allowed by Arjun Mehta"},
		{ZMove{By: "Priya", AllowedBy: "Priya"}, "By Priya, allowed by Priya"},
		{ZMove{By: "Meera Iyer"}, "By Meera Iyer"},
	} {
		if got := moveWho(tt.m); got != tt.want {
			t.Errorf("moveWho(%+v) = %q, want %q", tt.m, got, tt.want)
		}
	}
}
