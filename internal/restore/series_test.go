package restore

import (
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
	if err := OweSeries(dir, SeriesOwed{Generation: "5f2c9a1b3d4e6f70", Written: written}); err != nil {
		t.Fatal(err)
	}
	owed, err := SeriesOwedIn(dir)
	if err != nil || owed == nil || owed.Generation != "5f2c9a1b3d4e6f70" || !owed.Written.Equal(written) {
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
