package restore

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// SeriesFile, in the data directory, says the venue there was brought back
// from its backup and has still to start its new invoice and credit-note
// series (ADR-688). It is written before the restored database is put in
// place and removed once the series are started, so a start or a `mez
// restore` cut short in between leaves it, and the next start starts them:
// a venue restored never sells on from the old series, whose next numbers
// may be on bills printed before the failure.
const SeriesFile = "restore-series.json"

// SeriesOwed is what SeriesFile holds: the backup the venue came from, for
// the restore's record, and how many at its destination were begun after it,
// whose series the new ones pass over (restored.From.Later).
type SeriesOwed struct {
	Generation string    `json:"generation,omitempty"`
	Written    time.Time `json:"written,omitzero"`
	Later      int       `json:"later,omitempty"`
}

// OweSeries leaves word that the venue in dataDir is to start new series.
func OweSeries(dataDir string, owed SeriesOwed) error {
	raw, err := json.MarshalIndent(owed, "", "  ")
	if err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	if err := writeWhole(filepath.Join(dataDir, SeriesFile), append(raw, '\n')); err != nil {
		return fmt.Errorf("restore: leaving word that the venue owes new series: %w", err)
	}
	return nil
}

// SeriesOwedIn is the word OweSeries left, or nil where there is none. A
// word that cannot be read as one is still a venue that owes its series:
// the backup it came from is unknown, and nothing else.
func SeriesOwedIn(dataDir string) (*SeriesOwed, error) {
	raw, err := os.ReadFile(filepath.Join(dataDir, SeriesFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("restore: reading %s: %w", SeriesFile, err)
	}
	var owed SeriesOwed
	if err := json.Unmarshal(raw, &owed); err != nil {
		return &SeriesOwed{}, nil
	}
	return &owed, nil
}

// SeriesStarted removes the word: the venue's new series are started.
func SeriesStarted(dataDir string) error {
	if err := os.Remove(filepath.Join(dataDir, SeriesFile)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("restore: removing %s: %w", SeriesFile, err)
	}
	return nil
}
