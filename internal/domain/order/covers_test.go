package order

import (
	"errors"
	"testing"
)

// How many guests an order has, changed after it opened (Phase 20 Task 37b,
// ADR-644, 1): from the count the screen saw to one of at least one, until
// the invoice, which is when the Z-report reads it.
func TestGuestsAreCountedAgain(t *testing.T) {
	// A table of two with a flat white, 220.00.
	seated := []Payload{atTable(4), coffee(1)}
	with := func(base []Payload, more ...Payload) []Payload {
		return append(append([]Payload{}, base...), more...)
	}
	reopen := OrderReopened{Reason: "wrong tender", AuthorisedBy: 3}
	tests := []struct {
		name    string
		events  []Payload
		covers  int64
		wantErr error
	}{
		{"a friend arrives", with(seated, CoversChanged{From: 2, To: 3}), 3, nil},
		{"one leaves", with(seated, CoversChanged{From: 2, To: 1}), 1, nil},
		{"counted twice over", with(seated, CoversChanged{From: 2, To: 5}, CoversChanged{From: 5, To: 4}), 4, nil},
		{"a table opened with no count", []Payload{OrderOpened{Channel: ChannelQRTable, Currency: "INR", TableID: 4}, CoversChanged{From: 0, To: 3}}, 3, nil},
		{"a counter sale", []Payload{opened(), CoversChanged{From: 1, To: 2}}, 2, nil},
		{"part paid", with(seated, pay(PaymentCash, 10000), CoversChanged{From: 2, To: 3}), 3, nil},
		{"a payment taken back", with(seated, pay(PaymentCash, 10000), PaymentVoided{PaymentID: 3, Reason: "wrong tender", AuthorisedBy: 3}, CoversChanged{From: 2, To: 3}), 3, nil},
		{"brought back from being put aside", with(seated, OrderHeld{}, OrderResumed{}, CoversChanged{From: 2, To: 3}), 3, nil},
		{"as many as a count may be", with(seated, CoversChanged{From: 2, To: MaxCovers}), MaxCovers, nil},
		{"down from a count an order opened with, over the most", []Payload{OrderOpened{Channel: ChannelCounter, Currency: "INR", TableID: 4, Covers: MaxCovers + 50}, CoversChanged{From: MaxCovers + 50, To: 4}}, 4, nil},

		{"from a stale screen", with(seated, CoversChanged{From: 4, To: 5}), 0, ErrCoversMismatch},
		{"from a stale screen, to what it has", with(seated, CoversChanged{From: 3, To: 2}), 0, ErrCoversMismatch},
		{"the second of two the same", with(seated, CoversChanged{From: 2, To: 3}, CoversChanged{From: 2, To: 3}), 0, ErrCoversMismatch},
		{"to nobody", with(seated, CoversChanged{From: 2, To: 0}), 0, ErrInvalidPayload},
		{"to fewer than nobody", with(seated, CoversChanged{From: 2, To: -1}), 0, ErrInvalidPayload},
		{"to the same", with(seated, CoversChanged{From: 2, To: 2}), 0, ErrInvalidPayload},
		{"to one more than a count may be", with(seated, CoversChanged{From: 2, To: MaxCovers + 1}), 0, ErrInvalidPayload},
		{"to a number that would run a day's sum over", with(seated, CoversChanged{From: 2, To: 1<<63 - 1}), 0, ErrInvalidPayload},
		{"nothing said", with(seated, CoversChanged{}), 0, ErrCoversMismatch},
		{"put aside", with(seated, OrderHeld{}, CoversChanged{From: 2, To: 3}), 0, ErrOrderHeld},
		{"invoiced and still at its table", with(seated, pay(PaymentCash, 22000), invoiceNo("NF/26-27/000001"), CoversChanged{From: 2, To: 3}), 0, ErrOrderInvoiced},
		{"closed", with(seated, pay(PaymentCash, 22000), invoiceNo("NF/26-27/000001"), closed, CoversChanged{From: 2, To: 3}), 0, ErrOrderClosed},
		{"closed with nothing on it", []Payload{atTable(4), closed, CoversChanged{From: 2, To: 3}}, 0, ErrOrderClosed},
		{"reopened, its invoice standing", with(seated, pay(PaymentCash, 22000), invoiceNo("NF/26-27/000001"), closed, reopen, CoversChanged{From: 2, To: 3}), 0, ErrOrderInvoiced},
		{"before the order opens", []Payload{CoversChanged{From: 0, To: 2}}, 0, ErrNotOpened},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := Project(stream(tt.events...), untaxed)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if s.Covers != tt.covers {
				t.Errorf("covers = %d, want %d", s.Covers, tt.covers)
			}
		})
	}
}

// A count changes nothing on the bill and nothing for the kitchen: the same
// money to the paisa, the same status, and no ticket flagged CHANGED.
func TestCountingGuestsMovesNoMoneyAndNoTicket(t *testing.T) {
	base := []Payload{atTable(4), coffee(2), TicketSent{Station: "bar", LineIDs: []int64{2}}, pay(PaymentCash, 10000)}
	before := mustProject(t, base...)
	after := mustProject(t, append(append([]Payload{}, base...), CoversChanged{From: 2, To: 6})...)

	if after.Totals != before.Totals {
		t.Errorf("totals moved:\n got %+v\nwant %+v", after.Totals, before.Totals)
	}
	if after.Status != before.Status {
		t.Errorf("status = %s, want %s", after.Status, before.Status)
	}
	if got := after.Tickets[0].ChangedSeq; got != 0 {
		t.Errorf("the ticket is flagged changed by event %d; a count is nothing to make", got)
	}
	last := stream(append(append([]Payload{}, base...), CoversChanged{From: 2, To: 6})...)
	if got := after.TicketsChangedBy(last[len(last)-1]); len(got) != 0 {
		t.Errorf("a count changes %d tickets for the printer, want none", len(got))
	}
	if ReachesItsStations(CoversChanged{From: 2, To: 6}) {
		t.Error("a count is sent to the stations at once; it is nothing to them")
	}
	if after.Covers != 6 || before.Covers != 2 {
		t.Errorf("covers = %d after and %d before", after.Covers, before.Covers)
	}
}

// A projection carried on from a snapshot counts as one replayed whole does.
func TestResumeCarriesTheCount(t *testing.T) {
	events := stream(atTable(4), CoversChanged{From: 2, To: 3}, CoversChanged{From: 3, To: 5})
	head, err := Project(events[:2], untaxed)
	if err != nil {
		t.Fatal(err)
	}
	full, err := Resume(head, events[2:], untaxed)
	if err != nil {
		t.Fatal(err)
	}
	if head.Covers != 3 || full.Covers != 5 {
		t.Errorf("head %d, full %d, want 3 and 5", head.Covers, full.Covers)
	}
}

// A count sent to an order carried on from a snapshot is refused as it is on
// one replayed whole: what refuses it (invoiced, on hold, closed) is in the
// State the snapshot keeps, and a snapshot that lost any of them would let a
// count through after the Z-report had read it.
func TestACountIsRefusedThroughASnapshotToo(t *testing.T) {
	seated := []Payload{atTable(4), coffee(1)}
	with := func(more ...Payload) []Payload { return append(append([]Payload{}, seated...), more...) }
	reopen := OrderReopened{Reason: "wrong tender", AuthorisedBy: 3}
	tests := []struct {
		name    string
		before  []Payload
		wantErr error
	}{
		{"open", with(), nil},
		{"part paid", with(pay(PaymentCash, 10000)), nil},
		{"invoiced and still at its table", with(pay(PaymentCash, 22000), invoiceNo("NF/26-27/000001")), ErrOrderInvoiced},
		{"invoiced, closed and reopened", with(pay(PaymentCash, 22000), invoiceNo("NF/26-27/000001"), closed, reopen), ErrOrderInvoiced},
		{"put aside", with(OrderHeld{}), ErrOrderHeld},
		{"closed", with(pay(PaymentCash, 22000), invoiceNo("NF/26-27/000001"), closed), ErrOrderClosed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			snapshot, err := Project(stream(tt.before...), untaxed)
			if err != nil {
				t.Fatal(err)
			}
			count := NewEvent(snapshot.LastSeq+1, testAt, 11, 2, CoversChanged{From: 2, To: 3})
			next, err := Resume(snapshot, []Event{count}, untaxed)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if err == nil && next.Covers != 3 {
				t.Errorf("covers = %d, want 3", next.Covers)
			}
			if snapshot.Covers != 2 {
				t.Errorf("the snapshot's own count moved to %d", snapshot.Covers)
			}
		})
	}
}
