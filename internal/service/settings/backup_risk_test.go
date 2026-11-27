package settings

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/backup"
)

// riskBackups is a backup in a given state that last had everything at a
// given time.
type riskBackups struct {
	state backup.State
	whole backup.Whole
	// cause is why it is failing, where it is.
	cause backup.Cause
}

func (b riskBackups) Config() backup.Config                            { return backup.Config{} }
func (b riskBackups) Status() backup.Status                            { return backup.Status{State: b.state, Cause: b.cause} }
func (b riskBackups) SyncInterval() time.Duration                      { return 0 }
func (b riskBackups) RestartNeeded() bool                              { return false }
func (b riskBackups) BackUpNow(context.Context) error                  { return nil }
func (b riskBackups) LastWhole() backup.Whole                          { return b.whole }
func (b riskBackups) Places(context.Context) ([]backup.Place, error)   { return nil, nil }
func (b riskBackups) DataDir() string                                  { return "" }
func (b riskBackups) Set(context.Context, backup.Config) (bool, error) { return false, nil }
func (b riskBackups) Offered() (backup.Offer, bool)                    { return backup.Offer{}, false }

// TestTheDaysNoBackupHolds: the trading days with a bill opened or changed,
// and the invoices issued, since a backup last had everything; all of
// them where none ever has; none while it is well (ADR-557).
func TestTheDaysNoBackupHolds(t *testing.T) {
	ctx := context.Background()
	s, d := newService(t)
	at := func(day int, hour int) time.Time { return time.Date(2026, 11, day, hour, 0, 0, 0, time.UTC) }
	// Three trading days of bills, two on the 12th; one from before bills
	// kept their trading day, counted by its date; and one changed on the
	// 14th though opened on the 13th.
	bills := []struct {
		id, day         string
		opened, updated time.Time
		number          int
	}{
		{"ord_RISK0001", "2026-11-12", at(12, 9), at(12, 9), 1},
		{"ord_RISK0002", "2026-11-12", at(12, 10), at(12, 10), 2},
		{"ord_RISK0003", "2026-11-13", at(13, 9), at(14, 8), 1},
		{"ord_RISK0004", "2026-11-14", at(14, 9), at(14, 9), 1},
		{"ord_RISK0005", "", at(10, 9), at(10, 9), 0},
	}
	for _, b := range bills {
		if _, err := d.Writer().ExecContext(ctx,
			`INSERT INTO orders (public_id, venue_id, channel, status, last_seq, opened_at, updated_at, trading_day, day_number)
			 VALUES (?, 1, 'counter', 'closed', 1, ?, ?, ?, ?)`, b.id, b.opened, b.updated, b.day, b.number); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.Writer().ExecContext(ctx, `INSERT INTO invoice_series (venue_id, series, fy_start, last_seq) VALUES (1, 'INV', 2026, 3)`); err != nil {
		t.Fatal(err)
	}
	for i, issued := range []time.Time{at(12, 9), at(13, 9), at(14, 9)} {
		if _, err := d.Writer().ExecContext(ctx,
			`INSERT INTO invoices (venue_id, order_id, series, fy_start, seq, invoice_no, issued_at) VALUES (1, ?, 'INV', 2026, ?, ?, ?)`,
			i+1, i+1, "INV/26-27/00000"+string(rune('1'+i)), issued); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name           string
		backups        riskBackups
		days, invoices int64
	}{
		{"never backed up: every day", riskBackups{state: backup.StateOff}, 4, 3},
		// The 13th is at risk as well: its bill was paid on the 14th.
		{"failing since the 13th at noon", riskBackups{state: backup.StateFailing, whole: backup.Whole{At: at(13, 12), Destination: "E:\\mez"}}, 2, 1},
		{"off since the 12th at noon", riskBackups{state: backup.StateOff, whole: backup.Whole{At: at(12, 12)}}, 2, 2},
		{"starting, never whole", riskBackups{state: backup.StateStarting}, 4, 3},
		// Stamped before it was written: a bill in the minute before the
		// copy may have been written after it, and is counted.
		{"a bill in the minute before the copy", riskBackups{state: backup.StateFailing, whole: backup.Whole{At: at(14, 9).Add(30 * time.Second)}}, 1, 1},
		{"a copy over a minute after the last bill", riskBackups{state: backup.StateFailing, whole: backup.Whole{At: at(14, 9).Add(61 * time.Second)}}, 0, 0},
		{"well: nothing at risk", riskBackups{state: backup.StateOK, whole: backup.Whole{At: at(10, 0)}}, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s.backups = tt.backups
			got, err := s.BackupRisk(ctx, 1)
			if err != nil {
				t.Fatal(err)
			}
			if got.Days != tt.days || got.Invoices != tt.invoices || got.State != tt.backups.state || got.LastWhole != tt.backups.whole {
				t.Errorf("BackupRisk = %+v, want %d days and %d invoices, as %s since %v", got, tt.days, tt.invoices, tt.backups.state, tt.backups.whole.At)
			}
		})
	}

	s.backups = nil
	if _, err := s.BackupRisk(ctx, 1); !errors.Is(err, ErrNoBackups) {
		t.Errorf("BackupRisk with no backup built in: %v, want ErrNoBackups", err)
	}
}

// TestTheRiskSaysWhyTheBackupFails (ADR-660): the cause goes with the risk,
// so the till's close can say what whoever closes can do; none while the
// backup is well.
func TestTheRiskSaysWhyTheBackupFails(t *testing.T) {
	ctx := context.Background()
	s, _ := newService(t)
	s.backups = riskBackups{state: backup.StateFailing, cause: backup.CauseFull}
	if risk, err := s.BackupRisk(ctx, 1); err != nil || risk.State != backup.StateFailing || risk.Cause != backup.CauseFull {
		t.Errorf("failing for want of room: %+v, %v", risk, err)
	}
	s.backups = riskBackups{state: backup.StateOK}
	if risk, err := s.BackupRisk(ctx, 1); err != nil || risk.Cause != backup.CauseNone {
		t.Errorf("a backup that is well: %+v, %v", risk, err)
	}
}
