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
		ShiftID: sh.ID, Currency: v.currency, Taxes: taxes, TaxProfile: v.taxProfile, Location: v.location, Orders: orders, Staff: staff,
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
	return fmt.Sprintf("%s-z-report-%d-%s.csv", tradingDay, number, strings.ReplaceAll(string(kind), "_", "-"))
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
