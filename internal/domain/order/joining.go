package order

import (
	"errors"
	"fmt"
	"slices"
)

// What the server asks of two orders before it joins them, and the events it
// writes when it does (Phase 20 Task 37d, ADR-644, 7 and 9; ADR-648). Each
// order's fold checks its own story (join.go). This file is what only a
// reader of both can say: that they are taxed alike and billed to the same
// buyer, and which events on the bill that stays tell of the order that goes.

// The refusals of a pair.
var (
	// ErrJoinTaxes means the two orders were opened under different tax
	// settings, or in different currencies (ADR-374): a dish priced under
	// one cannot be put on a bill taxed under the other. Each is billed on
	// its own.
	ErrJoinTaxes = errors.New("the two orders were opened under different tax settings")
	// ErrJoinBuyer means the order that was to go names a buyer the bill
	// that stays does not (ADR-633): a bill somebody asked for by name is
	// not un-asked by a join. The buyer is taken off first, or it is billed
	// on its own.
	ErrJoinBuyer = errors.New("the order is billed to a buyer the other bill does not name")
)

// CheckJoin refuses a pair of orders that may not become one bill, for what
// neither fold can see alone: goes, the order that would end, against bill,
// the one that would stay. An order already over is said first, so that a
// screen a moment behind is told what happened and not what differs.
//
// What each order must be on its own (at a table, not on hold, nothing paid,
// no discount, not invoiced) is its fold's to refuse, as the events are
// written.
func CheckJoin(bill, goes State) error {
	if goes.JoinedInto != nil {
		return refusedAsJoined(*goes.JoinedInto)
	}
	if goes.Status == StatusClosed {
		return ErrOrderClosed
	}
	if bill.Currency != goes.Currency || !sameTaxes(bill.Taxes, goes.Taxes) {
		return ErrJoinTaxes
	}
	if goes.Buyer != nil && !sameBuyer(goes.Buyer, bill.Buyer) {
		return fmt.Errorf("%w: %s", ErrJoinBuyer, goes.Buyer.Name)
	}
	return nil
}

// sameTaxes reports whether two orders carry the same taxes: both none (each
// opened before an order carried them, and folded under the venue's as they
// are now), or the same profile over the same venue, field for field.
func sameTaxes(a, b *TaxSnapshot) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Profile == b.Profile && a.Currency == b.Currency && a.Pricing == b.Pricing &&
		a.GSTIN == b.GSTIN && a.StateCode == b.StateCode && a.PlaceOfSupply == b.PlaceOfSupply &&
		a.VATNumber == b.VATNumber && slices.Equal(a.Jurisdiction, b.Jurisdiction)
}

// Joining is a join as it is written: one event that ends the order that
// goes, and the events that put what it held on the bill that stays.
type Joining struct {
	OnGoes Payload
	OnBill []Payload
}

// Join is the events that make goes part of bill, each order as it stands
// and named as people name it. On the bill, in this order:
//
//	order.took_in         the order that goes
//	line.carried          each dish not voided, as it was rung up, with
//	note.added            each note it had, on its new line
//	note.added            the order's own notes, now the bill's
//	ticket.carried        each ticket holding a carried dish, where it stood
//	order.tables_joined   the tables of the order that goes, less any the
//	                      bill sits at already
//	order.covers_changed  its guests, where it counted any
//
// A line's id is the seq of the event that makes it, so each line.carried is
// placed after bill.LastSeq as the store will number it, and the notes and
// tickets after it name it by that. The order's notes come before the
// tickets on purpose: a note marks changed the tickets sent before it, which
// are the bill's own (the allergy said at one table is now said of the whole
// party), and a carried ticket, which heard it where it came from, is not
// told twice.
//
// A ticket is carried for every one holding a dish that goes, served ones
// too: a dish carried as sent and on no ticket would be sent again. One
// whose every dish was voided has nothing to carry and stays.
//
// It checks nothing: CheckJoin and the two folds do.
func Join(bill, goes State, billRef, goesRef JoinRef) Joining {
	on := []Payload{OrderTookIn(goesRef)}
	next := func() int64 { return bill.LastSeq + int64(len(on)) + 1 }

	carried := map[int64]int64{} // a line of goes, to its line on the bill
	for _, l := range goes.Lines {
		if l.Status == LineStatusVoided {
			continue
		}
		id := next()
		carried[l.ID] = id
		on = append(on, carriedLine(l, goesRef.Order))
		for _, n := range goes.Notes {
			if n.Scope == ScopeLine && n.LineID == l.ID {
				on = append(on, NoteAdded{Scope: ScopeLine, LineID: id, Text: n.Text})
			}
		}
	}
	for _, n := range goes.Notes {
		if n.Scope == ScopeOrder {
			on = append(on, NoteAdded{Scope: ScopeOrder, Text: n.Text})
		}
	}
	for _, t := range goes.Tickets {
		var ids []int64
		for _, id := range t.LineIDs {
			if to, ok := carried[id]; ok {
				ids = append(ids, to)
			}
		}
		if len(ids) == 0 {
			continue
		}
		on = append(on, TicketCarried{
			Station: t.Station, LineIDs: ids, FromOrder: goesRef.Order, FromSeq: t.Seq,
			SentAt: t.At, SentBy: t.SentBy, Status: t.Status,
			StartedAt: t.StartedAt, ReadyAt: t.ReadyAt, ServedAt: t.ServedAt,
		})
	}
	// Two parties sharing one long table hold it twice (ADR-578): the bill
	// joins only the tables it does not sit at already.
	at := bill.Tables()
	if tables := slices.DeleteFunc(goes.Tables(), func(t int64) bool { return slices.Contains(at, t) }); len(tables) > 0 {
		on = append(on, TablesJoined{Tables: tables})
	}
	// The guests are added, up to the most an order counts: a count beyond
	// it is nobody's real party, and must not leave two that cannot join.
	if to := min(bill.Covers+goes.Covers, MaxCovers); goes.Covers > 0 && to > bill.Covers {
		on = append(on, CoversChanged{From: bill.Covers, To: to})
	}
	return Joining{OnGoes: OrderJoinedInto(billRef), OnBill: on}
}

// carriedLine is a line as line.carried holds it: what it was rung up as,
// and what has happened to it since that the bill must know (a comp, a dish
// its station marked made, a course fired).
func carriedLine(l Line, from string) LineCarried {
	c := LineCarried{
		LineAdded: LineAdded{
			ItemID: l.ItemID, Name: l.Name, Qty: l.Qty, UnitPrice: l.UnitPrice, Modifiers: slices.Clone(l.Modifiers),
			Course: l.Course, Station: l.Station, TaxRate: l.TaxRate, HSN: l.HSN, TaxExempt: l.TaxExempt,
			PriceIncludesTax: l.PriceIncludesTax,
		},
		FromOrder: from, FromLine: l.ID, CourseFired: l.CourseFired,
	}
	if !l.Packing.IsZero() {
		c.Packing = l.Packing
	}
	if l.Status == LineStatusComped {
		c.Comp = &CarriedComp{ReasonCode: l.ReasonCode, AuthorisedBy: l.AuthorisedBy}
	}
	c.DoneUnits = slices.Clone(l.DoneUnits)
	if l.Done {
		c.DoneAt = l.DoneAt
	}
	return c
}
