package shift

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/device/escpos"
	"github.com/mez-pos/mez/internal/device/printq"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/printjob"
	"github.com/mez-pos/mez/internal/domain/zreport"
)

// PrintQueue is the print queue as the shift needs it: woken after a
// transaction that queued a Z-report commits. Nil prints nothing.
type PrintQueue interface {
	Wake()
}

// layoutZ is a stored report as the printer lays it out. Every figure is
// the document's; nothing is added up here.
func layoutZ(doc ZDocument, venueName, device string, loc *time.Location, copy bool) escpos.ZReport {
	r := doc.Report
	d := doc.Drawer
	counted, diff, float, net := d.Counted, d.Variance, d.Float, r.Sales.NetOfCredits
	z := escpos.ZReport{
		Final: true, Copy: copy, Venue: venueName, Device: device, Number: doc.Number,
		Corrects: doc.Corrects, Reason: doc.Reason, TradingDay: doc.Shift.TradingDay,
		From: doc.Shift.OpenedAt.In(loc), To: doc.Shift.ClosedAt.In(loc), By: staffName(doc.Names, doc.Shift.ClosedBy),
		Bills: r.Sales.Bills, Guests: r.Sales.Covers, Gross: r.Sales.Gross, Discounts: r.Sales.Discounts,
		Net: r.Sales.Net, Taxable: r.Sales.Taxable, Total: r.Sales.Total, Tips: r.Tips,
		TipsApproved: escpos.ZCount(r.TipsApproved),
		Discounted:   escpos.ZCount(r.Discounts),
		Packing:      escpos.ZCount(r.Packing),
		Refunds:      escpos.ZCount(r.Refunds),
		CreditNotes:  escpos.ZCount(r.CreditNotes),
		Voids:        escpos.ZCount(r.Voids),
		Comps:        escpos.ZCount(r.Comps),
		Removed:      removed(r.Removed, r.Currency),
		Reprints:     r.Reprints,
		Invoices:     r.Invoices.Count, FirstInvoice: r.Invoices.First, LastInvoice: r.Invoices.Last,
		CashFloat: &float, CashIn: d.CashIn, CashOut: d.CashOut, CashExpected: d.Expected,
		CashTaken: d.Sales.Taken, CashVoided: d.Sales.Voided, CashRefunded: d.Sales.Refunded,
		CashCounted: &counted, CountedBy: staffName(doc.Names, d.CountedBy), CashDifference: &diff, CashReason: d.Reason,
	}
	if doc.Seller != nil {
		z.TaxProfile, z.Registration = doc.Seller.TaxProfile, doc.Seller.Registration
	}
	for _, t := range r.TipsBy {
		z.TipsBy = append(z.TipsBy, escpos.ZLine{Name: staffName(doc.Names, t.StaffID), Count: t.Count, Amount: t.Amount})
	}
	for _, m := range d.Moves {
		zm := escpos.ZMove{Out: m.Kind == EventCashOut, At: m.At.In(loc), Amount: m.Amount, Reason: m.Reason, By: staffName(doc.Names, m.By)}
		if m.AuthorisedBy != 0 {
			zm.AllowedBy, zm.Self = staffName(doc.Names, m.AuthorisedBy), m.AuthorisedBy == m.By
		}
		z.Moves = append(z.Moves, zm)
	}
	if r.CreditNotes.Count > 0 {
		z.NetOfCredits = &net
	}
	if p := r.Balance.Parts; p != nil {
		z.Balance = &escpos.ZBalance{Rounding: p.Rounding, OnOpen: p.TakenOnOpen, Earlier: p.TakenEarlier, Other: p.Other}
	} else if !r.Balance.Difference.IsZero() {
		// A report issued before the parts were counted says its one figure.
		diff := r.Balance.Difference
		z.Unbalanced = &diff
	}
	if doc.Carried != nil {
		c := escpos.ZCount(*doc.Carried)
		z.Carried = &c
	}
	for _, r := range doc.Restored {
		x := escpos.ZRestored{
			At:           r.At.In(loc),
			InvoicesFrom: r.Invoices.From, InvoicesEarlier: r.Invoices.Earlier,
			CreditsFrom: r.Credits.From, CreditsEarlier: r.Credits.Earlier,
		}
		if r.BackupWrittenAt != nil {
			x.Written = r.BackupWrittenAt.In(loc)
		}
		z.Restored = append(z.Restored, x)
	}
	for _, t := range r.Taxes {
		z.Taxes = append(z.Taxes, escpos.ZTax{Name: t.Name + " " + t.Rate.String(), Amount: t.Amount})
	}
	for _, p := range r.Payments {
		z.Tenders = append(z.Tenders, escpos.ZTender{Method: p.Method, Count: p.Count, Amount: p.Net})
	}
	z.Categories = zLines(r.ByCategory, nil)
	z.Channels = zLines(r.ByChannel, zreport.ChannelName)
	z.Services = zLines(r.ByService, zreport.ServiceName)
	z.Staff = zLines(r.ByStaff, nil)
	z.Items = zLines(r.ByItem, nil)
	return z
}

func zLines(gs []zreport.Group, name func(zreport.Group) string) []escpos.ZLine {
	out := make([]escpos.ZLine, len(gs))
	for i, g := range gs {
		n := g.Name
		if name != nil {
			n = name(g)
		}
		out[i] = escpos.ZLine{Name: n, Count: g.Qty, Amount: g.Total}
	}
	return out
}

func removed(ts []zreport.StaffTally, currency string) escpos.ZCount {
	out := escpos.ZCount{Amount: money.Amount{Currency: currency}}
	for _, t := range ts {
		out.Count += t.Count
		out.Amount.Minor += t.Amount.Minor
	}
	return out
}

// queueZ lays a report out and queues it on the venue's report printer, in
// the caller's transaction. With no printer it is kept dead on the queue
// with the reason, as any job is, so it can be printed once one is set up.
func queueZ(ctx context.Context, q *gen.Queries, venueID, deviceID int64, v venue, doc ZDocument, copy bool, now time.Time) error {
	route, err := printq.RouteFor(ctx, q, venueID, printjob.ZReport, "")
	if err != nil {
		return err
	}
	device := ""
	if deviceID > 0 {
		switch row, err := q.DeviceByID(ctx, deviceID); {
		case err == nil && row.VenueID == venueID:
			device = row.Name
		case err != nil && !errors.Is(err, sql.ErrNoRows):
			return fmt.Errorf("reading device %d: %w", deviceID, err)
		}
	}
	paper := route.Paper()
	label := fmt.Sprintf("Z-report %d", doc.Number)
	if copy {
		label += " (copy)"
	}
	j := printq.Job{VenueID: venueID, PrinterID: route.PrinterID, Kind: printjob.ZReport, Label: label}
	data, err := layoutZ(doc, v.name, device, v.location, copy).Layout(paper)
	if err != nil {
		j.Payload, j.Fail = []byte(label), "could not be laid out: "+err.Error()
	} else {
		j.Payload = data
	}
	if _, err := printq.EnqueueTx(ctx, q, j, now); err != nil {
		return err
	}
	return nil
}

// PrintZReport prints a copy of a report, marked COPY, on the venue's
// report printer. With none set up it is refused, printq.ErrStillNoPrinter,
// and nothing is queued: a copy is asked for by a person who is there to be
// told, where a job kept dead only lit "Not printed" while they read "Printing
// a copy" (BO-30, ADR-508). The report the close prints is kept dead as
// before, to print once a printer is set up.
func (s *Service) PrintZReport(ctx context.Context, meta Meta, number int64) error {
	if err := meta.validate(); err != nil {
		return err
	}
	z, err := s.ZReport(ctx, meta.VenueID, number)
	if err != nil {
		return err
	}
	now := s.clock.Now().UTC()
	err = s.db.WriteTx(ctx, func(q *gen.Queries) error {
		route, err := printq.RouteFor(ctx, q, meta.VenueID, printjob.ZReport, "")
		if err != nil {
			return err
		}
		if route.PrinterID == 0 {
			return printq.ErrStillNoPrinter
		}
		v, err := venueOf(ctx, q, meta.VenueID)
		if err != nil {
			return err
		}
		return queueZ(ctx, q, meta.VenueID, meta.DeviceID, v, z.Document, true, now)
	})
	if err != nil {
		return fmt.Errorf("printing Z-report %d: %w", number, err)
	}
	s.wake()
	s.onChange(meta.VenueID)
	return nil
}

func (s *Service) wake() {
	if s.prints != nil {
		s.prints.Wake()
	}
}

// staffName is who a report names for an ID, or a plain placeholder.
func staffName(names map[int64]string, id int64) string {
	if n := strings.TrimSpace(names[id]); n != "" {
		return n
	}
	return fmt.Sprintf("Staff %d", id)
}
