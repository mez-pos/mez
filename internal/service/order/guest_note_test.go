package order

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// TestGuestNote: a guest's note is what the kitchen's printer prints, one
// line, at most MaxGuestNote characters, and trimmed (ADR-600).
func TestGuestNote(t *testing.T) {
	tests := []struct {
		name, in, want string
		char           rune
		long           bool
	}{
		{name: "none", in: "", want: ""},
		{name: "only spaces is none", in: "   ", want: ""},
		{name: "trimmed", in: "  no onions ", want: "no onions"},
		{name: "punctuation and digits", in: `Less spicy (2/5), "extra" chutney; ok?`, want: `Less spicy (2/5), "extra" chutney; ok?`},
		{name: "an accent the printer spells", in: "café au lait", want: "café au lait"},
		{name: "the rupee sign", in: "₹20 extra is fine", want: "₹20 extra is fine"},
		{name: "a curly quote", in: "chef’s choice", want: "chef’s choice"},
		{name: "as long as it may be", in: strings.Repeat("a", MaxGuestNote), want: strings.Repeat("a", MaxGuestNote)},
		{name: "long once trimmed is fine", in: " " + strings.Repeat("a", MaxGuestNote) + " ", want: strings.Repeat("a", MaxGuestNote)},
		{name: "one too long", in: strings.Repeat("a", MaxGuestNote+1), long: true},
		{name: "an emoji", in: "no 🥜 please", char: '🥜'},
		{name: "Devanagari", in: "कम मसाला", char: 'क'},
		{name: "a second line", in: "no onions\nno garlic", char: '\n'},
		{name: "a zero-width space", in: "no\u200bonions", char: '\u200b'},
		{name: "a printer's escape", in: "\x1b@", char: '\x1b'},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := guestNote(tt.in, "Masala dosa")
			var ne *NoteError
			switch {
			case tt.long || tt.char != 0:
				if !errors.As(err, &ne) || !errors.Is(err, ErrGuestNote) || ne.Dish != "Masala dosa" || ne.Char != tt.char {
					t.Errorf("guestNote(%q) = %q, %v; want refused with %q", tt.in, got, err, tt.char)
				}
			case err != nil || got != tt.want:
				t.Errorf("guestNote(%q) = %q, %v; want %q", tt.in, got, err, tt.want)
			}
		})
	}
}

// notedRound is the round most tests place, with a note on the flat white
// and one on the order.
func notedRound(g guestMenu, table int64) PlaceRound {
	cmd := g.twoOatAndABrownie(table)
	cmd.LineNotes, cmd.Note = []string{"extra hot", ""}, "a birthday, one candle"
	return cmd
}

// wantNotes fails unless the order's notes are the noted round's, on its
// flat white at seq white, and no ticket the round sent is marked CHANGED:
// they went out with the notes on them.
func wantNotes(t *testing.T, s *Service, orderID, white int64) {
	t.Helper()
	res, err := s.Order(context.Background(), 1, orderID)
	if err != nil {
		t.Fatal(err)
	}
	st := res.State
	want := []order.Note{
		{Seq: white + 2, Scope: order.ScopeLine, LineID: white, Text: "extra hot"},
		{Seq: white + 3, Scope: order.ScopeOrder, Text: "a birthday, one candle"},
	}
	if !reflect.DeepEqual(st.Notes, want) {
		t.Errorf("notes = %+v, want %+v", st.Notes, want)
	}
	for _, tk := range st.Tickets {
		if tk.Seq > white+3 && tk.ChangedSeq != 0 {
			t.Errorf("the %s ticket at %d is marked changed at %d", tk.Station, tk.Seq, tk.ChangedSeq)
		}
		if tk.Seq <= white+3 {
			t.Errorf("a ticket at %d, before the notes: they go before the round's tickets", tk.Seq)
		}
	}
}

// TestARoundTakesItsNotesToTheKitchen: at a table whose phone is of the
// party, the round's notes go onto the ticket with its lines, before their
// tickets, and the answer and the round tracked say them back.
func TestARoundTakesItsNotesToTheKitchen(t *testing.T) {
	s, d, _ := newService(t)
	g := seedGuestMenu(t, d)
	ctx := context.Background()
	opened := open(t, s) // table 4, seq 1

	round, err := party(t, s).PlaceRound(ctx, guest("k1"), notedRound(g, 4))
	if err != nil {
		t.Fatal(err)
	}
	wantSaid := RoundNotes{Lines: []string{"extra hot", ""}, Order: "a birthday, one candle"}
	if round.Status != RoundSent || !reflect.DeepEqual(round.Notes, wantSaid) {
		t.Fatalf("round = %+v", round)
	}
	wantNotes(t, s, opened.OrderID, 2)

	tracked, err := s.TrackRound(ctx, 1, 4, round.PublicID)
	if err != nil || !reflect.DeepEqual(tracked.Notes, wantSaid) {
		t.Errorf("tracked = %+v, %v", tracked.Notes, err)
	}
	again, err := party(t, s).PlaceRound(ctx, guest("k1"), notedRound(g, 4))
	if err != nil || !again.Replayed || !reflect.DeepEqual(again.Notes, wantSaid) {
		t.Errorf("placed again = %+v, %v", again, err)
	}
}

// TestARequestKeepsItsNotesUntilItIsAccepted: staff read them before they
// answer, and accepting puts them on the ticket.
func TestARequestKeepsItsNotesUntilItIsAccepted(t *testing.T) {
	w := newRequestWorld(t)
	ctx := context.Background()
	round, err := party(t, w.s).PlaceRound(ctx, guest("k1"), notedRound(w.g, 4))
	if err != nil || round.Status != RoundWaiting {
		t.Fatalf("round = %+v, %v", round, err)
	}
	list, err := w.s.WaitingRounds(ctx, 1)
	if err != nil || len(list) != 1 || list[0].Notes.Order != "a birthday, one candle" || list[0].Notes.Lines[0] != "extra hot" {
		t.Fatalf("waiting = %+v, %v", list, err)
	}
	got, err := w.s.AcceptRound(ctx, cashier("click-1"), round.PublicID, AcceptRequest{})
	if err != nil {
		t.Fatal(err)
	}
	// seq 1 the ticket opened, 2 and 3 the round's lines.
	wantNotes(t, w.s, got.Round.OrderID, 2)
}

// TestARoundPaidForTakesItsNotes: where guests pay first the notes wait
// with the round, and reach the ticket once it is paid; an order to collect
// carries them the same way.
func TestARoundPaidForTakesItsNotes(t *testing.T) {
	w := newPrepayWorld(t, true, PayFirst)
	ctx := context.Background()
	held, err := party(t, w.s).PlaceRound(ctx, guest("k1"), notedRound(w.g, 4))
	if err != nil || held.Status != RoundUnpaid {
		t.Fatalf("round = %+v, %v", held, err)
	}
	sent, err := w.s.SendPaidRound(ctx, 1, held.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	wantNotes(t, w.s, sent.OrderID, 2)

	cmd := w.g.pickup()
	cmd.LineNotes, cmd.Note = []string{"extra hot", ""}, "a birthday, one candle"
	placed, err := w.s.PlacePickup(ctx, guest("p1"), cmd)
	if err != nil || placed.Notes.Order != "a birthday, one candle" {
		t.Fatalf("to collect = %+v, %v", placed, err)
	}
	collected, err := w.s.SendPaidRound(ctx, 1, placed.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	wantNotes(t, w.s, collected.OrderID, 2)
}

// TestAGuestsNotesPrintOnTheirTicket: the kitchen's ticket for a round
// prints its dish's note and the order's, and no CHANGED slip besides,
// though the notes are appended in the command that sends it (ADR-600). A
// later round's note on the order changes the ticket sent before it, as a
// waiter's would (ADR-446).
func TestAGuestsNotesPrintOnTheirTicket(t *testing.T) {
	_, d, _ := newService(t)
	g := seedGuestMenu(t, d)
	ctx := context.Background()
	for _, stmt := range []string{
		`INSERT INTO printers (id, venue_id, name, transport, address, created_at, updated_at)
		 VALUES (2, 1, 'Kitchen', 'tcp', '10.0.0.6', '2026-09-18 04:30:00+00:00', '2026-09-18 04:30:00+00:00')`,
		`UPDATE stations SET printer_id = 2 WHERE venue_id = 1 AND code = 'kitchen'`,
	} {
		if _, err := d.Writer().ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	s, err := New(Options{DB: d, Clock: fixedClock{}, Prints: &waker{}})
	if err != nil {
		t.Fatal(err)
	}
	open(t, s) // table 4
	cmd := g.twoOatAndABrownie(4)
	cmd.LineNotes, cmd.Note = []string{"", "warm it, please"}, "a birthday"
	if _, err := party(t, s).PlaceRound(ctx, guest("k1"), cmd); err != nil {
		t.Fatal(err)
	}
	printed := jobs(t, d)
	if len(printed) != 1 || printed[0].Label != "Kitchen ticket, Table 4" {
		t.Fatalf("printed %+v, want the kitchen's ticket alone", printed)
	}
	p := string(payload(t, d, printed[0].ID))
	for _, want := range []string{"1  BROWNIE", "NOTE: warm it, please", "ORDER NOTE: a birthday"} {
		if !strings.Contains(p, want) {
			t.Errorf("no %q on the ticket:\n%s", want, p)
		}
	}

	next := PlaceRound{TableID: 4, Picks: cmd.Picks[1:], Note: "no rush"}
	if _, err := party(t, s).PlaceRound(ctx, guest("k2"), next); err != nil {
		t.Fatal(err)
	}
	var labels []string
	for _, j := range jobs(t, d)[1:] {
		labels = append(labels, j.Label)
	}
	slices.Sort(labels)
	if want := []string{"Kitchen ticket CHANGED, Table 4", "Kitchen ticket, Table 4"}; !slices.Equal(labels, want) {
		t.Errorf("the next round printed %q, want %q", labels, want)
	}
}

// TestANoteIsRefused: too long, a character the printer cannot print, a
// list of notes that is not one a line, or another note under a key already
// used; each before anything is kept. A note of nothing but spaces is none.
func TestANoteIsRefused(t *testing.T) {
	s, d, _ := newService(t)
	g := seedGuestMenu(t, d)
	ctx := context.Background()
	open(t, s) // table 4

	refused := []struct {
		name string
		with func(*PlaceRound)
		dish string
		char rune
	}{
		{"too long on a dish", func(c *PlaceRound) { c.LineNotes = []string{"", strings.Repeat("x", MaxGuestNote+1)} }, "Brownie", 0},
		{"an emoji on the order", func(c *PlaceRound) { c.Note = "happy birthday 🎂" }, "", '🎂'},
		{"two lines on a dish", func(c *PlaceRound) { c.LineNotes = []string{"no foam\nhot", ""} }, "Flat white", '\n'},
	}
	for i, tt := range refused {
		cmd := g.twoOatAndABrownie(4)
		tt.with(&cmd)
		_, err := party(t, s).PlaceRound(ctx, guest("bad-"+string(rune('a'+i))), cmd)
		var ne *NoteError
		if !errors.As(err, &ne) || ne.Dish != tt.dish || ne.Char != tt.char {
			t.Errorf("%s: err = %v, want a note refused on %q with %q", tt.name, err, tt.dish, tt.char)
		}
	}
	cmd := g.twoOatAndABrownie(4)
	cmd.LineNotes = []string{"extra hot"}
	if _, err := party(t, s).PlaceRound(ctx, guest("short"), cmd); !errors.Is(err, ErrInvalidCommand) {
		t.Errorf("one note for two lines: %v, want ErrInvalidCommand", err)
	}
	var kept int
	if err := d.Writer().QueryRowContext(ctx, `SELECT count(*) FROM guest_rounds`).Scan(&kept); err != nil || kept != 0 {
		t.Errorf("%d rounds kept after refusals, %v", kept, err)
	}

	// Spaces are no note: nothing on the ticket, and nothing kept beside the
	// round, as for a round from before notes.
	blank := g.twoOatAndABrownie(4)
	blank.LineNotes, blank.Note = []string{"  ", ""}, " "
	round, err := party(t, s).PlaceRound(ctx, guest("k1"), blank)
	if err != nil || round.Notes.Lines != nil || round.Notes.Order != "" {
		t.Fatalf("round = %+v, %v", round, err)
	}
	var stored string
	if err := d.Writer().QueryRowContext(ctx, `SELECT notes FROM guest_rounds WHERE public_id = ?`, round.PublicID).Scan(&stored); err != nil || stored != "" {
		t.Errorf("stored %q, %v; want nothing", stored, err)
	}
	res, err := s.Order(ctx, 1, round.OrderID)
	if err != nil || len(res.State.Notes) != 0 {
		t.Errorf("notes on the ticket %+v, %v", res.State.Notes, err)
	}

	// The same key with a note written since is another order.
	other := g.twoOatAndABrownie(4)
	other.Note = "no rush"
	if _, err := party(t, s).PlaceRound(ctx, guest("k1"), other); !errors.Is(err, ErrIdempotencyKeyReused) {
		t.Errorf("the key again with a note: %v, want ErrIdempotencyKeyReused", err)
	}
}
