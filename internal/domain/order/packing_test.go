package order

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// Packing (ADR-625, ADR-626, ADR-627): a dish may carry what its packing
// costs, for one, and a line keeps it as the menu had it. Food that leaves
// (takeaway, delivery) is priced with it, as a takeaway price; food eaten in
// never is.

// packed is l with packing for one.
func packed(l LineAdded, minor int64) LineAdded {
	l.Packing = inr(minor)
	return l
}

// coldCoffee is two cold coffees at 120.00, 10.00 each to pack.
func coldCoffee() LineAdded { return packed(dish("Cold coffee", 2, 12000), 1000) }

func TestPackingIsInThePriceOfFoodThatLeaves(t *testing.T) {
	tests := []struct {
		name        string
		opened      OrderOpened
		wantGross   int64
		wantPacking int64
	}{
		{"takeaway", openedAs(ServiceTakeaway, 0), 26000, 2000},
		{"delivery", openedAs(ServiceDelivery, 0), 26000, 2000},
		{"dine-in at a table", openedAs(ServiceDineIn, 4), 24000, 0},
		{"dine-in, the table still to pick", openedAs(ServiceDineIn, 0), 24000, 0},
		{"opened before service was written, no table: takeaway", opened(), 26000, 2000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := mustProject(t, tt.opened, coldCoffee())
			l := s.Lines[0]
			if l.Gross.Minor != tt.wantGross || s.Totals.Gross.Minor != tt.wantGross || s.Totals.Total.Minor != tt.wantGross {
				t.Errorf("line gross %d, gross %d, total %d, want %d", l.Gross.Minor, s.Totals.Gross.Minor, s.Totals.Total.Minor, tt.wantGross)
			}
			if l.PackingCharged.Minor != tt.wantPacking || s.Totals.Packing.Minor != tt.wantPacking {
				t.Errorf("line packing %d, bill packing %d, want %d", l.PackingCharged.Minor, s.Totals.Packing.Minor, tt.wantPacking)
			}
			if l.Packing != inr(1000) {
				t.Errorf("the line keeps the menu's packing for one whatever the service: %+v", l.Packing)
			}
			if l.UnitPrice != inr(12000) {
				t.Errorf("the unit price is the menu's, the packing apart: %+v", l.UnitPrice)
			}
			if s.Totals.Packing.Currency != "INR" || l.PackingCharged.Currency != "INR" {
				t.Errorf("packing figures carry the order's currency: %+v, %+v", s.Totals.Packing, l.PackingCharged)
			}
		})
	}
}

func TestALineWithNoPackingIsPricedAsEver(t *testing.T) {
	for _, service := range []ServiceType{ServiceTakeaway, ServiceDelivery, ServiceDineIn} {
		s := mustProject(t, openedAs(service, 0), dish("Cold coffee", 2, 12000))
		if s.Totals.Total.Minor != 24000 || s.Totals.Packing != inr(0) || s.Lines[0].PackingCharged != inr(0) || s.Lines[0].Packing != inr(0) {
			t.Errorf("%s: total %d, packing %+v, line %+v", service, s.Totals.Total.Minor, s.Totals.Packing, s.Lines[0].Packing)
		}
	}
}

// A takeaway that sits down becomes dine-in (ADR-146), and eats in at the
// menu's price.
func TestSeatingATakeawayTakesItsPackingOff(t *testing.T) {
	s := mustProject(t, openedAs(ServiceTakeaway, 0), coldCoffee(), OrderTableChanged{From: 0, To: 4})
	if s.Service != ServiceDineIn {
		t.Fatalf("service = %s", s.Service)
	}
	if s.Totals.Total.Minor != 24000 || s.Totals.Packing.Minor != 0 || s.Lines[0].PackingCharged.Minor != 0 {
		t.Errorf("total %d, packing %d, line %d: want 24000 and none", s.Totals.Total.Minor, s.Totals.Packing.Minor, s.Lines[0].PackingCharged.Minor)
	}
	if s.Lines[0].Packing != inr(1000) {
		t.Errorf("the line still knows its packing: %+v", s.Lines[0].Packing)
	}
}

// An invoice says what was sold: seating its takeaway would make the bill
// smaller than its invoice, so it is refused as any change to the bill is.
// One with no packing is seated as before, so stored streams project.
func TestSeatingAnInvoicedTakeawayIsRefusedOnlyWhereItChangesTheBill(t *testing.T) {
	seat := OrderTableChanged{From: 0, To: 4}
	withPacking := []Payload{openedAs(ServiceTakeaway, 0), coldCoffee(), pay(PaymentCard, 26000), invoiceNo("NF/26-27/000001"), seat}
	if _, err := Project(stream(withPacking...), untaxed); !errors.Is(err, ErrOrderInvoiced) {
		t.Errorf("seating an invoiced takeaway with packing: err = %v, want ErrOrderInvoiced", err)
	}

	without := []Payload{openedAs(ServiceTakeaway, 0), dish("Cold coffee", 2, 12000), pay(PaymentCard, 24000), invoiceNo("NF/26-27/000001"), seat}
	s, err := Project(stream(without...), untaxed)
	if err != nil {
		t.Fatalf("seating an invoiced takeaway with no packing, as before: %v", err)
	}
	if s.Service != ServiceDineIn || s.Totals.BalanceDue.Minor != 0 {
		t.Errorf("service %s, balance %d", s.Service, s.Totals.BalanceDue.Minor)
	}

	voided := []Payload{openedAs(ServiceTakeaway, 0), coldCoffee(), dish("Tea", 1, 4000), void(2), pay(PaymentCard, 4000), invoiceNo("NF/26-27/000001"), seat}
	if _, err := Project(stream(voided...), untaxed); err != nil {
		t.Errorf("the only packed line was voided, so seating changes nothing: %v", err)
	}

	reopened := append(withPacking[:4:4], closed, OrderReopened{Reason: "sat down after all", AuthorisedBy: 3}, seat)
	if _, err := Project(stream(reopened...), untaxed); !errors.Is(err, ErrOrderInvoiced) {
		t.Errorf("a reopen corrects payments, never what was sold: err = %v, want ErrOrderInvoiced", err)
	}
}

func TestPackingFollowsTheLine(t *testing.T) {
	takeaway := openedAs(ServiceTakeaway, 0)
	tests := []struct {
		name        string
		events      []Payload
		wantTotal   int64
		wantPacking int64
	}{
		{"a third is rung", []Payload{takeaway, coldCoffee(), LineQtyChanged{LineID: 2, From: 2, To: 3}}, 39000, 3000},
		{"voided", []Payload{takeaway, coldCoffee(), dish("Tea", 1, 4000), void(2)}, 4000, 0},
		{"comped", []Payload{takeaway, coldCoffee(), dish("Tea", 1, 4000), LineComped{LineID: 2, ReasonCode: "regular", AuthorisedBy: 3}}, 4000, 0},
		{"two dishes, one packed", []Payload{takeaway, coldCoffee(), dish("Tea", 1, 4000)}, 30000, 2000},
		{"a choice priced on top", []Payload{takeaway, withChoice(coldCoffee(), "Oat milk", 3000)}, 32000, 2000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := mustProject(t, tt.events...)
			if s.Totals.Total.Minor != tt.wantTotal || s.Totals.Packing.Minor != tt.wantPacking {
				t.Errorf("total %d, packing %d, want %d and %d", s.Totals.Total.Minor, s.Totals.Packing.Minor, tt.wantTotal, tt.wantPacking)
			}
		})
	}
}

func withChoice(l LineAdded, name string, minor int64) LineAdded {
	l.Modifiers = append(l.Modifiers, Modifier{ModifierID: 9, Name: name, Price: inr(minor)})
	return l
}

// A voided or comped line reports what it was worth, as it was priced.
func TestAVoidedPackedLineIsWorthItsTakeawayPrice(t *testing.T) {
	s := mustProject(t, openedAs(ServiceTakeaway, 0), coldCoffee(), dish("Tea", 1, 4000), void(2))
	if s.Totals.Voided.Minor != 26000 {
		t.Errorf("voided = %d, want 26000", s.Totals.Voided.Minor)
	}
}

// The takeaway price is a price: a discount takes its share of all of it.
func TestADiscountTakesOffTheTakeawayPrice(t *testing.T) {
	s := mustProject(t, openedAs(ServiceTakeaway, 0), coldCoffee(), pct(ScopeLine, 2, 1000))
	if s.Totals.LineDiscounts.Minor != 2600 || s.Totals.Total.Minor != 23400 {
		t.Errorf("line discount %d, total %d, want 2600 and 23400", s.Totals.LineDiscounts.Minor, s.Totals.Total.Minor)
	}
	s = mustProject(t, openedAs(ServiceTakeaway, 0), coldCoffee(), pct(ScopeOrder, 0, 5000))
	if s.Totals.OrderDiscounts.Minor != 13000 || s.Totals.Total.Minor != 13000 {
		t.Errorf("order discount %d, total %d, want 13000 and 13000", s.Totals.OrderDiscounts.Minor, s.Totals.Total.Minor)
	}
	if s.Totals.Packing.Minor != 2000 {
		t.Errorf("packing is the bill's packing as priced, before discounts: %d", s.Totals.Packing.Minor)
	}
}

// Packing is part of the value of the dish it goes with (CGST Act
// s.15(2)(c)): taxed at the dish's own rate, under its code.
func TestPackingIsTaxedAsItsDish(t *testing.T) {
	tests := []struct {
		name                         string
		taxes                        Taxes
		line                         LineAdded
		wantTaxable, wantTax, wantTo int64
	}{
		{"5% on top", gstCafe(tax.Exclusive), coldCoffee(), 26000, 1300, 27300},
		{"5% inside", gstCafe(tax.Inclusive), coldCoffee(), 24762, 1238, 26000},
		{"18% on top", gstCafe(tax.Exclusive), packed(dish18("Brownie", 2, 12000), 1000), 26000, 4680, 30680},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := projectTaxed(t, tt.taxes, openedAs(ServiceTakeaway, 0), tt.line)
			if s.Totals.Taxable.Minor != tt.wantTaxable || s.Totals.Tax.Minor != tt.wantTax || s.Totals.Total.Minor != tt.wantTo {
				t.Errorf("taxable %d, tax %d, total %d, want %d, %d, %d",
					s.Totals.Taxable.Minor, s.Totals.Tax.Minor, s.Totals.Total.Minor, tt.wantTaxable, tt.wantTax, tt.wantTo)
			}
			if len(s.TaxDetail.Lines) != 1 {
				t.Errorf("packing is no tax line of its own: %+v", s.TaxDetail.Lines)
			}
		})
	}
}

func TestAPackingThatCannotBeIsRefused(t *testing.T) {
	dollars := coldCoffee()
	dollars.Packing = money.Amount{Minor: 1000, Currency: "USD"}
	tests := []struct {
		name string
		line LineAdded
		says string
	}{
		{"below zero", packed(dish("Cold coffee", 1, 12000), -1000), "negative"},
		{"in another currency", dollars, `"USD"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Refused whatever the service: a line carries it either way.
			for _, service := range []ServiceType{ServiceTakeaway, ServiceDineIn} {
				_, err := Project(stream(openedAs(service, 0), tt.line), untaxed)
				if !errors.Is(err, ErrInvalidPayload) {
					t.Fatalf("%s: err = %v, want ErrInvalidPayload", service, err)
				}
				if !strings.Contains(err.Error(), tt.says) {
					t.Errorf("%s: %q does not say %q", service, err, tt.says)
				}
			}
		})
	}
}

// A line from before carries none, reads back with none, and one with none
// writes no key: stored events and their bytes are what they were.
func TestALineFromBeforeHasNoPacking(t *testing.T) {
	old := []byte(`{"item_id":7,"name":"Cold coffee","qty":2,"unit_price":{"minor":12000,"currency":"INR"},"modifiers":null,"course":0,"station":"bar","tax_rate":5000}`)
	var l LineAdded
	if err := json.Unmarshal(old, &l); err != nil {
		t.Fatal(err)
	}
	if !l.Packing.IsZero() {
		t.Errorf("packing = %+v, want none", l.Packing)
	}
	s := mustProject(t, openedAs(ServiceTakeaway, 0), l)
	if s.Totals.Total.Minor != 24000 || s.Totals.Packing != inr(0) {
		t.Errorf("total %d, packing %+v", s.Totals.Total.Minor, s.Totals.Packing)
	}

	b, err := json.Marshal(dish("Cold coffee", 2, 12000))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "packing") {
		t.Errorf("a line with no packing writes no key: %s", b)
	}
	b, err = json.Marshal(coldCoffee())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"packing":{"minor":1000,"currency":"INR"}`) {
		t.Errorf("a packed line writes its packing: %s", b)
	}
}

// A credit by units gives back what a unit was sold for, its packing in it.
func TestACreditByUnitsGivesThePackingBack(t *testing.T) {
	bill := []Payload{openedAs(ServiceTakeaway, 0), coldCoffee(), pay(PaymentCard, 27300), invoiceNo("NF/26-27/000001"), closed}
	s := projectTaxed(t, gst, bill...)
	p := plan(t, s, CreditRequest{Lines: []CreditItem{{LineID: 2, Qty: 1}}})
	if p.Taxable.Minor != 13000 || p.Tax.Minor != 650 || p.Total.Minor != 13650 {
		t.Errorf("one of two: taxable %d, tax %d, total %d, want 13000, 650, 13650", p.Taxable.Minor, p.Tax.Minor, p.Total.Minor)
	}
	s = projectTaxed(t, gst, append(bill, note(p, "CN/26-27/000001"), refund(3, 13650))...)
	if s.Totals.BalanceDue.Minor != 0 || s.Totals.Credited.Minor != 13650 {
		t.Errorf("after the credit and its refund: balance %d, credited %d", s.Totals.BalanceDue.Minor, s.Totals.Credited.Minor)
	}
}

// A change after the seating is priced as dine-in: the packing stays off.
func TestAChangeAfterTheSeatingIsPricedEatingIn(t *testing.T) {
	seat := OrderTableChanged{From: 0, To: 4}
	oat := []Modifier{{ModifierID: 9, Name: "Oat milk", Price: inr(3000)}}
	tests := []struct {
		name      string
		change    Payload
		wantTotal int64
	}{
		{"a third is rung", LineQtyChanged{LineID: 2, From: 2, To: 3}, 36000},
		{"a choice is added", LineModified{LineID: 2, From: nil, To: oat}, 30000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := mustProject(t, openedAs(ServiceTakeaway, 0), coldCoffee(), seat, tt.change)
			if s.Totals.Total.Minor != tt.wantTotal || s.Totals.Packing.Minor != 0 {
				t.Errorf("total %d, packing %d, want %d and none", s.Totals.Total.Minor, s.Totals.Packing.Minor, tt.wantTotal)
			}
		})
	}
}

// A credit by amount spreads over the bill's value, the packing in it.
func TestACreditByAmountOnAPackedBill(t *testing.T) {
	bill := []Payload{openedAs(ServiceTakeaway, 0), coldCoffee(), pay(PaymentCard, 27300), invoiceNo("NF/26-27/000001"), closed}
	s := projectTaxed(t, gst, bill...)
	half := inr(13650)
	p := plan(t, s, CreditRequest{Amount: &half})
	if p.Taxable.Minor != 13000 || p.Tax.Minor != 650 || p.Total.Minor != 13650 {
		t.Errorf("half the bill: taxable %d, tax %d, total %d, want 13000, 650, 13650", p.Taxable.Minor, p.Tax.Minor, p.Total.Minor)
	}
	whole := inr(27300)
	p = plan(t, s, CreditRequest{Amount: &whole})
	if p.Taxable.Minor != 26000 || p.Tax.Minor != 1300 {
		t.Errorf("the whole bill: taxable %d, tax %d, want 26000 and 1300", p.Taxable.Minor, p.Tax.Minor)
	}
}

// A packed order carried on from a stored snapshot, at any point, is the
// order projected from its first event: nothing about packing lives outside
// the state.
func TestAPackedOrderResumesAsItProjects(t *testing.T) {
	bill := []Payload{openedAs(ServiceTakeaway, 0), coldCoffee(), pay(PaymentCard, 27300), invoiceNo("NF/26-27/000001"), closed}
	credit := plan(t, projectTaxed(t, gst, bill...), CreditRequest{Lines: []CreditItem{{LineID: 2, Qty: 1}}})
	streams := []struct {
		name     string
		taxes    Taxes
		payloads []Payload
	}{
		{"seated, changed, paid and invoiced", untaxed, []Payload{
			openedAs(ServiceTakeaway, 0), coldCoffee(), dish("Tea", 1, 4000), LineQtyChanged{LineID: 2, From: 2, To: 3},
			OrderTableChanged{From: 0, To: 4}, void(3), pay(PaymentCash, 36000), invoiceNo("NF/26-27/000001"), closed,
		}},
		{"taken away, invoiced, one credited", gst, append(bill[:5:5], note(credit, "CN/26-27/000001"), refund(3, 13650))},
	}
	for _, st := range streams {
		t.Run(st.name, func(t *testing.T) {
			events := stream(st.payloads...)
			want, err := Project(events, st.taxes)
			if err != nil {
				t.Fatalf("Project: %v", err)
			}
			for k := 1; k <= len(events); k++ {
				head, err := Project(events[:k], st.taxes)
				if err != nil {
					t.Fatalf("Project(events[:%d]): %v", k, err)
				}
				got, err := Resume(roundTrip(t, head), events[k:], st.taxes)
				if err != nil {
					t.Fatalf("Resume at %d: %v", k, err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("resumed at %d:\n got %+v\nwant %+v", k, got, want)
				}
			}
		})
	}
}

// Resumed after its invoice, a packed takeaway is still not seated.
func TestSeatingIsRefusedOnAResumedInvoicedTakeaway(t *testing.T) {
	head := mustProject(t, openedAs(ServiceTakeaway, 0), coldCoffee(), pay(PaymentCard, 26000), invoiceNo("NF/26-27/000001"))
	seat := NewEvent(head.LastSeq+1, testAt, 11, 2, OrderTableChanged{From: 0, To: 4})
	if _, err := Resume(roundTrip(t, head), []Event{seat}, untaxed); !errors.Is(err, ErrOrderInvoiced) {
		t.Errorf("err = %v, want ErrOrderInvoiced", err)
	}
}
