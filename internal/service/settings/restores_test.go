package settings

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/service/restored"
)

// restoreAt restores the database at a moment, from a backup whose time is
// not known.
func restoreAt(t *testing.T, d *db.DB, at time.Time) {
	t.Helper()
	if _, err := restored.NewSeries(context.Background(), d, at, restored.From{}); err != nil {
		t.Fatal(err)
	}
}

// TestWhatTheBackOfficeSaysOfARestore (ADR-690): the restored cafe's
// restore as the back office reads it, the old series' last numbers and
// the new ones; read once, its first reading stands; another venue's, or
// one that is not, is no restore.
func TestWhatTheBackOfficeSaysOfARestore(t *testing.T) {
	s, d := restoredCafe(t)
	ctx := context.Background()
	list, err := s.Restores(ctx, 1)
	if err != nil || len(list) != 1 {
		t.Fatalf("%+v, %v", list, err)
	}
	r := list[0]
	if !r.RestoredAt.Equal(now) || !r.BackupWrittenAt.Equal(now.Add(-time.Minute)) || r.ReadAt != nil || r.TemplateReset {
		t.Errorf("the restore: %+v", r)
	}
	want := RestoredSeries{ClosedSeries: "SLC", ClosedPrefix: "SLC", LastNo: "SLC/26-27/000003", LostFrom: "SLC/26-27/000004", Series: "SLC2", Prefix: "SL2"}
	if r.Invoices != want {
		t.Errorf("invoices: %+v, want %+v", r.Invoices, want)
	}
	if want := (RestoredSeries{ClosedSeries: "CN", ClosedPrefix: "CN", LostFrom: "CN/26-27/000001", Series: "CN2", Prefix: "CN2"}); r.Credits != want {
		t.Errorf("credit notes: %+v, want %+v", r.Credits, want)
	}
	// The closed series are free again on 1 April 2027, at midnight in Bengaluru.
	if want := time.Date(2027, 3, 31, 18, 30, 0, 0, time.UTC); !r.OpenAgain.Equal(want) {
		t.Errorf("open again %v, want %v", r.OpenAgain, want)
	}

	if err := s.MarkRestoreRead(ctx, 1, r.ID); err != nil {
		t.Fatal(err)
	}
	later, err := New(Options{DB: d, Clock: clockAt(now.Add(time.Hour))})
	if err != nil {
		t.Fatal(err)
	}
	if err := later.MarkRestoreRead(ctx, 1, r.ID); err != nil {
		t.Fatalf("read again: %v", err)
	}
	list, err = s.Restores(ctx, 1)
	if err != nil || list[0].ReadAt == nil || !list[0].ReadAt.Equal(now) {
		t.Errorf("read: %+v, %v", list, err)
	}
	for _, c := range []struct {
		venue, id int64
	}{{2, r.ID}, {1, r.ID + 1}} {
		if err := s.MarkRestoreRead(ctx, c.venue, c.id); !errors.Is(err, ErrNoRestore) {
			t.Errorf("venue %d, restore %d: %v", c.venue, c.id, err)
		}
	}
}

// TestARestoreThatResetTheFormatSaysSo: a venue numbering with the
// sequence first is given the default format, and the back office says
// which.
func TestARestoreThatResetTheFormatSaysSo(t *testing.T) {
	s, d := newService(t)
	ctx := context.Background()
	if _, err := d.Writer().ExecContext(ctx, `INSERT INTO settings (venue_id, key, value, updated_at) VALUES (1, 'invoice.template', '{seq:06d}/{prefix}/{fy:short}', ?)`, now); err != nil {
		t.Fatal(err)
	}
	restoreAt(t, d, now)
	list, err := s.Restores(ctx, 1)
	if err != nil || len(list) != 1 || !list[0].TemplateReset || list[0].Template != "{prefix}/{fy:short}/{seq:06d}" || !list[0].BackupWrittenAt.IsZero() {
		t.Fatalf("%+v, %v", list, err)
	}
}
