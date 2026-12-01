package order

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
)

// takeUPI gives venue 1 a UPI address, without which there is nothing a
// guest could have paid from a phone.
func (w *requestWorld) takeUPI(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	err := w.d.WriteTx(ctx, func(q *gen.Queries) error {
		return q.SetSetting(ctx, gen.SetSettingParams{VenueID: 1, Key: SettingUPIAddress, Value: "cafe@okbank", UpdatedAt: now})
	})
	if err != nil {
		t.Fatal(err)
	}
}

// ticketWithCoffee seats table 4 and rings up one coffee: 40.00 plus 5%.
func (w *requestWorld) ticketWithCoffee(t *testing.T) Result {
	t.Helper()
	opened := must(t)(w.s.Open(context.Background(), cashier(""), OpenOrder{Channel: order.ChannelCounter, TableID: 4, Covers: 2}))
	return must(t)(w.s.AddLine(context.Background(), cashier(""), opened.OrderID, coffee(1)))
}

// TestTellingPaidIsAMessageAndNotAPayment: the notice reaches the
// terminals, and the bill is exactly as it was.
func TestTellingPaidIsAMessageAndNotAPayment(t *testing.T) {
	w := newRequestWorld(t)
	w.takeUPI(t)
	ctx := context.Background()
	ticket := w.ticketWithCoffee(t)
	version, nudges := w.floorVersion(t), w.nudges.Load()

	notice, err := w.s.TellPaid(ctx, 1, 4, 0)
	if err != nil {
		t.Fatal(err)
	}
	if notice.PublicID == "" || notice.Replayed || notice.TableID != 4 || notice.OrderID != ticket.OrderID ||
		notice.OrderPublicID != ticket.PublicID || notice.Amount != inr(4200) || !notice.ToldAt.Equal(now) {
		t.Errorf("notice = %+v", notice)
	}
	if w.floorVersion(t) != version+1 || w.nudges.Load() != nudges+1 {
		t.Error("telling did not tell the terminals")
	}

	// Nothing on the ticket moved: no event, nothing paid, the same owed.
	after, err := w.s.Order(ctx, 1, ticket.OrderID)
	if err != nil {
		t.Fatal(err)
	}
	if after.State.LastSeq != ticket.State.LastSeq || len(after.State.Tenders) != 0 || after.State.Totals.BalanceDue != inr(4200) {
		t.Errorf("the ticket changed: last seq %d, tenders %d, due %v", after.State.LastSeq, len(after.State.Tenders), after.State.Totals.BalanceDue)
	}

	list, err := w.s.PaidNotices(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].PublicID != notice.PublicID || list[0].TableName != "4" || list[0].Amount != inr(4200) || list[0].Due != inr(4200) {
		t.Errorf("list = %+v", list)
	}
	if told, err := w.s.PaidTold(ctx, ticket.OrderID, inr(4200), inr(4200)); err != nil || !told {
		t.Errorf("told = %v, %v", told, err)
	}
}

// TestTellingPaidFortyTimesIsOnce: one open notice a ticket, however often
// and however fast it is said.
func TestTellingPaidFortyTimesIsOnce(t *testing.T) {
	w := newRequestWorld(t)
	w.takeUPI(t)
	ctx := context.Background()
	w.ticketWithCoffee(t)

	const taps = 40
	got := make([]PaidNotice, taps)
	errs := make([]error, taps)
	var wg sync.WaitGroup
	for i := range taps {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i], errs[i] = w.s.TellPaid(ctx, 1, 4, 0)
		}()
	}
	wg.Wait()
	fresh := 0
	for i := range taps {
		if errs[i] != nil {
			t.Fatalf("tap %d: %v", i, errs[i])
		}
		if got[i].PublicID != got[0].PublicID {
			t.Errorf("tap %d made notice %s, tap 0 made %s", i, got[i].PublicID, got[0].PublicID)
		}
		if !got[i].Replayed {
			fresh++
		}
	}
	if fresh != 1 {
		t.Errorf("%d taps wrote a notice, want 1", fresh)
	}
	if list, _ := w.s.PaidNotices(ctx, 1); len(list) != 1 {
		t.Errorf("%d notices listed, want 1", len(list))
	}
	if w.nudges.Load() != 1 {
		t.Errorf("the terminals were told %d times, want once", w.nudges.Load())
	}
}

// TestTheAmountIsWhatWasOwedWhenSaid: a round added after the guest said so
// shows as more left than they could have paid, and the guest's bill no
// longer says staff were told (GST-17, ADR-511).
func TestTheAmountIsWhatWasOwedWhenSaid(t *testing.T) {
	w := newRequestWorld(t)
	w.takeUPI(t)
	ctx := context.Background()
	ticket := w.ticketWithCoffee(t)
	first, err := w.s.TellPaid(ctx, 1, 4, 0)
	if err != nil {
		t.Fatal(err)
	}
	must(t)(w.s.AddLine(ctx, cashier(""), ticket.OrderID, coffee(1)))

	list, err := w.s.PaidNotices(ctx, 1)
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %+v, %v", list, err)
	}
	if list[0].Amount != inr(4200) || list[0].Due != inr(8400) {
		t.Errorf("said of %v, now owing %v; want 42.00 and 84.00", list[0].Amount, list[0].Due)
	}
	if told, err := w.s.PaidTold(ctx, ticket.OrderID, inr(8400), inr(8400)); err != nil || told {
		t.Errorf("told of 42.00, the 84.00 bill reads told = %v, %v", told, err)
	}

	// Said again, ten minutes on: the same notice, told again of what is
	// owed now, and the terminals told. It keeps its time, and so its place
	// on the staff's list: the table has waited since it first said so.
	later := now.Add(10 * time.Minute)
	moved, err := New(Options{DB: w.d, Clock: &movedClock{at: later}, OnChange: func(int64) { w.nudges.Add(1) }})
	if err != nil {
		t.Fatal(err)
	}
	version, nudges := w.floorVersion(t), w.nudges.Load()
	again, err := moved.TellPaid(ctx, 1, 4, 0)
	if err != nil || again.Replayed || again.PublicID != first.PublicID || again.Amount != inr(8400) || !again.ToldAt.Equal(now) {
		t.Errorf("again = %+v, %v; want notice %s told again of 84.00, still said at %v", again, err, first.PublicID, now)
	}
	if w.floorVersion(t) != version+1 || w.nudges.Load() != nudges+1 {
		t.Error("telling again did not tell the terminals")
	}
	list, _ = w.s.PaidNotices(ctx, 1)
	if len(list) != 1 || list[0].Amount != inr(8400) || list[0].Due != inr(8400) || !list[0].ToldAt.Equal(now) {
		t.Errorf("after telling again: %+v", list)
	}
	if told, _ := w.s.PaidTold(ctx, ticket.OrderID, inr(8400), inr(8400)); !told {
		t.Error("told again of 84.00, the bill does not read told")
	}
	// And a third time, with nothing changed, is the second.
	if third, err := moved.TellPaid(ctx, 1, 4, 0); err != nil || !third.Replayed || third.Amount != inr(8400) {
		t.Errorf("third = %+v, %v", third, err)
	}
}

// TestAPartPaymentLetsTheToldGo: staff record part of the bill, so what the
// guest said they paid is no longer what is owed; telling again of the rest
// is said once, however many phones tap at once.
func TestAPartPaymentLetsTheToldGo(t *testing.T) {
	w := newRequestWorld(t)
	w.takeUPI(t)
	ctx := context.Background()
	ticket := w.ticketWithCoffee(t)
	first, err := w.s.TellPaid(ctx, 1, 4, 0)
	if err != nil {
		t.Fatal(err)
	}
	must(t)(w.s.TenderPayment(ctx, cashier(""), ticket.OrderID, TenderPayment{Method: order.PaymentCash, Amount: inr(2000)}))
	if told, _ := w.s.PaidTold(ctx, ticket.OrderID, inr(4200), inr(2200)); told {
		t.Error("told of 42.00, the bill with 22.00 left reads told")
	}
	version, nudges := w.floorVersion(t), w.nudges.Load()

	const taps = 10
	got := make([]PaidNotice, taps)
	errs := make([]error, taps)
	var wg sync.WaitGroup
	for i := range taps {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i], errs[i] = w.s.TellPaid(ctx, 1, 4, 0)
		}()
	}
	wg.Wait()
	fresh := 0
	for i := range taps {
		if errs[i] != nil || got[i].PublicID != first.PublicID || got[i].Amount != inr(2200) {
			t.Errorf("tap %d = %+v, %v", i, got[i], errs[i])
		}
		if !got[i].Replayed {
			fresh++
		}
	}
	if fresh != 1 {
		t.Errorf("%d taps told it again, want 1", fresh)
	}
	if w.floorVersion(t) != version+1 || w.nudges.Load() != nudges+1 {
		t.Errorf("ten taps moved the floor %d times and nudged %d, want once each", w.floorVersion(t)-version, w.nudges.Load()-nudges)
	}
	if told, _ := w.s.PaidTold(ctx, ticket.OrderID, inr(4200), inr(2200)); !told {
		t.Error("told again of 22.00, the bill does not read told")
	}
}

// TestTheSameFigureOfAnotherBill: told 42.00, a second coffee added and the
// first 42.00 recorded, the bill owes 42.00 again. It is not the bill the
// guest told of, so it does not read told, and said again it is told again.
func TestTheSameFigureOfAnotherBill(t *testing.T) {
	w := newRequestWorld(t)
	w.takeUPI(t)
	ctx := context.Background()
	ticket := w.ticketWithCoffee(t)
	first, err := w.s.TellPaid(ctx, 1, 4, 0)
	if err != nil {
		t.Fatal(err)
	}
	must(t)(w.s.AddLine(ctx, cashier(""), ticket.OrderID, coffee(1)))
	must(t)(w.s.TenderPayment(ctx, cashier(""), ticket.OrderID, TenderPayment{Method: order.PaymentUPI, Amount: inr(4200), Reference: "UTR 1"}))
	now := must(t)(w.s.Order(ctx, 1, ticket.OrderID)).State.Totals
	if now.Total != inr(8400) || now.BalanceDue != inr(4200) {
		t.Fatalf("the bill is %v owing %v, want 84.00 owing 42.00", now.Total, now.BalanceDue)
	}
	if told, _ := w.s.PaidTold(ctx, ticket.OrderID, now.Total, now.BalanceDue); told {
		t.Error("told of the 42.00 bill, the 84.00 bill owing 42.00 reads told")
	}
	again, err := w.s.TellPaid(ctx, 1, 4, 0)
	if err != nil || again.Replayed || again.PublicID != first.PublicID || again.Amount != inr(4200) {
		t.Errorf("again = %+v, %v; want notice %s told again", again, err, first.PublicID)
	}
	if told, _ := w.s.PaidTold(ctx, ticket.OrderID, now.Total, now.BalanceDue); !told {
		t.Error("told again of the 84.00 bill, it does not read told")
	}
}

// TestToldIsOfTheBillsOwnFigure: a notice speaks for the bill it was said
// of, owing what it says, in its currency, and for nothing else. One from
// before the total was kept is held to its figure alone.
func TestToldIsOfTheBillsOwnFigure(t *testing.T) {
	notice := func(amount int64, currency string, total int64) gen.OpenPaidNoticeForOrderRow {
		return gen.OpenPaidNoticeForOrderRow{AmountMinor: amount, Currency: currency, TotalMinor: sql.NullInt64{Int64: total, Valid: total > 0}}
	}
	tests := []struct {
		name       string
		notice     gen.OpenPaidNoticeForOrderRow
		total, due money.Amount
		want       bool
	}{
		{"the bill it was told of", notice(4200, "INR", 4200), inr(4200), inr(4200), true},
		{"a round added since", notice(4200, "INR", 4200), inr(8400), inr(8400), false},
		{"part of it paid since", notice(4200, "INR", 4200), inr(4200), inr(2200), false},
		{"the same figure of a bigger bill", notice(4200, "INR", 4200), inr(8400), inr(4200), false},
		{"another currency", notice(4200, "USD", 4200), inr(4200), inr(4200), false},
		{"from before the total was kept", notice(4200, "INR", 0), inr(8400), inr(4200), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := noticeStands(tt.notice, tt.total, tt.due); got != tt.want {
				t.Errorf("noticeStands(%+v, %v, %v) = %v, want %v", tt.notice, tt.total, tt.due, got, tt.want)
			}
		})
	}
}

// TestRecordingThePaymentPutsTheNoticeAway: once staff record the money,
// nothing is left to tell them, with no one having to dismiss it.
func TestRecordingThePaymentPutsTheNoticeAway(t *testing.T) {
	w := newRequestWorld(t)
	w.takeUPI(t)
	ctx := context.Background()
	ticket := w.ticketWithCoffee(t)
	if _, err := w.s.TellPaid(ctx, 1, 4, 0); err != nil {
		t.Fatal(err)
	}

	// Part of it: still owing, still listed.
	must(t)(w.s.TenderPayment(ctx, cashier(""), ticket.OrderID, TenderPayment{Method: order.PaymentUPI, Amount: inr(2000), Reference: "UTR 1"}))
	if list, _ := w.s.PaidNotices(ctx, 1); len(list) != 1 || list[0].Due != inr(2200) {
		t.Errorf("after a part payment: %+v", list)
	}
	// The rest: settled, and the notice is gone from the list.
	must(t)(w.s.TenderPayment(ctx, cashier(""), ticket.OrderID, TenderPayment{Method: order.PaymentUPI, Amount: inr(2200), Reference: "UTR 2"}))
	if list, _ := w.s.PaidNotices(ctx, 1); len(list) != 0 {
		t.Errorf("after the bill is settled: %+v", list)
	}
	must(t)(w.s.Close(ctx, cashier(""), ticket.OrderID))
	if list, _ := w.s.PaidNotices(ctx, 1); len(list) != 0 {
		t.Errorf("after the bill is closed: %+v", list)
	}
	// And a settled bill has nothing more to pay.
	if _, err := w.s.TellPaid(ctx, 1, 4, 0); !errors.Is(err, ErrNothingToPay) {
		t.Errorf("telling on a table with no ticket: %v", err)
	}
}

// TestPuttingANoticeAway: staff looked and found no payment. The notice
// goes, the bill is untouched, and the guest may say so again.
func TestPuttingANoticeAway(t *testing.T) {
	w := newRequestWorld(t)
	w.takeUPI(t)
	ctx := context.Background()
	ticket := w.ticketWithCoffee(t)
	first, err := w.s.TellPaid(ctx, 1, 4, 0)
	if err != nil {
		t.Fatal(err)
	}
	version, nudges := w.floorVersion(t), w.nudges.Load()

	if err := w.s.SeePaidNotice(ctx, cashier(""), first.PublicID); err != nil {
		t.Fatal(err)
	}
	if w.floorVersion(t) != version+1 || w.nudges.Load() != nudges+1 {
		t.Error("putting it away did not tell the terminals")
	}
	if list, _ := w.s.PaidNotices(ctx, 1); len(list) != 0 {
		t.Errorf("still listed: %+v", list)
	}
	if told, _ := w.s.PaidTold(ctx, ticket.OrderID, inr(4200), inr(4200)); told {
		t.Error("the bill still says staff have been told")
	}
	if after, _ := w.s.Order(ctx, 1, ticket.OrderID); after.State.Totals.BalanceDue != inr(4200) {
		t.Errorf("putting a notice away changed the bill: %v", after.State.Totals.BalanceDue)
	}
	// Twice is once.
	if err := w.s.SeePaidNotice(ctx, cashier(""), first.PublicID); err != nil || w.floorVersion(t) != version+1 {
		t.Errorf("put away twice: %v", err)
	}
	// Said again, it is a new notice.
	second, err := w.s.TellPaid(ctx, 1, 4, 0)
	if err != nil || second.Replayed || second.PublicID == first.PublicID {
		t.Errorf("said again = %+v, %v", second, err)
	}
}

func TestPaidNoticesAreRefused(t *testing.T) {
	tests := []struct {
		name string
		do   func(t *testing.T, w *requestWorld) error
		want error
	}{
		{"telling at a table with no ticket", func(_ *testing.T, w *requestWorld) error {
			_, err := w.s.TellPaid(context.Background(), 1, 4, 0)
			return err
		}, ErrNothingToPay},
		{"telling with nothing on the ticket", func(t *testing.T, w *requestWorld) error {
			must(t)(w.s.Open(context.Background(), cashier(""), OpenOrder{Channel: order.ChannelCounter, TableID: 4}))
			_, err := w.s.TellPaid(context.Background(), 1, 4, 0)
			return err
		}, ErrNothingToPay},
		{"telling a request nobody has accepted", func(t *testing.T, w *requestWorld) error {
			w.ask(t, "k1", 4)
			_, err := w.s.TellPaid(context.Background(), 1, 4, 0)
			return err
		}, ErrNothingToPay},
		{"putting away a notice that does not exist", func(_ *testing.T, w *requestWorld) error {
			return w.s.SeePaidNotice(context.Background(), cashier(""), "pdn_NOPE0000")
		}, ErrNoticeNotFound},
		{"putting away another venue's notice", func(t *testing.T, w *requestWorld) error {
			w.ticketWithCoffee(t)
			n, err := w.s.TellPaid(context.Background(), 1, 4, 0)
			if err != nil {
				t.Fatal(err)
			}
			return w.s.SeePaidNotice(context.Background(), Meta{VenueID: 2, ActorID: 7}, n.PublicID)
		}, ErrNoticeNotFound},
		{"putting one away as nobody", func(t *testing.T, w *requestWorld) error {
			w.ticketWithCoffee(t)
			n, err := w.s.TellPaid(context.Background(), 1, 4, 0)
			if err != nil {
				t.Fatal(err)
			}
			return w.s.SeePaidNotice(context.Background(), guest(""), n.PublicID)
		}, ErrInvalidCommand},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newRequestWorld(t)
			w.takeUPI(t)
			if err := tt.do(t, w); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}

	// A venue that takes no UPI: there was nothing to pay from a phone.
	w := newRequestWorld(t)
	w.ticketWithCoffee(t)
	if _, err := w.s.TellPaid(context.Background(), 1, 4, 0); !errors.Is(err, ErrNothingToPay) {
		t.Errorf("with no UPI address: %v", err)
	}
}
