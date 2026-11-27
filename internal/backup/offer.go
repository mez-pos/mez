package backup

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

// OfferFile, in the data directory, is the destination a venue was restored
// from, kept by `mez restore` to be offered on the Backup page (Phase 20 Task
// 42c2, ADR-694). It is never backed up to by itself: ADR-278's reason
// stands, a copy restored to look at last week must not begin a newer backup
// at the venue's own destination while the venue still trades. Not
// backup.json, then, which is a backup turned on; and not in the database,
// whose every backup would carry a bucket's secret.
const OfferFile = "backup-offered.json"

// Offer is a destination kept to be offered: where the venue was restored
// from, with what it takes to write there (a bucket's secret too, so that it
// is not typed again), and when.
type Offer struct {
	Config     Config    `json:"config"`
	RestoredAt time.Time `json:"restored_at"`
}

// LogValue is what a log line says of an offer: where and when, never the
// key.
func (o Offer) LogValue() slog.Value {
	return slog.GroupValue(slog.String("destination", o.Config.Destination()), slog.Time("restored_at", o.RestoredAt))
}

// SaveOffer keeps the destination a venue in dataDir was restored from,
// tidied as a saved one is (Config.Tidy). It is checked against dataDir as
// backup.json is, and written whole, readable by its owner only where modes
// mean something: it may hold a secret.
func SaveOffer(dataDir string, o Offer) error {
	o.Config = o.Config.Tidy()
	if !o.Config.Enabled() {
		return fmt.Errorf("backup: %w: an offer names no destination", ErrInvalidConfig)
	}
	if err := o.Config.Validate(dataDir); err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	o.RestoredAt = o.RestoredAt.UTC()
	path := filepath.Join(dataDir, OfferFile)
	raw, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		return fmt.Errorf("backup: writing %s: %w", path, err)
	}
	if err := writeWhole(path, append(raw, '\n')); err != nil {
		return fmt.Errorf("backup: writing %s: %w", path, err)
	}
	return nil
}

// LoadOffer reads the destination kept in dataDir to be offered, and says
// whether there is one. One that cannot be read, or would not be a
// destination for this directory, is an error and no offer: it is an offer,
// and a venue is not stopped for one it cannot make.
func LoadOffer(dataDir string) (Offer, bool, error) {
	path := filepath.Join(dataDir, OfferFile)
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Offer{}, false, nil
	}
	if err != nil {
		return Offer{}, false, fmt.Errorf("backup: reading %s: %w", path, err)
	}
	var o Offer
	if err := json.Unmarshal(raw, &o); err != nil {
		return Offer{}, false, fmt.Errorf("backup: %s: %w: %w", path, ErrInvalidConfig, err)
	}
	o.Config = o.Config.Tidy()
	if !o.Config.Enabled() {
		return Offer{}, false, fmt.Errorf("backup: %s: %w: it names no destination", path, ErrInvalidConfig)
	}
	if err := o.Config.Validate(dataDir); err != nil {
		return Offer{}, false, fmt.Errorf("backup: %s: %w", path, err)
	}
	o.RestoredAt = o.RestoredAt.UTC()
	return o, true, nil
}

// DropOffer removes the offer kept in dataDir, if there is one.
func DropOffer(dataDir string) error {
	path := filepath.Join(dataDir, OfferFile)
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("backup: removing %s: %w", path, err)
	}
	return nil
}
