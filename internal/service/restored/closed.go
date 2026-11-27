package restored

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/invoice"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// ClosedError refuses numbering that could issue a number again that a
// restore closed (Phase 20 Task 42a2a, ADR-689): the numbering field to
// change, and what to change, in an owner's words.
type ClosedError struct {
	Field string // invoice_series, credit_series, invoice_prefix, credit_prefix or template
	Words string
}

func (e *ClosedError) Error() string { return e.Words }

// closedStem is the stem of a series a restore closed, in one financial
// year: a lost bill's number begins with it, and is in no table here.
type closedStem struct {
	prefix string // the closed series' prefix, as its numbers print it
	stem   string
	what   string // "bills" or "credit notes"
	when   string // "the restore on 20 Nov 2026"
}

// closedCode is the code of a series a restore closed.
type closedCode struct {
	code string
	when string
}

// closed is what the restores at a venue closed that still matters in a
// financial year: the series codes, whose counters stand where the backup
// left them, and the stems of their numbers. A restore matters in the years
// its lost numbers may be in, from the backup's last write to the restore;
// in a later year every number writes that year, so nothing of it is closed.
type closed struct {
	codes []closedCode
	stems []closedStem
	when  string // the latest restore that matters, for the format's words
}

// closedIn reads what the venue's restores closed in fy.
func closedIn(ctx context.Context, q *gen.Queries, venueID int64, fy invoice.FinancialYear, loc *time.Location) (closed, error) {
	rows, err := q.RestoresForVenue(ctx, venueID)
	if err != nil {
		return closed{}, fmt.Errorf("reading the restores of venue %d: %w", venueID, err)
	}
	var out closed
	for _, r := range rows {
		lost, err := lostIn(r.RestoredAt, r.BackupWrittenAt, fy, loc)
		if err != nil {
			return closed{}, err
		}
		if !lost {
			continue
		}
		when := "the restore on " + r.RestoredAt.In(loc).Format("2 Jan 2006")
		if out.when == "" {
			out.when = when // RestoresForVenue reads the latest first
		}
		out.codes = append(out.codes, closedCode{r.InvoiceSeriesWas, when}, closedCode{r.CreditSeriesWas, when})
		// A format a later build could no longer read has no stem to tell
		// its numbers by, as one whose sequence came first: its codes stay
		// closed, and the card is not shut by it.
		if old, err := invoice.ParseTemplate(r.TemplateWas); err == nil {
			out.stems = append(out.stems, stemsOf(old, fy, when,
				[2]string{r.InvoicePrefixWas, "bills"}, [2]string{r.CreditPrefixWas, "credit notes"})...)
		}
	}
	return out, nil
}

// stemsOf is the stems of closed series under template in fy. A format
// whose sequence comes first has no stem to tell its numbers by (ADR-688,
// 4): it is left out, and the restore took the default format.
func stemsOf(t invoice.Template, fy invoice.FinancialYear, when string, series ...[2]string) []closedStem {
	var out []closedStem
	for _, s := range series {
		if stem := t.Stem(s[0], fy); stem != "" {
			out = append(out, closedStem{prefix: s[0], stem: stem, what: s[1], when: when})
		}
	}
	return out
}

// lostIn reports whether fy is a financial year in which a restore's lost
// numbers may be: from the year the backup was last written to the year of
// the restore. Where when the backup was written is not known (a staged
// restore whose generations could not be listed), the year before the
// restore's is taken too.
func lostIn(restoredAt, written time.Time, fy invoice.FinancialYear, loc *time.Location) (bool, error) {
	last, err := fy.Rule.YearOf(restoredAt, loc)
	if err != nil {
		return false, fmt.Errorf("the financial year of a restore: %w", err)
	}
	first := last.StartYear - 1
	if !written.IsZero() && !written.After(restoredAt) {
		y, err := fy.Rule.YearOf(written, loc)
		if err != nil {
			return false, fmt.Errorf("the financial year of a backup: %w", err)
		}
		first = y.StartYear
	}
	return fy.StartYear >= first && fy.StartYear <= last.StartYear, nil
}

// codeClosed is the closed code a series code is, if it is one.
func (c closed) codeClosed(code string) (closedCode, bool) {
	for _, cc := range c.codes {
		if strings.EqualFold(cc.code, code) {
			return cc, true
		}
	}
	return closedCode{}, false
}

// stemClosed is the closed stem a stem overlaps, if it overlaps one.
func (c closed) stemClosed(stem string) (closedStem, bool) {
	for _, cs := range c.stems {
		if overlap(stem, cs.stem) {
			return cs, true
		}
	}
	return closedStem{}, false
}

// CheckSeries refuses numbering that could issue a number again that a lost
// bill or credit note may carry, while the financial year at now is one a
// restore's lost numbers may be in: a series code a restore closed, whose
// counter stands where the backup left it; a format that does not write the
// year, and the prefix before the sequence, which could not tell a new
// number from a lost one; and a prefix whose numbers' stem overlaps a closed
// series' stem, either way round and in any case. It is the numbering
// card's check (42a2a); the series a restore starts keep to it by their own
// choice. The first refusal found is a *ClosedError.
func CheckSeries(ctx context.Context, q *gen.Queries, v gen.Venue, inv, credit invoice.Series, now time.Time) error {
	loc, err := time.LoadLocation(v.Timezone)
	if err != nil {
		return fmt.Errorf("restored: venue %d's timezone %q: %w", v.ID, v.Timezone, err)
	}
	fy, err := inv.FY.YearOf(now, loc)
	if err != nil {
		return fmt.Errorf("restored: the financial year of venue %d: %w", v.ID, err)
	}
	c, err := closedIn(ctx, q, v.ID, fy, loc)
	if err != nil {
		return fmt.Errorf("restored: %w", err)
	}
	if c.when == "" {
		return nil
	}
	for _, s := range []struct {
		field string
		code  string
	}{{"invoice_series", inv.Code}, {"credit_series", credit.Code}} {
		if cc, ok := c.codeClosed(s.code); ok {
			return &ClosedError{s.field, fmt.Sprintf(
				"Series %s was closed by %s: its next numbers may be on paper from before it. Choose another series.", cc.code, cc.when)}
		}
	}
	if !leadsWithPrefix(inv.Template) {
		return &ClosedError{"template", fmt.Sprintf(
			"Since %s, the format must write the year, and {prefix} before {seq}: a new number is told by its prefix from one that may be on paper from before it.", c.when)}
	}
	for _, s := range []struct {
		field  string
		prefix string
	}{{"invoice_prefix", inv.Prefix}, {"credit_prefix", credit.Prefix}} {
		stem := inv.Template.Stem(s.prefix, fy)
		cs, ok := c.stemClosed(stem)
		if !ok {
			continue
		}
		if strings.EqualFold(stem, cs.stem) {
			return &ClosedError{s.field, fmt.Sprintf(
				"Numbers under %s may be on %s printed before %s. Choose another prefix.", s.prefix, cs.what, cs.when)}
		}
		return &ClosedError{s.field, fmt.Sprintf(
			"Numbers under %s could be ones under %s, which may be on %s printed before %s. Choose another prefix.", s.prefix, cs.prefix, cs.what, cs.when)}
	}
	return nil
}

// Lost is where the numbers of one closed series that may be on paper
// begin: those printed before the failure and lost with it (ADR-690).
type Lost struct {
	// From is the series' next number in the restore's financial year, as
	// the backup left its counter: "SLC/26-27/000061". Empty where its
	// format could not be read.
	From string
	// Earlier is its last number in a year before the restore's, where it
	// had issued none in the restore's year when the backup was written:
	// the lost numbers may run on from it too. Empty otherwise.
	Earlier string
}

// Paper is what one restore of the venue left on paper: where the lost
// numbers of each closed series begin, and when the closed series may be
// used again, the first moment of the financial year after the restore's
// (CheckSeries refuses them until then).
func Paper(ctx context.Context, q *gen.Queries, v gen.Venue, r gen.RestoresForVenueRow) (inv, credit Lost, openAgain time.Time, err error) {
	settings, err := settingsOf(ctx, q, v.ID)
	if err != nil {
		return Lost{}, Lost{}, time.Time{}, err
	}
	series, _, err := svcorder.SeriesOf(v, settings)
	if err != nil {
		return Lost{}, Lost{}, time.Time{}, fmt.Errorf("restored: venue %d's numbering: %w", v.ID, err)
	}
	loc, err := time.LoadLocation(v.Timezone)
	if err != nil {
		return Lost{}, Lost{}, time.Time{}, fmt.Errorf("restored: venue %d's timezone %q: %w", v.ID, v.Timezone, err)
	}
	fy, err := series.FY.YearOf(r.RestoredAt, loc)
	if err != nil {
		return Lost{}, Lost{}, time.Time{}, fmt.Errorf("restored: the financial year of a restore: %w", err)
	}
	old, parseErr := invoice.ParseTemplate(r.TemplateWas)
	lost := func(code, prefix, lastNo string) (Lost, error) {
		last, err := q.InvoiceSeriesLastSeq(ctx, gen.InvoiceSeriesLastSeqParams{VenueID: v.ID, Series: code, FyStart: int64(fy.StartYear)})
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return Lost{}, fmt.Errorf("restored: the counter of series %s: %w", code, err)
		}
		var out Lost
		if last == 0 {
			out.Earlier = lastNo // a number from before the restore's year, or none
		}
		if parseErr == nil {
			if out.From, err = old.Format(prefix, fy, last+1); err != nil {
				out.From = ""
			}
		}
		return out, nil
	}
	if inv, err = lost(r.InvoiceSeriesWas, r.InvoicePrefixWas, r.InvoiceLastNo); err != nil {
		return Lost{}, Lost{}, time.Time{}, err
	}
	if credit, err = lost(r.CreditSeriesWas, r.CreditPrefixWas, r.CreditLastNo); err != nil {
		return Lost{}, Lost{}, time.Time{}, err
	}
	return inv, credit, fy.End(loc), nil
}
