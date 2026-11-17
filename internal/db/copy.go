package db

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pressly/goose/v3"
)

// A copy of the venue's database is taken beside it before any migration
// is applied (EO-2, ADR-553), so an upgrade that goes badly has a way back:
// mez.db.before-upgrade-schema71-20261117T091312Z is the database as it
// stood at schema version 71, taken at that time (UTC). One copy is kept
// for each of the copiesKept highest versions: versions only go up, so in
// the ordinary way they are the last copiesKept upgrades, and a clock set
// wrong on a venue's PC does not choose which goes.
const (
	copyMarker = ".before-upgrade-schema"
	copyStamp  = "20060102T150405Z"
	copiesKept = 3

	// upgradingSuffix names the file that says an upgrade began, and from
	// which copy, until it is done.
	upgradingSuffix = ".upgrading"
)

// beforeUpgrade is a copy of the database from before an upgrade.
type beforeUpgrade struct {
	path    string
	version int64
	taken   time.Time
}

// copyName is where a copy of the database at path, at version, taken at,
// is written.
func copyName(path string, version int64, at time.Time) string {
	return path + copyMarker + strconv.FormatInt(version, 10) + "-" + at.UTC().Format(copyStamp)
}

// copiesOf lists the copies beside the database at path, the highest
// version first and the newest first within one. A file whose name does
// not read as one is not one, and is left alone.
func copiesOf(path string) ([]beforeUpgrade, error) {
	dir, base := filepath.Split(path)
	entries, err := os.ReadDir(filepath.Clean(dir))
	if err != nil {
		return nil, fmt.Errorf("db: listing the copies beside %s: %w", path, err)
	}
	prefix := base + copyMarker
	var copies []beforeUpgrade
	for _, entry := range entries {
		rest, ok := strings.CutPrefix(entry.Name(), prefix)
		if !ok || !entry.Type().IsRegular() {
			continue
		}
		number, stamp, ok := strings.Cut(rest, "-")
		if !ok {
			continue
		}
		version, err := strconv.ParseInt(number, 10, 64)
		if err != nil || version < 0 {
			continue
		}
		taken, err := time.Parse(copyStamp, stamp)
		if err != nil {
			continue
		}
		copies = append(copies, beforeUpgrade{path: filepath.Join(dir, entry.Name()), version: version, taken: taken})
	}
	slices.SortFunc(copies, func(a, b beforeUpgrade) int {
		return cmp.Or(cmp.Compare(b.version, a.version), b.taken.Compare(a.taken), strings.Compare(b.path, a.path))
	})
	return copies, nil
}

// copyFor is the copy beside the database that a mez reading up to newest
// can open, the highest version it reads, or "" where there is none.
func (d *DB) copyFor(newest int64) string {
	copies, err := copiesOf(d.path)
	if err != nil {
		d.log.Warn("db: looking for a copy from before the upgrade", "error", err)
		return ""
	}
	for _, c := range copies {
		if c.version <= newest {
			return c.path
		}
	}
	return ""
}

// holdsAVenue is whether the database has a venue in it. One with none (a
// new install, or a setup never finished) has nothing a copy would keep:
// the wizard makes the venue, and everything else hangs from it.
func (d *DB) holdsAVenue(ctx context.Context) (bool, error) {
	var tables int
	err := d.read.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema WHERE type = 'table' AND name = 'venues'").Scan(&tables)
	if err != nil || tables == 0 {
		return false, err
	}
	var held bool
	if err := d.read.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM venues)").Scan(&held); err != nil {
		return false, err
	}
	return held, nil
}

// copyBefore takes a copy of the database at version beside it, before a
// migration is applied, and returns where. The copy is one consistent
// snapshot (VACUUM INTO, which reads the write-ahead log as well), written
// to the disk, and read back sound at that version before anything is
// migrated: a copy that would not open is no way back. Then the copies
// are pruned, the one just taken kept whatever its name says.
func (d *DB) copyBefore(ctx context.Context, version int64) (string, error) {
	to := copyName(d.path, version, d.now())
	if _, err := os.Lstat(to); err == nil {
		return "", fmt.Errorf("%s is already there", to)
	}
	if _, err := d.write.ExecContext(ctx, "VACUUM INTO ?", to); err != nil {
		// What it began is not a copy, and is not left to be taken for one.
		_ = os.Remove(to)
		return "", err
	}
	if err := checkCopy(ctx, to, version); err != nil {
		_ = os.Remove(to)
		return "", err
	}
	d.prune(to)
	return to, nil
}

// versionQuery is the schema version as goose reads it (its sqlite3
// dialect's latest version): the highest recorded.
const versionQuery = "SELECT coalesce(max(version_id), 0) FROM goose_db_version"

// checkCopy writes the copy at path to the disk and reads it back: sound,
// and at version.
func checkCopy(ctx context.Context, path string, version int64) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	if err := errors.Join(f.Sync(), f.Close(), syncDir(filepath.Dir(path))); err != nil {
		return fmt.Errorf("writing the copy to the disk: %w", err)
	}
	probe, err := sql.Open(driverName, "file:"+path+"?mode=ro")
	if err != nil {
		return err
	}
	defer probe.Close()
	var check string
	if err := probe.QueryRowContext(ctx, "PRAGMA quick_check").Scan(&check); err != nil {
		return fmt.Errorf("reading the copy back: %w", err)
	}
	if check != "ok" {
		return fmt.Errorf("the copy reads back unsound: %s", check)
	}
	var at int64
	if err := probe.QueryRowContext(ctx, versionQuery).Scan(&at); err != nil {
		return fmt.Errorf("reading the copy's schema version: %w", err)
	}
	if at != version {
		return fmt.Errorf("the copy reads back at schema version %d, not %d", at, version)
	}
	return nil
}

// syncDir writes a directory's entries to the disk, so a new file in it
// survives a power cut. Windows has no such call for a directory, and
// keeps the entry with the file's own.
func syncDir(dir string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	f, err := os.Open(dir)
	if err != nil {
		return err
	}
	return errors.Join(f.Sync(), f.Close())
}

// prune keeps the newest copy at each of the copiesKept highest versions
// and removes the rest, always keeping the copy at keep, the one just
// taken: another at its version is older than it whatever the clock said.
// One that cannot be removed is said and left: it costs disk, not data.
func (d *DB) prune(keep string) {
	copies, err := copiesOf(d.path)
	if err != nil {
		d.log.Warn("db: the older copies from before an upgrade could not be listed to tidy away", "error", err)
		return
	}
	kept := map[int64]bool{}
	for _, c := range copies {
		if c.path == keep {
			kept[c.version] = true
		}
	}
	for _, c := range copies {
		switch {
		case c.path == keep:
			continue
		case !kept[c.version] && len(kept) < copiesKept:
			kept[c.version] = true
			continue
		}
		if err := os.Remove(c.path); err != nil {
			d.log.Warn("db: an older copy from before an upgrade could not be removed", "copy", c.path, "error", err)
			continue
		}
		d.log.Info("an older copy from before an upgrade was removed", "copy", c.path, "kept", copiesKept)
	}
}

// upgrading is the word left beside the database while an upgrade is under
// way: the version it began from and the copy taken then. An upgrade that
// stops partway leaves it, so the next try knows the copy from before the
// whole upgrade, not one of the data upgraded part of the way.
type upgrading struct {
	From int64  `json:"from"`
	Copy string `json:"copy"`
}

// begunEarlier is the copy an earlier try of this upgrade was begun from,
// where it stopped partway past version from and its copy is still there.
func (d *DB) begunEarlier(before int64) (upgrading, bool) {
	raw, err := os.ReadFile(d.path + upgradingSuffix)
	if errors.Is(err, os.ErrNotExist) {
		return upgrading{}, false
	}
	var u upgrading
	if err == nil {
		err = json.Unmarshal(raw, &u)
	}
	if err != nil {
		d.log.Warn("db: the word left by an earlier upgrade cannot be read, and a copy is taken afresh", "error", err)
		return upgrading{}, false
	}
	if u.From >= before || u.Copy == "" {
		// Not partway: nothing of it applied, or the venue went back to a
		// copy since. A copy is taken afresh.
		return upgrading{}, false
	}
	if _, err := os.Stat(u.Copy); err != nil {
		d.log.Warn("db: the copy an earlier upgrade was begun from is not there", "copy", u.Copy, "error", err)
		return upgrading{}, false
	}
	return u, true
}

// leaveWord writes the word an upgrade leaves while it is under way. It
// only sharpens the words of a later failure, so one that cannot be
// written is said and the upgrade goes on.
func (d *DB) leaveWord(u upgrading) {
	raw, err := json.Marshal(u)
	if err == nil {
		err = os.WriteFile(d.path+upgradingSuffix, raw, 0o600)
	}
	if err != nil {
		d.log.Warn("db: the word that an upgrade is under way could not be left beside the database", "error", err)
	}
}

// upgraded clears the word an upgrade left, now that it is done.
func (d *DB) upgraded() {
	if err := os.Remove(d.path + upgradingSuffix); err != nil && !errors.Is(err, os.ErrNotExist) {
		d.log.Warn("db: the word an upgrade left could not be cleared", "error", err)
	}
}

// settle puts the writer back as a migration that failed partway may have
// left it: 00058 runs outside goose's transaction, turning foreign keys off
// and opening one of its own, and a failure inside that leaves both. The
// writer is one connection for life, so it is what the caller reads after.
func (d *DB) settle(ctx context.Context) {
	if _, err := d.write.ExecContext(ctx, "ROLLBACK"); err != nil && !strings.Contains(err.Error(), "no transaction is active") {
		d.log.Warn("db: undoing what a failed migration left open", "error", err)
	}
	if _, err := d.write.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err != nil {
		d.log.Warn("db: turning foreign keys back on after a failed migration", "error", err)
	}
}

// CopyError is an upgrade that did not begin, because the copy that must
// come before it could not be taken (ADR-553). Nothing is changed.
type CopyError struct {
	// Version is the database's schema version, as it stays.
	Version int64
	// Path is the database's file, and Size the size of it and its log in
	// bytes: about what a copy needs.
	Path string
	Size int64
	Err  error
}

func (e *CopyError) Error() string {
	return fmt.Sprintf("db: this venue's data was not upgraded, because a copy of it could not be taken first: %v. "+
		"Nothing is changed, and this mez will not upgrade data it has no copy of. If the disk is full, free %s beside %s "+
		"and start mez again; or install the mez you had (schema version %d)", e.Err, megabytes(e.Size), e.Path, e.Version)
}

func (e *CopyError) Unwrap() error { return e.Err }

// megabytes is a size for a person: "about 12 MB".
func megabytes(n int64) string {
	const mb = 1 << 20
	if n < mb {
		return "a little space"
	}
	return "about " + strconv.FormatInt((n+mb/2)/mb, 10) + " MB"
}

// MigrationError is an upgrade that stopped partway (ADR-553): the
// migrations before Failed were applied, Failed and those after it were
// not, each whole or not at all.
type MigrationError struct {
	// From is the version this try began at, Reached the version it
	// stopped at, Failed the migration that failed and Newest the newest
	// this binary carries. Migrations are numbered with no gaps, so From+1
	// to Reached were applied.
	From, Reached, Failed, Newest int64
	// Copy is the copy from before the upgrade (a try before this one's,
	// where an earlier try stopped partway), or "" where none was taken (a
	// database with no venue in it).
	Copy string
	Err  error
}

func (e *MigrationError) Error() string {
	applied := "no migration was applied"
	switch {
	case e.Reached == e.From+1:
		applied = fmt.Sprintf("migration %d was applied", e.Reached)
	case e.Reached > e.From:
		applied = fmt.Sprintf("migrations %d to %d were applied", e.From+1, e.Reached)
	}
	notApplied := fmt.Sprintf("%d was not", e.Failed)
	if e.Failed < e.Newest {
		notApplied = fmt.Sprintf("%d and after were not", e.Failed)
	}
	back := "Send this to whoever supports your mez: a release that mends the migration carries on from here"
	if e.Copy != "" {
		back = "To go back to the mez you had, run `mez go-back`: it puts back the copy taken before the upgrade, " + e.Copy +
			", and sets this data aside; then install the mez you had. Or send this to whoever supports your mez: a release that mends the migration carries on from here"
	}
	return fmt.Sprintf("db: the upgrade of this venue's data stopped at migration %d of %d (%v): %s, and %s. "+
		"Each is applied whole or not at all, so the failed one left nothing, and no sale, bill or payment is lost. "+
		"This mez will not start on data upgraded part of the way. %s",
		e.Failed, e.Newest, e.Err, applied, notApplied, back)
}

func (e *MigrationError) Unwrap() error { return e.Err }

// failedUpgrade is the error for an Up that failed, from the version
// before, with the copy from before the upgrade (or "").
func failedUpgrade(err error, from, newest int64, taken string) error {
	var partial *goose.PartialError
	if !errors.As(err, &partial) || partial.Failed == nil || partial.Failed.Source == nil {
		if taken != "" {
			return fmt.Errorf("db: applying migrations (a copy from before is at %s): %w", taken, err)
		}
		return fmt.Errorf("db: applying migrations: %w", err)
	}
	reached := from
	for _, r := range partial.Applied {
		if r != nil && r.Source != nil {
			reached = max(reached, r.Source.Version)
		}
	}
	return &MigrationError{From: from, Reached: reached, Failed: partial.Failed.Source.Version, Newest: newest, Copy: taken, Err: partial.Err}
}

// Copy is a copy of the database from before an upgrade, for `mez go-back`
// (ADR-554): where it is, the schema version it stood at, and when it was
// taken, as its name says.
type Copy struct {
	Path    string
	Version int64
	Taken   time.Time
}

// CopiesBeside lists the copies from before an upgrade beside the database
// at dbPath, the highest version first and the newest first within one.
func CopiesBeside(dbPath string) ([]Copy, error) {
	copies, err := copiesOf(dbPath)
	if err != nil {
		return nil, err
	}
	out := make([]Copy, 0, len(copies))
	for _, c := range copies {
		out = append(out, Copy{Path: c.path, Version: c.version, Taken: c.taken})
	}
	return out, nil
}

// UpgradeWord is the file an upgrade under way leaves beside the database
// at dbPath, until it is done.
func UpgradeWord(dbPath string) string { return dbPath + upgradingSuffix }

// UpgradeBegunFrom is the copy an upgrade that has not finished was begun
// from, as the word it left says, where that copy is still there.
func UpgradeBegunFrom(dbPath string) (string, bool) {
	raw, err := os.ReadFile(UpgradeWord(dbPath))
	if err != nil {
		return "", false
	}
	var u upgrading
	if err := json.Unmarshal(raw, &u); err != nil || u.Copy == "" {
		return "", false
	}
	if _, err := os.Stat(u.Copy); err != nil {
		return "", false
	}
	return u.Copy, true
}
