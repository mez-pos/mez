package order

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/mez-pos/mez/internal/device/escpos"
	"github.com/mez-pos/mez/internal/domain/order"
)

// What a guest writes on a round (Phase 20 Task 27, EG-2, ADR-600): a short
// note on a dish, and one on the order, which reach the kitchen as a
// waiter's typed notes do: a note.added on the line, or on the order, in the
// command that puts the round's lines on the ticket, before their tickets,
// so each ticket goes out with its notes on it.
//
// A note is the kitchen's to read on paper as on the screen, so it is held
// to what the kitchen's printer prints, as a receipt's own lines are
// (ADR-079): a character it would print as "?" is refused, where the guest
// can fix it, rather than reach a cook as "no ?". One line, and short.

// MaxGuestNote is the longest note a guest may write on a dish or on the
// order, in characters: about three lines of an 80mm ticket, a few more
// where the printer spells a character out ("₹" is "Rs.").
const MaxGuestNote = 140

// ErrGuestNote means a guest's note cannot be taken as written. The error
// is a *NoteError, which says on what and why.
var ErrGuestNote = errors.New("a guest's note cannot be taken as written")

// NoteError is a guest's note refused: on the dish named, or on the order
// where Dish is empty. Char is the first character the kitchen's printer
// cannot print, or 0 where the note is too long.
type NoteError struct {
	Dish string
	Char rune
}

func (e *NoteError) Error() string {
	on := "the order"
	if e.Dish != "" {
		on = e.Dish
	}
	if e.Char == 0 {
		return fmt.Sprintf("%v: the note on %s is longer than %d characters", ErrGuestNote, on, MaxGuestNote)
	}
	return fmt.Sprintf("%v: the note on %s has %q, which the kitchen's printer cannot print", ErrGuestNote, on, e.Char)
}

func (e *NoteError) Unwrap() error { return ErrGuestNote }

// RoundNotes is what a guest wrote on a round. Lines is a note for each of
// its lines, in their order, "" for a line with none, or nil where no line
// has one; Order is the note on the order, or "".
type RoundNotes struct {
	Lines []string `json:"lines,omitempty"`
	Order string   `json:"order,omitempty"`
}

// none reports whether the round carries no note at all.
func (n RoundNotes) none() bool {
	return n.Order == "" && !hasAny(n.Lines)
}

// guestNote is a note as the kitchen will read it, trimmed, "" for none, or
// a *NoteError naming dish ("" for the order).
func guestNote(text, dish string) (string, error) {
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) > MaxGuestNote {
		return "", &NoteError{Dish: dish}
	}
	if r, bad := escpos.Unprintable(text); bad {
		return "", &NoteError{Dish: dish, Char: r}
	}
	return text, nil
}

// roundNotes checks what a guest wrote on a round against its lines as the
// menu rang them up. A list of line notes is one for each line or none.
func roundNotes(lineNotes []string, note string, lines []order.LineAdded) (RoundNotes, error) {
	if len(lineNotes) != 0 && len(lineNotes) != len(lines) {
		return RoundNotes{}, fmt.Errorf("%w: %d notes for %d lines", ErrInvalidCommand, len(lineNotes), len(lines))
	}
	var out RoundNotes
	var err error
	if out.Order, err = guestNote(note, ""); err != nil {
		return RoundNotes{}, err
	}
	if !hasAny(lineNotes) {
		return out, nil
	}
	out.Lines = make([]string, len(lineNotes))
	for i, text := range lineNotes {
		if out.Lines[i], err = guestNote(text, lines[i].Name); err != nil {
			return RoundNotes{}, err
		}
	}
	if !hasAny(out.Lines) {
		out.Lines = nil
	}
	return out, nil
}

// hasAny reports whether any of notes says something.
func hasAny(notes []string) bool {
	for _, n := range notes {
		if strings.TrimSpace(n) != "" {
			return true
		}
	}
	return false
}

// encodeNotes is a round's notes as stored: ” for none.
func encodeNotes(n RoundNotes) (string, error) {
	if n.none() {
		return "", nil
	}
	b, err := json.Marshal(n)
	if err != nil {
		return "", fmt.Errorf("encoding a guest's notes: %w", err)
	}
	return string(b), nil
}

// decodeNotes is a stored round's notes. A round from before notes has ”.
// Notes for a number of lines other than the round's are refused: they
// would be put on the wrong dishes.
func decodeNotes(publicID, stored string, lines int) (RoundNotes, error) {
	if stored == "" {
		return RoundNotes{}, nil
	}
	var n RoundNotes
	if err := json.Unmarshal([]byte(stored), &n); err != nil {
		return RoundNotes{}, fmt.Errorf("decoding the notes of round %s: %w", publicID, err)
	}
	if len(n.Lines) != 0 && len(n.Lines) != lines {
		return RoundNotes{}, fmt.Errorf("round %s has %d notes for %d lines", publicID, len(n.Lines), lines)
	}
	return n, nil
}

// notePayloads is the notes a round appends after its lines, whose first is
// at seq first: each dish's on its line, then the order's.
func notePayloads(n RoundNotes, first int64) []order.Payload {
	var out []order.Payload
	for i, text := range n.Lines {
		if text != "" {
			out = append(out, order.NoteAdded{Scope: order.ScopeLine, LineID: first + int64(i), Text: text})
		}
	}
	if n.Order != "" {
		out = append(out, order.NoteAdded{Scope: order.ScopeOrder, Text: n.Order})
	}
	return out
}
