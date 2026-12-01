package shift

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/export"
	"github.com/mez-pos/mez/internal/domain/tax"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// ErrExportNotFound means no such export file at this venue.
var ErrExportNotFound = errors.New("no such export at this venue")

// ExportKind is which file an export is.
type ExportKind string

// The files a close writes.
const (
	ExportTaxRegister ExportKind = "tax_register"
	ExportTally       ExportKind = "tally"
	ExportSales       ExportKind = "sales"
)

// ExportKinds is every kind, for the generated vocabulary.
func ExportKinds() []ExportKind { return []ExportKind{ExportTaxRegister, ExportTally, ExportSales} }

// ExportFile is a stored export, without its contents.
type ExportFile struct {
	ID        int64      `json:"id"`
	Kind      ExportKind `json:"kind"`
	Filename  string     `json:"filename"`
	Size      int64      `json:"size"` // bytes
	CreatedAt time.Time  `json:"created_at"`
}

// ExportBody is a stored export and its contents, CSV text.
type ExportBody struct {
	ExportFile
	ShiftID int64  `json:"shift_id"`
	Text    string `json:"text"`
}

// writeExportsFrom builds a closing shift's files and stores them, in the
// closing transaction (ADR-104): a closed shift always has them, and a
// shift whose files cannot be written does not close. It takes the venue's
// taxes and the shift's orders already read (ADR-372), and number, the
// Z-report the close issued.
func writeExportsFrom(ctx context.Context, q *gen.Queries, venueID int64, sh Shift, number int64, v venue, now time.Time, taxes order.Taxes, orders [][]shift.StampedEvent) error {
	// The day's sales names who opened each bill (EC-14, ADR-551): everyone
	// who has worked at the venue, as the Z-report reads them.
	people, err := q.StaffNamesForVenue(ctx, venueID)
	if err != nil {
		return fmt.Errorf("the exports for %s: reading the staff names: %w", sh.PublicID, err)
	}
	staff := make(map[int64]string, len(people))
	for _, p := range people {
		staff[p.ID] = p.Name
	}
	files, err := export.Build(export.Input{
		ShiftID: sh.ID, ZReport: number, Currency: v.currency, Taxes: taxes, TaxProfile: v.taxProfile, Location: v.location, Orders: orders, Staff: staff,
	})
	if err != nil {
		return fmt.Errorf("the exports for %s: %w", sh.PublicID, err)
	}
	for _, f := range []struct {
		kind  ExportKind
		table export.Table
	}{{ExportTaxRegister, files.Register}, {ExportTally, files.Tally}, {ExportSales, files.Sales}} {
		body, err := f.table.CSV()
		if err != nil {
			return fmt.Errorf("writing the %s file: %w", f.kind, err)
		}
		err = q.CreateExport(ctx, gen.CreateExportParams{
			ShiftID: sh.ID, Kind: string(f.kind), Filename: filename(sh.TradingDay, number, f.kind), Body: string(body), CreatedAt: now,
		})
		if err != nil {
			return fmt.Errorf("storing the %s file: %w", f.kind, err)
		}
	}
	return nil
}

// filename is what the file is saved as: the trading day first, so a
// folder of them sorts by day, then the Z-report its shift closed with, as
// every screen names the shift, never its shf_ id (BO-22):
// "2026-09-28-z-report-12-tax-register.csv". A file stored before keeps
// the name it was stored with.
func filename(tradingDay string, number int64, kind ExportKind) string {
	return fmt.Sprintf("%s-z-report-%d-%s.csv", tradingDay, number, fileStem(kind))
}

// fileStem is what a kind of file is called in its name. The ledger file
// is named for what it is, its debit and credit lines by ledger, and not
// for Tally, which does not open it as it stands: an accountant maps its
// columns in Tally's import (EB-16, Phase 20 Task 48d, ADR-673). Its kind
// stays "tally" in the database and the API.
func fileStem(kind ExportKind) string {
	if kind == ExportTally {
		return "ledger-entries"
	}
	return strings.ReplaceAll(string(kind), "_", "-")
}

// Exports lists a shift's export files.
func (s *Service) Exports(ctx context.Context, venueID, shiftID int64) ([]ExportFile, error) {
	q := s.db.Queries()
	if _, err := shiftAt(ctx, q, venueID, shiftID); err != nil {
		return nil, err
	}
	rows, err := q.ExportsForShift(ctx, shiftID)
	if err != nil {
		return nil, fmt.Errorf("listing shift %d's exports: %w", shiftID, err)
	}
	out := make([]ExportFile, len(rows))
	for i, r := range rows {
		out[i] = ExportFile{ID: r.ID, Kind: ExportKind(r.Kind), Filename: r.Filename, Size: r.Size.Int64, CreatedAt: r.CreatedAt.UTC()}
	}
	return out, nil
}

// Export is one export file and its contents; another venue's is not found.
func (s *Service) Export(ctx context.Context, venueID, id int64) (ExportBody, error) {
	row, err := s.db.Queries().ExportByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && row.VenueID != venueID) {
		return ExportBody{}, fmt.Errorf("%w: %d", ErrExportNotFound, id)
	}
	if err != nil {
		return ExportBody{}, fmt.Errorf("reading export %d: %w", id, err)
	}
	return ExportBody{
		ExportFile: ExportFile{ID: row.ID, Kind: ExportKind(row.Kind), Filename: row.Filename, Size: int64(len(row.Body)), CreatedAt: row.CreatedAt.UTC()},
		ShiftID:    row.ShiftID,
		Text:       row.Body,
	}, nil
}

// ErrInvalidMonth is a month that is not one: "2026-11" is.
var ErrInvalidMonth = errors.New("not a month")

// MonthExport is a file built for a month, not stored: its name and text.
type MonthExport struct {
	Month    string `json:"month"`
	Filename string `json:"filename"`
	Text     string `json:"text"`
}

// MonthRegister is the venue's tax register for a calendar month on its
// clock (EB-16, Phase 20 Task 48c, ADR-672): every invoice and credit
// note issued in it, whatever shift issued them, as a shift's register
// has them, built now from the orders. A bill invoiced at 1:30 AM on the
// 1st is the new month's, as its invoice date says, though its shift's
// trading day is the month before. month is "2026-11".
func (s *Service) MonthRegister(ctx context.Context, venueID int64, month string) (MonthExport, error) {
	in, err := s.monthInput(ctx, venueID, month)
	if err != nil {
		return MonthExport{}, err
	}
	t, err := export.Register(in)
	if err != nil {
		return MonthExport{}, fmt.Errorf("%s's tax register: %w", month, err)
	}
	body, err := t.CSV()
	if err != nil {
		return MonthExport{}, fmt.Errorf("writing %s's tax register: %w", month, err)
	}
	return MonthExport{Month: month, Filename: month + "-tax-register.csv", Text: string(body)}, nil
}

// MonthHSN is a calendar month's HSN summary, GSTR-1's Table 12, built when
// asked from the same documents as its tax register (Phase 20 Task 40a,
// ADR-680). A venue not under regular GST has none (export.ErrNotGST).
func (s *Service) MonthHSN(ctx context.Context, venueID int64, month string) (MonthExport, error) {
	if err := s.filesGSTR1(ctx, venueID, month); err != nil {
		return MonthExport{}, err
	}
	in, err := s.monthInput(ctx, venueID, month)
	if err != nil {
		return MonthExport{}, err
	}
	t, err := export.HSNSummary(in)
	if err != nil {
		return MonthExport{}, fmt.Errorf("%s's HSN summary: %w", month, err)
	}
	body, err := t.CSV()
	if err != nil {
		return MonthExport{}, fmt.Errorf("writing %s's HSN summary: %w", month, err)
	}
	return MonthExport{Month: month, Filename: month + "-hsn-summary.csv", Text: string(body)}, nil
}

// monthInput is a calendar month on the venue's clock as an export's input:
// every order with an invoice or a credit note issued in it.
func (s *Service) monthInput(ctx context.Context, venueID int64, month string) (export.Input, error) {
	start, err := time.Parse("2006-01", month)
	if err != nil || start.Year() < 2000 {
		return export.Input{}, fmt.Errorf("%w: %q", ErrInvalidMonth, month)
	}
	q := s.db.Queries()
	v, err := venueOf(ctx, q, venueID)
	if err != nil {
		return export.Input{}, err
	}
	taxes, err := svcorder.VenueTaxes(ctx, q, venueID)
	if err != nil {
		return export.Input{}, err
	}
	from := time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, v.location)
	to := from.AddDate(0, 1, 0)
	rows, err := q.OrderEventsDocumentedBetween(ctx, gen.OrderEventsDocumentedBetweenParams{VenueID: venueID, FromAt: from.UTC(), ToAt: to.UTC()})
	if err != nil {
		return export.Input{}, fmt.Errorf("reading %s's invoices: %w", month, err)
	}
	same := make([]gen.OrderEventsTouchingShiftRow, len(rows))
	for i, r := range rows {
		same[i] = gen.OrderEventsTouchingShiftRow(r)
	}
	orders, err := streams(same)
	if err != nil {
		return export.Input{}, err
	}
	return export.Input{
		Currency: v.currency, Taxes: taxes, TaxProfile: v.taxProfile, Location: v.location, Orders: orders, From: from, To: to,
	}, nil
}

// MonthB2C is a calendar month's B2C summary, GSTR-1's Table 7 (Phase 20
// Task 40b, ADR-681), from the same documents as its tax register.
func (s *Service) MonthB2C(ctx context.Context, venueID int64, month string) (MonthExport, error) {
	if err := s.filesGSTR1(ctx, venueID, month); err != nil {
		return MonthExport{}, err
	}
	in, err := s.monthInput(ctx, venueID, month)
	if err != nil {
		return MonthExport{}, err
	}
	t, err := export.B2CSummary(in)
	if err != nil {
		return MonthExport{}, fmt.Errorf("%s's B2C summary: %w", month, err)
	}
	body, err := t.CSV()
	if err != nil {
		return MonthExport{}, fmt.Errorf("writing %s's B2C summary: %w", month, err)
	}
	return MonthExport{Month: month, Filename: month + "-b2c-summary.csv", Text: string(body)}, nil
}

// filesGSTR1 refuses a GSTR-1 summary before the month's orders are read: a
// month that is not one first, as everywhere, then a venue that files no
// GSTR-1 (export.ErrNotGST, ADR-680).
func (s *Service) filesGSTR1(ctx context.Context, venueID int64, month string) error {
	if start, err := time.Parse("2006-01", month); err != nil || start.Year() < 2000 {
		return fmt.Errorf("%w: %q", ErrInvalidMonth, month)
	}
	v, err := venueOf(ctx, s.db.Queries(), venueID)
	if err != nil {
		return err
	}
	if v.taxProfile != tax.CodeGST {
		return fmt.Errorf("%w: %q", export.ErrNotGST, v.taxProfile)
	}
	return nil
}
