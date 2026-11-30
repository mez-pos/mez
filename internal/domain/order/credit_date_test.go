package order

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// TestACreditNoteKeepsItsInvoicesDate (Phase 20 Task 64, CGST Rule 53
// (1A)(g)): an invoice is dated by its own event; a credit note carries
// that date as it was issued, and one issued before it carried one reads
// its invoice's, the same instant.
func TestACreditNoteKeepsItsInvoicesDate(t *testing.T) {
	s := projectTaxed(t, gst, invoicedBill()...)
	issued := testAt.Add(5 * time.Minute) // the invoice is seq 6, a minute apart from seq 1
	if got := s.Invoices[0].IssuedAt; !got.Equal(issued) {
		t.Fatalf("the invoice was issued at %v, want %v, its event's", got, issued)
	}
	if got := s.InvoiceIssuedAt("NF/26-27/000001"); !got.Equal(issued) {
		t.Errorf("InvoiceIssuedAt = %v, want %v", got, issued)
	}
	if got := s.InvoiceIssuedAt("NF/26-27/000099"); !got.IsZero() {
		t.Errorf("InvoiceIssuedAt of a number the bill has not = %v, want zero", got)
	}

	p := plan(t, s, CreditRequest{Lines: []CreditItem{{LineID: 2, Qty: 1}, {LineID: 3, Qty: 1}}}) // 168.00
	fromBefore := note(p, "CN/26-27/000001")
	kept := fromBefore
	kept.AgainstInvoiceAt = issued
	for _, tt := range []struct {
		name string
		note CreditNoteIssued
	}{{"kept as issued", kept}, {"a note from before", fromBefore}} {
		t.Run(tt.name, func(t *testing.T) {
			after := projectTaxed(t, gst, append(invoicedBill(), tt.note, refund(4, 10000), refund(5, 6800))...)
			if got := after.Credits[0].AgainstInvoiceAt; !got.Equal(issued) {
				t.Errorf("the credit note's invoice was issued at %v, want %v", got, issued)
			}
		})
	}

	// The note's own is what it was issued with: never read again.
	days := issued.Add(-48 * time.Hour)
	kept.AgainstInvoiceAt = days
	if got := kept.AgainstAt(s); !got.Equal(days) {
		t.Errorf("AgainstAt of a note that keeps its date = %v, want %v, its own", got, days)
	}
	if got := fromBefore.AgainstAt(s); !got.Equal(issued) {
		t.Errorf("AgainstAt of a note from before = %v, want %v, its invoice's", got, issued)
	}
	if got := fromBefore.AgainstAt(State{}); !got.IsZero() {
		t.Errorf("AgainstAt with no invoice to read = %v, want zero", got)
	}
}

// TestANoteFromBeforeKeepsItsShape: a note with no invoice date is encoded
// as notes always were, so a stored note reads the same; one with a date
// keeps it to the nanosecond.
func TestANoteFromBeforeKeepsItsShape(t *testing.T) {
	n := CreditNoteIssued{CreditNo: "CN/26-27/000001", Series: "CN", AgainstInvoiceNo: "NF/26-27/000001", Reason: "cold food", AuthorisedBy: 3}
	raw, err := json.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "against_invoice_at") {
		t.Errorf("a note with no invoice date says one: %s", raw)
	}
	n.AgainstInvoiceAt = time.Date(2026, 11, 16, 19, 0, 0, 123456789, time.UTC)
	if raw, err = json.Marshal(n); err != nil {
		t.Fatal(err)
	}
	var back CreditNoteIssued
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if !back.AgainstInvoiceAt.Equal(n.AgainstInvoiceAt) {
		t.Errorf("the invoice date came back %v, want %v: %s", back.AgainstInvoiceAt, n.AgainstInvoiceAt, raw)
	}
}
