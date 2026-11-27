package backup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// WholeFile is where the last time a backup had everything is kept, in the
// data directory (ADR-557). A destination's own status knows it only since
// the server started: a venue whose USB stick came out before a restart
// would otherwise be told that every day it ever traded is at risk.
const WholeFile = "backup-whole.json"

// wholeEvery is how often a running backup's last whole copy is written
// down. The risk it feeds is counted in trading days, and the shutdown
// writes it as well.
const wholeEvery = 5 * time.Minute

// Whole is the last time a destination had everything: what a restore
// from it would bring back. Zero is never, as far as this computer knows.
type Whole struct {
	At          time.Time `json:"at"`
	Destination string    `json:"destination"`
}

// loadWhole reads the record. None is never.
func loadWhole(dataDir string) (Whole, error) {
	path := filepath.Join(dataDir, WholeFile)
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Whole{}, nil
	}
	if err != nil {
		return Whole{}, fmt.Errorf("backup: reading %s: %w", path, err)
	}
	var w Whole
	if err := json.Unmarshal(raw, &w); err != nil {
		return Whole{}, fmt.Errorf("backup: reading %s: %w", path, err)
	}
	w.At = w.At.UTC()
	return w, nil
}

// saveWhole writes the record whole, or not at all.
func saveWhole(dataDir string, w Whole) error {
	path := filepath.Join(dataDir, WholeFile)
	raw, err := json.Marshal(w)
	if err != nil {
		return fmt.Errorf("backup: writing %s: %w", path, err)
	}
	if err := writeWhole(path, append(raw, '\n')); err != nil {
		return fmt.Errorf("backup: writing %s: %w", path, err)
	}
	return nil
}

// NoteRestored writes down, for a venue just restored into dataDir, that the
// backup it came from had everything until it was last written (Phase 20
// Task 42c2, ADR-694): what no backup holds is then counted from that time,
// as it is, and not from never, which would count every day the venue ever
// traded though the backup it came from holds them. A time not known is
// never: a record left in dataDir from before is removed, being of another
// copy's backup.
func NoteRestored(dataDir string, w Whole) error {
	if w.At.IsZero() {
		path := filepath.Join(dataDir, WholeFile)
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("backup: removing %s: %w", path, err)
		}
		return nil
	}
	w.At = w.At.UTC()
	return saveWhole(dataDir, w)
}

// wholeSkew is how far past now a record may be and still be believed: a
// clock set back by more than this, after a copy was written down under
// the wrong time, would otherwise count no day at risk until that time.
const wholeSkew = 10 * time.Minute

// LastWhole is the last time a destination had everything. While the
// backup is well it is the running destination's own time, and that time
// is nothing else's: a destination that is failing may still be told a
// tick with nothing to send reached it, so its time goes on while it
// holds nothing (ADR-557). Otherwise it is the one written down, which a
// restart and a stick taken out do not take away; but not one of the
// running destination after it has lost what it had, and not one later
// than now. Zero is never, as far as this computer knows.
func (m *Manager) LastWhole() Whole {
	if m == nil {
		return Whole{}
	}
	m.mu.RLock()
	kept, running, engine := m.whole, m.running, m.engine
	m.mu.RUnlock()
	st := engine.Status()
	switch {
	case st.State == StateOK && !st.LastSyncedAt.IsZero():
		return Whole{At: st.LastSyncedAt.UTC(), Destination: running.Destination()}
	case engine.Lost() && kept.Destination == running.Destination():
		return Whole{}
	case kept.At.After(time.Now().Add(wholeSkew)):
		return Whole{}
	}
	return kept
}

// noteWhole writes down the running backup's own time while it is well,
// when it is not the one written: later as it goes on, and earlier only
// where the clock was set back. A record that cannot be written is said in
// the log and tried again at the next turn: the backup itself is not
// harmed.
func (m *Manager) noteWhole() {
	m.noting.Lock()
	defer m.noting.Unlock()
	now := m.LastWhole()
	m.mu.RLock()
	kept := m.whole
	m.mu.RUnlock()
	if now.At.IsZero() || now == kept {
		return
	}
	if err := saveWhole(m.opts.DataDir, now); err != nil {
		m.opts.Log.Warn("could not write down when the backup last had everything; the days at risk may be overcounted after a restart", "error", err)
		return
	}
	m.mu.Lock()
	m.whole = now
	m.mu.Unlock()
}

// keepNoting writes the last whole copy down every turn, until ctx ends.
func (m *Manager) keepNoting(ctx context.Context, every time.Duration, done chan<- struct{}) {
	defer close(done)
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			m.noteWhole()
		}
	}
}
