package kitchen

// Flow is how a station's tickets move (Phase 19 Task 14b1, ADR-451), kept
// on the station and not on each screen (KDS-20).
type Flow struct {
	// SkipPreparing gives a new ticket one button, Ready: a drink made in
	// thirty seconds has no Preparing (KDS-17). The server takes a bump
	// from new either way (ADR-175); this is what the board offers.
	SkipPreparing bool
	// ReadyWhenDone puts a ticket on the pass with its last dish: the tap
	// that marks the last one done (ADR-449) readies the ticket too.
	ReadyWhenDone bool
}

// BarFlow is a bar's to start with: no Preparing, and Ready by its button.
var BarFlow = Flow{SkipPreparing: true}

// DefaultFlow is a new station's flow: the bar's for the station coded
// "bar", as DefaultTiming is; Start, then Ready, for any other.
func DefaultFlow(code string) Flow {
	if code == "bar" {
		return BarFlow
	}
	return Flow{}
}

// Settings is everything a station keeps for its board: its minutes and
// its flow.
type Settings struct {
	Timing
	Flow
}

// DefaultSettings is a station's settings when it has none of its own: a
// board left on a code the venue no longer has.
func DefaultSettings(code string) Settings {
	return Settings{Timing: DefaultTiming(code), Flow: DefaultFlow(code)}
}
