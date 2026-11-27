package restore

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestTheWordThatSeriesAreOwed (ADR-688): left, read back, and removed; a
// word that cannot be read is still a venue that owes its series.
func TestTheWordThatSeriesAreOwed(t *testing.T) {
	dir := t.TempDir()
	if owed, err := SeriesOwedIn(dir); err != nil || owed != nil {
		t.Fatalf("no word: %+v, %v", owed, err)
	}
	written := time.Date(2026, 11, 20, 11, 59, 0, 0, time.UTC)
	if err := OweSeries(dir, SeriesOwed{Generation: "5f2c9a1b3d4e6f70", Written: written, Later: 2}); err != nil {
		t.Fatal(err)
	}
	owed, err := SeriesOwedIn(dir)
	if err != nil || owed == nil || owed.Generation != "5f2c9a1b3d4e6f70" || !owed.Written.Equal(written) || owed.Later != 2 {
		t.Fatalf("read back %+v, %v", owed, err)
	}
	if err := SeriesStarted(dir); err != nil {
		t.Fatal(err)
	}
	if owed, err := SeriesOwedIn(dir); err != nil || owed != nil {
		t.Errorf("after the series started: %+v, %v", owed, err)
	}
	if err := SeriesStarted(dir); err != nil {
		t.Errorf("removing word that is not there: %v", err)
	}

	if err := os.WriteFile(filepath.Join(dir, SeriesFile), []byte("half a fil"), 0o600); err != nil {
		t.Fatal(err)
	}
	if owed, err := SeriesOwedIn(dir); err != nil || owed == nil || owed.Generation != "" {
		t.Errorf("a word that cannot be read: %+v, %v; want owed, from an unknown backup", owed, err)
	}
}

// TestAnAdoptedRestoreOwesWhatItCounted (Phase 20 Task 42c1): a staged
// restore's count of the generations begun after its own reaches the word the
// start that adopts it leaves, so the series it starts pass over as many.
func TestAnAdoptedRestoreOwesWhatItCounted(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mez.db"+StagedSuffix), []byte("a staged database"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeWhole(filepath.Join(dir, PendingFile), []byte(`{"venue_id":"ven_1","venue_name":"Saffron Lane Cafe","staged_at":"2026-11-27T10:00:00Z","generation":"20261127T102206Z-3975d9","later":1}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := Adopt(context.Background(), dir, time.Now()); err != nil {
		t.Fatal(err)
	}
	owed, err := SeriesOwedIn(dir)
	if err != nil || owed == nil || owed.Generation != "20261127T102206Z-3975d9" || owed.Later != 1 {
		t.Errorf("owed %+v, %v; want the generation and one begun after it", owed, err)
	}
}
