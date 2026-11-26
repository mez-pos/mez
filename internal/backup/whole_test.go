package backup_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/backup"
)

// TestTheLastWholeCopyOutlivesARestart: when a backup last had everything
// is written down, so that a restart with the USB stick out still knows
// it, and the days at risk are counted from it and not from the first day
// the venue traded (ADR-557).
func TestTheLastWholeCopyOutlivesARestart(t *testing.T) {
	ctx := context.Background()
	m := newManaged(t, venue{dataDir: t.TempDir()}, false)
	if got := m.manager.LastWhole(); !got.At.IsZero() {
		t.Fatalf("LastWhole with nothing ever backed up = %+v, want never", got)
	}
	to := folderAt(t, "stick")
	if _, err := m.manager.Set(ctx, to); err != nil {
		t.Fatal(err)
	}
	sell(t, m.database, 1, 5)
	if err := m.manager.BackUpNow(ctx); err != nil {
		t.Fatal(err)
	}
	whole := m.manager.LastWhole()
	if whole.At.IsZero() || whole.Destination != to.Destination() {
		t.Fatalf("LastWhole after a copy = %+v, want now, to %s", whole, to.Destination())
	}

	// Stopped, it is written down, after the last copy, which the stop
	// itself makes: no earlier than the copy above.
	if err := m.manager.Close(ctx); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(m.dataDir, backup.WholeFile))
	if err != nil {
		t.Fatalf("the record after a stop: %v", err)
	}
	var kept backup.Whole
	if err := json.Unmarshal(raw, &kept); err != nil || kept.At.Before(whole.At) || kept.Destination != whole.Destination {
		t.Fatalf("the record holds %s (%v), want no earlier than %+v", raw, err, whole)
	}
	whole = kept

	// The stick taken out, and the server started again: it is still
	// known, before the backup has even started. A file where the folder
	// was is a path no backup can write to, as a drive that is gone is.
	if err := os.RemoveAll(to.Folder); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to.Folder, []byte("not the stick"), 0o600); err != nil {
		t.Fatal(err)
	}
	again, err := backup.NewManager(backup.ManagerOptions{DataDir: m.dataDir, DBPath: m.dbPath(), Log: testLog(t), ProbeEvery: 100 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	if got := again.LastWhole(); !got.At.Equal(whole.At) || got.Destination != whole.Destination {
		t.Errorf("LastWhole after a restart = %+v, want %+v", got, whole)
	}

	// Started with the stick out, it fails, and the copy on the stick is
	// still the one counted from; stopped, it writes nothing over it.
	if err := again.Start(ctx); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(15 * time.Second)
	for again.Status().State != backup.StateFailing {
		if time.Now().After(deadline) {
			t.Fatalf("the backup with its stick out is %+v, want failing", again.Status())
		}
		time.Sleep(50 * time.Millisecond)
	}
	if got := again.LastWhole(); !got.At.Equal(whole.At) {
		t.Errorf("LastWhole with the stick out = %+v, want the copy on it, %+v", got, whole)
	}
	if err := again.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if after, _ := os.ReadFile(filepath.Join(m.dataDir, backup.WholeFile)); string(after) != string(raw) {
		t.Errorf("the record after a stop with the stick out is %s, want it as it was, %s", after, raw)
	}
}

// TestALostDestinationHoldsNothing: a destination that has lost what it
// had is no copy of anything, though Litestream counts a tick with nothing
// to send as reaching it, and its time goes on.
func TestALostDestinationHoldsNothing(t *testing.T) {
	backup.HurryLitestream(t)
	ctx := context.Background()
	to := folderAt(t, "usb")
	v := venue{dataDir: t.TempDir(), cfg: to}
	if err := backup.SaveConfig(v.dataDir, to); err != nil {
		t.Fatal(err)
	}
	// Not started again by itself, as off Windows: it stays lost.
	m := newManagedWith(t, v, false, 20*time.Millisecond)
	sell(t, m.database, 1, 30)
	if err := m.manager.BackUpNow(ctx); err != nil {
		t.Fatal(err)
	}
	if m.manager.LastWhole().At.IsZero() {
		t.Fatal("LastWhole after a copy is never")
	}
	time.Sleep(700 * time.Millisecond)

	// A blank stick in its place.
	deadline := time.Now().Add(10 * time.Second)
	for os.RemoveAll(to.Folder) != nil {
		if time.Now().After(deadline) {
			t.Fatal("could not empty the destination")
		}
		time.Sleep(20 * time.Millisecond)
	}
	sell(t, m.database, 31, 30)
	deadline = time.Now().Add(30 * time.Second)
	for !m.manager.LastWhole().At.IsZero() {
		if time.Now().After(deadline) {
			t.Fatalf("a destination that lost what it had is still counted as holding it: LastWhole %+v, status %+v", m.manager.LastWhole(), m.manager.Status())
		}
		time.Sleep(50 * time.Millisecond)
	}
	// And it says so in a word a screen can act on (ADR-660).
	if got := m.manager.Status(); got.State != backup.StateFailing || got.Cause != backup.CauseLost {
		t.Errorf("status %+v, want failing with the cause %q", got, backup.CauseLost)
	}
}

// TestARecordFromAClockSetAheadIsNotBelieved: a copy written down under a
// clock running a year fast would count no day at risk for a year.
func TestARecordFromAClockSetAheadIsNotBelieved(t *testing.T) {
	tests := []struct {
		name     string
		at       time.Time
		believed bool
	}{
		{"a year ahead", time.Now().AddDate(1, 0, 0), false},
		{"a minute ahead, as two clocks may be", time.Now().Add(time.Minute), true},
		{"an hour ago", time.Now().Add(-time.Hour), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			raw, _ := json.Marshal(backup.Whole{At: tt.at.UTC(), Destination: `E:\mez`})
			if err := os.WriteFile(filepath.Join(dir, backup.WholeFile), raw, 0o600); err != nil {
				t.Fatal(err)
			}
			m, err := backup.NewManager(backup.ManagerOptions{DataDir: dir, DBPath: filepath.Join(dir, "mez.db"), Log: testLog(t)})
			if err != nil {
				t.Fatal(err)
			}
			got := m.LastWhole()
			if believed := !got.At.IsZero(); believed != tt.believed {
				t.Errorf("LastWhole of a record %s = %+v, want believed %v", tt.name, got, tt.believed)
			}
		})
	}
}

// TestTheLastWholeCopyIsWrittenWhileItRuns: a power cut gives no stop to
// write it down in, so it is written as the backup runs.
func TestTheLastWholeCopyIsWrittenWhileItRuns(t *testing.T) {
	ctx := context.Background()
	v := venue{dataDir: t.TempDir()}
	to := folderAt(t, "disk")
	if err := backup.SaveConfig(v.dataDir, to); err != nil {
		t.Fatal(err)
	}
	m := newManagedEvery(t, v, 20*time.Millisecond)
	sell(t, m.database, 1, 3)
	if err := m.manager.BackUpNow(ctx); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		raw, err := os.ReadFile(filepath.Join(v.dataDir, backup.WholeFile))
		var kept backup.Whole
		if err == nil && json.Unmarshal(raw, &kept) == nil && !kept.At.IsZero() {
			if kept.Destination != to.Destination() || kept.At.After(time.Now()) {
				t.Errorf("the record written as it runs is %+v, want a time before now, to %s", kept, to.Destination())
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the record was never written while the backup ran: %v", err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// TestARecordThatCannotBeReadCostsNothingButTheCount: a damaged record is
// taken as never, and the server starts.
func TestARecordThatCannotBeReadCostsNothingButTheCount(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, backup.WholeFile), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := backup.NewManager(backup.ManagerOptions{DataDir: dir, DBPath: filepath.Join(dir, "mez.db"), Log: testLog(t)})
	if err != nil {
		t.Fatalf("NewManager with a damaged record: %v", err)
	}
	if got := m.LastWhole(); !got.At.IsZero() {
		t.Errorf("LastWhole with a damaged record = %+v, want never", got)
	}
}
