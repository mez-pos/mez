package order

import (
	"errors"
	"testing"
)

// noReceipt is an invoice issued at a venue that prints a receipt only when
// asked (Phase 19 Task 9b).
func noReceipt(n string) InvoiceIssued {
	inv := invoiceNo(n)
	inv.NoReceipt = true
	return inv
}

// TestAReceiptPrintsWhenAsked: an invoice issued with its receipt has it
// printed; one issued with NoReceipt has not, until a receipt.printed, which
// prints its original once, on an open or a closed order. A second ask, an
// ask for an invoice that printed with the payment, or for one the order
// never had, is refused, and changes no money.
func TestAReceiptPrintsWhenAsked(t *testing.T) {
	paid := []Payload{opened(), coffee(1), pay(PaymentCash, 22000)}
	with := func(more ...Payload) []Payload { return append(append([]Payload{}, paid...), more...) }

	t.Run("printed with the payment", func(t *testing.T) {
		s := mustProject(t, with(invoiceNo("NF/1"))...)
		if !s.Invoices[0].ReceiptPrinted {
			t.Error("an invoice issued with its receipt says it has not printed")
		}
	})
	t.Run("asked for, then printed once", func(t *testing.T) {
		before := mustProject(t, with(noReceipt("NF/1"))...)
		if before.Invoices[0].ReceiptPrinted {
			t.Fatal("an invoice issued with no receipt says it printed")
		}
		after := mustProject(t, with(noReceipt("NF/1"), ReceiptPrinted{InvoiceNo: "NF/1"})...)
		if !after.Invoices[0].ReceiptPrinted || after.Totals != before.Totals || after.Invoices[0].Reprints != 0 {
			t.Errorf("after the ask: %+v, totals %+v", after.Invoices[0], after.Totals)
		}
	})
	t.Run("after the close, and copies after it", func(t *testing.T) {
		s := mustProject(t, with(noReceipt("NF/1"), closed, ReceiptPrinted{InvoiceNo: "NF/1"},
			InvoiceReprinted{InvoiceNo: "NF/1", Reason: "guest_copy", AuthorisedBy: 3})...)
		if s.Status != StatusClosed || !s.Invoices[0].ReceiptPrinted || s.Invoices[0].Reprints != 1 {
			t.Errorf("closed order: %s, %+v", s.Status, s.Invoices[0])
		}
	})

	tests := []struct {
		name     string
		payloads []Payload
		want     error
	}{
		{"twice", with(noReceipt("NF/1"), ReceiptPrinted{InvoiceNo: "NF/1"}, ReceiptPrinted{InvoiceNo: "NF/1"}), ErrReceiptPrinted},
		{"printed with the payment", with(invoiceNo("NF/1"), ReceiptPrinted{InvoiceNo: "NF/1"}), ErrReceiptPrinted},
		{"another order's invoice", with(noReceipt("NF/1"), ReceiptPrinted{InvoiceNo: "NF/2"}), ErrInvoiceNotFound},
		{"before any invoice", with(ReceiptPrinted{InvoiceNo: "NF/1"}), ErrInvoiceNotFound},
		{"a copy before the original", with(noReceipt("NF/1"), InvoiceReprinted{InvoiceNo: "NF/1", Reason: "guest_copy", AuthorisedBy: 3}), ErrReceiptNotPrinted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Project(stream(tt.payloads...), untaxed); !errors.Is(err, tt.want) {
				t.Errorf("Project = %v, want %v", err, tt.want)
			}
		})
	}
}

// TestAReceiptAskCarriesOnFromASnapshot: Resume carries ReceiptPrinted, so a
// till resuming from a stored state refuses a second ask as a full replay does.
func TestAReceiptAskCarriesOnFromASnapshot(t *testing.T) {
	events := stream(opened(), coffee(1), pay(PaymentCash, 22000), noReceipt("NF/1"), ReceiptPrinted{InvoiceNo: "NF/1"})
	from, err := Project(events[:4], untaxed)
	if err != nil {
		t.Fatal(err)
	}
	mid, err := Resume(from, events[4:], untaxed)
	if err != nil || !mid.Invoices[0].ReceiptPrinted {
		t.Fatalf("resumed: %+v, %v", mid.Invoices, err)
	}
	again := NewEvent(6, testAt, 11, 2, ReceiptPrinted{InvoiceNo: "NF/1"})
	if _, err := Resume(mid, []Event{again}, untaxed); !errors.Is(err, ErrReceiptPrinted) {
		t.Errorf("a second ask after a resume: %v", err)
	}
}
