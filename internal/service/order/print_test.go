package order

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/device/escpos"
	"github.com/mez-pos/mez/internal/device/printq"
	"github.com/mez-pos/mez/internal/domain/order"
)

// waker counts wakes.
type waker struct{ n atomic.Int64 }

func (w *waker) Wake() { w.n.Add(1) }

// printingService is a service that queues print jobs, at a venue with a
// receipt printer (1, 58mm), a kitchen printer (2) on the kitchen station,
// and a bar station with no printer.
func printingService(t *testing.T, receipt bool) (*Service, *db.DB, *waker) {
	t.Helper()
	_, d, _ := newService(t)
	w := &waker{}
	s, err := New(Options{DB: d, Clock: fixedClock{}, Prints: w})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, stmt := range []string{
		`INSERT INTO printers (venue_id, name, transport, address, paper_mm, line_columns, is_receipt, created_at, updated_at)
		 VALUES (1, 'Counter', 'tcp', '10.0.0.5', 58, 32, 1, '2026-09-18 04:30:00+00:00', '2026-09-18 04:30:00+00:00')`,
		`INSERT INTO printers (venue_id, name, transport, address, created_at, updated_at)
		 VALUES (1, 'Kitchen', 'tcp', '10.0.0.6', '2026-09-18 04:30:00+00:00', '2026-09-18 04:30:00+00:00')`,
		`INSERT INTO stations (venue_id, code, name, printer_id, created_at, updated_at)
		 VALUES (1, 'kitchen', 'Kitchen', 2, '2026-09-18 04:30:00+00:00', '2026-09-18 04:30:00+00:00')`,
		`INSERT INTO stations (venue_id, code, name, created_at, updated_at)
		 VALUES (1, 'bar', 'Bar', '2026-09-18 04:30:00+00:00', '2026-09-18 04:30:00+00:00')`,
	} {
		if _, err := d.Writer().ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	if !receipt {
		if _, err := d.Writer().ExecContext(ctx, `UPDATE printers SET is_receipt = 0 WHERE id = 1`); err != nil {
			t.Fatal(err)
		}
	}
	return s, d, w
}

func jobs(t *testing.T, d *db.DB) []gen.PrintJobsForVenueRow {
	t.Helper()
	all, err := d.Queries().PrintJobsForVenue(context.Background(), gen.PrintJobsForVenueParams{VenueID: 1, Since: now.Add(-24 * time.Hour), MaxJobs: 100})
	if err != nil {
		t.Fatal(err)
	}
	return all
}

func payload(t *testing.T, d *db.DB, id int64) []byte {
	t.Helper()
	j, err := d.Queries().PrintJobByID(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return j.Payload
}

// TestTheKitchenTicketsFace: the ticket names its tables as the kitchen
// board does, joined ones too, says how it is served, for how many and who
// sent it, and, when one send went to two stations, "1 of 2", the bar's
// display counted though it prints nothing; a guest's phone is Guest
// (Phase 19 Task 16a1).
func TestTheKitchenTicketsFace(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	for _, stmt := range []string{
		`UPDATE tables SET name = 'Patio 2' WHERE id = 4`,
		`UPDATE tables SET name = 'Garden' WHERE id = 5`,
		`INSERT INTO roles (id, venue_id, name, created_at) VALUES (90, 1, 'Cashier', '2026-09-18 04:30:00+00:00')`,
		`INSERT INTO staff (id, public_id, venue_id, role_id, name, pin_hash, created_at, updated_at)
		 VALUES (7, 'stf_ASHA0001', 1, 90, 'Asha', 'x', '2026-09-18 04:30:00+00:00', '2026-09-18 04:30:00+00:00')`,
	} {
		if _, err := d.Writer().ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	m := cashier("")
	id := open(t, s).OrderID
	must(t)(s.JoinTables(ctx, m, id, JoinTables{Tables: []int64{5}}))
	must(t)(s.AddLine(ctx, m, id, dosa(2)))
	must(t)(s.AddLine(ctx, m, id, coffee(1)))
	must(t)(s.Send(ctx, m, id))
	got := jobs(t, d)
	if len(got) != 1 {
		t.Fatalf("one send to the kitchen and the bar's display: %d jobs", len(got))
	}
	if got[0].Label != "Kitchen ticket, Patio 2 + Garden" {
		t.Errorf("label = %q", got[0].Label)
	}
	p := string(payload(t, d, got[0].ID))
	for _, want := range []string{"PATIO 2 +", "GARDEN", "DINE IN  2 guests  Asha", "2  MASALA DOSA", "Kitchen  1 of 2", "1 item / 2 pcs"} {
		if !strings.Contains(p, want) {
			t.Errorf("no %q on the ticket:\n%s", want, p)
		}
	}
	if strings.Contains(p, "TABLE") {
		t.Errorf("named tables print with TABLE before them:\n%s", p)
	}
	// Queued with where its head ends, for a late line there (ADR-591).
	if j, err := d.Queries().PrintJobByID(ctx, got[0].ID); err != nil || !j.HeadEnd.Valid {
		t.Errorf("the ticket's job has no head's end: %v", err)
	} else if head, rest := string(j.Payload[:j.HeadEnd.Int64]), string(j.Payload[j.HeadEnd.Int64:]); !strings.Contains(head, "Asha") ||
		strings.Contains(head, "MASALA DOSA") || !strings.Contains(rest, "MASALA DOSA") {
		t.Errorf("the head ends in the wrong place:\nhead %q\nrest %q", head, rest)
	}

	// A guest's phone sends as nobody on the staff.
	guest := Meta{VenueID: 1, DeviceID: 3}
	other := must(t)(s.Open(ctx, m, OpenOrder{Channel: order.ChannelCounter, TableID: 6, Covers: 1})).OrderID
	must(t)(s.AddLine(ctx, m, other, dosa(1)))
	must(t)(s.Send(ctx, guest, other))
	got = jobs(t, d)
	var last gen.PrintJobsForVenueRow
	for _, j := range got {
		if j.ID > last.ID {
			last = j
		}
	}
	p = string(payload(t, d, last.ID))
	if !strings.Contains(p, "TABLE 6") || !strings.Contains(p, "DINE IN  1 guest  Guest") || strings.Contains(p, " of ") {
		t.Errorf("a guest's ticket at table 6, alone at its station:\n%s", p)
	}
}

// TestKitchenDeltaTickets: a sent line voided prints VOIDED at its station
// with why, a note on a sent line CHANGED there, and the order's note
// CHANGED at every station with a printer that has its tickets; a change
// before a send, a note on a voided line and a station with no printer
// print nothing (Phase 19 Task 16a2).
func TestKitchenDeltaTickets(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	m := cashier("")
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, id, dosa(1)))   // line 2, the kitchen
	must(t)(s.AddLine(ctx, m, id, coffee(1))) // line 3, the bar: no printer
	must(t)(s.AddLine(ctx, m, id, dosa(2)))   // line 4, the kitchen
	must(t)(s.AddNote(ctx, m, id, AddNote{Scope: order.ScopeOrder, Text: "before the send"}))
	must(t)(s.Send(ctx, m, id))
	newest := func() []gen.PrintJobsForVenueRow {
		t.Helper()
		var out []gen.PrintJobsForVenueRow
		for _, j := range jobs(t, d) {
			if j.Label != "Kitchen ticket, Table 4" {
				out = append(out, j)
			}
		}
		return out
	}
	if got := newest(); len(got) != 0 {
		t.Fatalf("a note before the send printed: %+v", got)
	}

	must(t)(s.VoidLine(ctx, m, id, VoidLine{LineID: 2, ReasonCode: "guest_changed_mind", AuthorisedBy: 7}))
	got := newest()
	if len(got) != 1 || got[0].Label != "Kitchen ticket VOIDED, Table 4" || got[0].Station != "kitchen" || got[0].PrinterID.Int64 != 2 {
		t.Fatalf("after a void: %+v", got)
	}
	p := string(payload(t, d, got[0].ID))
	for _, want := range []string{"VOIDED", "DO NOT MAKE", "of the ticket sent", "1  MASALA DOSA", "Why: changed their mind"} {
		if !strings.Contains(p, want) {
			t.Errorf("no %q on the void:\n%s", want, p)
		}
	}
	if strings.Contains(p, "2  MASALA DOSA") {
		t.Errorf("the void prints the line not voided:\n%s", p)
	}

	// A note on the voided line is history; a note on the bar's coffee goes
	// to a display. Neither prints.
	must(t)(s.AddNote(ctx, m, id, AddNote{Scope: order.ScopeLine, LineID: 2, Text: "sent back"}))
	must(t)(s.AddNote(ctx, m, id, AddNote{Scope: order.ScopeLine, LineID: 3, Text: "extra hot"}))
	if got := newest(); len(got) != 1 {
		t.Fatalf("a note on a voided line or at a display printed: %d deltas", len(got))
	}

	must(t)(s.AddNote(ctx, m, id, AddNote{Scope: order.ScopeLine, LineID: 4, Text: "extra crispy"}))
	must(t)(s.AddNote(ctx, m, id, AddNote{Scope: order.ScopeOrder, Text: "birthday, a candle"}))
	got = newest()
	var changed []string
	for _, j := range got {
		if j.Label == "Kitchen ticket CHANGED, Table 4" {
			changed = append(changed, string(payload(t, d, j.ID)))
		}
	}
	if len(got) != 3 || len(changed) != 2 {
		t.Fatalf("after two notes: %+v", got)
	}
	var line, whole string
	for _, p := range changed {
		if strings.Contains(p, "NOTE: extra crispy") {
			line = p
		}
		if strings.Contains(p, "ORDER NOTE: birthday, a candle") {
			whole = p
		}
	}
	if !strings.Contains(line, "2  MASALA DOSA") || !strings.Contains(line, "READ BEFORE MAKING") {
		t.Errorf("the line's note:\n%s", line)
	}
	if whole == "" || strings.Contains(whole, "before the send") || strings.Contains(whole, "MASALA") {
		t.Errorf("the order's note prints it alone:\n%s", whole)
	}
}

// TestKitchenMovedTickets: a party moved after its tickets were sent prints
// MOVED at each station with a printer that holds one not yet served, where
// it was and where it goes, of the ticket sent at its time, and nothing to
// make; once the station's tickets are served a move prints nothing there,
// and a counter ticket seated says it came from the counter (EC-17,
// ADR-589).
func TestKitchenMovedTickets(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	m := cashier("")
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, id, dosa(1)))   // the kitchen
	must(t)(s.AddLine(ctx, m, id, coffee(1))) // the bar: no printer
	sent := must(t)(s.Send(ctx, m, id))
	moved := func() []gen.PrintJobsForVenueRow {
		t.Helper()
		var out []gen.PrintJobsForVenueRow
		for _, j := range jobs(t, d) {
			if strings.Contains(j.Label, "MOVED") {
				out = append(out, j)
			}
		}
		return out
	}

	// A table joined to the party goes with it: where it was is both.
	must(t)(s.JoinTables(ctx, m, id, JoinTables{Tables: []int64{8}}))
	must(t)(s.MoveTable(ctx, m, id, MoveTable{From: 4, To: 5}))
	got := moved()
	if len(got) != 1 || got[0].Label != "Kitchen ticket MOVED, Table 5 + 8" || got[0].Station != "kitchen" || got[0].PrinterID.Int64 != 2 {
		t.Fatalf("after a move: %+v", got)
	}
	p := string(payload(t, d, got[0].ID))
	for _, want := range []string{"MOVED", "FROM TABLE 4 + 8 TO TABLE 5 + 8", "of the ticket sent", "TABLE 5 + 8"} {
		if !strings.Contains(p, want) {
			t.Errorf("no %q on the move:\n%s", want, p)
		}
	}
	if strings.Contains(p, "MASALA DOSA") || strings.Contains(p, "MAKE") {
		t.Errorf("a move asks for something to make:\n%s", p)
	}

	// Served, the dosa is at table 5 already: a move after it prints nothing.
	var kitchen int64
	for _, tk := range sent.State.Tickets {
		if tk.Station == "kitchen" {
			kitchen = tk.Seq
		}
	}
	must(t)(s.Bump(ctx, m, id, BumpTicket{TicketSeq: kitchen}))
	must(t)(s.Serve(ctx, m, id, ServeTickets{TicketSeqs: []int64{kitchen}}))
	must(t)(s.MoveTable(ctx, m, id, MoveTable{From: 5, To: 6}))
	if got := moved(); len(got) != 1 {
		t.Fatalf("a move after the kitchen served printed again: %+v", got)
	}

	// A counter ticket seated at a table came from the counter.
	counter := must(t)(s.Open(ctx, m, OpenOrder{Channel: order.ChannelCounter, Covers: 1})).OrderID
	must(t)(s.AddLine(ctx, m, counter, dosa(2)))
	must(t)(s.Send(ctx, m, counter))
	must(t)(s.MoveTable(ctx, m, counter, MoveTable{From: 0, To: 5}))
	got = moved()
	if len(got) != 2 {
		t.Fatalf("a counter ticket seated: %+v", got)
	}
	last := got[0]
	for _, j := range got {
		if j.ID > last.ID {
			last = j
		}
	}
	if p := string(payload(t, d, last.ID)); !strings.Contains(p, "FROM THE COUNTER TO TABLE 5") || !strings.Contains(p, "DINE IN") {
		t.Errorf("a counter ticket seated:\n%s", p)
	}
}

// TestReprintTicket: a sent ticket printed again on asking is headed
// REPRINT with its lines as they are now, a voided one left out, and who
// asked; at a station with no printer, or for a ticket the order does not
// have, it is refused and nothing is recorded (Phase 19 Task 16a3).
func TestReprintTicket(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	m := cashier("")
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, id, dosa(1)))   // line 2, the kitchen
	must(t)(s.AddLine(ctx, m, id, dosa(2)))   // line 3, the kitchen
	must(t)(s.AddLine(ctx, m, id, coffee(1))) // line 4, the bar: no printer
	sent := must(t)(s.Send(ctx, m, id)).State.Tickets
	if len(sent) != 2 || sent[0].Station != "kitchen" || sent[1].Station != "bar" {
		t.Fatalf("tickets = %+v", sent)
	}
	must(t)(s.VoidLine(ctx, m, id, VoidLine{LineID: 2, ReasonCode: "wrong_item", AuthorisedBy: 7}))

	res := must(t)(s.ReprintTicket(ctx, cashier("reprint-1"), id, BumpTicket{TicketSeq: sent[0].Seq}))
	if len(res.Events) != 1 || res.Events[0].Type != order.TypeTicketReprinted {
		t.Fatalf("events = %+v", res.Events)
	}
	var reprinted gen.PrintJobsForVenueRow
	for _, j := range jobs(t, d) {
		if j.Label == "Kitchen ticket REPRINT, Table 4" {
			reprinted = j
		}
	}
	if reprinted.ID == 0 || reprinted.Station != "kitchen" || reprinted.PrinterID.Int64 != 2 {
		t.Fatalf("no reprint queued: %+v", jobs(t, d))
	}
	p := string(payload(t, d, reprinted.ID))
	for _, want := range []string{"REPRINT", "ALREADY SENT, MAKE IT ONCE", "of the ticket sent", "2  MASALA DOSA", "1 item / 2 pcs"} {
		if !strings.Contains(p, want) {
			t.Errorf("no %q on the reprint:\n%s", want, p)
		}
	}
	if strings.Contains(p, "1  MASALA DOSA") {
		t.Errorf("the reprint prints the voided line:\n%s", p)
	}
	// A replay of the same press prints nothing more.
	before := len(jobs(t, d))
	if again := must(t)(s.ReprintTicket(ctx, cashier("reprint-1"), id, BumpTicket{TicketSeq: sent[0].Seq})); !again.Replayed || len(jobs(t, d)) != before {
		t.Errorf("a replayed press: replayed %v, %d jobs, want %d", again.Replayed, len(jobs(t, d)), before)
	}

	for _, tt := range []struct {
		name string
		seq  int64
		want error
	}{
		{"the bar works from its display", sent[1].Seq, printq.ErrStillNoPrinter},
		{"a ticket the order does not have", 99, order.ErrTicketNotFound},
	} {
		if _, err := s.ReprintTicket(ctx, m, id, BumpTicket{TicketSeq: tt.seq}); !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v, want %v", tt.name, err, tt.want)
		}
	}
	if got := len(jobs(t, d)); got != before {
		t.Errorf("a refused reprint queued a job: %d, want %d", got, before)
	}
}

// TestTheKitchenTicketNamesItsCourse: the paper says what the board's
// chip says (EK-5, ADR-588): the first course's ticket no course at all, a
// later course by the name the back office gives it, a later send of the
// same course ADD-ON, a reprint as its ticket was, and a course the menu no
// longer names by its number.
func TestTheKitchenTicketNamesItsCourse(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	for _, stmt := range []string{
		`INSERT INTO courses (venue_id, number, name, created_at, updated_at) VALUES (1, 1, 'Main', '2026-09-18 04:30:00+00:00', '2026-09-18 04:30:00+00:00')`,
		`INSERT INTO courses (venue_id, number, name, created_at, updated_at) VALUES (1, 2, 'Dessert', '2026-09-18 04:30:00+00:00', '2026-09-18 04:30:00+00:00')`,
	} {
		if _, err := d.Writer().ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	m := cashier("")
	id := open(t, s).OrderID
	main, tart, late := dosa(1), dosa(1), dosa(1)
	main.Course = 1
	tart.Name, tart.Course = "Lemon tart", 2
	late.Name, late.Course = "Kulfi", 3
	must(t)(s.AddLine(ctx, m, id, main))
	must(t)(s.AddLine(ctx, m, id, tart))
	must(t)(s.AddLine(ctx, m, id, late))

	last := func() string {
		t.Helper()
		var newest gen.PrintJobsForVenueRow
		for _, j := range jobs(t, d) {
			if j.ID > newest.ID {
				newest = j
			}
		}
		return string(payload(t, d, newest.ID))
	}
	sent := must(t)(s.Send(ctx, m, id)).State.Tickets
	if p := last(); strings.Contains(p, "COURSE") || strings.Contains(p, "MAIN") || strings.Contains(p, "ADD-ON") {
		t.Errorf("the first course's ticket is marked:\n%s", p)
	}
	must(t)(s.FireCourse(ctx, m, id, FireCourse{Course: 2}))
	if p := last(); !strings.Contains(p, "DESSERT") || strings.Contains(p, "COURSE 2") {
		t.Errorf("the dessert's ticket does not say DESSERT:\n%s", p)
	}
	more := main
	more.Name = "Plain dosa"
	must(t)(s.AddLine(ctx, m, id, more))
	must(t)(s.Send(ctx, m, id))
	if p := last(); !strings.Contains(p, "ADD-ON") || !strings.Contains(p, "PLAIN DOSA") {
		t.Errorf("a later send of the main is not ADD-ON:\n%s", p)
	}
	must(t)(s.FireCourse(ctx, m, id, FireCourse{Course: 3}))
	if p := last(); !strings.Contains(p, "COURSE 3") || !strings.Contains(p, "KULFI") {
		t.Errorf("a course the menu does not name:\n%s", p)
	}
	must(t)(s.ReprintTicket(ctx, m, id, BumpTicket{TicketSeq: sent[0].Seq}))
	if p := last(); !strings.Contains(p, "REPRINT") || strings.Contains(p, "ADD-ON") || strings.Contains(p, "COURSE") {
		t.Errorf("the first ticket's reprint is marked as a later one:\n%s", p)
	}
}

// TestTheLogoOnPaper: the venue's logo heads the bill and the receipt,
// centred on the receipt printer's line, and never a kitchen ticket
// (Phase 19 Task 16b1, ADR-468).
func TestTheLogoOnPaper(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	// An 8-dot bar, two rows: the first black, the second white.
	if _, err := d.Writer().ExecContext(ctx, `INSERT INTO venue_logos (venue_id, width, height, bits, updated_at)
		VALUES (1, 8, 2, X'FF00', '2026-09-18 04:30:00+00:00')`); err != nil {
		t.Fatal(err)
	}
	m := cashier("")
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, m, id, dosa(1)))
	must(t)(s.SendTicket(ctx, m, id, SendTicket{Station: "kitchen"}))
	must(t)(s.PrintBill(ctx, m, id))
	must(t)(s.TenderPayment(ctx, cashier("pay-logo"), id, TenderPayment{Method: order.PaymentCash, Amount: inr(12600)}))

	headed := map[string]bool{}
	for _, j := range jobs(t, d) {
		page, err := escpos.Replay(payload(t, d, j.ID))
		if err != nil {
			t.Fatalf("%s: %v", j.Label, err)
		}
		img := page.Lines[0].Image
		if j.Kind == "kitchen" {
			for _, l := range page.Lines {
				if l.Image != nil {
					t.Errorf("the kitchen ticket prints the logo")
				}
			}
			continue
		}
		// The receipt printer is 58mm: 384 dots, the bar in the middle.
		if img == nil || img.Width != 384 || img.Height != 2 || !img.Black(188, 0) || img.Black(187, 0) || img.Black(188, 1) {
			t.Errorf("%s does not head with the logo: %+v", j.Label, page.Lines[0])
			continue
		}
		headed[strings.Fields(j.Label)[0]] = true
	}
	if !headed["Bill"] || !headed["Receipt"] {
		t.Errorf("headed with the logo: %v, want the bill and the receipt", headed)
	}
}

// TestPrintJobsFromOrders: a kitchen ticket when lines are sent, a receipt
// with the drawer kick when a cash payment settles, a duplicate on reprint,
// each in the command that caused it.
func TestPrintJobsFromOrders(t *testing.T) {
	s, d, w := printingService(t, true)
	ctx := context.Background()
	m := cashier("")
	id := open(t, s).OrderID
	// A removal and an allergy print apart from a plain choice (ADR-445).
	withKinds := dosa(1)
	withKinds.Modifiers = []order.Modifier{
		{ModifierID: 3, Name: "Extra chutney", Price: inr(0)},
		{ModifierID: 4, Name: "No chilli", Price: inr(0), Kind: order.ModifierRemoval},
		{ModifierID: 5, Name: "Nut allergy", Price: inr(0), Kind: order.ModifierAllergy},
	}
	must(t)(s.AddLine(ctx, m, id, withKinds))
	must(t)(s.AddLine(ctx, m, id, coffee(1)))
	must(t)(s.AddNote(ctx, m, id, AddNote{Scope: order.ScopeLine, LineID: 2, Text: "no onion"}))
	if len(jobs(t, d)) != 0 || w.n.Load() != 0 {
		t.Fatal("jobs before anything was sent or paid")
	}

	must(t)(s.SendTicket(ctx, m, id, SendTicket{Station: "kitchen"}))
	must(t)(s.SendTicket(ctx, m, id, SendTicket{Station: "bar"}))
	got := jobs(t, d)
	// The bar has no printer: it works from its display, and a ticket sent
	// there queues nothing, so nothing says "not printed" of it (ADR-342).
	if len(got) != 1 || w.n.Load() != 1 {
		t.Fatalf("after two sends, one to a station with no printer: %d jobs, %d wakes", len(got), w.n.Load())
	}
	kitchen := got[0]
	// Table 4 is named "4": a bare number is "Table 4", on paper and in the
	// print queue (Task 16a1).
	if kitchen.Label != "Kitchen ticket, Table 4" || kitchen.State != "queued" || kitchen.PrinterID.Int64 != 2 || kitchen.Station != "kitchen" {
		t.Errorf("kitchen job = %+v", kitchen)
	}
	if p := payload(t, d, kitchen.ID); !bytes.Contains(p, []byte("1  MASALA DOSA")) || !bytes.Contains(p, []byte("TABLE 4")) || !bytes.Contains(p, []byte("NOTE: no onion")) || bytes.Contains(p, []byte("FILTER COFFEE")) {
		t.Errorf("kitchen ticket:\n%q", p)
	}
	if p := payload(t, d, kitchen.ID); !bytes.Contains(p, []byte("+ Extra chutney")) || !bytes.Contains(p, []byte("- NO CHILLI")) || !bytes.Contains(p, []byte("!! NUT ALLERGY")) {
		t.Errorf("the choices' kinds on the kitchen ticket:\n%q", p)
	}

	// A refused payment queues nothing.
	if _, err := s.TenderPayment(ctx, m, id, TenderPayment{Method: order.PaymentCash, Amount: inr(99999)}); err == nil {
		t.Fatal("an over-tender was taken")
	}
	if len(jobs(t, d)) != 1 || w.n.Load() != 1 {
		t.Fatal("a refused payment queued a job or woke the queue")
	}

	must(t)(s.TenderPayment(ctx, cashier("pay-1"), id, TenderPayment{Method: order.PaymentCash, Amount: inr(16800)}))
	got = jobs(t, d)
	if len(got) != 2 {
		t.Fatalf("after settling: %d jobs", len(got))
	}
	rcpt := got[0]
	if rcpt.Label != "Receipt INV/26-27/000001" || rcpt.State != "queued" || rcpt.PrinterID.Int64 != 1 || rcpt.Kind != "receipt" {
		t.Errorf("receipt job = %+v", rcpt)
	}
	p := payload(t, d, rcpt.ID)
	if !bytes.Contains(p, []byte("INV/26-27/000001")) || !bytes.Contains(p, []byte{0x10, 0x14, 1, 0, 2}) || bytes.Contains(p, []byte("DUPLICATE")) {
		t.Errorf("receipt is missing its number or the drawer kick, or says DUPLICATE")
	}
	// 58mm paper: 32 columns, so the rule under the header is 32 wide.
	if !bytes.Contains(p, bytes.Repeat([]byte("-"), 32)) || bytes.Contains(p, bytes.Repeat([]byte("-"), 33)) {
		t.Error("the receipt is not laid out for the printer's 58mm paper")
	}
	// A retry of the same payment is a replay, not a second receipt.
	must(t)(s.TenderPayment(ctx, cashier("pay-1"), id, TenderPayment{Method: order.PaymentCash, Amount: inr(16800)}))
	if len(jobs(t, d)) != 2 {
		t.Error("a replayed payment queued another receipt")
	}

	must(t)(s.Close(ctx, m, id))
	res := must(t)(s.Reprint(ctx, m, id, ReprintInvoice{InvoiceSeq: 8, Reason: "guest_copy", AuthorisedBy: 7}))
	got = jobs(t, d)
	if len(got) != 3 || got[0].Label != "Duplicate INV/26-27/000001" || got[0].PrinterID.Int64 != 1 {
		t.Fatalf("after the reprint: %+v", got[0])
	}
	dup := payload(t, d, got[0].ID)
	if !bytes.Contains(dup, []byte("DUPLICATE")) || bytes.Contains(dup, []byte{0x10, 0x14}) {
		t.Error("the duplicate does not say so, or kicks the drawer")
	}
	j, _ := d.Queries().PrintJobByID(ctx, got[0].ID)
	if j.EventSeq.Int64 != res.Events[0].Seq {
		t.Errorf("the duplicate names event %d, the reprint was %d", j.EventSeq.Int64, res.Events[0].Seq)
	}
}

// TestReceiptWithNoPrinter: a receipt with no receipt printer is kept,
// dead, and prints once one is set and the job retried.
func TestReceiptWithNoPrinter(t *testing.T) {
	s, d, _ := printingService(t, false)
	ctx := context.Background()
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), id, coffee(1)))
	must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: inr(4200)}))
	rcpt := jobs(t, d)[0]
	if rcpt.State != "dead" || rcpt.LastError != printq.NoPrinter {
		t.Fatalf("receipt = %+v", rcpt)
	}
	if p := payload(t, d, rcpt.ID); bytes.Contains(p, []byte{0x10, 0x14}) {
		t.Error("a card payment kicked the drawer")
	}

	q, err := printq.New(printq.Options{DB: d, Clock: fixedClock{}})
	if err != nil {
		t.Fatal(err)
	}
	if err := q.Retry(ctx, 1, rcpt.ID); err == nil {
		t.Error("a retry with still no printer was taken")
	}
	if _, err := d.Writer().ExecContext(ctx, `UPDATE printers SET is_receipt = 1 WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	if err := q.Retry(ctx, 1, rcpt.ID); err != nil {
		t.Fatal(err)
	}
	if again := jobs(t, d)[0]; again.State != "queued" || again.PrinterID.Int64 != 1 || again.LastError != "" {
		t.Errorf("after the retry: %+v", again)
	}
}

// TestCreditNotePrints: a credit note prints on the receipt printer, and
// opens the drawer when the money goes back in cash.
func TestCreditNotePrints(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), id, dosa(2)))
	paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCash, Amount: inr(25200)}))
	must(t)(s.Credit(ctx, cashier(""), id, IssueCredit{
		Credit: order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}}}, Reason: "cold_or_late", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: paid.State.Tenders[0].ID, Amount: inr(12600)}},
	}))
	cn := jobs(t, d)[0]
	if cn.Label != "Credit note CN/26-27/000001" || cn.PrinterID.Int64 != 1 || cn.Kind != "receipt" {
		t.Fatalf("credit note job = %+v", cn)
	}
	p := payload(t, d, cn.ID)
	if !bytes.Contains(p, []byte("CREDIT NOTE")) || !bytes.Contains(p, []byte("Against invoice INV/26-27/000001")) ||
		!bytes.Contains(p, []byte("Reason: Cold or late")) || !bytes.Contains(p, []byte("Refunded to Cash")) ||
		!bytes.Contains(p, []byte{0x10, 0x14, 1, 0, 2}) {
		t.Errorf("credit note payload:\n%q", p)
	}
}

// TestTheWholeOfARoundedBillPrintsItsRoundOff: a dosa (126.00) paid 0.60
// by card and 125.00 in cash rounded to the rupee, credited whole: the note
// prints the round-off it books back and the CREDIT as refunded (ADR-695).
func TestTheWholeOfARoundedBillPrintsItsRoundOff(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	if _, err := d.Writer().ExecContext(ctx, `UPDATE venues SET cash_rounding_step_minor = 100 WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), id, dosa(1)))
	must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: inr(60)}))
	paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCash, Amount: inr(12500)}))
	if paid.State.Totals.Rounding != inr(-40) {
		t.Fatalf("rounding %d, want -40", paid.State.Totals.Rounding.Minor)
	}
	must(t)(s.Credit(ctx, cashier(""), id, IssueCredit{
		Credit: order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}}}, Reason: "cold_or_late", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: paid.State.Tenders[0].ID, Amount: inr(60)}, {PaymentID: paid.State.Tenders[1].ID, Amount: inr(12500)}},
	}))
	cn := jobs(t, d)[0]
	p := payload(t, d, cn.ID)
	if cn.Label != "Credit note CN/26-27/000001" || !bytes.Contains(p, []byte("Round off")) || !bytes.Contains(p, []byte("-0.40")) || !bytes.Contains(p, []byte("Rs.125.60")) {
		t.Errorf("credit note %s payload:\n%q", cn.Label, p)
	}
}

// settle rings up a dosa and pays it in cash, returning the receipt's bytes.
func settle(t *testing.T, s *Service, d *db.DB, key string) []byte {
	t.Helper()
	ctx := context.Background()
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), id, dosa(1)))
	must(t)(s.TenderPayment(ctx, cashier(key), id, TenderPayment{Method: order.PaymentCash, Amount: inr(12600)}))
	return payload(t, d, jobs(t, d)[0].ID)
}

func setSetting(t *testing.T, d *db.DB, key, value string) {
	t.Helper()
	if _, err := d.Writer().ExecContext(context.Background(),
		`INSERT INTO settings (venue_id, key, value, updated_at) VALUES (1, ?, ?, '2026-09-18 04:30:00+00:00')
		 ON CONFLICT (venue_id, key) DO UPDATE SET value = excluded.value`, key, value); err != nil {
		t.Fatal(err)
	}
}

// TestReceiptsFollowTheVenuesTemplate: the header, footer and optional parts a
// venue sets are on the receipt it prints, and on a credit note's header and
// footer; a venue that has set none prints what it always did.
func TestReceiptsFollowTheVenuesTemplate(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()

	plain := settle(t, s, d, "pay-plain")
	if bytes.Contains(plain, []byte("MG Road")) || bytes.Count(plain, []byte("INV/26-27/000001")) != 2 {
		t.Fatalf("a venue with no template: %q", plain)
	}

	setSetting(t, d, "receipt.header", "Unit 4, MG Road\nTel 080 1234 5678")
	setSetting(t, d, "receipt.footer", "Thank you. Come back soon!")
	setSetting(t, d, "receipt.hide_barcode", "true")
	templated := settle(t, s, d, "pay-templated")
	for _, want := range []string{"Unit 4, MG Road", "Tel 080 1234 5678", "Thank you. Come back soon!"} {
		if !bytes.Contains(templated, []byte(want)) {
			t.Errorf("no %q on the receipt:\n%q", want, templated)
		}
	}
	// "No.   INV/..." and no barcode of it: the number once.
	if bytes.Count(templated, []byte("INV/26-27/000002")) != 1 {
		t.Errorf("the barcode printed though it is off: %q", templated)
	}

	// A credit note takes the header and footer, and keeps its barcode.
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), id, dosa(2)))
	paid := must(t)(s.TenderPayment(ctx, cashier("pay-credit"), id, TenderPayment{Method: order.PaymentCash, Amount: inr(25200)}))
	must(t)(s.Credit(ctx, cashier(""), id, IssueCredit{
		Credit: order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}}}, Reason: "cold_or_late", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: paid.State.Tenders[0].ID, Amount: inr(12600)}},
	}))
	cn := payload(t, d, jobs(t, d)[0].ID)
	if !bytes.Contains(cn, []byte("CREDIT NOTE")) || !bytes.Contains(cn, []byte("Unit 4, MG Road")) ||
		!bytes.Contains(cn, []byte("Thank you. Come back soon!")) || bytes.Count(cn, []byte("CN/26-27/000001")) != 2 {
		t.Errorf("credit note:\n%q", cn)
	}
}

// A template can never refuse a sale: whatever is stored, the receipt prints.
func TestAnUnreadableTemplateStillPrintsTheReceipt(t *testing.T) {
	s, d, _ := printingService(t, true)
	setSetting(t, d, "receipt.header", "स्वागत\n\n   \nline 2\nline 3\nline 4\nline 5\nline 6")
	setSetting(t, d, "receipt.hide_barcode", "perhaps")
	p := settle(t, s, d, "pay-odd")
	if !bytes.Contains(p, []byte("????")) || !bytes.Contains(p, []byte("line 4")) || bytes.Contains(p, []byte("line 5")) {
		t.Errorf("an odd template: unreadable text prints as ?, four lines at most:\n%q", p)
	}
	if bytes.Count(p, []byte("INV/26-27/000001")) != 2 {
		t.Error("a switch that is not true hid the barcode")
	}
}
