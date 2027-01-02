// Package install is what the mez on this computer is, and what its own
// person has asked of it (Phase 22, ADR-772). It knows nothing of HTTP or
// of the database: internal/api tells it to this computer, and "mez open"
// acts on it.
package install

// Kind is what an install is.
type Kind string

const (
	// Unset is an install with no venue: the wizard is to be run.
	Unset Kind = "unset"
	// Venue is an install that holds a venue, its main computer.
	Venue Kind = "venue"
)

// Kinds lists every kind, for the clients' types.
func Kinds() []Kind { return []Kind{Unset, Venue} }
