// Package restored is what a restore leaves a venue (Phase 20 Task 42a1,
// ADR-688): a record of the restore, and a new invoice series and a new
// credit-note series, started in the transaction that writes the record.
//
// A backup is seconds behind the venue at most, and a failure in those
// seconds loses bills that were printed and handed over. Numbering on from
// the backup's last would issue their numbers again, to other sales. So the
// series the backup left are closed where they stand, their last numbers
// kept, and the venue issues from new ones: a new code, which counts from
// one, and a prefix no number already issued at the venue begins with
// (ADR-342, 10; ADR-687, 3). Nothing is skipped inside a series, and no
// number is guessed at.
package restored

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/invoice"
	"github.com/mez-pos/mez/internal/domain/printjob"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// From is the backup a venue was restored from.
type From struct {
	Generation string    // the backup's generation, as `mez restore -list` names it
	Written    time.Time // when it was last written
	// Later is how many generations at the destination were begun after it
	// (Phase 20 Task 42c1). Each may be a venue restored from this backup,
	// or from one before it, that took a new invoice and credit-note series
	// this database has no word of: restored again from here, its series
	// would be taken a second time and its numbers issued again. So as many
	// free prefixes are passed over. A prefix passed over is a series never
	// used, which skips no number inside any series.
	Later int
}

// Series is one series as a restore found or left it: its code, its prefix,
// and its last number issued, or the first it will issue.
type Series struct {
	Code   string
	Prefix string
	// No is the last number issued, for a series the backup left (empty
	// where it issued none); the first number it will issue, for a new one.
	No string
}

// Restore is what a restore did at one venue.
type Restore struct {
	VenueID       int64
	Venue         string
	InvoicesWere  Series
	CreditsWere   Series
	Invoices      Series
	Credits       Series
	TemplateWas   string
	Template      string
	TemplateReset bool // the format wrote no {prefix}, and the default was taken (ADR-688, 3)
	// HeldJobs is how many print jobs the backup held as not printed, which
	// may have printed on the server that died: held for a person to print
	// again or let go (ADR-692).
	HeldJobs int64
}

// maxTries bounds the search for a code or a prefix no number has used.
const maxTries = 999

// NewSeries records the restore and starts new series at every venue in d,
// in one transaction: all of them, or none.
func NewSeries(ctx context.Context, d *db.DB, at time.Time, from From) ([]Restore, error) {
	var out []Restore
	err := d.WriteTx(ctx, func(q *gen.Queries) error {
		out = nil
		venues, err := q.ListVenues(ctx)
		if err != nil {
			return fmt.Errorf("restored: reading the venues: %w", err)
		}
		for _, v := range venues {
			r, err := restoreVenue(ctx, q, v, at.UTC(), from)
			if err != nil {
				return fmt.Errorf("restored: %s: %w", v.Name, err)
			}
			out = append(out, r)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// restoreVenue closes one venue's two series and starts their successors.
func restoreVenue(ctx context.Context, q *gen.Queries, v gen.Venue, at time.Time, from From) (Restore, error) {
	settings, err := settingsOf(ctx, q, v.ID)
	if err != nil {
		return Restore{}, err
	}
	inv, credit, err := svcorder.SeriesOf(v, settings)
	if err != nil {
		return Restore{}, fmt.Errorf("its numbering cannot issue a number: %w", err)
	}
	loc, err := time.LoadLocation(v.Timezone)
	if err != nil {
		return Restore{}, fmt.Errorf("its timezone %q: %w", v.Timezone, err)
	}
	fy, err := inv.FY.YearOf(at, loc)
	if err != nil {
		return Restore{}, fmt.Errorf("its financial year: %w", err)
	}

	r := Restore{
		VenueID: v.ID, Venue: v.Name,
		InvoicesWere: Series{Code: inv.Code, Prefix: inv.Prefix},
		CreditsWere:  Series{Code: credit.Code, Prefix: credit.Prefix},
		TemplateWas:  inv.Template.String(), Template: inv.Template.String(),
	}
	if r.InvoicesWere.No, err = lastNo(q.LastInvoiceNoInSeries(ctx, gen.LastInvoiceNoInSeriesParams{VenueID: v.ID, Series: inv.Code})); err != nil {
		return Restore{}, fmt.Errorf("its last invoice: %w", err)
	}
	if r.CreditsWere.No, err = lastNo(q.LastCreditNoInSeries(ctx, gen.LastCreditNoInSeriesParams{VenueID: v.ID, Series: credit.Code})); err != nil {
		return Restore{}, fmt.Errorf("its last credit note: %w", err)
	}
	// A new series is told from the old by its prefix, so its numbers must
	// begin with it, the year with it: a format with no {prefix}, none
	// before the sequence, or no year (which numbering refuses now, and a
	// venue from before may have) takes the default.
	if !leadsWithPrefix(inv.Template) {
		r.Template, r.TemplateReset = svcorder.DefaultTemplate, true
	}

	// The old series' stems, in the old format: a lost bill's number begins
	// with one of them, and a new stem may not overlap either. So with what an
	// earlier restore closed in this year, as the numbering card refuses it
	// (CheckSeries): the new series never stand on a closed one.
	earlier, err := closedIn(ctx, q, v.ID, fy, loc)
	if err != nil {
		return Restore{}, err
	}
	var avoid []string
	for _, s := range append(stemsOf(inv.Template, fy, "", [2]string{inv.Prefix, ""}, [2]string{credit.Prefix, ""}), earlier.stems...) {
		avoid = append(avoid, s.stem)
	}
	codes := []string{inv.Code, credit.Code}
	for _, c := range earlier.codes {
		codes = append(codes, c.code)
	}
	pick := picker{ctx: ctx, q: q, venueID: v.ID, fy: fy, rule: inv.FY, template: r.Template, maxLength: inv.MaxLength, avoid: avoid, codes: codes, skip: max(from.Later, 0)}
	if r.Invoices.Code, err = pick.code(inv.Code, ""); err != nil {
		return Restore{}, err
	}
	if r.Credits.Code, err = pick.code(credit.Code, r.Invoices.Code); err != nil {
		return Restore{}, err
	}
	if r.Invoices.Prefix, r.Invoices.No, err = pick.prefix(r.Invoices.Code, inv.Prefix, ""); err != nil {
		return Restore{}, err
	}
	if r.Credits.Prefix, r.Credits.No, err = pick.prefix(r.Credits.Code, credit.Prefix, r.Invoices.Prefix); err != nil {
		return Restore{}, err
	}

	newInv, err := invoice.NewSeries(r.Invoices.Code, r.Invoices.Prefix, inv.FY, r.Template, inv.MaxLength)
	if err != nil {
		return Restore{}, err
	}
	newCredit, err := invoice.NewSeries(r.Credits.Code, r.Credits.Prefix, inv.FY, r.Template, inv.MaxLength)
	if err != nil {
		return Restore{}, err
	}
	if err := invoice.CheckNumbering(newInv, newCredit); err != nil {
		return Restore{}, fmt.Errorf("the new series: %w", err)
	}

	keys := map[string]string{
		svcorder.SettingInvoiceSeries: r.Invoices.Code, svcorder.SettingInvoicePrefix: r.Invoices.Prefix,
		svcorder.SettingCreditSeries: r.Credits.Code, svcorder.SettingCreditPrefix: r.Credits.Prefix,
	}
	if r.TemplateReset {
		keys[svcorder.SettingInvoiceTemplate] = r.Template
	}
	for key, value := range keys {
		if err := q.SetSetting(ctx, gen.SetSettingParams{VenueID: v.ID, Key: key, Value: value, UpdatedAt: at}); err != nil {
			return Restore{}, fmt.Errorf("saving %s: %w", key, err)
		}
	}
	// Before the print queue starts on the venue brought back, so nothing
	// the dead server may have printed goes out again by itself (EO-16).
	if r.HeldJobs, err = q.HoldPrintJobsFromBefore(ctx, gen.HoldPrintJobsFromBeforeParams{
		Reason: printjob.HeldByRestore, Now: at, VenueID: v.ID,
	}); err != nil {
		return Restore{}, fmt.Errorf("holding its print jobs: %w", err)
	}
	if r.HeldJobs > 0 {
		if err := q.BumpPrintVersion(ctx, v.ID); err != nil {
			return Restore{}, fmt.Errorf("telling the tills of its held jobs: %w", err)
		}
	}
	if _, err := q.CreateRestore(ctx, gen.CreateRestoreParams{
		VenueID: v.ID, RestoredAt: at, Generation: from.Generation, BackupWrittenAt: from.Written.UTC(),
		InvoiceSeriesWas: r.InvoicesWere.Code, InvoicePrefixWas: r.InvoicesWere.Prefix, InvoiceLastNo: r.InvoicesWere.No,
		CreditSeriesWas: r.CreditsWere.Code, CreditPrefixWas: r.CreditsWere.Prefix, CreditLastNo: r.CreditsWere.No,
		InvoiceSeries: r.Invoices.Code, InvoicePrefix: r.Invoices.Prefix,
		CreditSeries: r.Credits.Code, CreditPrefix: r.Credits.Prefix,
		TemplateWas: r.TemplateWas, Template: r.Template,
	}); err != nil {
		return Restore{}, fmt.Errorf("recording the restore: %w", err)
	}
	return r, nil
}

// settingsOf is a venue's settings by key.
func settingsOf(ctx context.Context, q *gen.Queries, venueID int64) (map[string]string, error) {
	rows, err := q.SettingsForVenue(ctx, venueID)
	if err != nil {
		return nil, fmt.Errorf("reading its settings: %w", err)
	}
	out := make(map[string]string, len(rows))
	for _, r := range rows {
		out[r.Key] = r.Value
	}
	return out, nil
}

// lastNo is a series' last number, or empty where it issued none.
func lastNo(no string, err error) (string, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return no, err
}

// leadsWithPrefix reports whether a format's numbers begin with the prefix,
// before the sequence, and write the year: then two series with prefixes
// whose stems do not overlap can never write the same number.
func leadsWithPrefix(t invoice.Template) bool {
	const mark = "\x00"
	return t.UsesFY() && strings.Contains(t.Stem(mark, invoice.FinancialYear{StartYear: 2026, Rule: invoice.IndiaFY}), mark)
}

// overlap reports whether either stem begins with the other, in any case: a
// number of one could then be a number of the other.
func overlap(a, b string) bool {
	a, b = strings.ToUpper(a), strings.ToUpper(b)
	return strings.HasPrefix(a, b) || strings.HasPrefix(b, a)
}

// picker finds a new series' code and prefix at one venue.
type picker struct {
	ctx       context.Context
	q         *gen.Queries
	venueID   int64
	fy        invoice.FinancialYear
	rule      invoice.FYRule
	template  string
	maxLength int
	// avoid are the stems a new one may not overlap: the old series', whose
	// lost numbers are on paper and in no table here, and an earlier
	// restore's in the same year.
	avoid []string
	// codes are the series codes a new one may not be: the old series' and
	// those an earlier restore closed in the year, though they never counted.
	codes []string
	// skip is how many free prefixes are passed over (From.Later).
	skip int
}

// root is a code or a prefix without the digits a restore added to it: a
// second restore of SL2 takes SL3, not SL22.
func root(s, fallback string) string {
	s = strings.TrimRight(s, "0123456789")
	if s == "" {
		return fallback
	}
	return s
}

// code is a series code the venue has never counted in: the old one's
// letters and a number, within the eight characters a code may have.
func (p picker) code(was, not string) (string, error) {
	base := root(was, "S")
	for n := 2; n <= maxTries; n++ {
		suffix := strconv.Itoa(n)
		c := base
		if len(c)+len(suffix) > 8 {
			c = c[:8-len(suffix)]
		}
		c += suffix
		if c == was || c == not || slices.Contains(p.codes, c) {
			continue
		}
		used, err := p.q.SeriesCodeUsed(p.ctx, gen.SeriesCodeUsedParams{VenueID: p.venueID, Series: c})
		if err != nil {
			return "", fmt.Errorf("checking series %s: %w", c, err)
		}
		if !used {
			return c, nil
		}
	}
	return "", fmt.Errorf("no series code is free after %s", was)
}

// prefix is one in capitals whose stem no number issued at the venue begins
// with, and that overlaps neither old series' stem nor the other new one's:
// the old prefix's letters and a number, the letters cut short where the
// number would pass the profile's limit (SLC's first number
// SLC2/26-27/000001 is 17 characters, so SL2), or where a shorter stem
// overlaps nothing the longer did. It answers the series' first number as
// well. The format leads with the prefix (leadsWithPrefix), so a stem is
// never empty.
func (p picker) prefix(code, was, other string) (string, string, error) {
	base := []rune(strings.ToUpper(root(was, root(code, "S"))))
	tmpl, err := invoice.ParseTemplate(p.template)
	if err != nil {
		return "", "", err
	}
	avoid := p.avoid
	if other != "" {
		avoid = append(append([]string(nil), avoid...), tmpl.Stem(other, p.fy))
	}
	passed := 0
	for n := 2; n <= maxTries; n++ {
		suffix := strconv.Itoa(n)
		for cut := min(len(base), 8-len(suffix)); cut >= 1; cut-- {
			candidate := string(base[:cut]) + suffix
			// A prefix that is one of the series' own moves on to the next
			// number, SL2 to SL3, never to S2.
			if strings.EqualFold(candidate, was) || strings.EqualFold(candidate, other) {
				break
			}
			s, err := invoice.NewSeries(code, candidate, p.rule, p.template, p.maxLength)
			if errors.Is(err, invoice.ErrTooLong) {
				continue // shorter letters
			}
			if err != nil {
				return "", "", fmt.Errorf("a series under %s: %w", candidate, err)
			}
			first, err := s.Number(p.fy, 1)
			if errors.Is(err, invoice.ErrTooLong) {
				continue
			}
			if err != nil {
				return "", "", fmt.Errorf("the first number under %s: %w", candidate, err)
			}
			stem := tmpl.Stem(candidate, p.fy)
			if slices.ContainsFunc(avoid, func(a string) bool { return overlap(stem, a) }) {
				continue // a shorter stem may overlap nothing
			}
			used, err := p.used(stem)
			if err != nil {
				return "", "", err
			}
			if !used && passed < p.skip {
				// Free here, and a later restore's may be under it: the next.
				passed++
				break
			}
			if !used {
				return candidate, first, nil
			}
			break // issued under it once: the next number
		}
	}
	return "", "", fmt.Errorf("no prefix is free after %s", was)
}

// used reports whether an invoice or a credit note issued at the venue
// begins with stem, in any case.
func (p picker) used(stem string) (bool, error) {
	used, err := p.q.InvoiceStemUsed(p.ctx, gen.InvoiceStemUsedParams{VenueID: p.venueID, Stem: stem})
	if err != nil || used {
		return used, err
	}
	return p.q.CreditStemUsed(p.ctx, gen.CreditStemUsedParams{VenueID: p.venueID, Stem: stem})
}
