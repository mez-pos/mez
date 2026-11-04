package kitchen

// StationKind is what a station is for (Phase 19 Task 14b2b1, ADR-453).
type StationKind string

const (
	// StationPrep makes items: tickets are sent to it, and its board makes them.
	StationPrep StationKind = "prep"
	// StationExpo makes nothing: its board sees every station's tickets,
	// and serves a table's from the pass at once (ADR-452).
	StationExpo StationKind = "expo"
)

// StationKinds is every kind, for the generated vocabulary.
func StationKinds() []StationKind { return []StationKind{StationPrep, StationExpo} }

// Valid reports whether k is a kind a station may be.
func (k StationKind) Valid() bool { return k == StationPrep || k == StationExpo }

// Makes reports whether items may be made at a station of this kind.
func (k StationKind) Makes() bool { return k == StationPrep }
