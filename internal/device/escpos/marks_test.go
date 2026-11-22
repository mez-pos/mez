package escpos

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// TestTheHeadsEnd: a kitchen ticket says where its head ends in its bytes
// (ADR-591): what comes before is the head, the number, where it goes, how
// it is served and its mark, and what comes after starts with the rule over
// its dishes; the bytes are Layout's own.
func TestTheHeadsEnd(t *testing.T) {
	k := KitchenTicket{
		Station: "Kitchen", OrderRef: "#0058", Table: "T1", Service: "Dine in", Covers: 3, Course: "Dessert",
		At: time.Date(2026, 11, 23, 13, 5, 0, 0, time.UTC), By: "Priya",
		Lines: []KitchenLine{{Qty: 2, Name: "Gulab jamun"}},
	}
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		data, end, err := k.LayoutMarked(paper)
		if err != nil {
			t.Fatal(err)
		}
		plain := must(k.Layout(paper))
		if !bytes.Equal(data, plain) {
			t.Fatalf("at %d columns LayoutMarked's bytes are not Layout's", paper.Columns)
		}
		if end <= 0 || end >= len(data) {
			t.Fatalf("at %d columns the head ends at %d of %d", paper.Columns, end, len(data))
		}
		head := decode(t, data[:end]).text()
		for _, want := range []string{"#0058", "T1", "DINE IN  3 guests  Priya", "DESSERT"} {
			if !strings.Contains(head, want) {
				t.Errorf("at %d columns the head has no %q:\n%s", paper.Columns, want, head)
			}
		}
		if strings.Contains(head, "---") || strings.Contains(head, "GULAB") {
			t.Errorf("at %d columns the head runs past its end:\n%s", paper.Columns, head)
		}
		if !bytes.HasPrefix(data[end:], []byte(rule('-', paper.Columns))) {
			t.Errorf("at %d columns what follows the head is not the rule", paper.Columns)
		}
	}
}

// TestLateAndRepeatOnPaper: a ticket printed well after it was sent says
// so under its head, bold, when it was sent and when it printed; a job that
// may have printed already is headed REPEAT at double size, a kitchen
// ticket asked to be made once; both fit a 58mm roll, and the ticket under
// them is as it was (EK-7, ADR-591).
func TestLateAndRepeatOnPaper(t *testing.T) {
	k := KitchenTicket{
		Station: "Bar", OrderRef: "#0061", Table: "T7", Service: "Dine in", Covers: 2,
		At: time.Date(2026, 11, 23, 13, 5, 0, 0, time.UTC), By: "Kabir",
		Lines: []KitchenLine{{Qty: 2, Name: "Masala chai"}},
	}
	sent, printed := time.Date(2026, 11, 23, 13, 5, 40, 0, time.UTC), time.Date(2026, 11, 23, 13, 21, 10, 0, time.UTC)
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		data, end, err := k.LayoutMarked(paper)
		if err != nil {
			t.Fatal(err)
		}
		late := LateMark(sent, printed, paper.Columns)
		marked := append(append(append(RepeatBanner(true, paper.Columns), data[:end]...), late...), data[end:]...)
		p := decode(t, marked)
		p.fits(t, paper)
		var words []string
		for _, l := range p.lines {
			words = append(words, strings.TrimSpace(l.text))
		}
		got := strings.Join(words, "|")
		if want := "REPEAT|MAY HAVE PRINTED ALREADY|MAKE IT ONCE|#0061"; !strings.HasPrefix(got, want) {
			t.Errorf("at %d columns the paper starts %q, want %q", paper.Columns, got, want)
		}
		if first := p.lines[0]; first.width != 2 || !first.bold {
			t.Errorf("at %d columns REPEAT is at width %d, bold %v", paper.Columns, first.width, first.bold)
		}
		i := strings.Index(got, "LATE: SENT 13:05, PRINTED 13:21")
		if i < 0 || i > strings.Index(got, "-----") || i < strings.Index(got, "DINE IN") {
			t.Errorf("at %d columns the late line is not under the head:\n%s", paper.Columns, strings.ReplaceAll(got, "|", "\n"))
		}
		for _, l := range p.lines {
			if strings.HasPrefix(strings.TrimSpace(l.text), "LATE:") && !l.bold {
				t.Errorf("at %d columns the late line is not bold", paper.Columns)
			}
			// The late line leaves the ticket as it found it: the rule under it is not bold.
			if strings.HasPrefix(l.text, "---") && l.bold {
				t.Errorf("at %d columns a rule after the marks is bold", paper.Columns)
			}
		}
	}
	// A receipt's REPEAT asks nothing to be made.
	if p := decode(t, RepeatBanner(false, Paper80.Columns)); strings.Contains(p.text(), "MAKE") || !strings.Contains(p.text(), "MAY HAVE PRINTED ALREADY") {
		t.Errorf("a receipt's REPEAT:\n%s", p.text())
	}
	// Sent one day and printed the next, the late line says the day it was sent.
	overnight := decode(t, LateMark(time.Date(2026, 11, 22, 23, 50, 0, 0, time.UTC), time.Date(2026, 11, 23, 0, 10, 0, 0, time.UTC), Paper58.Columns))
	overnight.fits(t, Paper58)
	if got := strings.Join(strings.Fields(overnight.text()), " "); got != "LATE: SENT 22 NOV 23:50, PRINTED 00:10" {
		t.Errorf("overnight the late line says %q", got)
	}
}

// TestPrintsPaper: a drawer's kick alone puts nothing on paper, so a repeat
// of it is not headed REPEAT (ADR-591); a ticket, a cut alone and a stream
// that cannot be read are taken to print.
func TestPrintsPaper(t *testing.T) {
	kick := must(DrawerKick())
	ticket := must(KitchenTicket{Station: "Bar", Lines: []KitchenLine{{Qty: 1, Name: "Tea"}}}.Layout(Paper80))
	cut := must(New().Cut(false).Bytes())
	for _, c := range []struct {
		name string
		data []byte
		want bool
	}{
		{"a drawer's kick", kick, false},
		{"a ticket", ticket, true},
		{"a cut", cut, true},
		{"what cannot be read", []byte{esc, 0xFF}, true},
	} {
		if got := PrintsPaper(c.data); got != c.want {
			t.Errorf("PrintsPaper(%s) = %v, want %v", c.name, got, c.want)
		}
	}
}

// TestTheHeadsEndUnderABanner: on a REPRINT or a VOIDED slip the head ends
// after the banner and the head, before the rule, as on a ticket.
func TestTheHeadsEndUnderABanner(t *testing.T) {
	sent := time.Date(2026, 11, 23, 13, 5, 0, 0, time.UTC)
	for _, k := range []KitchenTicket{
		{Station: "Kitchen", OrderRef: "#0058", Table: "T1", At: sent.Add(10 * time.Minute), Reprint: true, SentAt: sent, Lines: []KitchenLine{{Qty: 1, Name: "Dosa"}}},
		{Station: "Kitchen", OrderRef: "#0058", Table: "T1", At: sent.Add(10 * time.Minute), Delta: Voided, SentAt: sent, Lines: []KitchenLine{{Qty: 1, Name: "Dosa", Why: "wrong item"}}},
	} {
		data, end, err := k.LayoutMarked(Paper58)
		if err != nil {
			t.Fatal(err)
		}
		head := decode(t, data[:end]).text()
		if !strings.Contains(head, "of the ticket sent 13:05") || !strings.Contains(head, "T1") || strings.Contains(head, "DOSA") {
			t.Errorf("the head of a slip:\n%s", head)
		}
		if !bytes.HasPrefix(data[end:], []byte(rule('-', Paper58.Columns))) {
			t.Errorf("what follows a slip's head is not the rule")
		}
	}
}
