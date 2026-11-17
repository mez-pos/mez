package restore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/db"
)

var (
	// ErrNoCopy is `mez go-back` beside a database with no copy from
	// before an upgrade that this mez reads.
	ErrNoCopy = errors.New("there is no copy from before an upgrade beside the database")

	// ErrNotACopy is a copy named that is not one of those beside the
	// database.
	ErrNotACopy = errors.New("that is not one of the copies from before an upgrade beside the database")

	// ErrCopyAhead is a copy at a later schema version than the database
	// in place: it is not from before an upgrade of it.
	ErrCopyAhead = errors.New("that copy is of a later version than the database in place")

	// ErrCopyTooNew is a copy of a later release's data than this mez
	// reads.
	ErrCopyTooNew = errors.New("that copy is of a later release's data than this mez reads")
)

// Issued is the documents of one kind issued after the copy was taken,
// found only in the database set aside: their numbers are not in the copy,
// so it will issue them again (ADR-342).
type Issued struct {
	Count       int
	First, Last string
}

// WentBack is what GoBack did.
type WentBack struct {
	// Copy is the copy put back, and Venue the venue in it.
	Copy  db.Copy
	Venue string
	// Aside is where the upgraded database was set aside, or "" where
	// there was none.
	Aside string
	// Kept is the copies of later versions than Copy, moved beside Aside:
	// earlier states of the data set aside, and no way back for the copy.
	Kept []string
	// Invoices and CreditNotes are those issued after the copy was taken.
	Invoices, CreditNotes Issued
	// Notes are what went right but not wholly: an owner that could not be
	// kept, a later copy that could not be moved, issued documents that
	// could not be counted.
	Notes []string
}

// ChooseCopy is the copy GoBack takes: the one named, which must be one of
// those beside the database at dbPath (by its path or its name alone), or,
// with none named, the one an unfinished upgrade was begun from, and else
// the one at the highest version this mez reads.
func ChooseCopy(dbPath, named string) (db.Copy, error) {
	copies, err := db.CopiesBeside(dbPath)
	if err != nil {
		return db.Copy{}, fmt.Errorf("restore: %w", err)
	}
	if len(copies) == 0 {
		return db.Copy{}, fmt.Errorf("restore: %w: %s", ErrNoCopy, dbPath)
	}
	if named != "" {
		bare := filepath.Base(named) == named
		if !bare {
			if abs, err := filepath.Abs(named); err == nil {
				named = abs
			}
		}
		for _, c := range copies {
			if (bare && sameName(filepath.Base(c.Path), named)) || samePath(c.Path, named) {
				return c, nil
			}
		}
		return db.Copy{}, fmt.Errorf("restore: %w: %s. `mez go-back -list` shows them", ErrNotACopy, named)
	}
	// With none named, only a copy this mez reads: one a later release
	// took of its own newer data is no way back from here.
	newest, err := db.NewestMigration()
	if err != nil {
		return db.Copy{}, fmt.Errorf("restore: %w", err)
	}
	if begun, ok := db.UpgradeBegunFrom(dbPath); ok {
		for _, c := range copies {
			if samePath(c.Path, begun) && c.Version <= newest {
				return c, nil
			}
		}
	}
	for _, c := range copies {
		if c.Version <= newest {
			return c, nil
		}
	}
	return db.Copy{}, fmt.Errorf("restore: %w that this mez reads (schema version %d or before): the copies beside %s are of a later release's data. Run go-back with that release, or name one with -copy", ErrNoCopy, newest, dbPath)
}

// sameName and samePath are whether two names, or paths, name one file as
// this system compares them: without case on Windows.
func sameName(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func samePath(a, b string) bool { return sameName(filepath.Clean(a), filepath.Clean(b)) }

// GoBack puts the copy c back in the place of the database at dbPath
// (EO-2, ADR-554). mez must not be running on it.
//
// Everything is checked before anything moves: the database in place has
// its log folded in, and the copy is written beside it whole and read
// back there, sound, at the version its name says, one this mez reads, no
// later than the database in place, and of the same venue. Then the
// upgraded database is kept under a name of its own (a second name for
// the same file, or a copy where the disk takes no second name), what was
// its own beside it is cleared, and the copy replaces it in one rename.
// So a power cut at any moment leaves a database in place, the upgraded
// one or the copy, never none, and the upgraded one is never removed.
func GoBack(ctx context.Context, dbPath string, c db.Copy, now time.Time) (WentBack, error) {
	out := WentBack{Copy: c}
	was, err := os.Stat(dbPath)
	inPlace := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return out, fmt.Errorf("restore: %w", err)
	}
	if !inPlace {
		if _, err := os.Stat(dbPath + "-wal"); err == nil {
			return out, fmt.Errorf("restore: %s is not there and its log is: put the database back, or move the log away, before going back", dbPath)
		}
	}
	newest, err := db.NewestMigration()
	if err != nil {
		return out, fmt.Errorf("restore: %w", err)
	}

	var version int64
	var venue string
	if inPlace {
		if err := NotRunning(ctx, dbPath); err != nil {
			return out, err
		}
		if err := foldInLog(ctx, dbPath); err != nil {
			return out, err
		}
		if version, venue, err = readDatabase(ctx, dbPath); err != nil {
			return out, err
		}
	}

	// The copy, written whole beside the database and read back there:
	// what is checked is what goes in.
	incoming := dbPath + ".going-back"
	if err := os.Remove(incoming); err != nil && !errors.Is(err, os.ErrNotExist) {
		return out, fmt.Errorf("restore: clearing %s, left by a go-back that did not finish: %w", incoming, err)
	}
	// A refusal takes back what was made for going back, and says what
	// stands, which changes as the steps go by.
	kept, stands := "", "Nothing was changed"
	refuse := func(err error) (WentBack, error) {
		_ = os.Remove(incoming)
		if kept != "" {
			_ = os.Remove(kept)
		}
		return WentBack{Copy: c}, fmt.Errorf("%w. %s", err, stands)
	}
	// Given the owner and permissions of the database it is to replace as
	// it is written, through its own handle (keepOwner).
	var owner os.FileInfo
	if inPlace {
		owner = was
	}
	wrote, err := copyWhole(c.Path, incoming, owner)
	if err != nil {
		return refuse(fmt.Errorf("restore: writing the copy beside the database: %w", err))
	}
	if err := soundCopy(ctx, incoming, c.Path); err != nil {
		return refuse(err)
	}
	got, copyVenue, err := readDatabase(ctx, incoming)
	switch {
	case err != nil:
		return refuse(err)
	case got != c.Version:
		return refuse(fmt.Errorf("restore: %s says schema version %d, and it is at %d: it is not what its name says", filepath.Base(c.Path), c.Version, got))
	case got > newest:
		return refuse(fmt.Errorf("restore: %w: %s is at schema version %d, and this mez reads up to %d. Put it back with the release that took it", ErrCopyTooNew, filepath.Base(c.Path), got, newest))
	case venue != "" && got > version:
		return refuse(fmt.Errorf("restore: %w: %s is at schema version %d, and the database in place at %d", ErrCopyAhead, filepath.Base(c.Path), got, version))
	case copyVenue == "":
		return refuse(fmt.Errorf("restore: %w", ErrNoVenueInBackup))
	case venue != "" && copyVenue != venue:
		return refuse(fmt.Errorf("restore: %w", ErrWrongVenue))
	}
	if out.Venue, err = venueName(ctx, incoming); err != nil {
		return refuse(err)
	}

	if inPlace {
		out.Aside = dbPath + ".upgraded-" + now.UTC().Format("20060102T150405Z")
		if err := keepAs(dbPath, out.Aside, was); err != nil {
			return refuse(fmt.Errorf("restore: keeping the upgraded database as %s: %w", out.Aside, err))
		}
		// From here the upgraded database is kept whatever happens, and a
		// refusal takes back only the second name.
		kept, stands = out.Aside, "The database in place is as it was"
		if err := syncDir(filepath.Dir(dbPath)); err != nil {
			return refuse(fmt.Errorf("restore: writing the second name to the disk: %w", err))
		}
		// Asked again, now the copy is written and as late as it can be: a
		// service set to restart may have started since the first time.
		if err := NotRunning(ctx, dbPath); err != nil {
			return refuse(err)
		}
	}
	// What was the upgraded database's own: its emptied log and index, the
	// backup's working folder, the word of an unfinished upgrade. Cleared
	// with it still in place, so a cut here leaves it whole, its backup to
	// begin a run of its own; a refusal from here says so.
	if inPlace {
		stands = "The database in place is as it was, and its backup begins a run of its own"
	} else {
		stands = "There is still no database in place"
	}
	if err := clearBeside(dbPath); err != nil {
		return refuse(err)
	}
	if err := os.Remove(db.UpgradeWord(dbPath)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return refuse(fmt.Errorf("restore: clearing %s: %w", db.UpgradeWord(dbPath), err))
	}
	// The file at that name must still be the one written and checked: in
	// a folder another account can write, it could have been changed for
	// something else since.
	if now, err := os.Lstat(incoming); err != nil || !now.Mode().IsRegular() || !os.SameFile(wrote, now) {
		return refuse(fmt.Errorf("restore: %s is not the copy written a moment ago (%v): something else writes in this folder", filepath.Base(incoming), err))
	}
	if err := os.Rename(incoming, dbPath); err != nil {
		return refuse(fmt.Errorf("restore: putting the copy in place: %w", err))
	}
	if err := syncDir(filepath.Dir(dbPath)); err != nil {
		out.Notes = append(out.Notes, fmt.Sprintf("the copy is in place, and the folder could not be written to the disk after it (%v): stop the computer only by shutting it down", err))
	}
	// Nothing of a server's may be beside the copy: one started in the
	// last moment would have left its log, which is not the copy's.
	for _, f := range []string{dbPath + "-wal", dbPath + "-shm"} {
		if _, err := os.Stat(f); err == nil {
			out.Notes = append(out.Notes, fmt.Sprintf("%s is beside the copy, and was not there a moment before: mez may have started while going back. Stop it, and run go-back again", filepath.Base(f)))
		}
	}

	if out.Aside != "" {
		out.Kept, out.Notes = keepLaterCopies(dbPath, out.Aside, c.Version, out.Notes)
		var notes []string
		out.Invoices, out.CreditNotes, notes = issuedSince(ctx, dbPath, out.Aside)
		out.Notes = append(out.Notes, notes...)
	}
	return out, nil
}

// foldInLog folds the log of the database at dbPath into it, so the
// database is one file before it is kept under another name. NotRunning
// closing as the last connection usually has; a log left with anything in
// it is folded in by a checkpoint, and refused if it cannot be.
func foldInLog(ctx context.Context, dbPath string) error {
	info, err := os.Stat(dbPath + "-wal")
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil
	case err != nil:
		return fmt.Errorf("restore: reading the database's log: %w. Nothing was changed", err)
	case info.Size() == 0:
		return nil
	}
	conn, err := sql.Open("sqlite", "file:"+dbPath+"?_pragma=busy_timeout(2000)")
	if err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	var busy, logged, folded int
	err = conn.QueryRowContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &logged, &folded)
	if err = errors.Join(err, conn.Close()); err != nil {
		return fmt.Errorf("restore: the database's log could not be folded into it: %w. Is mez still running? Nothing was changed", err)
	}
	if busy != 0 {
		return errors.New("restore: the database's log could not be folded into it: something else holds the database. Is mez still running? Nothing was changed")
	}
	if info, err := os.Stat(dbPath + "-wal"); err == nil && info.Size() > 0 {
		return fmt.Errorf("restore: the database's log still holds %d bytes after folding it in. Nothing was changed", info.Size())
	}
	return nil
}

// readDatabase is a database's schema version and its venue's public ID
// ("" for none), read as it lies: its log is folded in or it has none.
func readDatabase(ctx context.Context, path string) (version int64, venue string, err error) {
	probe, err := sql.Open("sqlite", "file:"+path+"?mode=ro&immutable=1")
	if err != nil {
		return 0, "", fmt.Errorf("restore: %s cannot be opened: %w", path, err)
	}
	defer probe.Close()
	err = probe.QueryRowContext(ctx, "SELECT coalesce(max(version_id), 0) FROM goose_db_version").Scan(&version)
	if err != nil && !strings.Contains(err.Error(), "no such table") {
		return 0, "", fmt.Errorf("restore: %s cannot be read: %w", path, err)
	}
	err = probe.QueryRowContext(ctx, "SELECT public_id FROM venues ORDER BY id LIMIT 1").Scan(&venue)
	if err != nil && !errors.Is(err, sql.ErrNoRows) && !strings.Contains(err.Error(), "no such table") {
		return 0, "", fmt.Errorf("restore: %s cannot be read: %w", path, err)
	}
	return version, venue, nil
}

// venueName is the name of the venue in the database at path.
func venueName(ctx context.Context, path string) (string, error) {
	probe, err := sql.Open("sqlite", "file:"+path+"?mode=ro&immutable=1")
	if err != nil {
		return "", fmt.Errorf("restore: %w", err)
	}
	defer probe.Close()
	var name string
	if err := probe.QueryRowContext(ctx, "SELECT name FROM venues ORDER BY id LIMIT 1").Scan(&name); err != nil {
		return "", fmt.Errorf("restore: reading the copy's venue: %w", err)
	}
	return name, nil
}

// soundCopy is whether the copy written at path reads back whole; named
// is the copy it was written from, as the owner knows it.
func soundCopy(ctx context.Context, path, named string) error {
	probe, err := sql.Open("sqlite", "file:"+path+"?mode=ro&immutable=1")
	if err != nil {
		return fmt.Errorf("restore: the copy cannot be opened: %w", err)
	}
	defer probe.Close()
	var check string
	if err := probe.QueryRowContext(ctx, "PRAGMA quick_check").Scan(&check); err != nil {
		return fmt.Errorf("restore: the copy %s cannot be read: %w. Choose another with -copy", filepath.Base(named), err)
	}
	if check != "ok" {
		return fmt.Errorf("restore: the copy %s is not sound (%s). Choose another with -copy", filepath.Base(named), check)
	}
	return nil
}

// keepAs gives the database at dbPath the name aside too: a second name
// for the same file, so nothing is written, or else a whole copy of it.
// The database stays in place under its own name.
func keepAs(dbPath, aside string, was os.FileInfo) error {
	if err := os.Link(dbPath, aside); err == nil {
		return nil
	}
	if _, err := copyWhole(dbPath, aside, was); err != nil {
		// What it began is taken back; a file that was there before is not
		// this one's to take.
		if !errors.Is(err, os.ErrExist) {
			_ = os.Remove(aside)
		}
		return err
	}
	return nil
}

// syncDir writes a directory's entries to the disk: a second name, a
// rename. Windows has no such call for a directory, and NTFS keeps its
// own journal of them.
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

// keepLaterCopies moves the copies of versions later than kept beside the
// database set aside, under its name: they are earlier states of it, and
// no way back for the copy now in place, which would otherwise take one
// for its own after its next upgrade. Nothing is removed.
func keepLaterCopies(dbPath, aside string, kept int64, notes []string) ([]string, []string) {
	copies, err := db.CopiesBeside(dbPath)
	if err != nil {
		return nil, append(notes, fmt.Sprintf("the copies of later versions could not be listed to keep with the database set aside: %v", err))
	}
	var moved []string
	for _, c := range copies {
		if c.Version <= kept {
			continue
		}
		to := aside + strings.TrimPrefix(filepath.Base(c.Path), filepath.Base(dbPath))
		if _, err := os.Lstat(to); err == nil {
			notes = append(notes, fmt.Sprintf("%s was not moved beside the database set aside: %s is there already", filepath.Base(c.Path), filepath.Base(to)))
			continue
		}
		if err := os.Rename(c.Path, to); err != nil {
			notes = append(notes, fmt.Sprintf("%s could not be moved beside the database set aside: %v", filepath.Base(c.Path), err))
			continue
		}
		moved = append(moved, to)
	}
	return moved, notes
}

// issuedSince is the invoices and credit notes in the database set aside
// that came after the copy now in place: the numbers the copy will issue
// again (ADR-342). They are told, not mended.
func issuedSince(ctx context.Context, copyPath, aside string) (invoices, credits Issued, notes []string) {
	for _, kind := range []struct {
		table, column string
		into          *Issued
	}{{"invoices", "invoice_no", &invoices}, {"credit_notes", "credit_no", &credits}} {
		got, err := issuedAfter(ctx, copyPath, aside, kind.table, kind.column)
		if err != nil {
			notes = append(notes, fmt.Sprintf("the %s issued since the copy could not be counted: %v", strings.ReplaceAll(kind.table, "_", " "), err))
			continue
		}
		*kind.into = got
	}
	return invoices, credits, notes
}

func issuedAfter(ctx context.Context, copyPath, aside, table, column string) (Issued, error) {
	var last int64
	from, err := sql.Open("sqlite", "file:"+copyPath+"?mode=ro&immutable=1")
	if err != nil {
		return Issued{}, err
	}
	err = from.QueryRowContext(ctx, "SELECT coalesce(max(id), 0) FROM "+table).Scan(&last)
	if noTable(err) {
		// A copy from before the table was: every one in the set-aside
		// database came after it.
		err, last = nil, 0
	}
	if err := errors.Join(err, from.Close()); err != nil {
		return Issued{}, err
	}
	since, err := sql.Open("sqlite", "file:"+aside+"?mode=ro&immutable=1")
	if err != nil {
		return Issued{}, err
	}
	defer since.Close()
	rows, err := since.QueryContext(ctx, "SELECT "+column+" FROM "+table+" WHERE id > ? ORDER BY id", last)
	if noTable(err) {
		return Issued{}, nil
	}
	if err != nil {
		return Issued{}, err
	}
	defer rows.Close()
	var out Issued
	for rows.Next() {
		var no string
		if err := rows.Scan(&no); err != nil {
			return Issued{}, err
		}
		if out.Count == 0 {
			out.First = no
		}
		out.Last, out.Count = no, out.Count+1
	}
	return out, rows.Err()
}

// String is the documents as a person reads them: "8, INV/26-27/000022 to
// INV/26-27/000029".
func (i Issued) String() string {
	switch i.Count {
	case 0:
		return "none"
	case 1:
		return "1, " + i.First
	}
	return strconv.Itoa(i.Count) + ", " + i.First + " to " + i.Last
}

// copyWhole writes the file at from to to, a new file, and to the disk,
// and returns what it wrote. Made new (O_EXCL), it is never a file or a
// link already at that name. With was given, it takes was's owner and
// permissions through its own handle while it is open (keepOwner): run
// with sudo, a change made by its name could be turned onto whatever a
// link put there in the moment between points at.
func copyWhole(from, to string, was os.FileInfo) (os.FileInfo, error) {
	src, err := os.Open(from)
	if err != nil {
		return nil, err
	}
	defer src.Close()
	dst, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(dst, src); err != nil {
		return nil, errors.Join(err, dst.Close())
	}
	if was != nil {
		if err := keepOwner(was, dst); err != nil {
			return nil, errors.Join(err, dst.Close())
		}
	}
	wrote, err := dst.Stat()
	if err = errors.Join(err, dst.Sync(), dst.Close()); err != nil {
		return nil, err
	}
	return wrote, nil
}

// noTable is whether err is SQLite saying a table is not there.
func noTable(err error) bool { return err != nil && strings.Contains(err.Error(), "no such table") }
