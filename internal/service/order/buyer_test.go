package order

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// A buyer on a bill, through the service (Phase 20 Task 36b2, ADR-633 to
// ADR-635): typed at a till, kept clean, held to the profile the order is
// taxed under, and carried onto the invoice and the credit note.

// gstinOf is a GSTIN whose check character agrees.
func gstinOf(t *testing.T, first14 string) string {
	t.Helper()
	c, ok := tax.GSTINCheckChar(first14)
	if !ok {
		t.Fatalf("%q is not fourteen of a GSTIN's characters", first14)
	}
	return first14 + string(c)
}

// acme is a registered buyer of another State than the venue's (29), as
// kept: what the till's typing below is cleaned to.
func acme(t *testing.T) order.Buyer {
	t.Helper()
	return order.Buyer{Name: "Acme Foods Pvt Ltd", Registration: gstinOf(t, "27AAACB1234C1Z"), Address: []string{"14 MG Road", "Pune 411001"}}
}

// acmeTyped is acme as a cashier in a queue keys it.
func acmeTyped(t *testing.T) SetBuyer {
	t.Helper()
	small := strings.ToLower(gstinOf(t, "27AAACB1234C1Z"))
	return SetBuyer{
		Name:         "  Acme   Foods Pvt Ltd ",
		Registration: " " + small[:2] + " " + small[2:7] + " " + small[7:11] + " " + small[11:] + " ",
		Address:      []string{" 14  MG Road \r\nPune 411001\n", "", "   "},
	}
}

func eventOf[P order.Payload](t *testing.T, res Result) P {
	t.Helper()
	for _, e := range res.Events {
		if p, ok := e.Payload.(P); ok {
			return p
		}
	}
	var zero P
	t.Fatalf("no %s among %d events", zero.EventType(), len(res.Events))
	return zero
}

func TestABuyerIsNamedOnTheBillItsInvoiceAndItsCreditNote(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	want := acme(t)
	id := open(t, s).OrderID
	before := must(t)(s.AddLine(ctx, cashier(""), id, dosa(2)))

	named := must(t)(s.SetBuyer(ctx, cashier(""), id, acmeTyped(t)))
	if len(named.Events) != 1 || named.Events[0].Type != order.TypeBuyerSet {
		t.Fatalf("events = %+v, want one buyer.set", named.Events)
	}
	if set := order.Buyer(eventOf[order.BuyerSet](t, named)); !reflect.DeepEqual(set, want) {
		t.Fatalf("the event keeps %+v, want what was typed made clean, %+v", set, want)
	}
	if named.State.Buyer == nil || !reflect.DeepEqual(*named.State.Buyer, want) {
		t.Fatalf("the order's buyer = %+v, want %+v", named.State.Buyer, want)
	}
	// A buyer registered in Maharashtra, at a venue in Karnataka: the tax
	// is what it was, CGST and SGST, and the place of supply the venue's.
	if named.State.Totals != before.State.Totals || !reflect.DeepEqual(named.State.TaxDetail, before.State.TaxDetail) {
		t.Errorf("naming a buyer moved the bill: %+v to %+v", before.State.Totals, named.State.Totals)
	}

	// The bill before payment would name them: the snapshot both documents
	// are built from.
	if p := pricesOf(named.State, order.InvoiceSeller{}); p.Buyer == nil || !reflect.DeepEqual(*p.Buyer, want) {
		t.Errorf("the price snapshot's buyer = %+v, want %+v", p.Buyer, want)
	}

	paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: named.State.Totals.BalanceDue}))
	issued := eventOf[order.InvoiceIssued](t, paid)
	if issued.Prices == nil || issued.Prices.Buyer == nil || !reflect.DeepEqual(*issued.Prices.Buyer, want) {
		t.Fatalf("the invoice's buyer = %+v, want %+v", issued.Prices, want)
	}
	if issued.Prices.Seller.StateCode != "29" {
		t.Errorf("place of supply %q, want the venue's 29 whoever the buyer is", issued.Prices.Seller.StateCode)
	}
	if inv := paid.State.Invoices[0]; inv.Buyer == nil || !reflect.DeepEqual(*inv.Buyer, want) {
		t.Errorf("the order's invoice names %+v, want %+v", inv.Buyer, want)
	}
	// Read back for the preview, from the event and nowhere else.
	read, err := s.Invoice(ctx, 1, id, paid.State.Invoices[0].Seq)
	if err != nil || read.Prices == nil || read.Prices.Buyer == nil || read.Prices.Buyer.Registration != want.Registration {
		t.Errorf("the invoice read back: %+v, %v", read.Prices, err)
	}

	// Once invoiced, nobody else goes on it and nobody comes off.
	if _, err := s.SetBuyer(ctx, cashier(""), id, SetBuyer{Name: "Priya Nair"}); !errors.Is(err, order.ErrOrderInvoiced) {
		t.Errorf("a buyer set on an invoiced bill: %v, want ErrOrderInvoiced", err)
	}
	if _, err := s.ClearBuyer(ctx, cashier(""), id); !errors.Is(err, order.ErrOrderInvoiced) {
		t.Errorf("a buyer cleared on an invoiced bill: %v, want ErrOrderInvoiced", err)
	}

	closed := must(t)(s.Close(ctx, cashier(""), id))
	req := order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}}}
	preview, err := s.PlanCredit(ctx, 1, id, req)
	if err != nil {
		t.Fatal(err)
	}
	credited := must(t)(s.Credit(ctx, cashier(""), id, IssueCredit{
		Credit: req, Reason: "one dosa was cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: closed.State.Tenders[0].ID, Amount: preview.Total}},
	}))
	if cn := eventOf[order.CreditNoteIssued](t, credited); cn.Buyer == nil || !reflect.DeepEqual(*cn.Buyer, want) {
		t.Errorf("the credit note's buyer = %+v, want its invoice's, %+v", cn.Buyer, want)
	}
	// And a second, on the same bill.
	again := must(t)(s.Credit(ctx, cashier(""), id, IssueCredit{
		Credit: req, Reason: "the other was cold too", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: closed.State.Tenders[0].ID, Amount: preview.Total}},
	}))
	if cn := eventOf[order.CreditNoteIssued](t, again); cn.Buyer == nil || cn.Buyer.Name != want.Name {
		t.Errorf("the second credit note's buyer = %+v", cn.Buyer)
	}
}

// With a receipt printer: the bill handed over before payment names the
// buyer, to be checked while it can still be put right, and the paper that
// follows (the receipt, the credit note) is planned in the same commands
// as ever, a buyer on the order or not.
func TestTheBillBeforePaymentNamesTheBuyer(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	want := acme(t)
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), id, dosa(2)))
	must(t)(s.SetBuyer(ctx, cashier(""), id, acmeTyped(t)))

	// paper is the newest print job's, as the printer would be sent it;
	// names is whether it says who it is to, the number on its own line.
	paper := func() []byte {
		t.Helper()
		var newest int64
		for _, j := range jobs(t, d) {
			newest = max(newest, j.ID)
		}
		return payload(t, d, newest)
	}
	names := func(what string, b order.Buyer) {
		t.Helper()
		p := paper()
		for _, line := range append([]string{"Billed to " + b.Name, "GSTIN " + b.Registration}, b.Address...) {
			if !bytes.Contains(p, []byte(line+"\n")) {
				t.Errorf("%s: no %q on its paper", what, line)
			}
		}
	}

	// The kitchen's ticket is for whoever cooks: it never says who pays.
	before := len(jobs(t, d))
	must(t)(s.Send(ctx, cashier(""), id))
	if ticket := paper(); len(jobs(t, d)) == before || bytes.Contains(ticket, []byte("Acme")) || bytes.Contains(ticket, []byte(want.Registration)) ||
		bytes.Contains(ticket, []byte("Billed to")) {
		t.Errorf("the kitchen ticket of an order with a buyer: %d jobs after %d, or the buyer on it", len(jobs(t, d)), before)
	}

	billed := must(t)(s.PrintBill(ctx, cashier(""), id))
	if b := eventOf[order.BillPrinted](t, billed).Prices.Buyer; b == nil || !reflect.DeepEqual(*b, want) {
		t.Fatalf("the printed bill's buyer = %+v, want %+v", b, want)
	}
	names("the bill before payment", want)
	// Changed after the bill was printed, the next bill says the new one.
	must(t)(s.SetBuyer(ctx, cashier(""), id, SetBuyer{Name: "Priya Nair"}))
	again := must(t)(s.PrintBill(ctx, cashier(""), id))
	if b := eventOf[order.BillPrinted](t, again).Prices.Buyer; b == nil || b.Name != "Priya Nair" || b.Registration != "" {
		t.Errorf("the second bill's buyer = %+v, want Priya Nair", b)
	}
	if p := paper(); !bytes.Contains(p, []byte("Billed to Priya Nair\n")) || bytes.Contains(p, []byte("Acme")) || bytes.Contains(p, []byte(want.Registration)) {
		t.Error("the second bill's paper does not name Priya Nair alone")
	}
	// Taken off, the bill names nobody.
	must(t)(s.ClearBuyer(ctx, cashier(""), id))
	bare := must(t)(s.PrintBill(ctx, cashier(""), id))
	if b := eventOf[order.BillPrinted](t, bare).Prices.Buyer; b != nil {
		t.Errorf("a bill to nobody names %+v", b)
	}
	if bytes.Contains(paper(), []byte("Billed to")) {
		t.Error("the paper of a bill to nobody says Billed to")
	}

	res := must(t)(s.SetBuyer(ctx, cashier(""), id, acmeTyped(t)))
	paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCash, Amount: res.State.Totals.BalanceDue}))
	if b := eventOf[order.InvoiceIssued](t, paid).Prices.Buyer; b == nil || b.Registration != want.Registration {
		t.Fatalf("the invoice's buyer = %+v", b)
	}
	names("the receipt", want)
	closed := must(t)(s.Close(ctx, cashier(""), id))
	req := order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}}}
	preview, err := s.PlanCredit(ctx, 1, id, req)
	if err != nil {
		t.Fatal(err)
	}
	must(t)(s.Credit(ctx, cashier(""), id, IssueCredit{
		Credit: req, Reason: "cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: closed.State.Tenders[0].ID, Amount: preview.Total}},
	}))
	names("the credit note", want)
	if !bytes.Contains(paper(), []byte("CREDIT NOTE")) {
		t.Error("the newest paper is not the credit note")
	}
	// A copy of the invoice, asked for later, is from the invoice's own
	// snapshot: the buyer with it.
	must(t)(s.Reprint(ctx, cashier(""), id, ReprintInvoice{InvoiceSeq: closed.State.Invoices[0].Seq, Reason: "guest asked", AuthorisedBy: 7}))
	names("the duplicate", want)
	if !bytes.Contains(paper(), []byte("DUPLICATE")) {
		t.Error("the newest paper is not the duplicate")
	}
}

func TestABuyerIsReplacedAndTakenOff(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), id, coffee(1)))

	// Taken off where nobody is named: refused, and nothing written.
	if _, err := s.ClearBuyer(ctx, cashier(""), id); !errors.Is(err, order.ErrNoBuyer) {
		t.Fatalf("cleared with nobody named: %v, want ErrNoBuyer", err)
	}

	must(t)(s.SetBuyer(ctx, cashier(""), id, acmeTyped(t)))
	replaced := must(t)(s.SetBuyer(ctx, cashier(""), id, SetBuyer{Name: "Priya Nair"}))
	if b := replaced.State.Buyer; b == nil || b.Name != "Priya Nair" || b.Registration != "" || b.Address != nil {
		t.Fatalf("after a second buyer: %+v, want Priya Nair alone", b)
	}
	cleared := must(t)(s.ClearBuyer(ctx, cashier(""), id))
	if cleared.State.Buyer != nil || len(cleared.Events) != 1 || cleared.Events[0].Type != order.TypeBuyerCleared {
		t.Fatalf("after a clear: buyer %+v, events %+v", cleared.State.Buyer, cleared.Events)
	}

	// Paid with nobody named, the invoice names nobody, and so does its
	// credit note.
	paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: cleared.State.Totals.BalanceDue}))
	if issued := eventOf[order.InvoiceIssued](t, paid); issued.Prices == nil || issued.Prices.Buyer != nil {
		t.Errorf("the invoice of a bill to nobody names %+v", issued.Prices)
	}
	closed := must(t)(s.Close(ctx, cashier(""), id))
	req := order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}}}
	credited := must(t)(s.Credit(ctx, cashier(""), id, IssueCredit{
		Credit: req, Reason: "cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: closed.State.Tenders[0].ID, Amount: closed.State.Totals.Total}},
	}))
	if cn := eventOf[order.CreditNoteIssued](t, credited); cn.Buyer != nil {
		t.Errorf("the credit note of a bill to nobody names %+v", cn.Buyer)
	}
}

func TestABuyerTheServiceRefuses(t *testing.T) {
	good := gstinOf(t, "27AAACB1234C1Z")
	tests := []struct {
		name    string
		profile string // the venue's, before the order opens
		cmd     SetBuyer
		want    []error
	}{
		{"a wrong check digit", tax.CodeGST, SetBuyer{Name: "Acme", Registration: good[:5] + "X" + good[6:]}, []error{tax.ErrBuyerRegistration}},
		{"a number of no State", tax.CodeGST, SetBuyer{Name: "Acme", Registration: gstinOf(t, "39AAACB1234C1Z")}, []error{tax.ErrBuyerRegistration}},
		{"a number with a hyphen", tax.CodeGST, SetBuyer{Name: "Acme", Registration: "27-AAACB-1234"}, []error{tax.ErrBuyerRegistration, order.ErrInvalidBuyer}},
		{"the venue's own, in small letters and groups", tax.CodeGST, SetBuyer{Name: "Filter Coffee House", Registration: "29 abcde 1234 f 1zw"}, []error{tax.ErrBuyerIsSeller}},
		{"the venue's own under the composition scheme", tax.CodeGSTComposition, SetBuyer{Name: "Filter Coffee House", Registration: "29ABCDE1234F1ZW"}, []error{tax.ErrBuyerIsSeller}},
		{"no name", tax.CodeGST, SetBuyer{Registration: good}, []error{order.ErrBuyerName, order.ErrInvalidBuyer}},
		{"a name of spaces", tax.CodeGST, SetBuyer{Name: "   "}, []error{order.ErrBuyerName}},
		{"four address lines", tax.CodeGST, SetBuyer{Name: "Acme", Address: []string{"a\nb", "c", "d"}}, []error{order.ErrBuyerAddress, order.ErrInvalidBuyer}},
		{"a number at a venue that charges no tax", tax.CodeNone, SetBuyer{Name: "Acme", Registration: good}, []error{tax.ErrNoBuyerRegistration}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, d, _ := newService(t)
			ctx := context.Background()
			if _, err := d.Writer().ExecContext(ctx, `UPDATE venues SET tax_profile = ? WHERE id = 1`, tt.profile); err != nil {
				t.Fatal(err)
			}
			opened := open(t, s)
			_, err := s.SetBuyer(ctx, cashier(""), opened.OrderID, tt.cmd)
			// Each refusal is the ones named and none of the others.
			for _, refusal := range []error{
				tax.ErrBuyerRegistration, tax.ErrBuyerIsSeller, tax.ErrNoBuyerRegistration,
				order.ErrInvalidBuyer, order.ErrBuyerName, order.ErrBuyerAddress,
			} {
				named := slices.Contains(tt.want, refusal)
				// A wrong name or address is ErrInvalidBuyer too, named or not.
				if refusal == order.ErrInvalidBuyer && (slices.Contains(tt.want, order.ErrBuyerName) || slices.Contains(tt.want, order.ErrBuyerAddress)) {
					named = true
				}
				if got := errors.Is(err, refusal); got != named {
					t.Errorf("SetBuyer(%+v) = %v: errors.Is %v is %v, want %v", tt.cmd, err, refusal, got, named)
				}
			}
			after := must(t)(s.Order(ctx, 1, opened.OrderID))
			if after.State.Buyer != nil || after.State.LastSeq != opened.State.LastSeq {
				t.Errorf("a refused buyer was written: %+v at seq %d", after.State.Buyer, after.State.LastSeq)
			}
		})
	}
}

func TestABuyerWithNoNumberIsNamedUnderAnyProfile(t *testing.T) {
	for _, profile := range []string{tax.CodeGST, tax.CodeGSTComposition, tax.CodeNone} {
		t.Run(profile, func(t *testing.T) {
			s, d, _ := newService(t)
			ctx := context.Background()
			if _, err := d.Writer().ExecContext(ctx, `UPDATE venues SET tax_profile = ? WHERE id = 1`, profile); err != nil {
				t.Fatal(err)
			}
			id := open(t, s).OrderID
			res := must(t)(s.SetBuyer(ctx, cashier(""), id, SetBuyer{Name: "Priya Nair", Address: []string{"3 Church Street"}}))
			if b := res.State.Buyer; b == nil || b.Name != "Priya Nair" || len(b.Address) != 1 {
				t.Errorf("buyer = %+v", b)
			}
		})
	}
	// And a registered buyer on a composition venue's bill of supply.
	s, d, _ := newService(t)
	ctx := context.Background()
	if _, err := d.Writer().ExecContext(ctx, `UPDATE venues SET tax_profile = ? WHERE id = 1`, tax.CodeGSTComposition); err != nil {
		t.Fatal(err)
	}
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), id, coffee(1)))
	res := must(t)(s.SetBuyer(ctx, cashier(""), id, acmeTyped(t)))
	paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: res.State.Totals.BalanceDue}))
	if issued := eventOf[order.InvoiceIssued](t, paid); issued.Prices.Buyer == nil || issued.Prices.Seller.TaxProfile != tax.CodeGSTComposition {
		t.Errorf("a bill of supply to a registered buyer: %+v", issued.Prices)
	}
}

// An order keeps the profile it opened under (ADR-374): a buyer's number is
// held to that, not to what the venue has become since.
func TestABuyersNumberIsHeldToTheProfileTheOrderOpenedUnder(t *testing.T) {
	s, d, _ := newService(t)
	ctx := context.Background()
	id := open(t, s).OrderID // under GST
	if _, err := d.Writer().ExecContext(ctx, `UPDATE venues SET tax_profile = ? WHERE id = 1`, tax.CodeNone); err != nil {
		t.Fatal(err)
	}
	if res, err := s.SetBuyer(ctx, cashier(""), id, acmeTyped(t)); err != nil || res.State.Buyer == nil {
		t.Errorf("a GSTIN on an order opened under GST, the venue untaxed since: %v", err)
	}
	// And the other way: opened untaxed, the venue on GST since.
	untaxed := open(t, s).OrderID
	if _, err := d.Writer().ExecContext(ctx, `UPDATE venues SET tax_profile = ? WHERE id = 1`, tax.CodeGST); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetBuyer(ctx, cashier(""), untaxed, acmeTyped(t)); !errors.Is(err, tax.ErrNoBuyerRegistration) {
		t.Errorf("a GSTIN on an order opened untaxed: %v, want ErrNoBuyerRegistration", err)
	}
}

// The venue's own number is the one the order opened under, which its
// invoice will name as the seller: the service refuses that one as a
// buyer's, in its own words and before the fold has to, whatever the venue
// has changed its number to since.
func TestTheVenuesOwnNumberIsTheOneTheOrderOpenedUnder(t *testing.T) {
	s, d, _ := newService(t)
	ctx := context.Background()
	id := open(t, s).OrderID // the seller is 29ABCDE1234F1ZW
	moved := gstinOf(t, "29AAACF9999K1Z")
	if _, err := d.Writer().ExecContext(ctx, `UPDATE venues SET tax_registration_id = ? WHERE id = 1`, moved); err != nil {
		t.Fatal(err)
	}
	_, err := s.SetBuyer(ctx, cashier(""), id, SetBuyer{Name: "Filter Coffee House", Registration: "29ABCDE1234F1ZW"})
	var folded *order.ProjectionError
	if !errors.Is(err, tax.ErrBuyerIsSeller) || errors.As(err, &folded) {
		t.Errorf("the number this bill's seller has: %v, want ErrBuyerIsSeller from the service, not the fold", err)
	}
	// The venue's number of today is not this bill's seller.
	if _, err := s.SetBuyer(ctx, cashier(""), id, SetBuyer{Name: "Filter Coffee House", Registration: moved}); err != nil {
		t.Errorf("the venue's new number on a bill that opened under the old: %v", err)
	}
	// A bill opened since is held to the new one.
	since := open(t, s).OrderID
	if _, err := s.SetBuyer(ctx, cashier(""), since, SetBuyer{Name: "Filter Coffee House", Registration: moved}); !errors.Is(err, tax.ErrBuyerIsSeller) {
		t.Errorf("the venue's number on a bill opened under it: %v, want ErrBuyerIsSeller", err)
	}
}

// Every way a bill is invoiced carries the buyer: by the payment that
// settles it, by Close on a bill settled without one (a part paid, the rest
// voided), and by an invoice asked for outright. None is refused by the
// fold for want of it.
func TestEveryWayABillIsInvoicedNamesItsBuyer(t *testing.T) {
	want := acme(t)
	settledByAVoid := func(t *testing.T) (*Service, int64) {
		t.Helper()
		s, _, _ := newService(t)
		ctx := context.Background()
		id := open(t, s).OrderID
		must(t)(s.AddLine(ctx, cashier(""), id, dosa(1)))   // line 2: 126.00
		must(t)(s.AddLine(ctx, cashier(""), id, coffee(1))) // line 3
		must(t)(s.SetBuyer(ctx, cashier(""), id, acmeTyped(t)))
		must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: inr(12600)}))
		res := must(t)(s.VoidLine(ctx, cashier(""), id, VoidLine{LineID: 3, ReasonCode: "wrong_item", AuthorisedBy: 7}))
		if res.State.Invoiced || !res.State.Totals.BalanceDue.IsZero() {
			t.Fatalf("the fixture: invoiced %v, due %v; want a settled bill with no invoice", res.State.Invoiced, res.State.Totals.BalanceDue)
		}
		return s, id
	}
	t.Run("by Close", func(t *testing.T) {
		s, id := settledByAVoid(t)
		closed := must(t)(s.Close(context.Background(), cashier(""), id))
		if b := eventOf[order.InvoiceIssued](t, closed).Prices.Buyer; b == nil || !reflect.DeepEqual(*b, want) {
			t.Errorf("the invoice Close issued names %+v, want %+v", b, want)
		}
	})
	t.Run("asked for outright", func(t *testing.T) {
		s, id := settledByAVoid(t)
		issued := must(t)(s.IssueInvoice(context.Background(), cashier(""), id))
		if b := eventOf[order.InvoiceIssued](t, issued).Prices.Buyer; b == nil || !reflect.DeepEqual(*b, want) {
			t.Errorf("the invoice asked for names %+v, want %+v", b, want)
		}
	})
}

// A bill to a buyer whose payment is put right after the close: reopened,
// the payment voided and taken again. The invoice stands and so does who
// it is to; nothing in the correction is refused for the buyer's sake.
func TestABillToABuyerIsReopenedAndPaidAgain(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), id, dosa(2)))
	res := must(t)(s.SetBuyer(ctx, cashier(""), id, acmeTyped(t)))
	due := res.State.Totals.BalanceDue
	paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: due}))
	must(t)(s.Close(ctx, cashier(""), id))
	must(t)(s.Reopen(ctx, cashier(""), id, Reopen{Reason: "paid on the wrong card", AuthorisedBy: 7}))
	must(t)(s.VoidPayment(ctx, cashier(""), id, VoidPayment{PaymentID: paid.State.Tenders[0].ID, Reason: "wrong card", AuthorisedBy: 7}))
	must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentUPI, Amount: due}))
	closed := must(t)(s.Close(ctx, cashier(""), id))
	if len(closed.State.Invoices) != 1 || closed.State.Invoices[0].Buyer == nil || closed.State.Buyer == nil ||
		closed.State.Buyer.Registration != acme(t).Registration || closed.State.Status != order.StatusClosed {
		t.Errorf("after the correction: invoices %+v, buyer %+v, %s", closed.State.Invoices, closed.State.Buyer, closed.State.Status)
	}
}

// An order from before it carried its taxes (ADR-374): the fold cannot tell
// its profile, so it is the service that holds the number to the venue as
// it is (ADR-634, 5).
func TestABuyerOnAnOrderFromBeforeItsTaxes(t *testing.T) {
	s, d, _ := newService(t)
	ctx := context.Background()
	v, err := loadVenue(ctx, d.Queries(), 1)
	if err != nil {
		t.Fatal(err)
	}
	opened := order.NewEvent(1, now, 7, 3, order.OrderOpened{Channel: order.ChannelCounter, Currency: "INR", TableID: 4, Covers: 2, OpenedBy: 7})
	id, state, err := d.OpenOrder(ctx, db.NewOrder{PublicID: "ord_BEFORE74", VenueID: 1, Opened: opened}, v.Taxes)
	if err != nil {
		t.Fatal(err)
	}
	if state.Taxes != nil {
		t.Fatalf("the fixture carries taxes: %+v", state.Taxes)
	}
	good := gstinOf(t, "27AAACB1234C1Z")
	if _, err := s.SetBuyer(ctx, cashier(""), id, SetBuyer{Name: "Acme", Registration: good[:5] + "X" + good[6:]}); !errors.Is(err, tax.ErrBuyerRegistration) {
		t.Errorf("a wrong check digit: %v, want ErrBuyerRegistration from the service", err)
	}
	if _, err := s.SetBuyer(ctx, cashier(""), id, SetBuyer{Name: "Filter Coffee House", Registration: "29ABCDE1234F1ZW"}); !errors.Is(err, tax.ErrBuyerIsSeller) {
		t.Errorf("the venue's own: %v, want ErrBuyerIsSeller", err)
	}
	must(t)(s.AddLine(ctx, cashier(""), id, dosa(2)))
	res := must(t)(s.SetBuyer(ctx, cashier(""), id, acmeTyped(t)))
	if res.State.Buyer == nil || res.State.Buyer.Registration != good {
		t.Fatalf("buyer = %+v", res.State.Buyer)
	}
	// And it is paid, invoiced and credited as any bill to a buyer is.
	paid := must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: res.State.Totals.BalanceDue}))
	if b := eventOf[order.InvoiceIssued](t, paid).Prices.Buyer; b == nil || b.Registration != good {
		t.Fatalf("its invoice names %+v", b)
	}
	closed := must(t)(s.Close(ctx, cashier(""), id))
	credited := must(t)(s.Credit(ctx, cashier(""), id, IssueCredit{
		Credit: order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 2}}}, Reason: "cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: closed.State.Tenders[0].ID, Amount: closed.State.Totals.Total}},
	}))
	if b := eventOf[order.CreditNoteIssued](t, credited).Buyer; b == nil || b.Registration != good {
		t.Errorf("its credit note names %+v", b)
	}
}

func TestABuyerIsSetOnceUnderOneKey(t *testing.T) {
	s, _, rec := newService(t)
	ctx := context.Background()
	id := open(t, s).OrderID
	published := rec.count()

	first := must(t)(s.SetBuyer(ctx, cashier("buyer-1"), id, acmeTyped(t)))
	again := must(t)(s.SetBuyer(ctx, cashier("buyer-1"), id, acmeTyped(t)))
	if first.Replayed || !again.Replayed || again.State.LastSeq != first.State.LastSeq {
		t.Fatalf("a retry under one key: replayed %v then %v, seq %d then %d", first.Replayed, again.Replayed, first.State.LastSeq, again.State.LastSeq)
	}
	if got := rec.count() - published; got != 1 {
		t.Errorf("published %d changes for one buyer, want 1", got)
	}
	// The key again with the same buyer typed another way is not the same
	// request: refused, never written a second time.
	spaced := acmeTyped(t)
	spaced.Name = "Acme Foods Pvt Ltd"
	if _, err := s.SetBuyer(ctx, cashier("buyer-1"), id, spaced); !errors.Is(err, ErrIdempotencyKeyReused) {
		t.Errorf("one key, the same buyer typed another way: %v, want ErrIdempotencyKeyReused", err)
	}
	if after := must(t)(s.Order(ctx, 1, id)); after.State.LastSeq != first.State.LastSeq {
		t.Errorf("the order moved from seq %d to %d", first.State.LastSeq, after.State.LastSeq)
	}
	// The key again for another buyer is a mistake, not a retry.
	if _, err := s.SetBuyer(ctx, cashier("buyer-1"), id, SetBuyer{Name: "Priya Nair"}); !errors.Is(err, ErrIdempotencyKeyReused) {
		t.Errorf("one key, two buyers: %v, want ErrIdempotencyKeyReused", err)
	}
	// And for taking the buyer off: another command.
	if _, err := s.ClearBuyer(ctx, cashier("buyer-1"), id); !errors.Is(err, ErrIdempotencyKeyReused) {
		t.Errorf("one key, a set and a clear: %v, want ErrIdempotencyKeyReused", err)
	}
	cleared := must(t)(s.ClearBuyer(ctx, cashier("buyer-2"), id))
	replay := must(t)(s.ClearBuyer(ctx, cashier("buyer-2"), id))
	if cleared.Replayed || !replay.Replayed || replay.State.Buyer != nil {
		t.Errorf("a clear retried: replayed %v then %v, buyer %+v", cleared.Replayed, replay.Replayed, replay.State.Buyer)
	}
}

func TestABuyerIsRefusedOnHoldAndAfterAClose(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), id, coffee(1)))
	must(t)(s.Hold(ctx, cashier(""), id))
	if _, err := s.SetBuyer(ctx, cashier(""), id, SetBuyer{Name: "Priya Nair"}); !errors.Is(err, order.ErrOrderHeld) {
		t.Errorf("a buyer on a held order: %v, want ErrOrderHeld", err)
	}
	res := must(t)(s.Resume(ctx, cashier(""), id))
	must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: res.State.Totals.BalanceDue}))
	must(t)(s.Close(ctx, cashier(""), id))
	if _, err := s.SetBuyer(ctx, cashier(""), id, SetBuyer{Name: "Priya Nair"}); !errors.Is(err, order.ErrOrderClosed) {
		t.Errorf("a buyer on a closed bill: %v, want ErrOrderClosed", err)
	}
	// Reopened, its invoice still says who it was to: nobody.
	must(t)(s.Reopen(ctx, cashier(""), id, Reopen{Reason: "card reversed", AuthorisedBy: 7}))
	if _, err := s.SetBuyer(ctx, cashier(""), id, SetBuyer{Name: "Priya Nair"}); !errors.Is(err, order.ErrOrderInvoiced) {
		t.Errorf("a buyer on a reopened invoiced bill: %v, want ErrOrderInvoiced", err)
	}
}
