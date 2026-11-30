package order

import (
	"errors"
	"fmt"

	"github.com/mez-pos/mez/internal/domain/money"
)

// ErrNotATaking means Collected was handed an event that moves no money: a
// caller that read the wrong events, never something to skip, since a sum
// that quietly drops one is a total that looks right and is not.
var ErrNotATaking = errors.New("not a payment, a void of one or a refund")

// A Taking is one event that moved the money an order has taken: a payment,
// a payment voided, or a refund. For a void, Voided is the payment it
// cancels, read from the same order's stream; nil for any other.
type Taking struct {
	Payload Payload
	Voided  *PaymentTendered
}

// Collected is what takings come to: each payment at what it paid of the
// bill, less each void at what its payment had paid and each refund at what
// it gave back. Tips are apart, as they are in Totals.NetPaid, which is the
// same sum over one order's whole life.
//
// Each taking counts on the day it was recorded, whichever day took the
// money, as the drawer counts a shift's (CashFromOrders in the shift
// package): the caller hands over the takings recorded in the span it
// means (Phase 20 Task 62, ADR-713). So a payment on a tab carried over a
// night is the night before's, and a refund given today against yesterday's
// bill is today's.
func Collected(currency string, takings []Taking) (money.Amount, error) {
	out, err := money.New(0, currency)
	if err != nil {
		return money.Amount{}, err
	}
	for i, tk := range takings {
		switch p := tk.Payload.(type) {
		case PaymentTendered:
			out, err = out.Add(p.Amount)
		case PaymentVoided:
			if tk.Voided == nil {
				return money.Amount{}, fmt.Errorf("order: taking %d voids payment %d, not read with it: %w", i, p.PaymentID, ErrPaymentNotFound)
			}
			out, err = out.Sub(tk.Voided.Amount)
		case RefundIssued:
			out, err = out.Sub(p.Amount)
		default:
			return money.Amount{}, fmt.Errorf("order: taking %d is a %T: %w", i, tk.Payload, ErrNotATaking)
		}
		if err != nil {
			return money.Amount{}, fmt.Errorf("order: adding up taking %d: %w", i, err)
		}
	}
	return out, nil
}
