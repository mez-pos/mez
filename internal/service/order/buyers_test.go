package order

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/domain/order"
)

// The till remembers a buyer (Phase 20 Task 36f1, ADR-633, 11; ADR-642):
// the number, the name and the address an invoice was last issued to, kept
// as the invoice is issued and offered to whoever keys the start of either.

// billedTo rings a dosa to buyer and pays for it, which issues the invoice.
func billedTo(t *testing.T, s *Service, buyer SetBuyer) Result {
	t.Helper()
	ctx := context.Background()
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), id, dosa(1)))
	named := must(t)(s.SetBuyer(ctx, cashier(""), id, buyer))
	return must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: named.State.Totals.BalanceDue}))
}

// later is the same venue's service a while on, so one invoice is after
// another.
func later(t *testing.T, d *db.DB, after time.Duration) *Service {
	t.Helper()
	s, err := New(Options{DB: d, Clock: clockAt(now.Add(after))})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func found(t *testing.T, s *Service, query string) []order.Buyer {
	t.Helper()
	got, err := s.Buyers(context.Background(), 1, query)
	if err != nil {
		t.Fatalf("Buyers(%q): %v", query, err)
	}
	return got
}

func buyerNames(buyers []order.Buyer) []string {
	out := make([]string, len(buyers))
	for i, b := range buyers {
		out[i] = b.Name
	}
	return out
}

func TestAnInvoiceToARegisteredBuyerIsRemembered(t *testing.T) {
	s, _, _ := newService(t)
	want := acme(t)
	if got := found(t, s, "27"); len(got) != 0 {
		t.Fatalf("before any invoice the till remembers %+v", got)
	}
	billedTo(t, s, acmeTyped(t))

	// Found by the start of the number, as kept or as a cashier keys it,
	// and by the start of the name in any case.
	for _, query := range []string{"27", "27AAACB", "27 aaacb", want.Registration, "ac", "Acme Foods", "ACME"} {
		got := found(t, s, query)
		if len(got) != 1 || !reflect.DeepEqual(got[0], want) {
			t.Errorf("Buyers(%q) = %+v, want the invoice's own buyer, %+v", query, got, want)
		}
	}
	// Not by a middle, and not by another number or name.
	for _, query := range []string{"Foods", "AAACB", "29", "Zenith"} {
		if got := found(t, s, query); len(got) != 0 {
			t.Errorf("Buyers(%q) = %+v, want nobody", query, got)
		}
	}
}

// TestOnlyAnInvoiceRemembers: a sheet that was only filled in is not a
// sale, and a buyer with no number is a name on one bill (ADR-633, 11).
func TestOnlyAnInvoiceRemembers(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()

	open1 := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), open1, dosa(1)))
	must(t)(s.SetBuyer(ctx, cashier(""), open1, acmeTyped(t)))
	if got := found(t, s, "27"); len(got) != 0 {
		t.Errorf("a buyer named on a bill not yet invoiced is remembered: %+v", got)
	}
	// Taken off again before the payment: the invoice is to nobody.
	must(t)(s.ClearBuyer(ctx, cashier(""), open1))
	must(t)(s.TenderPayment(ctx, cashier(""), open1, TenderPayment{Method: order.PaymentCard, Amount: inr(12600)}))
	if got := found(t, s, "27"); len(got) != 0 {
		t.Errorf("a buyer taken off before the invoice is remembered: %+v", got)
	}

	billedTo(t, s, SetBuyer{Name: "Priya Raman", Address: []string{"22 Church Street"}})
	if got := found(t, s, "Priya"); len(got) != 0 {
		t.Errorf("a buyer with no number is remembered: %+v", got)
	}
}

// TestABuyerIsAsLastInvoiced: one row to a number. The name and address a
// later invoice gives it take the earlier one's place, and the till offers
// the most lately invoiced first.
func TestABuyerIsAsLastInvoiced(t *testing.T) {
	s, d, _ := newService(t)
	number := gstinOf(t, "27AAACB1234C1Z")
	billedTo(t, s, SetBuyer{Name: "Acme Foods", Registration: number, Address: []string{"Old Road"}})
	billedTo(t, later(t, d, time.Minute), SetBuyer{Name: "Zenith Traders", Registration: gstinOf(t, "29AABCZ1234C1Z")})
	billedTo(t, later(t, d, 2*time.Minute), SetBuyer{Name: "Acme Foods Pvt Ltd", Registration: number, Address: []string{"14 MG Road", "Pune 411001"}})

	got := found(t, s, "27AAACB")
	want := order.Buyer{Name: "Acme Foods Pvt Ltd", Registration: number, Address: []string{"14 MG Road", "Pune 411001"}}
	if len(got) != 1 || !reflect.DeepEqual(got[0], want) {
		t.Fatalf("the number's buyer = %+v, want it as last invoiced, %+v", got, want)
	}
	// A later invoice with no address leaves none: it is as last invoiced, not a mix of the two.
	billedTo(t, later(t, d, 3*time.Minute), SetBuyer{Name: "Acme Foods Pvt Ltd", Registration: number})
	if got := found(t, s, "27AAACB"); len(got) != 1 || got[0].Address != nil {
		t.Errorf("after an invoice with no address: %+v, want no address", got)
	}

	billedTo(t, later(t, d, 4*time.Minute), SetBuyer{Name: "Zen Cafe", Registration: gstinOf(t, "29AABCN1234C1Z")})
	if got, want := buyerNames(found(t, s, "ze")), []string{"Zen Cafe", "Zenith Traders"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Buyers(ze) = %v, want the most lately invoiced first, %v", got, want)
	}
}

// TestWhatIsTypedIsHeldToAFew: fewer than two characters finds nobody, so
// the till never lists everyone it remembers; what is typed is text, never
// a pattern; and no more than a handful are offered.
func TestWhatIsTypedIsHeldToAFew(t *testing.T) {
	s, d, _ := newService(t)
	for i := range MaxBuyersOffered + 2 {
		number := gstinOf(t, fmt.Sprintf("27AAACB12%02dC1Z", i))
		billedTo(t, later(t, d, time.Duration(i)*time.Minute), SetBuyer{Name: fmt.Sprintf("Acme %02d", i), Registration: number})
	}
	billedTo(t, later(t, d, time.Hour), SetBuyer{Name: "100% Juice Co", Registration: gstinOf(t, "29AABCJ1234C1Z")})

	for _, query := range []string{"", " ", "2", "A", " a ", "%", "_"} {
		if got := found(t, s, query); len(got) != 0 {
			t.Errorf("Buyers(%q) = %d buyers, want none for so little typed", query, len(got))
		}
	}
	for _, query := range []string{"%%", "__", "%c", "A_me", "27%"} {
		if got := found(t, s, query); len(got) != 0 {
			t.Errorf("Buyers(%q) = %v: what is typed must be text, not a pattern", query, buyerNames(got))
		}
	}
	if got := found(t, s, "100%"); len(got) != 1 || got[0].Name != "100% Juice Co" {
		t.Errorf("Buyers(100%%) = %v, want the one whose name starts so", buyerNames(got))
	}
	got := found(t, s, "Acme")
	if len(got) != MaxBuyersOffered {
		t.Fatalf("Buyers(Acme) = %d, want the %d most lately invoiced", len(got), MaxBuyersOffered)
	}
	if first, want := got[0].Name, fmt.Sprintf("Acme %02d", MaxBuyersOffered+1); first != want {
		t.Errorf("the first offered is %q, want the latest, %q", first, want)
	}
	if long := strings.Repeat("a", 500); len(found(t, s, long)) != 0 {
		t.Error("a very long thing typed found somebody")
	}
}

// TestABuyerIsTheVenuesOwn: another venue is offered nobody.
func TestABuyerIsTheVenuesOwn(t *testing.T) {
	s, _, _ := newService(t)
	billedTo(t, s, acmeTyped(t))
	got, err := s.Buyers(context.Background(), 2, "27")
	if err != nil || len(got) != 0 {
		t.Errorf("venue 2 is offered venue 1's buyers: %+v, %v", got, err)
	}
}

// TestABuyerIsForgotten: the till stops offering them. The invoice keeps
// who it was to, and the next invoice to that number remembers it again.
func TestABuyerIsForgotten(t *testing.T) {
	s, d, _ := newService(t)
	ctx := context.Background()
	want := acme(t)
	paid := billedTo(t, s, acmeTyped(t))

	if was, err := s.ForgetBuyer(ctx, 2, want.Registration); err != nil || was {
		t.Errorf("venue 2 forgetting venue 1's buyer: %v, %v; want nothing forgotten", was, err)
	}
	// As keyed, small letters and spaces: the number is the number.
	was, err := s.ForgetBuyer(ctx, 1, " "+strings.ToLower(want.Registration[:5])+" "+want.Registration[5:])
	if err != nil || !was {
		t.Fatalf("forgetting: %v, %v", was, err)
	}
	if got := found(t, s, "27"); len(got) != 0 {
		t.Errorf("a forgotten buyer is still offered: %+v", got)
	}
	if again, err := s.ForgetBuyer(ctx, 1, want.Registration); err != nil || again {
		t.Errorf("forgetting twice: %v, %v; want nothing left to forget and no error", again, err)
	}
	// The invoice is as it was issued.
	inv, err := s.Invoice(ctx, 1, paid.OrderID, paid.State.Invoices[0].Seq)
	if err != nil || inv.Prices == nil || inv.Prices.Buyer == nil || !reflect.DeepEqual(*inv.Prices.Buyer, want) {
		t.Errorf("the invoice after its buyer was forgotten: %+v, %v", inv.Prices, err)
	}
	billedTo(t, later(t, d, time.Minute), acmeTyped(t))
	if got := found(t, s, "27"); len(got) != 1 || !reflect.DeepEqual(got[0], want) {
		t.Errorf("invoiced again after being forgotten: %+v, want %+v", got, want)
	}
}

// TestEveryWayABillIsInvoicedRemembersItsBuyer: by the settling payment
// (the tests above), by Close, and asked for outright.
func TestEveryWayABillIsInvoicedRemembersItsBuyer(t *testing.T) {
	want := acme(t)
	settled := func(t *testing.T) (*Service, int64) {
		t.Helper()
		s, _, _ := newService(t)
		ctx := context.Background()
		id := open(t, s).OrderID
		must(t)(s.AddLine(ctx, cashier(""), id, dosa(1)))
		must(t)(s.AddLine(ctx, cashier(""), id, coffee(1)))
		must(t)(s.SetBuyer(ctx, cashier(""), id, acmeTyped(t)))
		must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: inr(12600)}))
		must(t)(s.VoidLine(ctx, cashier(""), id, VoidLine{LineID: 3, ReasonCode: "wrong_item", AuthorisedBy: 7}))
		if got := found(t, s, "27"); len(got) != 0 {
			t.Fatalf("a settled bill with no invoice yet is remembered: %+v", got)
		}
		return s, id
	}
	t.Run("by Close", func(t *testing.T) {
		s, id := settled(t)
		must(t)(s.Close(context.Background(), cashier(""), id))
		if got := found(t, s, "27"); len(got) != 1 || !reflect.DeepEqual(got[0], want) {
			t.Errorf("after Close issued the invoice: %+v", got)
		}
	})
	t.Run("asked for outright", func(t *testing.T) {
		s, id := settled(t)
		must(t)(s.IssueInvoice(context.Background(), cashier(""), id))
		if got := found(t, s, "27"); len(got) != 1 || !reflect.DeepEqual(got[0], want) {
			t.Errorf("after the invoice was asked for: %+v", got)
		}
	})
}

// TestARefusedInvoiceRemembersNobody: the buyer is written in the invoice's
// transaction, before the order can refuse the invoice. A bill that is not
// settled is refused its invoice, and the number it drew and the buyer it
// would have remembered both go back with it.
func TestARefusedInvoiceRemembersNobody(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	id := open(t, s).OrderID
	must(t)(s.AddLine(ctx, cashier(""), id, dosa(1)))
	must(t)(s.SetBuyer(ctx, cashier(""), id, acmeTyped(t)))
	if _, err := s.IssueInvoice(ctx, cashier(""), id); err == nil {
		t.Fatal("a bill with nothing paid was invoiced")
	}
	if got := found(t, s, "27"); len(got) != 0 {
		t.Errorf("an invoice that was refused left %+v remembered", got)
	}
	// Paid, the invoice is issued and the buyer remembered once.
	must(t)(s.TenderPayment(ctx, cashier(""), id, TenderPayment{Method: order.PaymentCard, Amount: inr(12600)}))
	if got := found(t, s, "27"); len(got) != 1 {
		t.Errorf("after the payment that issues the invoice: %+v", got)
	}
}

// TestACreditNoteRemembersNobody: a credit note names who its invoice
// named, and is not a sale to them. One on the bill of a forgotten buyer
// does not bring them back.
func TestACreditNoteRemembersNobody(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	paid := billedTo(t, s, acmeTyped(t))
	if was, err := s.ForgetBuyer(ctx, 1, acme(t).Registration); err != nil || !was {
		t.Fatalf("forgetting: %v, %v", was, err)
	}
	closed := must(t)(s.Close(ctx, cashier(""), paid.OrderID))
	req := order.CreditRequest{Lines: []order.CreditItem{{LineID: 2, Qty: 1}}}
	preview, err := s.PlanCredit(ctx, 1, paid.OrderID, req)
	if err != nil {
		t.Fatal(err)
	}
	credited := must(t)(s.Credit(ctx, cashier(""), paid.OrderID, IssueCredit{
		Credit: req, Reason: "cold", AuthorisedBy: 7,
		Refunds: []RefundPart{{PaymentID: closed.State.Tenders[0].ID, Amount: preview.Total}},
	}))
	if cn := eventOf[order.CreditNoteIssued](t, credited); cn.Buyer == nil {
		t.Fatal("the fixture: the credit note names nobody")
	}
	if got := found(t, s, "27"); len(got) != 0 {
		t.Errorf("a credit note brought back a forgotten buyer: %+v", got)
	}
}

// TestOneLetterOfAnyAlphabetIsTooLittle: the least that is asked about is
// two characters, counted as a person counts them, not as bytes.
func TestOneLetterOfAnyAlphabetIsTooLittle(t *testing.T) {
	s, _, _ := newService(t)
	billedTo(t, s, SetBuyer{Name: "Écurie Café", Registration: gstinOf(t, "27AAACB1234C1Z")})
	for _, query := range []string{"É", " É ", "\u0905"} {
		if got := found(t, s, query); len(got) != 0 {
			t.Errorf("Buyers(%q) = %v, want nobody for one character", query, buyerNames(got))
		}
	}
	if got := found(t, s, "Éc"); len(got) != 1 {
		t.Errorf("Buyers(Éc) = %v, want the one whose name starts so", buyerNames(got))
	}
}
