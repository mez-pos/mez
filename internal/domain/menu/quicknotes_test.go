package menu

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestCleanQuickNotes(t *testing.T) {
	long := strings.Repeat("é", MaxQuickNoteChars) // 30 characters, 60 bytes
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{"nil is an empty list", nil, []string{}},
		{"empty stays empty", []string{}, []string{}},
		{"trimmed, in order", []string{" No onion ", "\tPack to go\n"}, []string{"No onion", "Pack to go"}},
		{"blanks dropped", []string{"", "No onion", "   ", "Pack to go"}, []string{"No onion", "Pack to go"}},
		{"repeats dropped, the first kept", []string{"No Onion", "no onion", " NO ONION "}, []string{"No Onion"}},
		{"four is the most", []string{"a", "b", "c", "d"}, []string{"a", "b", "c", "d"}},
		{"counted after blanks and repeats", []string{"a", "", "b", "A", "c", "d"}, []string{"a", "b", "c", "d"}},
		{"thirty characters, not bytes", []string{long}, []string{long}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CleanQuickNotes(tt.in)
			if err != nil {
				t.Fatalf("refused: %v", err)
			}
			if got == nil || !slices.Equal(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestCleanQuickNotesRefuses(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want string
	}{
		{"five", []string{"a", "b", "c", "d", "e"}, "at most 4"},
		{"a note too long, named by its box", []string{"", strings.Repeat("x", MaxQuickNoteChars+1)}, "quick note 2 to 30 characters"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := CleanQuickNotes(tt.in)
			var qe *QuickNotesError
			if !errors.As(err, &qe) || !strings.Contains(qe.Message, tt.want) {
				t.Errorf("got %v, want a refusal saying %q", err, tt.want)
			}
		})
	}
}

func TestQuickNotesOf(t *testing.T) {
	tests := []struct {
		name   string
		stored string
		want   []string
	}{
		{"no row is the defaults", "", DefaultQuickNotes()},
		{"none chosen", "[]", []string{}},
		{"the venue's own", `["Jain"," Less oil "]`, []string{"Jain", "Less oil"}},
		{"not JSON is the defaults", "No onion", DefaultQuickNotes()},
		{"null is the defaults", "null", DefaultQuickNotes()},
		{"too many is the defaults", `["a","b","c","d","e"]`, DefaultQuickNotes()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := QuickNotesOf(tt.stored)
			if got == nil || !slices.Equal(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestStoredQuickNotes(t *testing.T) {
	tests := []struct {
		name  string
		notes []string
		want  string
	}{
		{"the defaults are no row", DefaultQuickNotes(), ""},
		{"none is an empty list, not no row", []string{}, "[]"},
		{"nil is an empty list too", nil, "[]"},
		{"the defaults reordered are the venue's own", []string{"Pack to go", "No onion", "Less spicy", "Extra chilli"}, `["Pack to go","No onion","Less spicy","Extra chilli"]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := StoredQuickNotes(tt.notes)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if !slices.Equal(QuickNotesOf(got), cleanOrDie(t, tt.notes)) {
				t.Errorf("%q does not read back as %#v", got, tt.notes)
			}
		})
	}
}

// cleanOrDie is notes cleaned, for a case that expects them to be fine.
func cleanOrDie(t *testing.T, notes []string) []string {
	t.Helper()
	out, err := CleanQuickNotes(notes)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestDefaultQuickNotesCannotBeChanged(t *testing.T) {
	d := DefaultQuickNotes()
	d[0] = "changed"
	if DefaultQuickNotes()[0] != "Extra chilli" {
		t.Error("changing one copy of the defaults changed the next")
	}
	if got := DefaultQuickNotes(); len(got) != MaxQuickNotes {
		t.Errorf("the defaults are %d notes, the dialog has room for %d", len(got), MaxQuickNotes)
	}
}
