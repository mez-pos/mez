package menus

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/menu"
)

// station makes an active station of the venue through the service.
func (w *world) station(t *testing.T, venue int64, code, name string) int64 {
	t.Helper()
	id, err := w.s.CreateStation(context.Background(), venue, StationInput{Code: code, Name: name})
	if err != nil {
		t.Fatalf("creating station %q: %v", name, err)
	}
	return id
}

// printerFor gives a station a printer, as the printers screen does.
func (w *world) printerFor(t *testing.T, venue, station int64, name string) int64 {
	t.Helper()
	ctx := context.Background()
	var id int64
	err := w.d.WriteTx(ctx, func(q *gen.Queries) error {
		var err error
		id, err = q.CreatePrinter(ctx, gen.CreatePrinterParams{
			VenueID: venue, Name: name, Transport: "tcp", Address: "10.0.0.9", PaperMm: 80, LineColumns: 48, CreatedAt: now, UpdatedAt: now,
		})
		if err != nil {
			return err
		}
		n, err := q.SetStationPrinterByID(ctx, gen.SetStationPrinterByIDParams{PrinterID: sql.NullInt64{Int64: id, Valid: true}, Now: now, VenueID: venue, ID: station})
		return oneRow(n, err, ErrStationNotFound)
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// printerOf is the printer a station sends to, or 0.
func (w *world) printerOf(t *testing.T, venue, station int64) int64 {
	t.Helper()
	st, err := w.d.Queries().StationRouting(context.Background(), gen.StationRoutingParams{VenueID: venue, ID: station})
	if err != nil {
		t.Fatal(err)
	}
	return st.PrinterID.Int64
}

func stationByID(e Editor, id int64) (Station, bool) {
	i := slices.IndexFunc(e.Stations, func(s Station) bool { return s.ID == id })
	if i < 0 {
		return Station{}, false
	}
	return e.Stations[i], true
}

func TestCodesFromNames(t *testing.T) {
	tests := []struct{ name, want string }{
		{"Bar", "bar"},
		{"Juice Bar", "juice-bar"},
		{"  Pastry & Cakes ", "pastry-cakes"},
		{"Bar 2", "bar-2"},
		{"9 Lives", "lives"},
		{"--x--", "x"},
		{"Café Bar", "caf-bar"},
		{"123", ""},
		{"!!!", ""},
		{strings.Repeat("a", 31) + " b c", strings.Repeat("a", 31)},
		{strings.Repeat("ab ", 20), "ab-ab-ab-ab-ab-ab-ab-ab-ab-ab-ab"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := slug(tt.name)
			if got != tt.want {
				t.Errorf("slug(%q) = %q, want %q", tt.name, got, tt.want)
			}
			if got != "" && !validCode(got) {
				t.Errorf("slug(%q) = %q, which the schema would refuse", tt.name, got)
			}
		})
	}
}

func TestCreateAStation(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	before := w.version(t, plain)

	juice, err := w.s.CreateStation(ctx, plain, StationInput{Name: "  Juice Bar "})
	if err != nil {
		t.Fatal(err)
	}
	pastry := w.station(t, plain, "cakes", "Pastry")
	if w.version(t, plain) != before+2 || !slices.Equal(w.nudged, []int64{plain, plain}) {
		t.Errorf("version %d (was %d), nudged %v: two edits, two bumps", w.version(t, plain), before, w.nudged)
	}

	e := w.editor(t, plain)
	got, _ := stationByID(e, juice)
	// A juice bar is not "bar": a station's minutes are its owner's to set (ADR-447).
	if got != (Station{ID: juice, Code: "juice-bar", Name: "Juice Bar", Active: true, WarnMinutes: 8, LateMinutes: 15, Kind: kitchen.StationPrep}) {
		t.Errorf("juice = %+v: the code comes from the name, the name is trimmed", got)
	}
	if got, _ := stationByID(e, pastry); got.Code != "cakes" {
		t.Errorf("pastry = %+v: a code given is kept", got)
	}
	if n := len(e.Stations); n != 4 || e.Stations[2].ID != juice || e.Stations[3].ID != pastry {
		t.Errorf("stations = %+v: new ones go at the end", e.Stations)
	}
	if m, err := w.d.Menu(ctx, plain); err != nil || len(m.Stations) != 3 {
		t.Errorf("the till's stations: %+v, %v; kitchen and the two new ones", m.Stations, err)
	}

	// Another venue may use the same code.
	if _, err := w.s.CreateStation(ctx, gst, StationInput{Name: "Juice Bar"}); err != nil {
		t.Errorf("the same code at another venue: %v", err)
	}
}

func TestCreateAStationRefusals(t *testing.T) {
	tests := []struct {
		name  string
		in    StationInput
		field string
	}{
		{"no name", StationInput{Code: "x", Name: " "}, "name"},
		{"a long name", StationInput{Name: strings.Repeat("a", MaxNameLength+1)}, "name"},
		{"a name that makes no code", StationInput{Name: "123"}, "code"},
		{"a code in capitals", StationInput{Code: "Bar2", Name: "Bar"}, "code"},
		{"a code with a space", StationInput{Code: "juice bar", Name: "Juice"}, "code"},
		{"a code starting with a digit", StationInput{Code: "2bar", Name: "Bar"}, "code"},
		{"a code over 32", StationInput{Code: strings.Repeat("a", 33), Name: "Bar"}, "code"},
		{"a code in use", StationInput{Code: "kitchen", Name: "Second kitchen"}, "code"},
		{"a code a retired station holds", StationInput{Name: "Bar"}, "code"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t)
			before := w.version(t, plain)
			_, err := w.s.CreateStation(context.Background(), plain, tt.in)
			if fieldOf(err) != tt.field {
				t.Fatalf("err = %v, want a refusal of %q", err, tt.field)
			}
			if w.version(t, plain) != before || len(w.nudged) != 0 || len(w.editor(t, plain).Stations) != 2 {
				t.Error("a refusal must change nothing and tell nobody")
			}
		})
	}
}

func TestRenameAStation(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	r := w.refs[plain]
	if err := w.s.RenameStation(ctx, plain, r.kitchen, StationInput{Code: "ignored", Name: " Hot kitchen "}); err != nil {
		t.Fatal(err)
	}
	if got, _ := stationByID(w.editor(t, plain), r.kitchen); got.Name != "Hot kitchen" || got.Code != "kitchen" {
		t.Errorf("kitchen = %+v: the name changes, the code never does", got)
	}
	if err := w.s.RenameStation(ctx, plain, r.kitchen, StationInput{Name: ""}); fieldOf(err) != "name" {
		t.Errorf("an empty name: %v", err)
	}
	if err := w.s.RenameStation(ctx, plain, 999, StationInput{Name: "X"}); !errors.Is(err, ErrStationNotFound) {
		t.Errorf("a missing station: %v", err)
	}
	if err := w.s.RenameStation(ctx, plain, w.refs[gst].kitchen, StationInput{Name: "X"}); !errors.Is(err, ErrStationNotFound) {
		t.Errorf("another venue's station: %v", err)
	}
}

func TestOrderStations(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	r := w.refs[plain]
	juice := w.station(t, plain, "juice", "Juice")

	if err := w.s.OrderStations(ctx, plain, []int64{juice, r.bar, r.kitchen}); err != nil {
		t.Fatal(err)
	}
	var got []int64
	for _, s := range w.editor(t, plain).Stations {
		got = append(got, s.ID)
	}
	if !slices.Equal(got, []int64{juice, r.bar, r.kitchen}) {
		t.Errorf("order = %v, want juice, bar (retired), kitchen", got)
	}
	for _, stale := range [][]int64{
		{juice, r.kitchen},                   // a station missing
		{juice, r.bar, r.kitchen, r.kitchen}, // one twice
		{juice, r.bar, w.refs[gst].kitchen},  // another venue's
		nil,
	} {
		if err := w.s.OrderStations(ctx, plain, stale); !errors.Is(err, ErrStaleOrder) {
			t.Errorf("OrderStations(%v) = %v, want ErrStaleOrder", stale, err)
		}
	}
}

func TestRetireAStationNeedsToSayWhereThingsGo(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	r := w.refs[plain]
	juice := w.station(t, plain, "juice", "Juice")
	cat := w.category(t, plain, "Food")
	dosa := w.create(t, plain, w.item(plain, cat, "Dosa", 12000, ""))
	w.nudged = nil
	before := w.version(t, plain)

	tests := []struct {
		name string
		in   RetireInput
	}{
		{"naming nowhere", RetireInput{}},
		{"itself", RetireInput{MoveTo: r.kitchen}},
		{"a retired station", RetireInput{MoveTo: r.bar}},
		{"a station that is not there", RetireInput{MoveTo: 999}},
		{"another venue's station", RetireInput{MoveTo: w.refs[gst].kitchen}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := w.s.RetireStation(ctx, plain, r.kitchen, tt.in)
			if fieldOf(err) != "move_to" {
				t.Fatalf("err = %v, want a refusal of move_to", err)
			}
		})
	}
	e := w.editor(t, plain)
	if st, _ := stationByID(e, r.kitchen); !st.Active || e.Items[0].StationID != r.kitchen || e.Version != before || len(w.nudged) != 0 {
		t.Errorf("a refused retire changed something: %+v, item on %d, version %d (was %d), nudged %v", st, e.Items[0].StationID, e.Version, before, w.nudged)
	}

	moved, err := w.s.RetireStation(ctx, plain, r.kitchen, RetireInput{MoveTo: juice})
	if err != nil {
		t.Fatal(err)
	}
	if moved != (StationRetired{ItemsMoved: 1}) {
		t.Errorf("moved = %+v, want one item and no printer", moved)
	}
	e = w.editor(t, plain)
	if st, _ := stationByID(e, r.kitchen); st.Active {
		t.Error("the kitchen is still in service")
	}
	if i := slices.IndexFunc(e.Items, func(it Item) bool { return it.ID == dosa }); e.Items[i].StationID != juice {
		t.Errorf("dosa is on station %d, want juice %d", e.Items[i].StationID, juice)
	}
	if e.Version != before+1 || len(w.nudged) != 1 {
		t.Errorf("version %d (was %d), nudged %v: one edit, one bump", e.Version, before, w.nudged)
	}
	m, err := w.d.Menu(ctx, plain)
	if err != nil || len(m.Items) != 1 || m.Items[0].Station != "juice" {
		t.Errorf("the till's menu: %+v, %v; dosa goes to juice", m.Items, err)
	}
}

func TestRetiringAStationMovesRetiredItemsToo(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	r := w.refs[plain]
	juice := w.station(t, plain, "juice", "Juice")
	cat := w.category(t, plain, "Food")
	dosa := w.create(t, plain, w.item(plain, cat, "Dosa", 12000, ""))
	if err := w.s.SetItemActive(ctx, plain, dosa, false); err != nil {
		t.Fatal(err)
	}
	moved, err := w.s.RetireStation(ctx, plain, r.kitchen, RetireInput{MoveTo: juice})
	if err != nil || moved.ItemsMoved != 1 {
		t.Fatalf("moved %+v, %v: a retired item counts", moved, err)
	}
	// Brought back, it is on a station that is in service.
	if err := w.s.SetItemActive(ctx, plain, dosa, true); err != nil {
		t.Fatalf("bringing dosa back: %v", err)
	}
}

// TestRetireAStationWithTicketsToMake (BO-56, ADR-533): a station worked
// from a board, with a ticket still to make, is not retired, since its display
// would no longer offer it and nobody could mark the ticket ready. Once the
// ticket is on the pass, it can go. A station worked from paper alone never
// puts a ticket on the pass, so its tickets never leave the kitchen; they do
// not hold it (ADR-473).
func TestRetireAStationWithTicketsToMake(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	r := w.refs[plain]
	juice := w.station(t, plain, "juice", "Juice bar")
	w.openTicket(t, plain)
	ticket := func(seq int, station, status, readyAt string) {
		t.Helper()
		var ready any
		if readyAt != "" {
			ready = readyAt
		}
		if _, err := w.d.Writer().ExecContext(ctx,
			`INSERT INTO station_tickets (order_id, ticket_seq, venue_id, station, status, sent_at, ready_at)
			 VALUES ((SELECT id FROM orders WHERE public_id = 'ord_COURSE01'), ?, ?, ?, ?, '2026-11-11 10:00:00+00:00', ?)`,
			seq, plain, station, status, ready); err != nil {
			t.Fatal(err)
		}
	}
	ticket(1, "kitchen", "fired", "")
	ticket(2, "kitchen", "collected", "2026-11-11 09:30:00+00:00") // worked from a board
	ticket(3, "bar", "fired", "")                                  // printed, never bumped

	if _, err := w.s.RetireStation(ctx, plain, r.kitchen, RetireInput{MoveTo: juice}); fieldOf(err) != "id" {
		t.Fatalf("retiring a board's station with a ticket to make: %v, want it refused", err)
	}
	if st, _ := stationByID(w.editor(t, plain), r.kitchen); !st.Active {
		t.Fatal("the refused retire took the kitchen out of service")
	}
	if _, err := w.s.RetireStation(ctx, plain, r.bar, RetireInput{MoveTo: juice}); err != nil {
		t.Fatalf("retiring a station worked from paper: %v, want it retired", err)
	}

	if _, err := w.d.Writer().ExecContext(ctx,
		`UPDATE station_tickets SET status = 'ready', ready_at = '2026-11-11 10:05:00+00:00' WHERE station = 'kitchen' AND ticket_seq = 1`); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.RetireStation(ctx, plain, r.kitchen, RetireInput{MoveTo: juice}); err != nil {
		t.Fatalf("retiring the station once its ticket is on the pass: %v", err)
	}
}

// TestRetireAStationDishesWaitFor (BO-56, ADR-534): dishes rung up for a
// station and not yet sent, a dessert held for its course, would go to it
// once retired and no board would offer them; the station is not retired
// while any wait. Asked of the orders by its code.
func TestRetireAStationDishesWaitFor(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	r := w.refs[plain]
	juice := w.station(t, plain, "juice", "Juice bar")
	waiting := map[string]int{"kitchen": 2}
	var asked []string
	s, err := New(Options{DB: w.d, Unsent: func(_ context.Context, _ int64, station string) (int, error) {
		asked = append(asked, station)
		return waiting[station], nil
	}})
	if err != nil {
		t.Fatal(err)
	}

	_, err = s.RetireStation(ctx, plain, r.kitchen, RetireInput{MoveTo: juice})
	if fieldOf(err) != "id" || !strings.Contains(err.Error(), "2 items") {
		t.Fatalf("retiring a station two dishes wait for: %v, want it refused, saying 2 items", err)
	}
	if len(asked) != 1 || asked[0] != "kitchen" {
		t.Errorf("asked the orders about %v, want the kitchen by its code", asked)
	}
	waiting["kitchen"] = 0
	if _, err := s.RetireStation(ctx, plain, r.kitchen, RetireInput{MoveTo: juice}); err != nil {
		t.Fatalf("retiring once nothing waits: %v", err)
	}
}

func TestRetireAStationWithAPrinter(t *testing.T) {
	tests := []struct {
		name        string
		targetOwn   bool // the station it moves to has a printer already
		wantMoved   bool
		wantTargetP func(own, from int64) int64
	}{
		{"the printer follows when the other has none", false, true, func(_, from int64) int64 { return from }},
		{"the other keeps its own printer", true, false, func(own, _ int64) int64 { return own }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t)
			ctx := context.Background()
			r := w.refs[plain]
			juice := w.station(t, plain, "juice", "Juice")
			from := w.printerFor(t, plain, r.kitchen, "Pass")
			var own int64
			if tt.targetOwn {
				own = w.printerFor(t, plain, juice, "Juice printer")
			}

			// No items, but a printer: it still has to say where it goes.
			if _, err := w.s.RetireStation(ctx, plain, r.kitchen, RetireInput{}); fieldOf(err) != "move_to" {
				t.Fatalf("a printer and no destination: %v", err)
			}
			moved, err := w.s.RetireStation(ctx, plain, r.kitchen, RetireInput{MoveTo: juice})
			if err != nil {
				t.Fatal(err)
			}
			if moved.PrinterMoved != tt.wantMoved || moved.ItemsMoved != 0 {
				t.Errorf("moved = %+v", moved)
			}
			if got := w.printerOf(t, plain, juice); got != tt.wantTargetP(own, from) {
				t.Errorf("juice prints on %d, want %d", got, tt.wantTargetP(own, from))
			}
			if got := w.printerOf(t, plain, r.kitchen); got != 0 {
				t.Errorf("the retired kitchen still names printer %d", got)
			}
		})
	}
}

func TestRetireAStationThatCarriesNothing(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	juice := w.station(t, plain, "juice", "Juice")
	moved, err := w.s.RetireStation(ctx, plain, juice, RetireInput{})
	if err != nil || moved != (StationRetired{}) {
		t.Fatalf("an empty station: %+v, %v; it needs no destination", moved, err)
	}
	// Again: nothing to do.
	if moved, err = w.s.RetireStation(ctx, plain, juice, RetireInput{}); err != nil || moved != (StationRetired{}) {
		t.Errorf("retiring it again: %+v, %v", moved, err)
	}
	if _, err := w.s.RetireStation(ctx, plain, 999, RetireInput{}); !errors.Is(err, ErrStationNotFound) {
		t.Errorf("a missing station: %v", err)
	}
	if _, err := w.s.RetireStation(ctx, plain, w.refs[gst].kitchen, RetireInput{}); !errors.Is(err, ErrStationNotFound) {
		t.Errorf("another venue's station: %v", err)
	}
}

func TestTheLastStationInServiceStays(t *testing.T) {
	w := newWorld(t) // the bar is retired: the kitchen is the only one
	_, err := w.s.RetireStation(context.Background(), plain, w.refs[plain].kitchen, RetireInput{})
	if fieldOf(err) != "id" {
		t.Fatalf("err = %v, want the only station refused", err)
	}
	if st, _ := stationByID(w.editor(t, plain), w.refs[plain].kitchen); !st.Active {
		t.Error("the only station was retired")
	}
}

func TestRestoreAStation(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	r := w.refs[plain]
	before := w.version(t, plain)
	if err := w.s.RestoreStation(ctx, plain, r.bar); err != nil {
		t.Fatal(err)
	}
	if st, _ := stationByID(w.editor(t, plain), r.bar); !st.Active || w.version(t, plain) != before+1 {
		t.Errorf("bar = %+v, version %d (was %d)", st, w.version(t, plain), before)
	}
	m, err := w.d.Menu(ctx, plain)
	if err != nil || len(m.Stations) != 2 {
		t.Errorf("the till's stations: %+v, %v; the bar is back", m.Stations, err)
	}
	if err := w.s.RestoreStation(ctx, plain, 999); !errors.Is(err, ErrStationNotFound) {
		t.Errorf("a missing station: %v", err)
	}
}

// An item cannot name a station that is retired, when it is made or when it
// comes back.
func TestItemsAvoidRetiredStations(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	r := w.refs[plain]
	cat := w.category(t, plain, "Food")
	in := w.item(plain, cat, "Dosa", 12000, "")
	in.StationID = r.bar
	if _, err := w.s.CreateItem(ctx, plain, in); fieldOf(err) != "station_id" {
		t.Fatalf("a new item on a retired station: %v", err)
	}
	dosa := w.create(t, plain, w.item(plain, cat, "Dosa", 12000, ""))
	if err := w.s.SetItemActive(ctx, plain, dosa, false); err != nil {
		t.Fatal(err)
	}
	if _, err := w.d.Writer().ExecContext(ctx, `UPDATE items SET station_id = ? WHERE id = ?`, r.bar, dosa); err != nil {
		t.Fatal(err)
	}
	if err := w.s.SetItemActive(ctx, plain, dosa, true); fieldOf(err) != "station_id" {
		t.Errorf("bringing back an item on a retired station: %v", err)
	}
}

// A station's minutes (ADR-447): its code's to start with, its owner's to
// set, kept when an edit says nothing of them, and never Late before Waiting.
func TestAStationKeepsItsMinutes(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	minutes := func(id int64) (int64, int64) {
		t.Helper()
		st, ok := stationByID(w.editor(t, plain), id)
		if !ok {
			t.Fatalf("no station %d", id)
		}
		return st.WarnMinutes, st.LateMinutes
	}
	// Given none, a new station takes a kitchen's (a bar's are the domain's to test: this venue has its bar).
	pass := w.station(t, plain, "", "Pass")
	if warn, late := minutes(pass); warn != 8 || late != 15 {
		t.Errorf("a new station starts at %d and %d, want 8 and 15", warn, late)
	}
	grill, err := w.s.CreateStation(ctx, plain, StationInput{Name: "Grill", WarnMinutes: 12, LateMinutes: 20})
	if err != nil {
		t.Fatal(err)
	}
	if warn, late := minutes(grill); warn != 12 || late != 20 {
		t.Errorf("the grill keeps %d and %d, want 12 and 20", warn, late)
	}

	// A rename that says nothing of them keeps them; one that sets one keeps the other.
	if err := w.s.RenameStation(ctx, plain, grill, StationInput{Name: "Tandoor"}); err != nil {
		t.Fatal(err)
	}
	if warn, late := minutes(grill); warn != 12 || late != 20 {
		t.Errorf("renamed, the grill has %d and %d", warn, late)
	}
	if err := w.s.RenameStation(ctx, plain, grill, StationInput{Name: "Tandoor", LateMinutes: 25}); err != nil {
		t.Fatal(err)
	}
	if warn, late := minutes(grill); warn != 12 || late != 25 {
		t.Errorf("late moved, the grill has %d and %d", warn, late)
	}

	var bad *Invalid
	if err := w.s.RenameStation(ctx, plain, grill, StationInput{Name: "Tandoor", WarnMinutes: 30}); !errors.As(err, &bad) || bad.Field != "late_minutes" {
		t.Errorf("waiting after late: %v", err)
	}
	if _, err := w.s.CreateStation(ctx, plain, StationInput{Name: "Pass", WarnMinutes: 5, LateMinutes: 300}); !errors.As(err, &bad) || bad.Field != "late_minutes" {
		t.Errorf("late past four hours: %v", err)
	}
	if warn, late := minutes(grill); warn != 12 || late != 25 {
		t.Errorf("a refused edit changed the grill to %d and %d", warn, late)
	}
	if err := w.s.RenameStation(ctx, plain, 9999, StationInput{Name: "Nowhere"}); !errors.Is(err, ErrStationNotFound) {
		t.Errorf("another venue's station: %v", err)
	}
}

// A station's flow (ADR-451): its code's to start with (a bar skips
// Preparing), its owner's to set, and kept when an edit says nothing of it.
func TestAStationKeepsItsFlow(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	flow := func(id int64) (bool, bool) {
		t.Helper()
		st, ok := stationByID(w.editor(t, plain), id)
		if !ok {
			t.Fatalf("no station %d", id)
		}
		return st.SkipPreparing, st.ReadyWhenDone
	}
	yes, no := true, false
	pass := w.station(t, plain, "", "Pass")
	if skip, ready := flow(pass); skip || ready {
		t.Errorf("a new station starts with skip %v, ready when done %v", skip, ready)
	}
	juice, err := w.s.CreateStation(ctx, plain, StationInput{Name: "Juices", SkipPreparing: &yes, ReadyWhenDone: &yes})
	if err != nil {
		t.Fatal(err)
	}
	if skip, ready := flow(juice); !skip || !ready {
		t.Errorf("made with both on: skip %v, ready when done %v", skip, ready)
	}
	// A rename that says nothing of them, or only of the minutes, keeps them.
	if err := w.s.RenameStation(ctx, plain, juice, StationInput{Name: "Juice bar", WarnMinutes: 4, LateMinutes: 9}); err != nil {
		t.Fatal(err)
	}
	if skip, ready := flow(juice); !skip || !ready {
		t.Errorf("renamed: skip %v, ready when done %v", skip, ready)
	}
	if err := w.s.RenameStation(ctx, plain, juice, StationInput{Name: "Juice bar", ReadyWhenDone: &no}); err != nil {
		t.Fatal(err)
	}
	if skip, ready := flow(juice); !skip || ready {
		t.Errorf("ready when done off: skip %v, ready when done %v", skip, ready)
	}
	// A refused edit changes none of it.
	var bad *Invalid
	if err := w.s.RenameStation(ctx, plain, juice, StationInput{Name: "Juice bar", WarnMinutes: 30, SkipPreparing: &no}); !errors.As(err, &bad) {
		t.Errorf("waiting after late: %v", err)
	}
	if skip, _ := flow(juice); !skip {
		t.Error("a refused edit turned Preparing back on")
	}
}

// An expo (ADR-453): a station that makes nothing. Its kind is chosen when it
// is made and kept; no item is made there, a retired station's items do not
// go to it, a venue keeps a station that makes items, and an import does not
// offer it.
func TestAnExpoStation(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	r := w.refs[plain] // the kitchen in service, the bar retired
	if _, err := w.s.CreateStation(ctx, plain, StationInput{Name: "Line", Kind: "line"}); fieldOf(err) != "kind" {
		t.Errorf("a kind there is not: %v", err)
	}
	pass, err := w.s.CreateStation(ctx, plain, StationInput{Name: "Pass", Kind: kitchen.StationExpo})
	if err != nil {
		t.Fatal(err)
	}
	kindOf := func(id int64) kitchen.StationKind {
		t.Helper()
		st, ok := stationByID(w.editor(t, plain), id)
		if !ok {
			t.Fatalf("no station %d", id)
		}
		return st.Kind
	}
	if kindOf(pass) != kitchen.StationExpo || kindOf(r.kitchen) != kitchen.StationPrep {
		t.Errorf("kinds: the pass %q, the kitchen %q", kindOf(pass), kindOf(r.kitchen))
	}
	// Kept: an edit cannot make an expo a prep station.
	if err := w.s.RenameStation(ctx, plain, pass, StationInput{Name: "Expo", Kind: kitchen.StationPrep}); err != nil {
		t.Fatal(err)
	}
	if kindOf(pass) != kitchen.StationExpo {
		t.Error("an edit changed the expo's kind")
	}

	// No item is made at an expo, made there or moved there.
	cat := w.category(t, plain, "Food")
	at := w.item(plain, cat, "Dosa", 12000, "")
	at.StationID = pass
	if _, err := w.s.CreateItem(ctx, plain, at); fieldOf(err) != "station_id" {
		t.Errorf("an item made at the expo: %v", err)
	}
	dosa := w.create(t, plain, w.item(plain, cat, "Dosa", 12000, ""))
	if err := w.s.UpdateItem(ctx, plain, dosa, at); fieldOf(err) != "station_id" {
		t.Errorf("an item moved to the expo: %v", err)
	}

	// The kitchen is the only station in service that makes items: the expo beside it does not count.
	if _, err := w.s.RetireStation(ctx, plain, r.kitchen, RetireInput{MoveTo: pass}); fieldOf(err) != "id" {
		t.Errorf("the last station that makes items retired: %v", err)
	}
	juice := w.station(t, plain, "juice", "Juice")
	if _, err := w.s.RetireStation(ctx, plain, r.kitchen, RetireInput{MoveTo: pass}); fieldOf(err) != "move_to" {
		t.Errorf("the kitchen's items moved to the expo: %v", err)
	}
	// The expo retires alone: it carries nothing, and is not what keeps the venue making.
	if _, err := w.s.RetireStation(ctx, plain, pass, RetireInput{}); err != nil {
		t.Errorf("the expo retired: %v", err)
	}
	if _, err := w.s.RetireStation(ctx, plain, r.kitchen, RetireInput{MoveTo: juice}); err != nil {
		t.Errorf("the kitchen retired to the juice bar: %v", err)
	}

	// An import offers the stations items are made at, and not the expo.
	if err := w.s.RestoreStation(ctx, plain, pass); err != nil {
		t.Fatal(err)
	}
	var offered menu.ImportVenue
	if err := w.d.WriteTx(ctx, func(q *gen.Queries) error { return importChoices(ctx, q, plain, &offered) }); err != nil {
		t.Fatal(err)
	}
	for _, c := range offered.Stations {
		if c.ID == pass {
			t.Errorf("an import offers the expo: %+v", offered.Stations)
		}
	}
}
