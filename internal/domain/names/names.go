// Package names says when two names read as one (Phase 20 Task 29c,
// ADR-606): a category, a menu item or a person given a name another in use
// already has is asked about before it is saved, because a till tile, a
// kitchen ticket and a lock-screen tile print the name alone.
package names

import "strings"

// Same reports whether a and b read as one name: the same words, whatever
// their case and however many spaces stand between them (a page shows a run
// of spaces as one).
func Same(a, b string) bool {
	return strings.EqualFold(squash(a), squash(b))
}

func squash(s string) string { return strings.Join(strings.Fields(s), " ") }

// Row is one thing that has a name: a category, an item or a person.
// Active is whether it is in use; a retired one's name is free.
type Row struct {
	ID     int64
	Name   string
	Active bool
}

// Clash is the first row in use, other than self, whose name reads as name;
// ok is false when there is none. self is the row being saved, 0 for a new
// one. A row whose saved name already reads as name is never asked about:
// the owner said yes to the pair once, and an edit of its price is not the
// moment to ask again.
func Clash(rows []Row, self int64, name string) (Row, bool) {
	for _, r := range rows {
		if self != 0 && r.ID == self && Same(r.Name, name) {
			return Row{}, false
		}
	}
	for _, r := range rows {
		if r.Active && r.ID != self && Same(r.Name, name) {
			return r, true
		}
	}
	return Row{}, false
}
