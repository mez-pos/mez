package names

import "testing"

func TestSame(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"Latte", "Latte", true},
		{"Latte", "latte", true},
		{"Kabir Khan", "KABIR KHAN", true},
		// Runs of spaces read as one on a tile and a ticket.
		{"Kabir  Khan", "Kabir Khan", true},
		{" Latte ", "Latte", true},
		{"Masala chai", "masala chai", true},
		// Unicode case, not only ASCII.
		{"ÉCLAIR", "éclair", true},
		{"Latte", "Lattes", false},
		{"Iced latte", "Latte", false},
		{"KabirKhan", "Kabir Khan", false},
		{"", "", true},
	}
	for _, c := range cases {
		if got := Same(c.a, c.b); got != c.want {
			t.Errorf("Same(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestClash(t *testing.T) {
	rows := []Row{
		{ID: 1, Name: "Latte", Active: true},
		{ID: 2, Name: "Mocha", Active: false},
		{ID: 3, Name: "Flat white", Active: true},
	}
	cases := []struct {
		name    string
		self    int64
		newName string
		want    int64 // the row it clashes with; 0 for none
	}{
		{"a new one with a name in use", 0, "latte", 1},
		{"a new one with a free name", 0, "Cortado", 0},
		{"a retired one's name is not in use", 0, "Mocha", 0},
		{"its own name kept, as it was saved", 1, "Latte", 0},
		{"its own name in another case is still its own", 1, "LATTE", 0},
		{"renamed to another's name", 3, "Latte", 1},
		{"a retired one renamed to a name in use", 2, "Flat  white", 3},
		{"one unknown to the list, renamed to a name in use", 9, "Latte", 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := Clash(rows, c.self, c.newName)
			if c.want == 0 {
				if ok {
					t.Fatalf("Clash = %+v, want none", got)
				}
				return
			}
			if !ok || got.ID != c.want {
				t.Fatalf("Clash = %+v, %v; want row %d", got, ok, c.want)
			}
		})
	}
}

// A name kept with another's is not asked about again: two already the same,
// either saved again unchanged, is no clash.
func TestClashKeptTwice(t *testing.T) {
	rows := []Row{{ID: 1, Name: "Latte", Active: true}, {ID: 2, Name: "Latte", Active: true}}
	if got, ok := Clash(rows, 2, "Latte"); ok {
		t.Fatalf("Clash = %+v, want none: its own name, unchanged", got)
	}
	if got, ok := Clash(rows, 0, "Latte"); !ok || got.ID != 1 {
		t.Fatalf("Clash = %+v, %v; want the first, row 1", got, ok)
	}
}
