package order

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// Two parties become one bill, through the service and a real database
// (Phase 20 Task 37d, ADR-648).

func seat(t *testing.T, s *Service, table, covers int64) Result {
	t.Helper()
	return must(t)(s.Open(context.Background(), cashier(""), OpenOrder{Channel: order.ChannelCounter, TableID: table, Covers: covers}))
}

// twoTables is a bill at table 4 (a dosa in the kitchen) and an order at
// table 7 (a dosa on the pass, two coffees served, a note for the table).
func twoTables(t *testing.T, s *Service) (bill, goes Result) {
	t.Helper()
	ctx, m := context.Background(), cashier("")
	bill = seat(t, s, 4, 2)
	must(t)(s.AddLine(ctx, m, bill.OrderID, dosa(1)))
	bill = must(t)(s.Send(ctx, m, bill.OrderID))

	goes = seat(t, s, 7, 3)
	must(t)(s.AddLine(ctx, m, goes.OrderID, dosa(1)))   // 2
	must(t)(s.AddLine(ctx, m, goes.OrderID, coffee(2))) // 3
	goes = must(t)(s.Send(ctx, m, goes.OrderID))
	for _, k := range goes.State.Tickets {
		must(t)(s.Bump(ctx, m, goes.OrderID, BumpTicket{TicketSeq: k.Seq}))
		if k.Station == "bar" {
			must(t)(s.Serve(ctx, m, goes.OrderID, ServeTickets{TicketSeqs: []int64{k.Seq}}))
		}
	}
	goes = must(t)(s.AddNote(ctx, m, goes.OrderID, AddNote{Scope: order.ScopeOrder, Text: "nut allergy"}))
	return bill, goes
}

func TestTwoTablesBecomeOneBill(t *testing.T) {
	s, d, rec := newService(t)
	ctx := context.Background()
	bill, goes := twoTables(t, s)
	apart := bill.State.Totals.Total.Minor + goes.State.Totals.Total.Minor
	published := rec.count()

	res := must(t)(s.JoinOrder(ctx, cashier("join-1"), bill.OrderID, JoinOrder{Order: goes.PublicID}))
	if res.OrderID != bill.OrderID || res.PublicID != bill.PublicID || res.Replayed {
		t.Fatalf("the result is order %d %s, want the bill's", res.OrderID, res.PublicID)
	}
	st := res.State
	if len(st.Lines) != 3 || st.Totals.Total.Minor != apart || st.Covers != 5 || !slices.Equal(st.Tables(), []int64{4, 7}) {
		t.Errorf("the bill: %d lines, total %d (apart %d), %d guests at %v", len(st.Lines), st.Totals.Total.Minor, apart, st.Covers, st.Tables())
	}
	if len(st.TookIn) != 1 || st.TookIn[0] != (order.JoinRef{Order: goes.PublicID, Number: goes.State.Number}) || goes.State.Number == 0 {
		t.Errorf("the bill took in %+v, want %s, number %d", st.TookIn, goes.PublicID, goes.State.Number)
	}
	if len(st.Tickets) != 3 {
		t.Fatalf("the bill has %d tickets, want its own and two carried", len(st.Tickets))
	}
	byStation := map[string]kitchen.TicketStatus{}
	for _, k := range st.Tickets[1:] {
		byStation[k.Station] = k.Status
	}
	if byStation["kitchen"] != kitchen.TicketReady || byStation["bar"] != kitchen.TicketCollected {
		t.Errorf("the carried tickets stand at %v, want the dosa on the pass and the coffees served", byStation)
	}
	// Every event is the cashier's, on their till, at the join's own time.
	for _, e := range res.Events {
		if e.ActorID != 7 || e.DeviceID != 3 || !e.At.Equal(now) {
			t.Errorf("%s at seq %d: by %d on %d at %v", e.Type, e.Seq, e.ActorID, e.DeviceID, e.At)
		}
	}

	// The order that went: over, naming the bill, selling nothing.
	went := must(t)(s.Order(ctx, 1, goes.OrderID))
	if went.State.Status != order.StatusClosed || went.State.JoinedInto == nil ||
		*went.State.JoinedInto != (order.JoinRef{Order: bill.PublicID, Number: bill.State.Number}) {
		t.Errorf("the order that went: %s, joined into %+v", went.State.Status, went.State.JoinedInto)
	}
	if len(went.State.Lines) != 0 || len(went.State.Moved) != 2 || len(went.State.Tickets) != 0 || !went.State.Totals.Total.IsZero() {
		t.Errorf("the order that went keeps %d lines, %d moved, %d tickets, total %d", len(went.State.Lines), len(went.State.Moved), len(went.State.Tickets), went.State.Totals.Total.Minor)
	}
	if len(soldLines(went.State)) != 0 {
		t.Errorf("the order that went would take stock for %d lines", len(soldLines(went.State)))
	}

	// Both screens are told, the order that went first.
	rec.mu.Lock()
	told := rec.changes[published:]
	rec.mu.Unlock()
	if len(told) != 2 || told[0].OrderID != goes.OrderID || told[1].OrderID != bill.OrderID {
		t.Fatalf("published %d changes, want the order that went and then the bill", len(told))
	}
	if len(told[0].Events) != 1 || told[0].Events[0].Type != order.TypeOrderJoinedInto || len(told[1].Events) != len(res.Events) {
		t.Errorf("published %d events for the order that went and %d for the bill", len(told[0].Events), len(told[1].Events))
	}

	// What the database holds agrees with what was answered, from a snapshot
	// or from the events alone.
	for id, want := range map[int64]order.State{bill.OrderID: st, goes.OrderID: went.State} {
		rebuilt, err := d.RebuildOrder(ctx, id, order.Taxes{})
		if err != nil {
			t.Fatalf("RebuildOrder(%d): %v", id, err)
		}
		if rebuilt.LastSeq != want.LastSeq || rebuilt.Totals != want.Totals || len(rebuilt.Lines) != len(want.Lines) {
			t.Errorf("order %d rebuilt from its events disagrees with the answer", id)
		}
	}

	// The bill is paid once, invoiced once and closed; the order that went
	// has no invoice and cannot be paid, added to or reopened.
	paid := must(t)(s.TenderPayment(ctx, cashier(""), bill.OrderID, TenderPayment{Method: order.PaymentUPI, Amount: st.Totals.BalanceDue, Tip: inr(0)}))
	closed := must(t)(s.Close(ctx, cashier(""), bill.OrderID))
	if len(paid.State.Invoices)+len(closed.State.Invoices) == 0 || closed.State.Status != order.StatusClosed {
		t.Errorf("the bill after paying: %s with %d invoices", closed.State.Status, len(closed.State.Invoices))
	}
	if _, err := s.AddLine(ctx, cashier(""), goes.OrderID, coffee(1)); !errors.Is(err, order.ErrOrderJoined) || !errors.Is(err, order.ErrOrderClosed) {
		t.Errorf("a dish rung up on the order that went: %v, want joined (and closed)", err)
	}
	if _, err := s.Reopen(ctx, cashier(""), goes.OrderID, Reopen{Reason: "mistake", AuthorisedBy: 7}); !errors.Is(err, order.ErrOrderJoined) {
		t.Errorf("a reopen of the order that went: %v, want joined", err)
	}
	// A retry of the join whose answer was lost, arriving after the bill is
	// paid and closed, is still answered from its key: the join as it was.
	again := must(t)(s.JoinOrder(ctx, cashier("join-1"), bill.OrderID, JoinOrder{Order: goes.PublicID}))
	if !again.Replayed || again.State.LastSeq != st.LastSeq || again.State.Status == order.StatusClosed {
		t.Errorf("the late retry: replayed %v at seq %d, %s; want the join's own answer at seq %d", again.Replayed, again.State.LastSeq, again.State.Status, st.LastSeq)
	}
}

// TestAJoinHappensOnce: a retry under the same key is answered with the
// first answer, and nothing is carried twice; the key cannot be spent on
// another join.
func TestAJoinHappensOnce(t *testing.T) {
	s, _, rec := newService(t)
	ctx := context.Background()
	bill, goes := twoTables(t, s)
	third := seat(t, s, 9, 1)

	first := must(t)(s.JoinOrder(ctx, cashier("join-1"), bill.OrderID, JoinOrder{Order: goes.PublicID}))
	published := rec.count()
	again := must(t)(s.JoinOrder(ctx, cashier("join-1"), bill.OrderID, JoinOrder{Order: goes.PublicID}))
	if !again.Replayed || again.State.LastSeq != first.State.LastSeq || len(again.Events) != len(first.Events) || len(again.State.Lines) != 3 {
		t.Errorf("the retry: replayed %v, seq %d (first %d), %d events (first %d), %d lines",
			again.Replayed, again.State.LastSeq, first.State.LastSeq, len(again.Events), len(first.Events), len(again.State.Lines))
	}
	if rec.count() != published {
		t.Errorf("the retry published %d more changes", rec.count()-published)
	}
	now := must(t)(s.Order(ctx, 1, bill.OrderID))
	if now.State.LastSeq != first.State.LastSeq {
		t.Errorf("the bill moved from seq %d to %d on a retry", first.State.LastSeq, now.State.LastSeq)
	}

	if _, err := s.JoinOrder(ctx, cashier("join-1"), bill.OrderID, JoinOrder{Order: third.PublicID}); !errors.Is(err, ErrIdempotencyKeyReused) {
		t.Errorf("the key spent on another join: %v, want ErrIdempotencyKeyReused", err)
	}
	// Without a key, the same join again is refused: that order is over.
	if _, err := s.JoinOrder(ctx, cashier(""), bill.OrderID, JoinOrder{Order: goes.PublicID}); !errors.Is(err, order.ErrOrderJoined) || !errors.Is(err, ErrOtherOrder) {
		t.Errorf("joining an order that has joined: %v, want joined, the other order's", err)
	}
	// A third party joins the same bill, and the bill names both.
	both := must(t)(s.JoinOrder(ctx, cashier("join-2"), bill.OrderID, JoinOrder{Order: third.PublicID}))
	if len(both.State.TookIn) != 2 || !slices.Equal(both.State.Tables(), []int64{4, 7, 9}) || both.State.Covers != 6 {
		t.Errorf("after a third party: took in %d, tables %v, %d guests", len(both.State.TookIn), both.State.Tables(), both.State.Covers)
	}
}

func openCharge(t *testing.T, d *db.DB, orderID int64, publicID string, letGo bool) {
	t.Helper()
	ctx := context.Background()
	err := d.WriteTx(ctx, func(q *gen.Queries) error {
		id, err := q.CreateGatewayCharge(ctx, gen.CreateGatewayChargeParams{
			PublicID: publicID, VenueID: 1, TableID: sql.NullInt64{Int64: 7, Valid: true}, OrderID: sql.NullInt64{Int64: orderID, Valid: true},
			Gateway: "fake", GatewayID: "gw_" + publicID, CheckoutUrl: "https://pay.example/" + publicID,
			AmountMinor: 100, Currency: "INR", CreatedAt: now,
		})
		if err != nil || !letGo {
			return err
		}
		_, err = q.LetGoGatewayCharge(ctx, gen.LetGoGatewayChargeParams{LetGoAt: sql.NullTime{Time: now, Valid: true}, ID: id})
		return err
	})
	if err != nil {
		t.Fatalf("a charge on order %d: %v", orderID, err)
	}
}

// TestJoinRefusals: each thing that stops a join, whose order it is said of,
// and that it leaves both orders as they were.
func TestJoinRefusals(t *testing.T) {
	ctx := context.Background()
	m := cashier("")
	tenth := ApplyDiscount{Scope: order.ScopeOrder, Kind: order.DiscountPercent, BasisPoints: 1000, Reason: "staff", AuthorisedBy: 7}
	type world struct {
		s          *Service
		d          *db.DB
		bill, goes Result
	}
	tests := []struct {
		name   string
		break_ func(t *testing.T, w *world)
		want   error
		others bool // said of the order that was to join
	}{
		{"the order to join is put aside", func(t *testing.T, w *world) { must(t)(w.s.Hold(ctx, m, w.goes.OrderID)) }, order.ErrOrderHeld, true},
		{"the bill is put aside", func(t *testing.T, w *world) { must(t)(w.s.Hold(ctx, m, w.bill.OrderID)) }, order.ErrOrderHeld, false},
		{"something is paid on the order to join", func(t *testing.T, w *world) {
			must(t)(w.s.TenderPayment(ctx, m, w.goes.OrderID, TenderPayment{Method: order.PaymentUPI, Amount: inr(1000), Tip: inr(0)}))
		}, order.ErrJoinPaid, true},
		{"the order to join has a discount", func(t *testing.T, w *world) {
			must(t)(w.s.ApplyDiscount(ctx, m, w.goes.OrderID, tenth))
		}, order.ErrJoinDiscount, true},
		{"the order to join names a buyer", func(t *testing.T, w *world) {
			must(t)(w.s.SetBuyer(ctx, m, w.goes.OrderID, SetBuyer{Name: "Acme Traders"}))
		}, order.ErrJoinBuyer, true},
		{"the order to join is paid and closed", func(t *testing.T, w *world) {
			must(t)(w.s.TenderPayment(ctx, m, w.goes.OrderID, TenderPayment{Method: order.PaymentUPI, Amount: w.goes.State.Totals.BalanceDue, Tip: inr(0)}))
			must(t)(w.s.Close(ctx, m, w.goes.OrderID))
		}, order.ErrOrderClosed, true},
		{"the bill is paid and closed", func(t *testing.T, w *world) {
			must(t)(w.s.TenderPayment(ctx, m, w.bill.OrderID, TenderPayment{Method: order.PaymentUPI, Amount: w.bill.State.Totals.BalanceDue, Tip: inr(0)}))
			must(t)(w.s.Close(ctx, m, w.bill.OrderID))
		}, order.ErrOrderClosed, false},
		{"a guest is paying the order to join online", func(t *testing.T, w *world) {
			openCharge(t, w.d, w.goes.OrderID, "chg_OPEN0001", false)
		}, ErrJoinPaying, true},
		{"the two were opened under different taxes", func(t *testing.T, w *world) {
			if err := w.d.WriteTx(ctx, func(q *gen.Queries) error {
				return q.SetSetting(ctx, gen.SetSettingParams{VenueID: 1, Key: SettingTaxPricing, Value: "inclusive", UpdatedAt: now})
			}); err != nil {
				t.Fatal(err)
			}
			// A third table, seated since the owner changed how prices read.
			w.goes = seat(t, w.s, 9, 2)
		}, order.ErrJoinTaxes, true},
		{"the order to join is a counter sale", func(t *testing.T, w *world) {
			w.goes = must(t)(w.s.Open(ctx, m, OpenOrder{Channel: order.ChannelCounter, Covers: 1}))
		}, order.ErrNoTable, true},
		{"the bill is a counter sale", func(t *testing.T, w *world) {
			w.bill = must(t)(w.s.Open(ctx, m, OpenOrder{Channel: order.ChannelCounter, Covers: 1}))
		}, order.ErrNoTable, false},
		{"no shift is open", func(t *testing.T, w *world) {
			if err := w.d.WriteTx(ctx, func(q *gen.Queries) error {
				_, err := q.CloseShift(ctx, gen.CloseShiftParams{ID: 1, ClosedBy: 1, ClosedAt: sql.NullTime{Time: now, Valid: true}})
				return err
			}); err != nil {
				t.Fatal(err)
			}
		}, shift.ErrNoOpenShift, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, d, rec := newService(t)
			w := &world{s: s, d: d}
			w.bill, w.goes = twoTables(t, s)
			tt.break_(t, w)
			billSeq := must(t)(s.Order(ctx, 1, w.bill.OrderID)).State.LastSeq
			goesSeq := must(t)(s.Order(ctx, 1, w.goes.OrderID)).State.LastSeq
			published := rec.count()

			_, err := s.JoinOrder(ctx, cashier("refused"), w.bill.OrderID, JoinOrder{Order: w.goes.PublicID})
			if !errors.Is(err, tt.want) {
				t.Fatalf("JoinOrder = %v, want %v", err, tt.want)
			}
			if got := errors.Is(err, ErrOtherOrder); got != tt.others {
				t.Errorf("said of the order that was to join: %v, want %v (%v)", got, tt.others, err)
			}
			if got := must(t)(s.Order(ctx, 1, w.bill.OrderID)).State.LastSeq; got != billSeq {
				t.Errorf("the bill moved from seq %d to %d", billSeq, got)
			}
			if got := must(t)(s.Order(ctx, 1, w.goes.OrderID)).State.LastSeq; got != goesSeq {
				t.Errorf("the order that was to join moved from seq %d to %d", goesSeq, got)
			}
			if rec.count() != published {
				t.Errorf("a refused join published %d changes", rec.count()-published)
			}
			// The key was not spent: once what stopped it is put right, the
			// same request goes through. Checked where it can be put right.
			if tt.want == order.ErrOrderHeld {
				held := w.goes.OrderID
				if !tt.others {
					held = w.bill.OrderID
				}
				must(t)(s.Resume(ctx, m, held))
				must(t)(s.JoinOrder(ctx, cashier("refused"), w.bill.OrderID, JoinOrder{Order: w.goes.PublicID}))
			}
		})
	}
}

// TestJoinNamesAnOrderThatCanBeJoined: what is refused before either order
// is read as a pair.
func TestJoinNamesAnOrderThatCanBeJoined(t *testing.T) {
	s, d, _ := newService(t)
	ctx := context.Background()
	bill, goes := twoTables(t, s)
	addVenue(t, d, "ven_OTHER001", map[string]string{SettingTaxStateCode: "29", SettingTaxPricing: "exclusive"})
	theirs := must(t)(s.Open(ctx, Meta{VenueID: 2, ActorID: 7, DeviceID: 3}, OpenOrder{Channel: order.ChannelCounter, TableID: 11, Covers: 2}))

	tests := []struct {
		name   string
		meta   Meta
		bill   int64
		order  string
		want   error
		others bool
	}{
		{"no order named", cashier(""), bill.OrderID, "  ", ErrInvalidCommand, false},
		{"its own bill", cashier(""), bill.OrderID, bill.PublicID, ErrInvalidCommand, false},
		{"an order nobody has", cashier(""), bill.OrderID, "ord_NOBODY01", ErrOrderNotFound, true},
		{"another venue's order", cashier(""), bill.OrderID, theirs.PublicID, ErrOrderNotFound, true},
		{"onto another venue's bill", cashier(""), theirs.OrderID, goes.PublicID, ErrOrderNotFound, false},
		{"onto a bill nobody has", cashier(""), 9999, goes.PublicID, ErrOrderNotFound, false},
		{"by nobody at no venue", Meta{}, bill.OrderID, goes.PublicID, ErrInvalidCommand, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s.JoinOrder(ctx, tt.meta, tt.bill, JoinOrder{Order: tt.order})
			if !errors.Is(err, tt.want) || errors.Is(err, ErrOtherOrder) != tt.others {
				t.Errorf("JoinOrder = %v, want %v (the other order's: %v)", err, tt.want, tt.others)
			}
		})
	}
	// And the two are still joinable: nothing above touched them.
	must(t)(s.JoinOrder(ctx, cashier(""), bill.OrderID, JoinOrder{Order: goes.PublicID}))
}

// TestAPaymentPageLetGoDoesNotStopAJoin: a charge the table gave up is no
// claim on the bill (ADR-234), and a paid or failed one is not on its way.
func TestAPaymentPageLetGoDoesNotStopAJoin(t *testing.T) {
	s, d, _ := newService(t)
	ctx := context.Background()
	bill, goes := twoTables(t, s)
	openCharge(t, d, goes.OrderID, "chg_LETGO001", true)
	// One the provider has said will not be paid is not on its way either.
	openCharge(t, d, goes.OrderID, "chg_FAILED01", false)
	if _, err := d.Writer().ExecContext(ctx, `UPDATE gateway_charges SET status = 'failed', settled_at = created_at WHERE public_id = 'chg_FAILED01'`); err != nil {
		t.Fatal(err)
	}
	// One open on the bill that stays is that bill's own business.
	openCharge(t, d, bill.OrderID, "chg_BILL0001", false)
	must(t)(s.JoinOrder(ctx, cashier(""), bill.OrderID, JoinOrder{Order: goes.PublicID}))
}

// TestAJoinPrintsOnlyWhatChanged: the note that came with the other table is
// told to the kitchen holding the bill's own ticket, once; the carried
// tickets, which heard it where they were sent, print nothing, and no
// kitchen ticket is printed again.
func TestAJoinPrintsOnlyWhatChanged(t *testing.T) {
	s, d, w := printingService(t, true)
	ctx := context.Background()
	bill, goes := twoTables(t, s)
	before := jobs(t, d)
	woken := w.n.Load()

	must(t)(s.JoinOrder(ctx, cashier(""), bill.OrderID, JoinOrder{Order: goes.PublicID}))

	after := jobs(t, d)
	if len(after) != len(before)+1 {
		for _, j := range after {
			t.Logf("job %d: %s at %s", j.ID, j.Label, j.Station)
		}
		t.Fatalf("the join queued %d jobs, want one", len(after)-len(before))
	}
	seen := map[int64]bool{}
	for _, j := range before {
		seen[j.ID] = true
	}
	for _, j := range after {
		if seen[j.ID] {
			continue
		}
		if !strings.Contains(j.Label, "CHANGED") || j.Station != "kitchen" {
			t.Errorf("the join printed %q at %q, want the kitchen's CHANGED", j.Label, j.Station)
		}
		if p := string(payload(t, d, j.ID)); !strings.Contains(strings.ToLower(p), "nut allergy") {
			t.Errorf("the slip does not say the note:\n%s", p)
		}
	}
	if w.n.Load() != woken+1 {
		t.Errorf("the print queue was woken %d times, want once", w.n.Load()-woken)
	}
}

// TestAJoinTellsNoKitchenTwice: where the bill has nothing of its own in the
// kitchen, the other table's note has nobody new to reach: the tickets that
// came with it were sent with it said, and nothing prints.
func TestAJoinTellsNoKitchenTwice(t *testing.T) {
	s, d, w := printingService(t, true)
	ctx := context.Background()
	bill := seat(t, s, 9, 2)
	_, goes := twoTables(t, s) // table 4's bill there is a third party's, and stays out of it
	before, woken := len(jobs(t, d)), w.n.Load()

	res := must(t)(s.JoinOrder(ctx, cashier(""), bill.OrderID, JoinOrder{Order: goes.PublicID}))
	if len(res.State.Tickets) != 2 {
		t.Fatalf("the bill has %d tickets, want the two that came", len(res.State.Tickets))
	}
	if after := jobs(t, d); len(after) != before {
		t.Errorf("the join queued %d jobs, want none: %q", len(after)-before, after[len(after)-1].Label)
	}
	if w.n.Load() != woken {
		t.Error("the print queue was woken for nothing")
	}
}
