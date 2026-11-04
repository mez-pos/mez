package escpos

import (
	"slices"
	"testing"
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
