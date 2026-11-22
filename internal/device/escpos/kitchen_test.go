package escpos

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// TestPhrases: the ticket's short phrases share a line two spaces apart, a
// phrase is never split while it fits, and one too long for a line wraps
// on lines of its own (Task 16a1).
func TestPhrases(t *testing.T) {
	tests := []struct {
		name  string
		parts []string
		w     int
		want  []string
	}{
		{"all on one line", []string{"DINE IN", "4 guests", "Asha"}, 32, []string{"DINE IN  4 guests  Asha"}},
		{"the next phrase on the next line", []string{"DINE IN", "12 guests", "Priyadarshini"}, 24, []string{"DINE IN  12 guests", "Priyadarshini"}},
		{"one too long wraps alone", []string{"DINE IN", "Priyadarshini Raghunathan Iyer", "4"}, 16, []string{"DINE IN", "Priyadarshini", "Raghunathan Iyer", "4"}},
		{"an empty phrase is skipped", []string{"", "Kitchen", ""}, 32, []string{"Kitchen"}},
		{"spaces inside a phrase are one", []string{"  Hot   kitchen ", "1 of 2"}, 32, []string{"Hot kitchen  1 of 2"}},
		{"nothing is no lines", nil, 32, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := phrases(tt.parts, tt.w); !slices.Equal(got, tt.want) {
				t.Errorf("phrases(%q, %d) = %q, want %q", tt.parts, tt.w, got, tt.want)
			}
		})
	}
}

// TestCountText: what the foot says is on the ticket, in the singular for one.
func TestCountText(t *testing.T) {
	tests := []struct {
		lines []KitchenLine
		want  string
	}{
		{[]KitchenLine{{Qty: 1}}, "1 item / 1 pc"},
		{[]KitchenLine{{Qty: 3}}, "1 item / 3 pcs"},
		{[]KitchenLine{{Qty: 2}, {Qty: 1}}, "2 items / 3 pcs"},
		{nil, "0 items / 0 pcs"},
	}
	for _, tt := range tests {
		if got := countText(tt.lines); got != tt.want {
			t.Errorf("countText(%v) = %q, want %q", tt.lines, got, tt.want)
		}
	}
}

// TestKitchenDeltaTickets: a change to a ticket already sent prints headed
// VOIDED or CHANGED at double size, says what to do and which ticket it
// changes, and counts nothing and no "1 of 2" at its foot (Task 16a2).
func TestKitchenDeltaTickets(t *testing.T) {
	sent := time.Date(2026, 11, 4, 18, 8, 0, 0, time.UTC)
	base := KitchenTicket{
		Station: "Kitchen", OrderRef: "#0058", Table: "T1", Service: "Dine in", Covers: 3, At: sent.Add(12 * time.Minute),
		By: "Priya", Part: 1, Parts: 2, SentAt: sent,
	}
	voided := base
	voided.Delta = Voided
	voided.Lines = []KitchenLine{{Qty: 1, Name: "Masala dosa", Modifiers: []KitchenModifier{{Name: "No onion", Alert: Removal}}, Why: "changed their mind"}}
	noted := base
	noted.Delta = Changed
	noted.Lines = []KitchenLine{{Qty: 2, Name: "Idli vada", Note: "extra crispy"}}
	ordered := base
	ordered.Delta, ordered.SentAt, ordered.Note = Changed, time.Time{}, "birthday, a candle on the cake"
	// A move says where it was and where it goes, and nothing to make (EC-17, ADR-589).
	moved := base
	moved.Delta, moved.Table, moved.MovedFrom = Moved, "T7", "T1"
	seated := base
	seated.Delta, seated.OrderRef, seated.Table, seated.MovedFrom, seated.SentAt = Moved, "#0061", "T7", "", time.Time{}
	far := base
	far.Delta, far.Table, far.MovedFrom = Moved, "Garden terrace 14 + Garden terrace 15", "Garden terrace 12 + Garden terrace 15"

	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		for _, tt := range []struct {
			name string
			k    KitchenTicket
			want []string
		}{
			{"a void", voided, []string{"VOIDED", "DO NOT MAKE", "of the ticket sent 18:08", "#0058", "18:20", "T1", "1  MASALA DOSA", "- NO ONION", "Why: changed their mind"}},
			{"a line's note", noted, []string{"CHANGED", "READ BEFORE MAKING", "of the ticket sent 18:08", "2  IDLI VADA", "NOTE: extra crispy"}},
			{"the order's note", ordered, []string{"CHANGED", "READ BEFORE MAKING", "ORDER NOTE: birthday"}},
			{"a move", moved, []string{"MOVED", "FROM T1 TO T7", "of the ticket sent 18:08", "#0058", "18:20", "T7", "DINE IN  3 guests  Priya"}},
			{"a counter ticket seated", seated, []string{"MOVED", "FROM THE COUNTER TO T7", "#0061", "T7"}},
			{"a move between long names", far, []string{"MOVED", "GARDEN TERRACE 12", "GARDEN TERRACE 14"}},
		} {
			p := decode(t, must(tt.k.Layout(paper)))
			p.fits(t, paper)
			p.has(t, tt.want...)
			text := p.text()
			if strings.Contains(text, " of 2") || strings.Contains(text, "item") {
				t.Errorf("%s at %d columns counts or parts:\n%s", tt.name, paper.Columns, text)
			}
			if rule := rule('-', paper.Columns); strings.Contains(text, rule+"\n"+rule) {
				t.Errorf("%s at %d columns has two rules together:\n%s", tt.name, paper.Columns, text)
			}
			if word := strings.TrimSpace(p.lines[0].text); word != string(tt.k.Delta) || p.lines[0].width != 2 || !p.lines[0].bold {
				t.Errorf("%s heads with %q at width %d, bold %v", tt.name, word, p.lines[0].width, p.lines[0].bold)
			}
			if tt.k.SentAt.IsZero() && strings.Contains(text, "of the ticket sent") {
				t.Errorf("%s names one ticket it changes, of several:\n%s", tt.name, text)
			}
			if last := strings.TrimSpace(p.lines[len(p.lines)-3].text); last != "Kitchen" {
				t.Errorf("%s's foot = %q, want the station alone", tt.name, last)
			}
			if tt.k.Delta == Moved && (strings.Contains(text, "MAKE") || strings.Contains(text, "NOTE")) {
				t.Errorf("%s asks for something to make:\n%s", tt.name, text)
			}
		}
	}
}

// TestKitchenReprint: a sent ticket printed again is headed REPRINT at
// double size, says it was already sent and when, and is otherwise the
// whole ticket, its count at the foot (Task 16a3, ADR-467).
func TestKitchenReprint(t *testing.T) {
	sent := time.Date(2026, 11, 4, 18, 8, 0, 0, time.UTC)
	k := KitchenTicket{
		Station: "Kitchen", OrderRef: "#0058", Table: "T1", At: sent.Add(30 * time.Minute), By: "Priya",
		Reprint: true, SentAt: sent, Lines: []KitchenLine{{Qty: 2, Name: "Masala dosa"}},
	}
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		p := decode(t, must(k.Layout(paper)))
		p.fits(t, paper)
		p.has(t, "ALREADY SENT, MAKE IT ONCE", "of the ticket sent 18:08", "#0058", "18:38", "2  MASALA DOSA", "1 item / 2 pcs")
		if first := p.lines[0]; strings.TrimSpace(first.text) != "REPRINT" || first.width != 2 || !first.bold {
			t.Errorf("a reprint heads with %q at width %d, bold %v", first.text, first.width, first.bold)
		}
	}
}

// TestKitchenTicketWithNothingNamed: a ticket with no station, number,
// time or table still lays out, its foot the count alone.
func TestKitchenTicketWithNothingNamed(t *testing.T) {
	data, err := KitchenTicket{Lines: []KitchenLine{{Qty: 1, Name: "Tea"}}}.Layout(Paper58)
	if err != nil {
		t.Fatal(err)
	}
	p := decode(t, data)
	p.fits(t, Paper58)
	p.has(t, "COUNTER", "1  TEA", "1 item / 1 pc")
}
