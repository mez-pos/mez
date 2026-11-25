package order

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/tax"
)

// A buyer on a bill (Phase 20 Task 36b1, ADR-633): a name, a registration
// the order's tax profile takes, an address; set and taken off by events
// that move no money, refused once the bill is invoiced, and kept on each
// document as it was issued.

// gstinOf is a GSTIN whose check character agrees.
func gstinOf(first14 string) string {
	c, ok := tax.GSTINCheckChar(first14)
	if !ok {
		panic(first14 + " is not fourteen of a GSTIN's characters")
	}
	return first14 + string(c)
}

// acme is a registered buyer from another State than the venue's (29).
func acme() BuyerSet {
	return BuyerSet{Name: "Acme Foods Pvt Ltd", Registration: gstinOf("27AAACB1234C1Z"), Address: []string{"14 MG Road", "Pune 411001"}}
}

// openedUnder is an order that carries the taxes it opened under (ADR-374),
// as every order since has: the projection knows its profile.
func openedUnder(code string, taxes Taxes) OrderOpened {
	o := opened()
	o.Taxes = SnapshotTaxes(code, taxes)
	return o
}

func gstOpened() OrderOpened { return openedUnder(tax.CodeGST, gst) }

// invoiceTo is an invoice whose price snapshot names buyer, as the service
// builds one: the total the bill's, the buyer the order's.
func invoiceTo(n string, totalMinor int64, buyer *Buyer) InvoiceIssued {
	inv := invoiceNo(n)
	inv.Prices = &InvoicePrices{Total: inr(totalMinor), Buyer: buyer}
	return inv
}

func buyerOf(b BuyerSet) *Buyer {
	out := Buyer(b)
	return &out
}

func TestABillNamesItsBuyer(t *testing.T) {
	before := projectTaxed(t, gst, gstOpened(), dish("Masala dosa", 2, 12000))
	if before.Buyer != nil {
		t.Fatalf("an order nobody named a buyer on has %+v", before.Buyer)
	}

	named := projectTaxed(t, gst, gstOpened(), dish("Masala dosa", 2, 12000), acme())
	if named.Buyer == nil || !reflect.DeepEqual(*named.Buyer, Buyer(acme())) {
		t.Fatalf("buyer = %+v, want %+v", named.Buyer, acme())
	}
	// It moves no money and is not a status of its own.
	if named.Totals != before.Totals || named.Status != before.Status {
		t.Errorf("naming a buyer changed the bill: %+v to %+v", before.Totals, named.Totals)
	}
	if !reflect.DeepEqual(named.TaxDetail, before.TaxDetail) {
		t.Error("naming a buyer of another State changed the tax: the place of supply is the venue's")
	}

	// A second replaces the first whole: no address is carried over.
	other := BuyerSet{Name: "Priya Nair"}
	replaced := projectTaxed(t, gst, gstOpened(), dish("Masala dosa", 2, 12000), acme(), other)
	if replaced.Buyer == nil || !reflect.DeepEqual(*replaced.Buyer, Buyer(other)) {
		t.Fatalf("after a second buyer.set: %+v, want %+v", replaced.Buyer, other)
	}

	cleared := projectTaxed(t, gst, gstOpened(), dish("Masala dosa", 2, 12000), acme(), BuyerCleared{})
	if cleared.Buyer != nil {
		t.Errorf("after buyer.cleared: %+v", cleared.Buyer)
	}
	// And named again after.
	again := projectTaxed(t, gst, gstOpened(), acme(), BuyerCleared{}, other)
	if again.Buyer == nil || again.Buyer.Name != "Priya Nair" {
		t.Errorf("named again after a clear: %+v", again.Buyer)
	}
}

func TestABuyerIsNamedWhileMoneyIsBeingTaken(t *testing.T) {
	// A part payment taken, the invoice not yet issued: the last moment a
	// guest can say "a GST bill, please".
	s := projectTaxed(t, gst, gstOpened(), dish("Masala dosa", 2, 12000), pay(PaymentCash, 10000), acme())
	if s.Status != StatusSettling || s.Buyer == nil {
		t.Errorf("status %q, buyer %+v: want a buyer on a bill being settled", s.Status, s.Buyer)
	}
}

func TestABuyerThatCannotBeIsRefused(t *testing.T) {
	good := gstinOf("27AAACB1234C1Z")
	wrongCheck := good[:14] + "0"
	if wrongCheck == good {
		wrongCheck = good[:14] + "1"
	}
	long := func(n int) string { return strings.Repeat("a", n) }
	tests := []struct {
		name  string
		open  OrderOpened
		buyer BuyerSet
		want  error
	}{
		{"a name alone", gstOpened(), BuyerSet{Name: "Priya Nair"}, nil},
		{"a name and an address", gstOpened(), BuyerSet{Name: "Priya Nair", Address: []string{"3 Church Street"}}, nil},
		{"a registered buyer with no address", gstOpened(), BuyerSet{Name: "Acme Foods Pvt Ltd", Registration: good}, nil},
		{"a name of a hundred characters", gstOpened(), BuyerSet{Name: long(MaxBuyerNameChars)}, nil},
		{"a name not in Latin letters", gstOpened(), BuyerSet{Name: "कैफ़े मुंबई प्राइवेट लिमिटेड"}, nil},
		{"three address lines of the paper's width", gstOpened(), BuyerSet{Name: "Acme", Address: []string{long(MaxAddressLineChars), "b", "c"}}, nil},

		{"nothing at all", gstOpened(), BuyerSet{}, ErrInvalidBuyer},
		{"a blank name", gstOpened(), BuyerSet{Name: "   "}, ErrInvalidBuyer},
		{"a GSTIN with no name", gstOpened(), BuyerSet{Registration: good}, ErrInvalidBuyer},
		{"a name too long", gstOpened(), BuyerSet{Name: long(MaxBuyerNameChars + 1)}, ErrInvalidBuyer},
		{"a name over two lines", gstOpened(), BuyerSet{Name: "Acme\nFoods"}, ErrInvalidBuyer},
		{"a name with a printer's escape in it", gstOpened(), BuyerSet{Name: "Acme\x1b@"}, ErrInvalidBuyer},
		{"a name not trimmed", gstOpened(), BuyerSet{Name: " Acme "}, ErrInvalidBuyer},
		// What a paste brings and nobody sees (the runes are spelled by
		// number so the file holds none of them).
		{"a name that turns the reading round", gstOpened(), BuyerSet{Name: "Acme" + string(rune(0x202e)) + "dtL"}, ErrInvalidBuyer},
		{"a name of a mark nobody sees", gstOpened(), BuyerSet{Name: string(rune(0x200b))}, ErrInvalidBuyer},
		{"a name with a zero-width space in it", gstOpened(), BuyerSet{Name: "Acme" + string(rune(0x200b)) + "Foods"}, ErrInvalidBuyer},
		{"a name that starts with a byte-order mark", gstOpened(), BuyerSet{Name: string(rune(0xfeff)) + "Acme"}, ErrInvalidBuyer},
		{"a name with a private-use character", gstOpened(), BuyerSet{Name: "Acme" + string(rune(0xe000))}, ErrInvalidBuyer},
		{"a name of bytes that are no text", gstOpened(), BuyerSet{Name: "a\x85b"}, ErrInvalidBuyer},
		{"a name of punctuation alone", gstOpened(), BuyerSet{Name: "- . -"}, ErrInvalidBuyer},
		{"a name of a number", gstOpened(), BuyerSet{Name: "1947"}, nil},
		// A name in Malayalam or Kannada is written with joiners.
		{"a name written with a joiner", gstOpened(), BuyerSet{Name: "Acme" + string(rune(0x200d)) + "Foods " + string(rune(0x200c)) + "Ltd"}, nil},
		{"an address line that turns the reading round", gstOpened(), BuyerSet{Name: "Acme", Address: []string{"14 MG" + string(rune(0x202e)) + " Road"}}, ErrInvalidBuyer},
		{"an address line of bytes that are no text", gstOpened(), BuyerSet{Name: "Acme", Address: []string{"14\xff MG Road"}}, ErrInvalidBuyer},
		{"an address line of punctuation alone", gstOpened(), BuyerSet{Name: "Acme", Address: []string{"-"}}, nil},
		{"four address lines", gstOpened(), BuyerSet{Name: "Acme", Address: []string{"a", "b", "c", "d"}}, ErrInvalidBuyer},
		{"an address line too long", gstOpened(), BuyerSet{Name: "Acme", Address: []string{long(MaxAddressLineChars + 1)}}, ErrInvalidBuyer},
		{"an empty address line", gstOpened(), BuyerSet{Name: "Acme", Address: []string{"14 MG Road", ""}}, ErrInvalidBuyer},
		{"an address line with a tab", gstOpened(), BuyerSet{Name: "Acme", Address: []string{"14\tMG Road"}}, ErrInvalidBuyer},
		{"an address of no lines, written as one", gstOpened(), BuyerSet{Name: "Acme", Address: []string{}}, nil},

		{"a wrong check digit", gstOpened(), BuyerSet{Name: "Acme", Registration: wrongCheck}, tax.ErrBuyerRegistration},
		{"a GSTIN in small letters", gstOpened(), BuyerSet{Name: "Acme", Registration: strings.ToLower(good)}, ErrInvalidBuyer},
		{"a GSTIN in groups", gstOpened(), BuyerSet{Name: "Acme", Registration: good[:2] + " " + good[2:]}, ErrInvalidBuyer},
		{"the venue's own GSTIN", gstOpened(), BuyerSet{Name: "Filter Coffee House", Registration: gst.Venue.GSTIN}, tax.ErrBuyerIsSeller},
		{"a GSTIN under the composition scheme", openedUnder(tax.CodeGSTComposition, Taxes{Venue: gst.Venue}),
			BuyerSet{Name: "Acme", Registration: good}, nil},
		{"the venue's own under the composition scheme", openedUnder(tax.CodeGSTComposition, Taxes{Venue: gst.Venue}),
			BuyerSet{Name: "Acme", Registration: gst.Venue.GSTIN}, tax.ErrBuyerIsSeller},
		{"a registration at a venue that charges no tax", openedUnder(tax.CodeNone, untaxed), BuyerSet{Name: "Acme", Registration: good}, tax.ErrNoBuyerRegistration},
		{"a name at a venue that charges no tax", openedUnder(tax.CodeNone, untaxed), BuyerSet{Name: "Acme", Address: []string{"14 MG Road"}}, nil},

		// An order from before it carried its taxes (ADR-374): the
		// projection does not know its profile, so it holds the number to
		// the shape every profile shares, and the service to the venue's.
		{"before taxes were carried: letters and digits", opened(), BuyerSet{Name: "Acme", Registration: wrongCheck}, nil},
		{"before taxes were carried: a space", opened(), BuyerSet{Name: "Acme", Registration: "GB 123"}, ErrInvalidBuyer},
		{"before taxes were carried: too long", opened(), BuyerSet{Name: "Acme", Registration: good + "5"}, ErrInvalidBuyer},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := Project(stream(tt.open, tt.buyer), untaxed)
			if !errors.Is(err, tt.want) || (tt.want == nil && err != nil) {
				t.Fatalf("buyer.set %+v: %v, want %v", tt.buyer, err, tt.want)
			}
			if tt.want != nil {
				return
			}
			if s.Buyer == nil || s.Buyer.Name != tt.buyer.Name {
				t.Fatalf("buyer = %+v, want %q", s.Buyer, tt.buyer.Name)
			}
			// An address of no lines is kept as none, so the State is the
			// same folded from events and read back from a snapshot.
			if len(tt.buyer.Address) == 0 && s.Buyer.Address != nil {
				t.Errorf("an address of no lines is kept as %#v, want nil", s.Buyer.Address)
			}
			if back := roundTrip(t, s); !reflect.DeepEqual(back, s) {
				t.Errorf("read back from a snapshot:\n got %+v\nwant %+v", back.Buyer, s.Buyer)
			}
		})
	}
}

func TestABuyerIsRefusedWhereTheBillCannotChange(t *testing.T) {
	dosas := dish("Masala dosa", 2, 12000) // 240.00 + 12.00
	tests := []struct {
		name     string
		payloads []Payload
		want     error
	}{
		{"cleared where none is named", []Payload{gstOpened(), dosas, BuyerCleared{}}, ErrNoBuyer},
		{"cleared twice", []Payload{gstOpened(), dosas, acme(), BuyerCleared{}, BuyerCleared{}}, ErrNoBuyer},
		{"set on hold", []Payload{gstOpened(), dosas, OrderHeld{}, acme()}, ErrOrderHeld},
		{"cleared on hold", []Payload{gstOpened(), dosas, acme(), OrderHeld{}, BuyerCleared{}}, ErrOrderHeld},
		{"set after a resume", []Payload{gstOpened(), dosas, OrderHeld{}, OrderResumed{}, acme()}, nil},
		{"set after a close with no invoice", []Payload{gstOpened(), dosas, pay(PaymentCard, 25200), closed, acme()}, ErrOrderClosed},
		{"set after a reopen with no invoice",
			[]Payload{gstOpened(), dosas, pay(PaymentCard, 25200), closed, OrderReopened{Reason: "wrong method", AuthorisedBy: 3}, acme()}, nil},
		{"set once invoiced", []Payload{gstOpened(), dosas, pay(PaymentCard, 25200), invoiceNo("NF/26-27/000001"), acme()}, ErrOrderInvoiced},
		{"changed once invoiced",
			[]Payload{gstOpened(), dosas, acme(), pay(PaymentCard, 25200), invoiceTo("NF/26-27/000001", 25200, buyerOf(acme())), BuyerSet{Name: "Priya Nair"}},
			ErrOrderInvoiced},
		{"cleared once invoiced",
			[]Payload{gstOpened(), dosas, acme(), pay(PaymentCard, 25200), invoiceTo("NF/26-27/000001", 25200, buyerOf(acme())), BuyerCleared{}},
			ErrOrderInvoiced},
		{"set once invoiced and closed",
			[]Payload{gstOpened(), dosas, pay(PaymentCard, 25200), invoiceNo("NF/26-27/000001"), closed, acme()}, ErrOrderClosed},
		{"set after a reopen of an invoiced bill",
			[]Payload{gstOpened(), dosas, pay(PaymentCard, 25200), invoiceNo("NF/26-27/000001"), closed,
				OrderReopened{Reason: "wrong method", AuthorisedBy: 3}, acme()},
			ErrOrderInvoiced},
		{"cleared after a reopen of an invoiced bill",
			[]Payload{gstOpened(), dosas, acme(), pay(PaymentCard, 25200), invoiceTo("NF/26-27/000001", 25200, buyerOf(acme())), closed,
				OrderReopened{Reason: "wrong method", AuthorisedBy: 3}, BuyerCleared{}},
			ErrOrderInvoiced},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Project(stream(tt.payloads...), untaxed)
			if !errors.Is(err, tt.want) || (tt.want == nil && err != nil) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
			var pe *ProjectionError
			if tt.want != nil && (!errors.As(err, &pe) || pe.Seq != int64(len(tt.payloads))) {
				t.Errorf("the refusal names %+v, want the last event, %d", pe, len(tt.payloads))
			}
		})
	}
}

func TestAnInvoiceKeepsTheBuyerItWasIssuedTo(t *testing.T) {
	dosas := dish("Masala dosa", 2, 12000)
	bill := []Payload{gstOpened(), dosas, acme(), pay(PaymentCard, 25200)}

	s := projectTaxed(t, gst, append(bill[:4:4], invoiceTo("NF/26-27/000001", 25200, buyerOf(acme())), closed)...)
	if len(s.Invoices) != 1 || s.Invoices[0].Buyer == nil || !reflect.DeepEqual(*s.Invoices[0].Buyer, Buyer(acme())) {
		t.Fatalf("the invoice's buyer = %+v, want %+v", s.Invoices, acme())
	}
	if s.Buyer == nil || s.Buyer.Name != "Acme Foods Pvt Ltd" {
		t.Errorf("the order's buyer after its invoice = %+v", s.Buyer)
	}

	tests := []struct {
		name    string
		order   []Payload
		invoice InvoiceIssued
		want    error
	}{
		{"the order's buyer", bill, invoiceTo("NF/26-27/000001", 25200, buyerOf(acme())), nil},
		{"nobody, where the order names one", bill, invoiceTo("NF/26-27/000001", 25200, nil), ErrInvalidPayload},
		{"another buyer", bill, invoiceTo("NF/26-27/000001", 25200, &Buyer{Name: "Priya Nair"}), ErrInvalidPayload},
		{"the same name, another number", bill,
			invoiceTo("NF/26-27/000001", 25200, &Buyer{Name: "Acme Foods Pvt Ltd", Registration: gstinOf("27AAACB1234C2Z"), Address: acme().Address}),
			ErrInvalidPayload},
		{"the same buyer, another address", bill,
			invoiceTo("NF/26-27/000001", 25200, &Buyer{Name: "Acme Foods Pvt Ltd", Registration: acme().Registration, Address: []string{"14 MG Road"}}),
			ErrInvalidPayload},
		{"a buyer, where the order names none", []Payload{gstOpened(), dosas, pay(PaymentCard, 25200)},
			invoiceTo("NF/26-27/000001", 25200, buyerOf(acme())), ErrInvalidPayload},
		{"a buyer taken off before the invoice", []Payload{gstOpened(), dosas, acme(), BuyerCleared{}, pay(PaymentCard, 25200)},
			invoiceTo("NF/26-27/000001", 25200, nil), nil},
		// An invoice with no price snapshot says nothing of a buyer, as
		// every invoice before prices were kept: on an order that names
		// one it would drop them, and its credit notes after it.
		{"no price snapshot, where the order names a buyer", bill, invoiceNo("NF/26-27/000001"), ErrInvalidPayload},
		{"no price snapshot, on an order with no buyer", []Payload{gstOpened(), dosas, pay(PaymentCard, 25200)}, invoiceNo("NF/26-27/000001"), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := Project(stream(append(tt.order[:len(tt.order):len(tt.order)], tt.invoice)...), untaxed)
			if !errors.Is(err, tt.want) || (tt.want == nil && err != nil) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
			if tt.want == nil && !sameBuyer(s.Invoices[0].Buyer, s.Buyer) {
				t.Errorf("the invoice names %+v, the order %+v", s.Invoices[0].Buyer, s.Buyer)
			}
		})
	}
}

func TestAPrintedBillNamesTheBuyerTheOrderDoes(t *testing.T) {
	dosas := dish("Masala dosa", 2, 12000)
	billTo := func(b *Buyer) BillPrinted {
		return BillPrinted{Prices: InvoicePrices{Total: inr(25200), Buyer: b}}
	}
	tests := []struct {
		name     string
		payloads []Payload
		want     error
	}{
		{"the order's buyer", []Payload{gstOpened(), dosas, acme(), billTo(buyerOf(acme()))}, nil},
		{"nobody, on an order with none", []Payload{gstOpened(), dosas, billTo(nil)}, nil},
		{"nobody, where the order names one", []Payload{gstOpened(), dosas, acme(), billTo(nil)}, ErrInvalidPayload},
		{"a buyer the order does not name", []Payload{gstOpened(), dosas, billTo(buyerOf(acme()))}, ErrInvalidPayload},
		// The bill shows the buyer to be checked while it can be put right.
		{"printed, then the buyer changed, then printed again",
			[]Payload{gstOpened(), dosas, acme(), billTo(buyerOf(acme())), BuyerSet{Name: "Priya Nair"}, billTo(&Buyer{Name: "Priya Nair"})}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Project(stream(tt.payloads...), untaxed); !errors.Is(err, tt.want) || (tt.want == nil && err != nil) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}

// A credit note names who its invoice named (ADR-633, 5; CGST Rule 53
// (1A)(e)), and nothing after the invoice can make the two differ.
func TestACreditNoteNamesItsInvoicesBuyer(t *testing.T) {
	to := func(b *Buyer) []Payload {
		order := []Payload{gstOpened(), dish("Masala dosa", 3, 12000), dish("Filter coffee", 1, 4000)}
		if b != nil {
			order = append(order, BuyerSet(*b))
		}
		return append(order, pay(PaymentCard, 42000), invoiceTo("NF/26-27/000001", 42000, b), closed)
	}
	creditTo := func(t *testing.T, bill []Payload, b *Buyer) CreditNoteIssued {
		t.Helper()
		s := projectTaxed(t, gst, bill...)
		n := note(plan(t, s, CreditRequest{Lines: []CreditItem{{LineID: 2, Qty: 1}}}), "CN/26-27/000001")
		n.Buyer = b
		return n
	}
	tests := []struct {
		name    string
		invoice *Buyer
		credit  *Buyer
		want    error
	}{
		{"the invoice's buyer", buyerOf(acme()), buyerOf(acme()), nil},
		{"nobody, on an invoice to nobody", nil, nil, nil},
		{"nobody, on an invoice to a registered buyer", buyerOf(acme()), nil, ErrInvalidPayload},
		{"another buyer", buyerOf(acme()), &Buyer{Name: "Priya Nair"}, ErrInvalidPayload},
		{"a buyer, on an invoice to nobody", nil, buyerOf(acme()), ErrInvalidPayload},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bill := to(tt.invoice)
			_, err := Project(stream(append(bill[:len(bill):len(bill)], creditTo(t, bill, tt.credit))...), gst)
			if !errors.Is(err, tt.want) || (tt.want == nil && err != nil) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}

	// The second credit note on the bill names the same buyer as the first:
	// the invoice's, however many notes there are.
	bill := to(buyerOf(acme()))
	first := creditTo(t, bill, buyerOf(acme()))
	withFirst := append(bill[:len(bill):len(bill)], first)
	second := note(plan(t, projectTaxed(t, gst, withFirst...), CreditRequest{Lines: []CreditItem{{LineID: 3, Qty: 1}}}), "CN/26-27/000002")
	second.Buyer = buyerOf(acme())
	s := projectTaxed(t, gst, append(withFirst, second)...)
	if len(s.Credits) != 2 {
		t.Errorf("credits = %d, want 2", len(s.Credits))
	}
}

func TestABuyerResumesAsItProjects(t *testing.T) {
	dosas := dish("Masala dosa", 3, 12000)
	invoiced := []Payload{gstOpened(), dosas, acme(), BuyerCleared{}, acme(), BillPrinted{Prices: InvoicePrices{Total: inr(37800), Buyer: buyerOf(acme())}},
		pay(PaymentCard, 37800), invoiceTo("NF/26-27/000001", 37800, buyerOf(acme())), closed}
	credit := note(plan(t, projectTaxed(t, gst, invoiced...), CreditRequest{Lines: []CreditItem{{LineID: 2, Qty: 1}}}), "CN/26-27/000001")
	credit.Buyer = buyerOf(acme())
	events := stream(append(invoiced, credit, refund(7, 12600))...)

	want, err := Project(events, gst)
	if err != nil {
		t.Fatalf("Project: %v", err)
	}
	for k := 1; k <= len(events); k++ {
		head, err := Project(events[:k], gst)
		if err != nil {
			t.Fatalf("Project(events[:%d]): %v", k, err)
		}
		got, err := Resume(roundTrip(t, head), events[k:], gst)
		if err != nil {
			t.Fatalf("Resume at %d: %v", k, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("resumed at %d:\n got %+v\nwant %+v", k, got, want)
		}
	}

	// Resumed after its invoice, the bill still refuses a new buyer: the
	// refusal is carried in the State, not in the fold's memory.
	head, err := Project(events[:8], gst)
	if err != nil {
		t.Fatal(err)
	}
	late := NewEvent(9, testAt, 11, 2, BuyerSet{Name: "Priya Nair"})
	if _, err := Resume(head, []Event{late}, gst); !errors.Is(err, ErrOrderInvoiced) {
		t.Errorf("a buyer set on a resumed invoiced bill: %v, want ErrOrderInvoiced", err)
	}
}

func TestAStateDoesNotShareItsBuyer(t *testing.T) {
	set := acme()
	invoiced := buyerOf(acme())
	events := stream(gstOpened(), dish("Masala dosa", 2, 12000), set, pay(PaymentCard, 25200), invoiceTo("NF/26-27/000001", 25200, invoiced))
	first, err := Project(events, gst)
	if err != nil {
		t.Fatal(err)
	}
	// Scribbling on the events' buyers, the order's and the invoice's, or
	// on a projected state, reaches neither that state, the next
	// projection, nor a state resumed from it.
	set.Address[0] = "scribbled"
	invoiced.Name = "scribbled"
	invoiced.Address[1] = "scribbled"
	if first.Buyer.Address[0] != "14 MG Road" || first.Invoices[0].Buyer.Name != "Acme Foods Pvt Ltd" || first.Invoices[0].Buyer.Address[1] != "Pune 411001" {
		t.Fatalf("a projected state shares its buyer with its events: %+v, %+v", first.Buyer, first.Invoices[0].Buyer)
	}
	resumed, err := Resume(first, nil, gst)
	if err != nil {
		t.Fatal(err)
	}
	first.Buyer.Address[0] = "scribbled"
	first.Buyer.Name = "scribbled"
	first.Invoices[0].Buyer.Address[1] = "scribbled"
	if resumed.Buyer.Name != "Acme Foods Pvt Ltd" || resumed.Buyer.Address[0] != "14 MG Road" || resumed.Invoices[0].Buyer.Address[1] != "Pune 411001" {
		t.Errorf("a resumed state shares its buyer with the one it came from, or with its events: %+v, %+v", resumed.Buyer, resumed.Invoices[0].Buyer)
	}
	again, err := Project(stream(gstOpened(), dish("Masala dosa", 2, 12000), acme()), gst)
	if err != nil {
		t.Fatal(err)
	}
	if again.Buyer.Address[0] != "14 MG Road" {
		t.Errorf("a projection shares its buyer's address with another's: %+v", again.Buyer)
	}
}

// TestCleanBuyer: a buyer as typed becomes a buyer as kept, which is what
// the projection takes.
func TestCleanBuyer(t *testing.T) {
	good := gstinOf("27AAACB1234C1Z")
	tests := []struct {
		name string
		in   Buyer
		want Buyer
	}{
		{"as kept already", Buyer(acme()), Buyer(acme())},
		{"spaces", Buyer{Name: "  Acme   Foods  Pvt Ltd "}, Buyer{Name: "Acme Foods Pvt Ltd"}},
		{"a number in small letters and groups", Buyer{Name: "Acme", Registration: " 27 aaacb 1234 c 1z" + strings.ToLower(good[14:])},
			Buyer{Name: "Acme", Registration: good}},
		{"an address typed in a box", Buyer{Name: "Acme", Address: []string{" 14  MG Road \r\nPune 411001\n\n", "", "  Maharashtra "}},
			Buyer{Name: "Acme", Address: []string{"14 MG Road", "Pune 411001", "Maharashtra"}}},
		{"an address of blanks", Buyer{Name: "Acme", Address: []string{" ", ""}}, Buyer{Name: "Acme"}},
		{"a name over two lines is one", Buyer{Name: "Acme\nFoods"}, Buyer{Name: "Acme Foods"}},
		{"nothing", Buyer{}, Buyer{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CleanBuyer(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("CleanBuyer(%+v) = %+v, want %+v", tt.in, got, tt.want)
			}
			// What is kept is clean already.
			if again := CleanBuyer(got); !reflect.DeepEqual(again, got) {
				t.Errorf("cleaned twice: %+v, then %+v", got, again)
			}
		})
	}
	// It does not write through to what it was given.
	in := Buyer{Name: "Acme", Address: []string{" 14 MG Road "}}
	_ = CleanBuyer(in)
	if in.Address[0] != " 14 MG Road " {
		t.Errorf("CleanBuyer changed its argument: %+v", in)
	}
}

// TestABuyersRefusalSaysWhichPartIsWrong (Phase 20 Task 36b2): each refusal
// of a buyer's words is ErrInvalidBuyer and also names its part, so a
// screen can put the words under the right box without reading them.
func TestABuyersRefusalSaysWhichPartIsWrong(t *testing.T) {
	good := gstinOf("27AAACB1234C1Z")
	parts := []error{ErrBuyerName, ErrBuyerAddress, tax.ErrBuyerRegistration}
	tests := []struct {
		name string
		b    Buyer
		part error
	}{
		{"no name", Buyer{Registration: good}, ErrBuyerName},
		{"a name too long", Buyer{Name: strings.Repeat("a", MaxBuyerNameChars+1)}, ErrBuyerName},
		{"a name over two lines", Buyer{Name: "Acme\nFoods"}, ErrBuyerName},
		{"a name of punctuation", Buyer{Name: "..."}, ErrBuyerName},
		{"four address lines", Buyer{Name: "Acme", Address: []string{"a", "b", "c", "d"}}, ErrBuyerAddress},
		{"an address line too long", Buyer{Name: "Acme", Address: []string{strings.Repeat("a", MaxAddressLineChars+1)}}, ErrBuyerAddress},
		{"an address line with a tab", Buyer{Name: "Acme", Address: []string{"14\tMG Road"}}, ErrBuyerAddress},
		{"a registration with a hyphen", Buyer{Name: "Acme", Registration: "27-AAACB1234C1"}, tax.ErrBuyerRegistration},
		{"a registration too long", Buyer{Name: "Acme", Registration: good + "5"}, tax.ErrBuyerRegistration},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckBuyer(tt.b, tax.CodeGST, gst.Venue.GSTIN)
			if !errors.Is(err, ErrInvalidBuyer) {
				t.Fatalf("CheckBuyer = %v, want ErrInvalidBuyer", err)
			}
			for _, p := range parts {
				if got, want := errors.Is(err, p), p == tt.part; got != want {
					t.Errorf("errors.Is(%v, %v) = %v, want %v", err, p, got, want)
				}
			}
		})
	}
	// A registration that fails its profile's own check is the tax
	// package's refusal alone: its words are not wrong, its number is.
	slip := good[:5] + "X" + good[6:]
	if err := CheckBuyer(Buyer{Name: "Acme", Registration: slip}, tax.CodeGST, gst.Venue.GSTIN); !errors.Is(err, tax.ErrBuyerRegistration) || errors.Is(err, ErrInvalidBuyer) {
		t.Errorf("a GSTIN one character off: %v, want the tax package's refusal and not ErrInvalidBuyer", err)
	}
}

// TestCheckBuyer is the one check the projection and the service share: the
// words, then the registration by the profile's code.
func TestCheckBuyer(t *testing.T) {
	good := gstinOf("27AAACB1234C1Z")
	tests := []struct {
		name    string
		b       Buyer
		profile string
		sellers string
		want    error
	}{
		{"a registered buyer under GST", Buyer{Name: "Acme", Registration: good}, tax.CodeGST, gst.Venue.GSTIN, nil},
		{"no name", Buyer{Registration: good}, tax.CodeGST, gst.Venue.GSTIN, ErrInvalidBuyer},
		{"the venue's own", Buyer{Name: "Acme", Registration: gst.Venue.GSTIN}, tax.CodeGST, gst.Venue.GSTIN, tax.ErrBuyerIsSeller},
		{"a number under US sales tax", Buyer{Name: "Acme", Registration: good}, tax.CodeSales, "", tax.ErrNoBuyerRegistration},
		{"a VAT number", Buyer{Name: "Acme Ltd", Registration: "GB123456789"}, tax.CodeVAT, "GB999999973", nil},
		{"a name under US sales tax", Buyer{Name: "Acme Inc", Address: []string{"1 Main St"}}, tax.CodeSales, "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := CheckBuyer(tt.b, tt.profile, tt.sellers); !errors.Is(err, tt.want) || (tt.want == nil && err != nil) {
				t.Errorf("CheckBuyer = %v, want %v", err, tt.want)
			}
		})
	}
}
