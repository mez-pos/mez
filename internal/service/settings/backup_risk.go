package settings

import (
	"context"
	"fmt"
	"time"

	"github.com/mez-pos/mez/internal/backup"
	"github.com/mez-pos/mez/internal/db/gen"
)

// BackupRisk is what no backup holds (ADR-557): the trading days with a
// bill opened or changed, and the invoices issued, since the last time a
// backup had everything. It is the venue's to know at every device: the
// owner's warning says it, and the till's close of day names it to whoever
// closes, who may not read the backup's settings.
type BackupRisk struct {
	// State is the running backup's, and Cause why it is failing while it
	// is (ADR-660): the word alone, which says nothing of where the backup
	// goes, so whoever closes the day may be told what they can do.
	State backup.State
	Cause backup.Cause
	// LastWhole is when a backup last had everything, and where; a zero
	// At is never, as far as this computer knows.
	LastWhole backup.Whole
	// Days and Invoices are what came since. Both are zero while the
	// backup is well: it sends what changes as it changes.
	Days     int64
	Invoices int64
}

// riskMargin is how much earlier than a copy's time the count begins. A
// write waits at most its busy timeout to be made, five seconds; a minute
// over-counts only a day whose last bill was in the minute before the copy.
const riskMargin = time.Minute

// BackupRisk counts what no backup holds.
func (s *Service) BackupRisk(ctx context.Context, venueID int64) (BackupRisk, error) {
	if s.backups == nil {
		return BackupRisk{}, ErrNoBackups
	}
	st := s.backups.Status()
	risk := BackupRisk{State: st.State, Cause: st.Cause, LastWhole: s.backups.LastWhole()}
	if risk.State == backup.StateOK {
		return risk, nil
	}
	// Never is the zero time, before any bill. A time is taken a margin
	// early: a bill is stamped before it is written, and one stamped just
	// before the copy may have been written just after it.
	since := risk.LastWhole.At.UTC()
	if !since.IsZero() {
		since = since.Add(-riskMargin)
	}
	q := s.db.Queries()
	days, err := q.TradingDaysChangedSince(ctx, gen.TradingDaysChangedSinceParams{VenueID: venueID, Since: since})
	if err != nil {
		return BackupRisk{}, fmt.Errorf("settings: counting the days no backup holds: %w", err)
	}
	invoices, err := q.InvoicesIssuedSince(ctx, gen.InvoicesIssuedSinceParams{VenueID: venueID, Since: since})
	if err != nil {
		return BackupRisk{}, fmt.Errorf("settings: counting the invoices no backup holds: %w", err)
	}
	risk.Days, risk.Invoices = days, invoices
	return risk, nil
}
