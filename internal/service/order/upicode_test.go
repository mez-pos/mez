package order

import (
	"context"
	"errors"
	"net/url"
	"testing"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/payment"
)

// TestTheTillsUPICode (Phase 20 Task 38a, ADR-656): the till's code is for
// what this payment takes of the bill and its tip, noted with the order's
// number as the paper's is, held to what the bill still owes, and nothing
// is recorded by asking for it.
func TestTheTillsUPICode(t *testing.T) {
	s, d, _ := newService(t)
	ctx := context.Background()
	m := cashier("")
	id := open(t, s).OrderID
	before := must(t)(s.AddLine(ctx, m, id, dosa(1)))
	owed := before.State.Totals.BalanceDue.Minor
	if owed != 12600 {
		t.Fatalf("a dosa owes %d", owed)
	}

	if _, err := s.UPICode(ctx, 1, id, owed, 0); !errors.Is(err, payment.ErrNoUPIAddress) {
		t.Fatalf("at a venue with no UPI address: %v", err)
	}
	if err := d.WriteTx(ctx, func(q *gen.Queries) error {
		return q.SetSetting(ctx, gen.SetSettingParams{VenueID: 1, Key: SettingUPIAddress, Value: "cafe@okbank", UpdatedAt: now})
	}); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name        string
		amount, tip int64
		wantSum     int64
		wantAm      string
	}{
		{"the whole bill", owed, 0, 12600, "126.00"},
		{"the whole bill and a tip", owed, 1000, 13600, "136.00"},
		{"a part of it", 4200, 0, 4200, "42.00"},
		{"a part and a tip in paise", 4200, 5, 4205, "42.05"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, err := s.UPICode(ctx, 1, id, tt.amount, tt.tip)
			if err != nil {
				t.Fatal(err)
			}
			if code.Amount != inr(tt.wantSum) || code.Account.Address != "cafe@okbank" || code.Account.Payee == "" {
				t.Errorf("code = %+v", code)
			}
			u, err := url.Parse(code.Link)
			if err != nil {
				t.Fatal(err)
			}
			if q := u.Query(); u.Scheme != "upi" || q.Get("pa") != "cafe@okbank" || q.Get("am") != tt.wantAm || q.Get("tn") != "Order #0001" || q.Get("pn") != code.Account.Payee {
				t.Errorf("link = %s", code.Link)
			}
		})
	}

	refused := []struct {
		name        string
		amount, tip int64
		want        error
	}{
		{"a paisa more than the bill owes", owed + 1, 0, payment.ErrUPIOverBalance},
		{"nothing of the bill", 0, 500, payment.ErrUPIAmount},
		{"a tip below nothing", owed, -1, payment.ErrUPITip},
	}
	for _, tt := range refused {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.UPICode(ctx, 1, id, tt.amount, tt.tip); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}

	// Put aside, an order takes no payment, so it shows no code to pay by.
	must(t)(s.Hold(ctx, m, id))
	if _, err := s.UPICode(ctx, 1, id, owed, 0); !errors.Is(err, order.ErrOrderHeld) {
		t.Errorf("an order put aside: %v", err)
	}
	must(t)(s.Resume(ctx, m, id))

	// Part paid on another device since the till keyed its amount: the code
	// for the old sum is refused, and the one for what is left is drawn.
	must(t)(s.TenderPayment(ctx, m, id, TenderPayment{Method: order.PaymentCard, Amount: inr(5000)}))
	if _, err := s.UPICode(ctx, 1, id, owed, 0); !errors.Is(err, payment.ErrUPIOverBalance) {
		t.Errorf("the whole bill once part of it is paid: %v", err)
	}
	if code, err := s.UPICode(ctx, 1, id, owed-5000, 0); err != nil || code.Amount != inr(7600) {
		t.Errorf("what is left: %+v, %v", code, err)
	}

	// Asking records nothing: the order's events are the line and the card.
	after, err := s.Order(ctx, 1, id)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(after.State.Tenders); got != 1 || after.State.Totals.BalanceDue != inr(7600) {
		t.Errorf("after asking for codes: %d payments, %v owed", got, after.State.Totals.BalanceDue)
	}

	if _, err := s.UPICode(ctx, 1, id+99, 100, 0); !errors.Is(err, ErrOrderNotFound) {
		t.Errorf("an order that is not there: %v", err)
	}
	if _, err := s.UPICode(ctx, 2, id, 100, 0); !errors.Is(err, ErrOrderNotFound) {
		t.Errorf("another venue's order: %v", err)
	}
}
