package zreport

import (
	"testing"
	"time"
)

// TestTheRunOfInvoicesIsByWhenTheyWereIssued (ADR-691): a shift a restore
// fell in issued SLC/26-27/000059 and SLC/26-27/000064 before it and
// SL2/26-27/000001 after; by their text SL2 comes first. The run is the
// first issued to the last, whichever way the orders are added; numbers
// issued at one moment, or from a report without times, by their text.
func TestTheRunOfInvoicesIsByWhenTheyWereIssued(t *testing.T) {
	at := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	one := func(no string, after time.Duration) Invoices {
		return Invoices{Count: 1, First: no, Last: no, FirstAt: at.Add(after), LastAt: at.Add(after)}
	}
	runs := []Invoices{one("SLC/26-27/000059", 0), one("SL2/26-27/000001", time.Hour), one("SLC/26-27/000064", time.Minute)}
	for _, order := range [][]int{{0, 1, 2}, {1, 2, 0}, {2, 0, 1}, {1, 0, 2}} {
		var got Invoices
		for _, i := range order {
			got = addInvoices(got, runs[i])
		}
		if got.Count != 3 || got.First != "SLC/26-27/000059" || got.Last != "SL2/26-27/000001" ||
			!got.FirstAt.Equal(at) || !got.LastAt.Equal(at.Add(time.Hour)) {
			t.Errorf("added in the order %v: %+v", order, got)
		}
	}

	same := addInvoices(one("INV/26-27/000002", 0), one("INV/26-27/000001", 0))
	if same.First != "INV/26-27/000001" || same.Last != "INV/26-27/000002" {
		t.Errorf("issued at one moment: %+v", same)
	}
	old := addInvoices(Invoices{Count: 1, First: "INV/26-27/000007", Last: "INV/26-27/000009"}, Invoices{Count: 1, First: "INV/26-27/000003", Last: "INV/26-27/000005"})
	if old.First != "INV/26-27/000003" || old.Last != "INV/26-27/000009" {
		t.Errorf("without times: %+v", old)
	}
}

// TestAddingRunsIsTheSameHoweverGrouped: with a run of no time among runs
// with times, and two at one moment, every grouping and every order of
// three runs comes to the same run (the second reader's cycle: SLC with no
// time, SLD then SL2 with times, gave SL2 one way and SLC the other).
func TestAddingRunsIsTheSameHoweverGrouped(t *testing.T) {
	at := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	run := func(no string, when time.Time) Invoices {
		return Invoices{Count: 1, First: no, Last: no, FirstAt: when, LastAt: when}
	}
	sets := [][3]Invoices{
		{run("SLC/26-27/000064", time.Time{}), run("SLD/26-27/000001", at), run("SL2/26-27/000001", at.Add(time.Hour))},
		{run("A", time.Time{}), run("A", at), run("B", at)},
		{run("INV/26-27/000002", at), run("INV/26-27/000001", at), run("INV/26-27/000003", time.Time{})},
	}
	for i, s := range sets {
		want := addInvoices(addInvoices(s[0], s[1]), s[2])
		for _, p := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
			x, y, z := s[p[0]], s[p[1]], s[p[2]]
			for name, got := range map[string]Invoices{
				"(x+y)+z": addInvoices(addInvoices(x, y), z),
				"x+(y+z)": addInvoices(x, addInvoices(y, z)),
			} {
				if got != want {
					t.Errorf("set %d, order %v, %s: %+v, want %+v", i, p, name, got, want)
				}
			}
		}
	}
}
