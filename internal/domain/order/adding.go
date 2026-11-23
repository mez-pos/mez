package order

import (
	"fmt"
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
)

// Adding is what a ticket's total would rise by if lines were added to it:
// the lines, with their tax as the venue's profile works it out on the whole
// bill, and nothing rounded twice (phase 11, Task 4e5a, ADR-225).
//
// It is how a guest is told what to pay before their order is one. It asks
// the projection, the same function that will bill the lines when they are
// added, so the figure asked for and the figure billed are one calculation
// and not two that are meant to agree.
//
// prior is the ticket's stream as it stands. With none, the lines are
// priced as the first on a ticket of their own, opened now in currency at
// the table. A ticket that would refuse the lines (invoiced, on hold,
// closed) refuses here with the projection's own error.
func Adding(prior []Event, lines []LineAdded, taxes Taxes, currency string, tableID int64, at time.Time) (money.Amount, error) {
	rise, err := RiseOf(prior, lines, taxes, currency, tableID, at)
	if err != nil {
		return money.Amount{}, err
	}
	return rise.Total, nil
}

// Rise is what adding lines does to a bill, in the parts a guest reads it in
// before ordering (Phase 20 Task 26, EG-3): Dishes, the lines at the menu's
// prices; Discount, what a discount already on the bill takes off them;
// Tax, what the bill adds on top of the prices, none where they hold it or
// the venue charges none; and Total, what the bill rises by. Dishes less
// Discount and with Tax is Total, to the paisa, since Tax is what is left of
// the rise once the dishes and the discount are counted.
type Rise struct {
	Dishes   money.Amount
	Discount money.Amount
	Tax      money.Amount
	Total    money.Amount
}

// RiseOf is Adding in its parts: the bill before and after the lines, both
// by the projection, and the difference of each figure.
func RiseOf(prior []Event, lines []LineAdded, taxes Taxes, currency string, tableID int64, at time.Time) (Rise, error) {
	if len(lines) == 0 {
		return Rise{}, invalid("nothing is being added")
	}
	events := make([]Event, 0, len(prior)+len(lines)+1)
	zero := money.Amount{Currency: currency}
	before := Totals{Gross: zero, LineDiscounts: zero, OrderDiscounts: zero, Subtotal: zero, Total: zero}
	if len(prior) == 0 {
		events = append(events, NewEvent(1, at, 0, 0, OrderOpened{
			Channel: ChannelQRTable, Currency: currency, Service: DefaultService(tableID), TableID: tableID,
		}))
	} else {
		events = append(events, prior...)
		was, err := Project(prior, taxes)
		if err != nil {
			return Rise{}, err
		}
		before = was.Totals
	}
	seq := int64(len(events))
	for _, l := range lines {
		seq++
		events = append(events, NewEvent(seq, at, 0, 0, l))
	}
	with, err := Project(events, taxes)
	if err != nil {
		return Rise{}, err
	}
	return riseBetween(before, with.Totals)
}

// riseBetween is each figure of after less before. The tax is the rest of
// the rise, so the parts always add up to it.
func riseBetween(before, after Totals) (Rise, error) {
	var sum summer
	dishes := sum.sub(after.Gross, before.Gross)
	discount := sum.sub(sum.add(after.LineDiscounts, after.OrderDiscounts), sum.add(before.LineDiscounts, before.OrderDiscounts))
	total := sum.sub(after.Total, before.Total)
	taxAdded := sum.sub(total, sum.sub(after.Subtotal, before.Subtotal))
	if sum.err != nil {
		return Rise{}, fmt.Errorf("working out what the lines add: %w", sum.err)
	}
	return Rise{Dishes: dishes, Discount: discount, Tax: taxAdded, Total: total}, nil
}
