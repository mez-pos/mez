package order

import (
	"errors"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/tax"
)

var addingAt = time.Date(2026, 10, 6, 6, 0, 0, 0, time.UTC)

// TestAddingToNoTicket: the lines as the first on a ticket of their own,
// with tax where the venue adds it, and none added where prices hold it.
func TestAddingToNoTicket(t *testing.T) {
	tests := []struct {
		name  string
		taxes Taxes
		lines []LineAdded
		want  int64
	}{
		{"an untaxed venue", Taxes{}, []LineAdded{dish("Dosa", 2, 12000)}, 24000},
		{"GST on top", gstCafe(tax.Exclusive), []LineAdded{dish("Dosa", 2, 12000)}, 25200},
		{"GST in the price", gstCafe(tax.Inclusive), []LineAdded{dish("Dosa", 2, 12000)}, 24000},
		{"two lines", gstCafe(tax.Exclusive), []LineAdded{dish("Dosa", 1, 12000), dish("Coffee", 1, 4000)}, 16800},
		// 5% of 33.00 is 1.65, but GST is two halves of 0.825 each, and each
		// rounds half to even, to 0.82: 1.64. A second calculation here would
		// have said 34.65 and been a paisa off the bill, which is why there
		// is no second calculation.
		{"an amount whose tax does not come out even", gstCafe(tax.Exclusive), []LineAdded{dish("Tea", 1, 3300)}, 3464},
		{"a choice that costs more", gstCafe(tax.Exclusive), []LineAdded{{
			Name: "Flat white", Qty: 2, UnitPrice: inr(18000), Modifiers: []Modifier{{ModifierID: 1, Name: "Oat", Price: inr(4000)}},
			Station: "bar", TaxRate: 5000, HSN: "996331",
		}}, 46200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Adding(nil, tt.lines, tt.taxes, "INR", 4, addingAt)
			if err != nil {
				t.Fatal(err)
			}
			if got != inr(tt.want) {
				t.Errorf("adds %v, want %v", got, inr(tt.want))
			}
		})
	}
}

// TestAddingIsWhatTheBillRisesBy: for a ticket with lines, a discount and a
// part payment already on it, what Adding says is exactly the difference
// between the bill before and the bill after the lines are really added.
func TestAddingIsWhatTheBillRisesBy(t *testing.T) {
	for _, pricing := range []tax.Pricing{tax.Exclusive, tax.Inclusive} {
		taxes := gstCafe(pricing)
		prior := stream(
			opened(),
			dish("Dosa", 1, 12000),
			dish("Tea", 3, 3300),
			DiscountApplied{Scope: ScopeOrder, Kind: DiscountPercent, BasisPoints: 1000, Reason: "regular"},
			PaymentTendered{Method: PaymentCash, Amount: inr(5000), Tip: inr(0), TenderedBy: 7},
		)
		before, err := Project(prior, taxes)
		if err != nil {
			t.Fatal(err)
		}
		lines := []LineAdded{dish("Coffee", 2, 4700), dish("Vada", 1, 3300)}

		said, err := Adding(prior, lines, taxes, "INR", 4, addingAt)
		if err != nil {
			t.Fatal(err)
		}

		payloads := []Payload{}
		for _, l := range lines {
			payloads = append(payloads, l)
		}
		after, err := Project(append(prior, numbered(int64(len(prior)), payloads...)...), taxes)
		if err != nil {
			t.Fatal(err)
		}
		rise := after.Totals.Total.Minor - before.Totals.Total.Minor
		if said.Minor != rise || said.Currency != "INR" {
			t.Errorf("%s: Adding said %d, the bill rose by %d", pricing, said.Minor, rise)
		}
		if owed := after.Totals.BalanceDue.Minor - before.Totals.BalanceDue.Minor; owed != rise {
			t.Errorf("%s: the balance rose by %d and the total by %d", pricing, owed, rise)
		}
	}
}

// numbered is payloads as events following seq.
func numbered(after int64, payloads ...Payload) []Event {
	out := make([]Event, len(payloads))
	for i, p := range payloads {
		out[i] = NewEvent(after+int64(i)+1, addingAt, 0, 0, p)
	}
	return out
}

func TestAddingRefuses(t *testing.T) {
	settled := stream(opened(), dish("Dosa", 1, 12000),
		PaymentTendered{Method: PaymentCash, Amount: inr(12000), Tip: inr(0), TenderedBy: 7},
		InvoiceIssued{InvoiceNo: "INV/26-27/000001", Series: "INV", TaxSnapshot: []byte(`{}`)})
	tests := []struct {
		name  string
		prior []Event
		lines []LineAdded
		want  error
	}{
		{"nothing to add", nil, nil, ErrInvalidPayload},
		{"a line of none", nil, []LineAdded{dish("Dosa", 0, 12000)}, ErrInvalidPayload},
		{"a line in another currency", nil, []LineAdded{{Name: "Dosa", Qty: 1, UnitPrice: money.Amount{Minor: 100, Currency: "USD"}}}, ErrInvalidPayload},
		{"a ticket on hold", stream(opened(), OrderHeld{}), []LineAdded{dish("Dosa", 1, 12000)}, ErrOrderHeld},
		{"a bill already invoiced", settled, []LineAdded{dish("Dosa", 1, 12000)}, ErrOrderInvoiced},
		{"a bill closed", append(settled, numbered(int64(len(settled)), OrderClosed{ClosedBy: 7})...), []LineAdded{dish("Dosa", 1, 12000)}, ErrOrderClosed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Adding(tt.prior, tt.lines, Taxes{}, "INR", 4, addingAt)
			if !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

// TestRiseOf: what adding lines does to a bill, in its parts. The parts add
// up to the rise, and the rise is Adding's, in every case.
func TestRiseOf(t *testing.T) {
	tea := []LineAdded{dish("Tea", 1, 3300)}
	discounted := stream(opened(), dish("Dosa", 1, 12000),
		DiscountApplied{Scope: ScopeOrder, Kind: DiscountPercent, BasisPoints: 1000, Reason: "regular"})
	tests := []struct {
		name  string
		prior []Event
		taxes Taxes
		lines []LineAdded
		want  [4]int64 // dishes, discount, tax, total
	}{
		{"an untaxed venue", nil, Taxes{}, []LineAdded{dish("Dosa", 2, 12000)}, [4]int64{24000, 0, 0, 24000}},
		{"GST on top", nil, gstCafe(tax.Exclusive), []LineAdded{dish("Dosa", 2, 12000)}, [4]int64{24000, 0, 1200, 25200}},
		{"GST in the price adds no tax", nil, gstCafe(tax.Inclusive), []LineAdded{dish("Dosa", 2, 12000)}, [4]int64{24000, 0, 0, 24000}},
		// Two halves of 0.825, each rounded half to even (TestAddingToNoTicket).
		{"a tea on a ticket of its own", nil, gstCafe(tax.Exclusive), tea, [4]int64{3300, 0, 164, 3464}},
		// The same tea onto a bill with a tea on it: the bill's two teas are
		// 1.65 a half, 3.30, where the first alone was 1.64, so the second
		// adds 1.66. Priced alone it would say two paise less than the bill
		// rises by: a cart is priced on the table's bill, never beside it.
		{"a second tea on the bill", stream(opened(), tea[0]), gstCafe(tax.Exclusive), tea, [4]int64{3300, 0, 166, 3466}},
		// 10% off the bill reaches the new lines too: 4.00 of the 40.00,
		// and 5% on the 36.00 left.
		{"a bill with a discount on it", discounted, gstCafe(tax.Exclusive), []LineAdded{dish("Coffee", 1, 4000)}, [4]int64{4000, 400, 180, 3780}},
		{"a discount and prices with GST in them", discounted, gstCafe(tax.Inclusive), []LineAdded{dish("Coffee", 1, 4000)}, [4]int64{4000, 400, 0, 3600}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RiseOf(tt.prior, tt.lines, tt.taxes, "INR", 4, addingAt)
			if err != nil {
				t.Fatal(err)
			}
			want := Rise{Dishes: inr(tt.want[0]), Discount: inr(tt.want[1]), Tax: inr(tt.want[2]), Total: inr(tt.want[3])}
			if got != want {
				t.Errorf("rise = %+v, want %+v", got, want)
			}
			if sum := got.Dishes.Minor - got.Discount.Minor + got.Tax.Minor; sum != got.Total.Minor {
				t.Errorf("the parts come to %d, the total is %d", sum, got.Total.Minor)
			}
			total, err := Adding(tt.prior, tt.lines, tt.taxes, "INR", 4, addingAt)
			if err != nil || total != got.Total {
				t.Errorf("Adding says %v (%v), RiseOf %v", total, err, got.Total)
			}
		})
	}
}

// TestRiseOfRefuses as Adding does: the same projection says no.
func TestRiseOfRefuses(t *testing.T) {
	held := stream(opened(), OrderHeld{})
	if _, err := RiseOf(held, []LineAdded{dish("Dosa", 1, 12000)}, Taxes{}, "INR", 4, addingAt); !errors.Is(err, ErrOrderHeld) {
		t.Errorf("onto a ticket on hold: err = %v, want %v", err, ErrOrderHeld)
	}
	if _, err := RiseOf(nil, nil, Taxes{}, "INR", 4, addingAt); !errors.Is(err, ErrInvalidPayload) {
		t.Errorf("nothing: err = %v, want %v", err, ErrInvalidPayload)
	}
}

// TestRiseOfTaxIsTheBillsTax: where tax is added on top, the rise's Tax,
// worked out as what is left of the rise, is the bill's own tax rise, so
// nothing but tax is ever called tax.
func TestRiseOfTaxIsTheBillsTax(t *testing.T) {
	tea := dish("Tea", 1, 3300)
	priors := map[string][]Event{
		"no ticket":         nil,
		"a tea on the bill": stream(opened(), tea),
		"10% off the bill": stream(opened(), dish("Dosa", 1, 12000),
			DiscountApplied{Scope: ScopeOrder, Kind: DiscountPercent, BasisPoints: 1000, Reason: "regular"}),
	}
	taxes := gstCafe(tax.Exclusive)
	lines := []LineAdded{tea, dish("Coffee", 2, 4700)}
	for name, prior := range priors {
		t.Run(name, func(t *testing.T) {
			got, err := RiseOf(prior, lines, taxes, "INR", 4, addingAt)
			if err != nil {
				t.Fatal(err)
			}
			before := int64(0)
			if prior != nil {
				was, err := Project(prior, taxes)
				if err != nil {
					t.Fatal(err)
				}
				before = was.Totals.Tax.Minor
			} else {
				prior = stream(opened())
			}
			payloads := make([]Payload, len(lines))
			for i, l := range lines {
				payloads[i] = l
			}
			after, err := Project(append(prior, numbered(int64(len(prior)), payloads...)...), taxes)
			if err != nil {
				t.Fatal(err)
			}
			if want := after.Totals.Tax.Minor - before; got.Tax.Minor != want {
				t.Errorf("the rise says %d of tax, the bill's tax rose by %d", got.Tax.Minor, want)
			}
		})
	}
}
