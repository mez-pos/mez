package menu

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// The limits on the till's quick notes (Phase 19 Task 7): four chips fill
// the item dialog's row, and a chip is a few words, not a sentence.
const (
	MaxQuickNotes     = 4
	MaxQuickNoteChars = 30
)

// DefaultQuickNotes are the chips a venue starts with. Each call is a new
// slice, so no caller can change the defaults another reads.
func DefaultQuickNotes() []string {
	return []string{"Extra chilli", "Less spicy", "No onion", "Pack to go"}
}

// QuickNotesError is a list of quick notes that cannot be kept. Message is
// what to tell the owner.
type QuickNotesError struct{ Message string }

func (e *QuickNotesError) Error() string { return "menu: quick notes: " + e.Message }

// CleanQuickNotes is notes as they are kept: each trimmed, blank ones and
// repeats (ignoring case, the first kept) dropped, the rest in order. It
// refuses a note over MaxQuickNoteChars, counted in characters, and more
// than MaxQuickNotes once blanks and repeats are gone. The result is never
// nil, so a list emptied on purpose stays a list.
func CleanQuickNotes(notes []string) ([]string, error) {
	out := make([]string, 0, len(notes))
	seen := make(map[string]bool, len(notes))
	for i, n := range notes {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		// Numbered as sent, so it names the box the owner typed it in.
		if utf8.RuneCountInString(n) > MaxQuickNoteChars {
			return nil, &QuickNotesError{fmt.Sprintf("Keep quick note %d to %d characters.", i+1, MaxQuickNoteChars)}
		}
		if k := strings.ToLower(n); !seen[k] {
			seen[k] = true
			out = append(out, n)
		}
	}
	if len(out) > MaxQuickNotes {
		return nil, &QuickNotesError{fmt.Sprintf("Use at most %d quick notes.", MaxQuickNotes)}
	}
	return out, nil
}

// ParseQuickNotes reads a stored value of SettingTillQuickNotes: a JSON list
// of strings, cleaned. "null" is not a list.
func ParseQuickNotes(stored string) ([]string, error) {
	var raw []string
	if err := json.Unmarshal([]byte(stored), &raw); err != nil || raw == nil {
		return nil, &QuickNotesError{`Enter the notes as a JSON list, like ["No onion","Pack to go"].`}
	}
	return CleanQuickNotes(raw)
}

// QuickNotesOf is the venue's quick notes from what is stored: "" (no row)
// is the defaults. So is a value that will not read: the key's check
// refuses one as it is saved, so it was edited by hand, and four chips are
// not worth a till that cannot load its menu.
func QuickNotesOf(stored string) []string {
	if strings.TrimSpace(stored) == "" {
		return DefaultQuickNotes()
	}
	notes, err := ParseQuickNotes(stored)
	if err != nil {
		return DefaultQuickNotes()
	}
	return notes
}

// StoredQuickNotes is the value to store for cleaned notes: "" (no row) for
// the defaults, as "Show photos" stores off, else the JSON list. An empty
// list is "[]", which is not the same as no row.
func StoredQuickNotes(notes []string) string {
	if slices.Equal(notes, DefaultQuickNotes()) {
		return ""
	}
	if notes == nil {
		notes = []string{}
	}
	b, _ := json.Marshal(notes) // a list of strings always encodes
	return string(b)
}
