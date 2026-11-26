package order

import (
	"context"
	"fmt"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/payment"
	"github.com/mez-pos/mez/internal/service/printing"
)

// UPICode is a UPI payment a till asks its guest for (Phase 20 Task 38a,
// ADR-656): the link a code is drawn from, the sum it carries, and whose
// account it pays, for the till to show beside it.
type UPICode struct {
	payment.UPIRequest
	Account payment.UPIAccount
}

// UPICode is the venue's UPI code for one payment on an order: amount of
// what the bill owes and tip on top, both in the order's minor units. It
// reads and records nothing: the code moves no money and tells the venue
// nothing (ADR-215), and the payment is the one a member of staff records
// after seeing it arrive.
//
// The refusals: order.ErrOrderHeld for an order put aside, which takes no
// payment until it is resumed; then payment's own, ErrNoUPIAddress or
// ErrUPICurrency where the venue cannot be paid by UPI, ErrUPIOverBalance
// where the bill owes less than was asked (it was paid on another device
// since, or it is closed and owes nothing), ErrUPIAmount and ErrUPITip for
// sums no payment has. A tip over the venue's ceiling is not refused here:
// the till asks a manager before it shows a code, and the payment is held
// to the ceiling when it is recorded (ADR-570, ADR-656, 4).
func (s *Service) UPICode(ctx context.Context, venueID, orderID, amount, tip int64) (UPICode, error) {
	res, err := s.Order(ctx, venueID, orderID)
	if err != nil {
		return UPICode{}, err
	}
	if res.State.Status == order.StatusHeld {
		return UPICode{}, fmt.Errorf("a UPI code for order %d: %w", orderID, order.ErrOrderHeld)
	}
	account, err := s.UPIAccount(ctx, venueID)
	if err != nil {
		return UPICode{}, err
	}
	owed := res.State.Totals.BalanceDue
	in := func(minor int64) money.Amount { return money.Amount{Minor: minor, Currency: owed.Currency} }
	req, err := account.Request(owed, in(amount), in(tip), printing.PayNote(res.State))
	if err != nil {
		return UPICode{}, fmt.Errorf("a UPI code for order %d: %w", orderID, err)
	}
	return UPICode{UPIRequest: req, Account: account}, nil
}
