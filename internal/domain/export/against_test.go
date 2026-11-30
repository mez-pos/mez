package export

import (
	"slices"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

// A credit note gives the date of the invoice it is against (Phase 20 Task
// 64, CGST Rule 53 (1A)(g)): the day's sales under "Against date" and the
// Tally file under "Reference date", each the last column (ADR-482), each
// in the file's own Date form, on the venue's clock.

// invoiced is when the bill's invoice was issued: 00:30 on the 17th in
// Kolkata, still the 16th in UTC, so a date taken on the wrong clock shows.
var invoiced = time.Date(2026, 11, 16, 19, 0, 0, 0, time.UTC)

// timeFrom moves an order's events from seq from on to the time at.
func timeFrom(events []shift.StampedEvent, from int64, at time.Time) {
	for i := range events {
		if events[i].Event.Seq >= from {
			events[i].Event.At = at
		}
	}
}

// keepInvoiceDate gives the bill's credit note numbered no its invoice's
// date, as this build issues one; without it the note is one from before.
func keepInvoiceDate(t *testing.T, events []shift.StampedEvent, no string, at time.Time) {
	t.Helper()
	for i, se := range events {
		if p, ok := se.Event.Payload.(order.CreditNoteIssued); ok && p.CreditNo == no {
			p.AgainstInvoiceAt = at
			events[i].Event.Payload = p
			return
		}
	}
	t.Fatalf("no credit note %s", no)
}

func TestACreditNoteGivesItsInvoicesDate(t *testing.T) {
	for _, tt := range []struct {
		name     string
		credited time.Time
		kept     bool // the note carries the date, as issued now
	}{
		// 01:30 on the 17th, the invoice's day, in the shift that issued it.
		{"the same day", invoiced.Add(time.Hour), true},
		// The 18th, in a shift of its own.
		{"days after", time.Date(2026, 11, 18, 6, 0, 0, 0, time.UTC), true},
		// Issued before a note carried it: its invoice's own event says it.
		{"a note from before", time.Date(2026, 11, 18, 6, 0, 0, 0, time.UTC), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			b := newBill(t, gstCafe, "INR", order.ChannelCounter)
			latte := b.line("Latte", "996331", 2, 20000, 5000, false)
			card := b.settle(order.PaymentCard, "INV/26-27/000054")
			note := int64(len(b.events) + 1)
			b.credit(latte, 1, card, "CN/26-27/000012")
			if tt.kept {
				keepInvoiceDate(t, b.events, "CN/26-27/000012", invoiced)
			}
			timeFrom(b.events, 1, invoiced)
			timeFrom(b.events, note, tt.credited)
			shiftID := int64(1)
			if tt.credited.In(kolkata).Day() != invoiced.In(kolkata).Day() {
				shiftID = 2
				stampFrom(b.events, note, shiftID)
			}

			f, err := Build(Input{ShiftID: shiftID, Currency: "INR", Taxes: gstCafe, TaxProfile: "gst_in", Location: kolkata, Staff: staff, Orders: [][]shift.StampedEvent{b.events}})
			if err != nil {
				t.Fatal(err)
			}
			againstDate := map[string]string{}
			for _, r := range f.Sales.Rows {
				againstDate[r[3]] = r[len(r)-1]
			}
			if got := againstDate["CN/26-27/000012"]; got != "2026-11-17" {
				t.Errorf("the credit note's Against date = %q, want 2026-11-17, its invoice's day in Kolkata", got)
			}
			if got, ok := againstDate["INV/26-27/000054"]; ok && got != "" {
				t.Errorf("the invoice's own row has an Against date %q", got)
			}
			if got := column(t, f.Sales, "Against"); !slices.Contains(got, "INV/26-27/000054") {
				t.Errorf("the sales file's Against = %q, want the invoice", got)
			}

			if h := f.Tally.Header; h[len(h)-1] != "Reference date" {
				t.Fatalf("the Tally file's last column is %q, want Reference date", h[len(h)-1])
			}
			notes := 0
			for _, r := range f.Tally.Rows {
				switch ref, date := r[3], r[len(r)-1]; r[1] {
				case "Credit Note":
					notes++
					if ref != "INV/26-27/000054" || date != "17-11-2026" {
						t.Errorf("a credit note's ledger row names %q of %q, want INV/26-27/000054 of 17-11-2026: %v", ref, date, r)
					}
				default:
					if ref != "" || date != "" {
						t.Errorf("an invoice's ledger row has a reference %q of %q: %v", ref, date, r)
					}
				}
			}
			if notes == 0 {
				t.Error("the Tally file has no credit note")
			}
		})
	}
}

// TestAMoveGivesItsInvoicesDate: a move row names the invoice the money
// was about in Against (ADR-550), and so its date beside it; a move on a
// bill with no invoice has neither.
func TestAMoveGivesItsInvoicesDate(t *testing.T) {
	b := numbered(t, 9)
	b.line("Latte", "996331", 1, 20000, 5000, false)
	card := b.settle(order.PaymentCard, "INV/26-27/000004")
	voided := b.add(order.PaymentVoided{PaymentID: card, Reason: "wrong card", AuthorisedBy: 2})
	timeFrom(b.events, 1, invoiced)
	timeFrom(b.events, voided, time.Date(2026, 11, 18, 6, 0, 0, 0, time.UTC))
	stampFrom(b.events, 1, 0)
	stampFrom(b.events, voided, 1)

	open := numbered(t, 10)
	open.line("Latte", "996331", 1, 20000, 5000, false)
	open.pay(order.PaymentUPI, 10000)

	f, err := Build(Input{ShiftID: 1, Currency: "INR", Taxes: gstCafe, Location: kolkata, Staff: staff, Orders: [][]shift.StampedEvent{b.events, open.events}})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := column(t, f.Sales, "Against"), []string{"INV/26-27/000004", ""}; !slices.Equal(got, want) {
		t.Fatalf("Against = %q, want %q", got, want)
	}
	if got, want := column(t, f.Sales, againstDateHeader), []string{"2026-11-17", ""}; !slices.Equal(got, want) {
		t.Errorf("Against date = %q, want %q", got, want)
	}
}
