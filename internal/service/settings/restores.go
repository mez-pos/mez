package settings

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/service/restored"
)

// ErrNoRestore is a restore the venue has no record of.
var ErrNoRestore = errors.New("no such restore")

// RestoredSeries is one series a restore closed, and the one it started in
// its place (ADR-688).
type RestoredSeries struct {
	// ClosedSeries and ClosedPrefix are the series the backup left, closed.
	ClosedSeries string
	ClosedPrefix string
	// LastNo is its last number in the backup. Empty where it had issued
	// none.
	LastNo string
	// LostFrom is where the numbers that may be on paper, printed before the
	// failure, begin: its next number in the restore's financial year.
	// LostEarlier is its last number in a year before, where it had issued
	// none in the restore's year: they may run on from it too (restored.Lost).
	LostFrom    string
	LostEarlier string
	// Series and Prefix are the series started in its place.
	Series string
	Prefix string
}

// Restore is one time the venue was brought back from its backup, as the
// back office tells it (Phase 20 Task 42a2b, ADR-690).
type Restore struct {
	ID         int64
	RestoredAt time.Time
	// BackupWrittenAt is when the backup was last written; zero where it
	// is not known.
	BackupWrittenAt time.Time
	Invoices        RestoredSeries
	Credits         RestoredSeries
	// TemplateReset: the number format was set to Template, the default, as
	// the old one could not tell a new number from an old.
	TemplateReset bool
	Template      string
	// OpenAgain is when the closed series may be used again: the first
	// moment of the financial year after the restore's (ADR-689).
	OpenAgain time.Time
	// ReadAt is when someone at the venue read it; nil until then.
	ReadAt *time.Time
}

// Restores is every restore of the venue, the latest first.
func (s *Service) Restores(ctx context.Context, venueID int64) ([]Restore, error) {
	q := s.db.Queries()
	rows, err := q.RestoresForVenue(ctx, venueID)
	if err != nil {
		return nil, fmt.Errorf("reading the restores of venue %d: %w", venueID, err)
	}
	out := make([]Restore, 0, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	v, _, err := rawVenue(ctx, q, venueID)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		x := restoreOf(r)
		inv, credit, openAgain, err := restored.Paper(ctx, q, v, r)
		if err != nil {
			return nil, err
		}
		x.Invoices.LostFrom, x.Invoices.LostEarlier = inv.From, inv.Earlier
		x.Credits.LostFrom, x.Credits.LostEarlier = credit.From, credit.Earlier
		x.OpenAgain = openAgain.UTC() // as every time the API sends
		out = append(out, x)
	}
	return out, nil
}

// restoreOf is one row as the back office tells it.
func restoreOf(r gen.RestoresForVenueRow) Restore {
	out := Restore{
		ID: r.ID, RestoredAt: r.RestoredAt,
		Invoices: RestoredSeries{
			ClosedSeries: r.InvoiceSeriesWas, ClosedPrefix: r.InvoicePrefixWas, LastNo: r.InvoiceLastNo,
			Series: r.InvoiceSeries, Prefix: r.InvoicePrefix,
		},
		Credits: RestoredSeries{
			ClosedSeries: r.CreditSeriesWas, ClosedPrefix: r.CreditPrefixWas, LastNo: r.CreditLastNo,
			Series: r.CreditSeries, Prefix: r.CreditPrefix,
		},
		// A restore keeps the format unless it could not tell the series apart.
		TemplateReset: r.Template != r.TemplateWas,
		Template:      r.Template,
	}
	if !r.BackupWrittenAt.IsZero() {
		out.BackupWrittenAt = r.BackupWrittenAt
	}
	if r.ReadAt.Valid {
		at := r.ReadAt.Time
		out.ReadAt = &at
	}
	return out
}

// MarkRestoreRead records that someone at the venue has read that it was
// restored, and when: the first reading stands. ErrNoRestore where the venue
// has no such restore.
func (s *Service) MarkRestoreRead(ctx context.Context, venueID, id int64) error {
	now := s.clock.Now().UTC()
	return s.db.WriteTx(ctx, func(q *gen.Queries) error {
		n, err := q.MarkRestoreRead(ctx, gen.MarkRestoreReadParams{
			ReadAt: sql.NullTime{Time: now, Valid: true}, ID: id, VenueID: venueID,
		})
		if err != nil {
			return fmt.Errorf("marking restore %d read: %w", id, err)
		}
		if n == 0 {
			return ErrNoRestore
		}
		return nil
	})
}
