package order

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/order"
)

// Staff say which bill a request goes on, and a phone's sitting is the bill
// its session is bound to (Phase 20 Task 70b, ADR-727, 2 to 4, RG-1).

// sittingOf is the bill a phone's session reads now, by its public id.
func sittingOf(t *testing.T, s *Service, table int64, token string) string {
	t.Helper()
	held, err := s.GuestSession(context.Background(), 1, table, token)
	if err != nil {
		t.Fatalf("the phone's session at table %d: %v", table, err)
	}
	res, open, err := s.SittingTicket(context.Background(), 1, table, held.OrderID)
	if err != nil || !open {
		t.Fatalf("the phone's bill at table %d: open %v, %v", table, open, err)
	}
	return res.PublicID
}

// handedSession is the session a request's phone is handed once accepted.
func handedSession(t *testing.T, s *Service, table int64, round string) string {
	t.Helper()
	tracked, err := s.TrackRound(context.Background(), 1, table, round)
	if err != nil || tracked.Session == "" {
		t.Fatalf("tracking %s: %+v, %v; want a session handed over", round, tracked, err)
	}
	return tracked.Session
}

// TestStaffSayWhichBillAndEachPhoneHasItsOwn: a new party at a table holding
// an earlier day's bill is given one of its own; each phone reads and orders
// onto its own bill and never the other's; the new party's second phone is
// put on the new bill by name; a bill named that is not open there, a request
// put on two, and a new bill at a table joined to a party's are refused.
func TestStaffSayWhichBillAndEachPhoneHasItsOwn(t *testing.T) {
	w := newRequestWorld(t)
	ctx := context.Background()
	clock := &movedClock{at: now.Add(13 * time.Hour)} // 18 Sep, 23:00 at the venue
	s, err := New(Options{DB: w.d, Clock: clock})
	if err != nil {
		t.Fatal(err)
	}

	// The 18th's party at table 4: its phone lands, orders, and is accepted.
	a := landing(t, s, 4)
	ra := sure[Round](t)(s.PlaceRound(ctx, guest("a1"), roundWith(w.g, 4, a)))
	old := sure[Decision](t)(s.AcceptRound(ctx, cashier("a-accept"), ra.PublicID, AcceptRequest{Covers: 2}))
	oldLines := len(must(t)(s.Order(ctx, 1, old.Round.OrderID)).State.Lines)

	// The next trading day: a new party's phone asks, and staff give it a bill of its own.
	clock.at = now.Add(19 * time.Hour) // 19 Sep, 05:00: the next trading day, the old phone still live
	rb := sure[Round](t)(s.PlaceRound(ctx, guest("b1"), w.g.twoOatAndABrownie(4)))
	took := sure[Decision](t)(s.AcceptRound(ctx, cashier("b-accept"), rb.PublicID, AcceptRequest{NewBill: true, Covers: 3}))
	if took.OrderPublicID == "" || took.OrderPublicID == old.OrderPublicID {
		t.Fatalf("a new bill went on %q, the old is %q", took.OrderPublicID, old.OrderPublicID)
	}
	fresh := must(t)(s.Order(ctx, 1, took.Round.OrderID))
	if fresh.State.Covers != 3 || fresh.State.Status == order.StatusClosed {
		t.Errorf("the new bill: %d guests, %s", fresh.State.Covers, fresh.State.Status)
	}
	b := handedSession(t, s, 4, rb.PublicID)

	// Each phone reads its own bill, whichever is the table's oldest.
	if got := sittingOf(t, s, 4, a); got != old.OrderPublicID {
		t.Errorf("the old party's phone reads %s, want %s", got, old.OrderPublicID)
	}
	if got := sittingOf(t, s, 4, b); got != took.OrderPublicID {
		t.Errorf("the new party's phone reads %s, want %s", got, took.OrderPublicID)
	}
	// And orders onto it, straight through.
	rb2 := sure[Round](t)(s.PlaceRound(ctx, guest("b2"), roundWith(w.g, 4, b)))
	ra2 := sure[Round](t)(s.PlaceRound(ctx, guest("a2"), roundWith(w.g, 4, a)))
	if rb2.Status != RoundSent || rb2.OrderID != took.Round.OrderID {
		t.Errorf("the new party's next round = %+v, want it sent on its own bill", rb2)
	}
	if ra2.Status != RoundSent || ra2.OrderID != old.Round.OrderID {
		t.Errorf("the old party's next round = %+v, want it sent on the old bill", ra2)
	}
	perRound := len(fresh.State.Lines)
	if got := len(must(t)(s.Order(ctx, 1, old.Round.OrderID)).State.Lines); got != oldLines+perRound {
		t.Errorf("the old bill has %d lines, want %d: its own two rounds alone", got, oldLines+perRound)
	}
	if got := len(must(t)(s.Order(ctx, 1, took.Round.OrderID)).State.Lines); got != 2*perRound {
		t.Errorf("the new bill has %d lines, want %d: its own two rounds alone", got, 2*perRound)
	}

	// The new party's second phone asks: told both bills, staff name the new one.
	rc := sure[Round](t)(s.PlaceRound(ctx, guest("c1"), w.g.twoOatAndABrownie(4)))
	list := sure[[]Request](t)(s.WaitingRounds(ctx, 1))
	if len(list) != 1 || len(list[0].Joins) != 2 || list[0].Joins[0].PublicID != old.OrderPublicID || list[0].Joins[1].PublicID != took.OrderPublicID {
		t.Fatalf("the second phone's request = %+v, want the old bill then the new", list)
	}
	tc := sure[Decision](t)(s.AcceptRound(ctx, cashier("c-accept"), rc.PublicID, AcceptRequest{Order: took.OrderPublicID}))
	if tc.OrderPublicID != took.OrderPublicID {
		t.Errorf("named the new bill, went on %s", tc.OrderPublicID)
	}
	if got := sittingOf(t, s, 4, handedSession(t, s, 4, rc.PublicID)); got != took.OrderPublicID {
		t.Errorf("the second phone reads %s, want the new bill", got)
	}

	// Refused: a bill not open at the table, and two bills at once.
	rd := sure[Round](t)(s.PlaceRound(ctx, guest("d1"), w.g.twoOatAndABrownie(4)))
	if _, err := s.AcceptRound(ctx, cashier("d-gone"), rd.PublicID, AcceptRequest{Order: "ord_NOTHERE1"}); !errors.Is(err, ErrBillNotOpen) {
		t.Errorf("a bill not open there: %v, want ErrBillNotOpen", err)
	}
	if _, err := s.AcceptRound(ctx, cashier("d-both"), rd.PublicID, AcceptRequest{Order: took.OrderPublicID, NewBill: true}); !errors.Is(err, ErrInvalidCommand) {
		t.Errorf("two bills at once: %v, want ErrInvalidCommand", err)
	}
	// A table joined to a party's bill takes no bill of its own (ADR-578).
	five := must(t)(s.Open(ctx, cashier("t5"), OpenOrder{Channel: order.ChannelCounter, TableID: 5, Covers: 2}))
	if _, err := s.JoinTables(ctx, cashier("t5-join"), five.OrderID, JoinTables{Tables: []int64{6}}); err != nil {
		t.Fatal(err)
	}
	re := sure[Round](t)(s.PlaceRound(ctx, guest("e1"), w.g.twoOatAndABrownie(6)))
	if _, err := s.AcceptRound(ctx, cashier("e-new"), re.PublicID, AcceptRequest{NewBill: true}); !errors.Is(err, ErrTableTaken) {
		t.Errorf("a new bill at a joined table: %v, want ErrTableTaken", err)
	}
}

// TestAPaidRoundGoesOnItsPhonesBill: where guests pay first, with nobody
// asked, a round from a phone bound to none at a table whose only open bill
// is an earlier day's opens one of its own, and the phone's next round goes
// there; at a table with today's bill it joins that one, as before.
func TestAPaidRoundGoesOnItsPhonesBill(t *testing.T) {
	w := newPrepayWorld(t, true, PayFirst)
	ctx := context.Background()
	clock := &movedClock{at: now}
	s, err := New(Options{DB: w.d, Clock: clock, CanCharge: true})
	if err != nil {
		t.Fatal(err)
	}
	old := must(t)(s.Open(ctx, cashier("t4"), OpenOrder{Channel: order.ChannelCounter, TableID: 4, Covers: 2}))
	must(t)(s.AddLine(ctx, cashier("t4-dosa"), old.OrderID, dosa(1)))

	clock.at = now.Add(48 * time.Hour)
	held := sure[Round](t)(s.PlaceRound(ctx, guest("p1"), w.g.twoOatAndABrownie(4)))
	sent := sure[Round](t)(s.SendPaidRound(ctx, 1, held.PublicID))
	if sent.OrderID == 0 || sent.OrderID == old.OrderID {
		t.Fatalf("a paid round at a table holding only the 18th's bill went on %d, the old is %d", sent.OrderID, old.OrderID)
	}
	if got := must(t)(s.Order(ctx, 1, old.OrderID)); len(got.State.Lines) != 1 {
		t.Errorf("the old bill has %d lines, want its dosa alone", len(got.State.Lines))
	}
	token := handedSession(t, s, 4, held.PublicID)
	again := sure[Round](t)(s.PlaceRound(ctx, guest("p2"), roundWith(w.g, 4, token)))
	if sent2 := sure[Round](t)(s.SendPaidRound(ctx, 1, again.PublicID)); sent2.OrderID != sent.OrderID {
		t.Errorf("the phone's next paid round went on %d, want its own bill %d", sent2.OrderID, sent.OrderID)
	}

	// A phone whose own bill closes while it pays for a round is that party
	// still: the round opens a bill of its own, never another party's.
	p := landing(t, s, 8)
	firstAt8 := sure[Round](t)(s.PlaceRound(ctx, guest("p8"), roundWith(w.g, 8, p)))
	billA := sure[Round](t)(s.SendPaidRound(ctx, 1, firstAt8.PublicID)).OrderID
	billB := must(t)(s.Open(ctx, cashier("t8-other"), OpenOrder{Channel: order.ChannelCounter, TableID: 8, Covers: 2, AnotherParty: true}))
	paying := sure[Round](t)(s.PlaceRound(ctx, guest("p8-again"), roundWith(w.g, 8, p)))
	due := must(t)(s.Order(ctx, 1, billA)).State.Totals.BalanceDue
	must(t)(s.TenderPayment(ctx, cashier("t8-pay"), billA, TenderPayment{Method: order.PaymentCash, Amount: due}))
	must(t)(s.Close(ctx, cashier("t8-close"), billA))
	landed := sure[Round](t)(s.SendPaidRound(ctx, 1, paying.PublicID)).OrderID
	if landed == billA || landed == billB.OrderID || landed == 0 {
		t.Errorf("a paid round whose bill closed went on %d; its closed bill %d, the other party's %d", landed, billA, billB.OrderID)
	}

	five := must(t)(s.Open(ctx, cashier("t5"), OpenOrder{Channel: order.ChannelCounter, TableID: 5, Covers: 2}))
	at5 := sure[Round](t)(s.PlaceRound(ctx, guest("p3"), w.g.twoOatAndABrownie(5)))
	if sent3 := sure[Round](t)(s.SendPaidRound(ctx, 1, at5.PublicID)); sent3.OrderID != five.OrderID {
		t.Errorf("a paid round at a table with today's bill went on %d, want it %d", sent3.OrderID, five.OrderID)
	}
}

// sure is must for a call of any type: its error fails the test.
func sure[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}
