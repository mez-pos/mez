package restore

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db"
)

// Going back to a copy from before an upgrade (EO-2, ADR-554).

// aVenueWithACopy is a data directory as an upgrade leaves it: the venue's
// database, with a copy from before beside it, and a second venue's row
// added since, as a day's trade would be. With keepLog it is as a mez
// killed mid-trade leaves it: the database and its log as they stood, what
// came since in the log alone. It returns the database's path and the copy.
func aVenueWithACopy(t *testing.T, keepLog bool) (dbPath string, c db.Copy) {
	t.Helper()
	ctx := context.Background()
	dbPath = filepath.Join(t.TempDir(), db.FileName)
	live := dbPath
	if keepLog {
		live = filepath.Join(t.TempDir(), db.FileName)
	}
	d, err := db.Open(ctx, db.Options{Path: live})
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	newest, err := db.NewestMigration()
	if err != nil {
		t.Fatal(err)
	}
	addVenue(t, d, 1, "ven_A1B2C3D4", "Filter Coffee House")
	c = db.Copy{Path: copyAt(dbPath, newest, "20261117T091312Z"), Version: newest, Taken: time.Date(2026, 11, 17, 9, 13, 12, 0, time.UTC)}
	if _, err := d.Writer().ExecContext(ctx, "VACUUM INTO ?", c.Path); err != nil {
		t.Fatal(err)
	}
	addVenue(t, d, 2, "ven_SINCE001", "Opened after the upgrade")
	if keepLog {
		for _, suffix := range []string{"", "-wal"} {
			if _, err := copyWhole(live+suffix, dbPath+suffix, nil); err != nil {
				t.Fatalf("taking the database as a killed mez leaves it: %v", err)
			}
		}
	}
	if err := d.Close(ctx); err != nil {
		t.Fatal(err)
	}
	return dbPath, c
}

func copyAt(dbPath string, version int64, stamp string) string {
	return dbPath + ".before-upgrade-schema" + strconv.FormatInt(version, 10) + "-" + stamp
}

func addVenue(t *testing.T, d *db.DB, id int, publicID, name string) {
	t.Helper()
	const at = "2026-11-17 09:00:00+00:00"
	if _, err := d.Writer().ExecContext(context.Background(),
		"INSERT INTO venues (id, public_id, name, currency, timezone, created_at, updated_at) VALUES (?, ?, ?, 'INR', 'Asia/Kolkata', ?, ?)",
		id, publicID, name, at, at); err != nil {
		t.Fatal(err)
	}
}

// onFile runs statements on the database file at path, as a mez would
// have left it, and closes it with its log folded in.
func onFile(t *testing.T, path string, statements ...string) {
	t.Helper()
	conn, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for _, s := range statements {
		if _, err := conn.Exec(s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
}

// venues is the names of the venues in the database at path, its log read.
func venues(t *testing.T, path string) []string {
	t.Helper()
	conn, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	rows, err := conn.Query("SELECT name FROM venues ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		names = append(names, n)
	}
	return names
}

func there(path string) bool { _, err := os.Stat(path); return err == nil }

// TestGoingBackPutsTheCopyInPlace: the copy becomes the database; the
// upgraded one is kept whole under a name of its own, what came since
// with it even where that was in its log alone; what was its own beside
// it is cleared; the copies of later versions are kept beside it, and an
// earlier copy and the one put back stay where they were.
func TestGoingBackPutsTheCopyInPlace(t *testing.T) {
	for _, keepLog := range []bool{false, true} {
		t.Run("log kept "+strconv.FormatBool(keepLog), func(t *testing.T) {
			ctx := context.Background()
			dbPath, c := aVenueWithACopy(t, keepLog)
			if keepLog && !there(dbPath+"-wal") {
				t.Fatal("the database was closed with its log folded in; the test wants one left")
			}
			working := filepath.Join(filepath.Dir(dbPath), "."+db.FileName+"-litestream")
			if err := os.MkdirAll(filepath.Join(working, "generations"), 0o700); err != nil {
				t.Fatal(err)
			}
			for _, f := range []string{working + "-for", db.UpgradeWord(dbPath)} {
				if err := os.WriteFile(f, []byte("the upgraded database's"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			later := copyAt(dbPath, c.Version+1, "20261117T120000Z")
			earlier := copyAt(dbPath, c.Version-1, "20261001T090000Z")
			for _, f := range []string{later, earlier} {
				if err := os.WriteFile(f, []byte("another copy"), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			now := time.Date(2026, 11, 18, 8, 30, 0, 0, time.UTC)
			went, err := GoBack(ctx, dbPath, c, now)
			if err != nil {
				t.Fatalf("GoBack: %v", err)
			}
			aside := dbPath + ".upgraded-20261118T083000Z"
			if went.Aside != aside || went.Venue != "Filter Coffee House" || went.Copy != c {
				t.Errorf("went back %+v; want the upgraded one at %s", went, aside)
			}
			if got := venues(t, dbPath); strings.Join(got, ",") != "Filter Coffee House" {
				t.Errorf("in place: %v; want the copy's one venue", got)
			}
			if got := venues(t, aside); strings.Join(got, ",") != "Filter Coffee House,Opened after the upgrade" {
				t.Errorf("set aside: %v; want it whole, with what came since", got)
			}
			movedLater := aside + ".before-upgrade-schema" + strconv.FormatInt(c.Version+1, 10) + "-20261117T120000Z"
			if len(went.Kept) != 1 || went.Kept[0] != movedLater || !there(movedLater) || there(later) {
				t.Errorf("kept %v; want the later copy moved to %s", went.Kept, movedLater)
			}
			for _, gone := range []string{working, working + "-for", db.UpgradeWord(dbPath), dbPath + ".going-back", dbPath + "-shm"} {
				if there(gone) {
					t.Errorf("%s is still there", gone)
				}
			}
			if !there(c.Path) || !there(earlier) {
				t.Error("a copy was used up or moved: the one put back and an earlier one stay where they were")
			}
			d, err := db.Open(ctx, db.Options{Path: dbPath})
			if err != nil {
				t.Fatal(err)
			}
			defer d.Close(ctx)
			if err := d.Migrate(ctx); err != nil {
				t.Errorf("Migrate on the copy put back: %v", err)
			}
		})
	}
}

// TestGoingBackRefusesAndChangesNothing: each refused, the database in
// place as it was and nothing left beside it.
func TestGoingBackRefusesAndChangesNothing(t *testing.T) {
	newest, err := db.NewestMigration()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		prepare func(t *testing.T, dbPath string, c *db.Copy) func()
		is      error
		says    string
		not     string
	}{
		{"mez running on it", func(t *testing.T, dbPath string, _ *db.Copy) func() {
			d, err := db.Open(context.Background(), db.Options{Path: dbPath})
			if err != nil {
				t.Fatal(err)
			}
			return func() { _ = d.Close(context.Background()) }
		}, ErrStillRunning, "Stop it first", ""},
		{"another venue's copy", func(t *testing.T, _ string, c *db.Copy) func() {
			onFile(t, c.Path, "UPDATE venues SET public_id = 'ven_OTHER001'")
			return func() {}
		}, ErrWrongVenue, "Nothing was changed", ""},
		{"a copy not what its name says", func(t *testing.T, dbPath string, c *db.Copy) func() {
			to := copyAt(dbPath, c.Version-1, "20261117T091312Z")
			if err := os.Rename(c.Path, to); err != nil {
				t.Fatal(err)
			}
			c.Path, c.Version = to, c.Version-1
			return func() {}
		}, nil, "it is not what its name says", ""},
		{"a copy later than the database in place", func(t *testing.T, dbPath string, _ *db.Copy) func() {
			onFile(t, dbPath, "DELETE FROM goose_db_version WHERE version_id = (SELECT max(version_id) FROM goose_db_version)")
			return func() {}
		}, ErrCopyAhead, "and the database in place at " + strconv.FormatInt(newest-1, 10), ""},
		{"a later release's copy, named", func(t *testing.T, dbPath string, c *db.Copy) func() {
			onFile(t, c.Path, "INSERT INTO goose_db_version (version_id, is_applied) VALUES ("+strconv.FormatInt(newest+1, 10)+", 1)")
			to := copyAt(dbPath, newest+1, "20261117T091312Z")
			if err := os.Rename(c.Path, to); err != nil {
				t.Fatal(err)
			}
			c.Path, c.Version = to, newest+1
			return func() {}
		}, ErrCopyTooNew, "Put it back with the release that took it", "go-back"},
		{"a copy cut short", func(t *testing.T, _ string, c *db.Copy) func() {
			raw, err := os.ReadFile(c.Path)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(c.Path, raw[:len(raw)/3], 0o600); err != nil {
				t.Fatal(err)
			}
			return func() {}
		}, nil, "Choose another with -copy", ""},
		{"a step after the upgraded database is kept", func(t *testing.T, dbPath string, _ *db.Copy) func() {
			// The word of an upgrade that will not be removed: a folder
			// with something in it.
			if err := os.MkdirAll(filepath.Join(db.UpgradeWord(dbPath), "in the way"), 0o700); err != nil {
				t.Fatal(err)
			}
			return func() {}
		}, nil, "The database in place is as it was, and its backup begins a run of its own", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbPath, c := aVenueWithACopy(t, false)
			done := tt.prepare(t, dbPath, &c)
			_, err := GoBack(context.Background(), dbPath, c, time.Now())
			done()
			if err == nil {
				t.Fatal("GoBack went through; want it refused")
			}
			if tt.is != nil && !errors.Is(err, tt.is) {
				t.Errorf("err = %v, want %v", err, tt.is)
			}
			if !strings.Contains(err.Error(), tt.says) || (tt.not != "" && strings.Contains(err.Error(), tt.not)) {
				t.Errorf("err = %v, want it to say %q and not %q", err, tt.says, tt.not)
			}
			if got := venues(t, dbPath); strings.Join(got, ",") != "Filter Coffee House,Opened after the upgrade" {
				t.Errorf("the database in place holds %v; want it as it was", got)
			}
			matches, _ := filepath.Glob(dbPath + ".upgraded-*")
			if len(matches) != 0 || there(dbPath+".going-back") {
				t.Errorf("a refusal left %v, or the copy half written beside it", matches)
			}
		})
	}
}

// TestChooseCopy: the one named, by its name or its path; else the one an
// unfinished upgrade was begun from; else the highest version this mez
// reads.
func TestChooseCopy(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, db.FileName)
	write := func(name string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("a copy"), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	if _, err := ChooseCopy(dbPath, ""); !errors.Is(err, ErrNoCopy) {
		t.Errorf("none beside it: %v, want ErrNoCopy", err)
	}
	at999 := write("mez.db.before-upgrade-schema999-20261115T100000Z")
	if _, err := ChooseCopy(dbPath, ""); !errors.Is(err, ErrNoCopy) || !strings.Contains(err.Error(), "later release's data") {
		t.Errorf("only a later release's: %v, want ErrNoCopy saying so", err)
	}
	at70 := write("mez.db.before-upgrade-schema70-20261101T100000Z")
	at71 := write("mez.db.before-upgrade-schema71-20261110T100000Z")
	write("mez.db.empty-20261101T100000Z")

	tests := []struct {
		name, named, want string
		is                error
	}{
		{"the highest version this mez reads", "", at71, nil},
		{"a later release's, named", filepath.Base(at999), at999, nil},
		{"by its name", filepath.Base(at70), at70, nil},
		{"by its path", at70, at70, nil},
		{"one not there", "mez.db.before-upgrade-schema69-20261001T100000Z", "", ErrNotACopy},
		{"a file that is no copy", "mez.db.empty-20261101T100000Z", "", ErrNotACopy},
	}
	if runtime.GOOS == "windows" {
		tests = append(tests, struct {
			name, named, want string
			is                error
		}{"by its name in other case, on Windows", strings.ToUpper(filepath.Base(at70)), at70, nil})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ChooseCopy(dbPath, tt.named)
			if tt.is != nil {
				if !errors.Is(err, tt.is) {
					t.Errorf("err = %v, want %v", err, tt.is)
				}
				return
			}
			if err != nil || !samePath(got.Path, tt.want) {
				t.Errorf("chose %+v, %v; want %s", got, err, tt.want)
			}
		})
	}

	// An upgrade that stopped partway names the copy it began from.
	if err := os.WriteFile(db.UpgradeWord(dbPath), []byte(`{"from":70,"copy":"`+filepath.ToSlash(at70)+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := ChooseCopy(dbPath, ""); err != nil || !samePath(got.Path, at70) {
		t.Errorf("after an upgrade that stopped: %+v, %v; want %s", got, err, at70)
	}
}

// TestKeepAs: the database in place is kept under a second name, with its
// content, and stays in place; a name already taken is refused.
func TestKeepAs(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, db.FileName)
	if err := os.WriteFile(dbPath, []byte("the upgraded database"), 0o600); err != nil {
		t.Fatal(err)
	}
	aside := dbPath + ".upgraded-20261118T083000Z"
	if err := keepAs(dbPath, aside, nil); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{dbPath, aside} {
		if raw, err := os.ReadFile(f); err != nil || string(raw) != "the upgraded database" {
			t.Errorf("%s: %q, %v", f, raw, err)
		}
	}
	if err := keepAs(dbPath, aside, nil); err == nil {
		t.Error("kept under a name already taken")
	}
	if raw, err := os.ReadFile(aside); err != nil || string(raw) != "the upgraded database" {
		t.Errorf("the file already under that name: %q, %v; want it left as it was", raw, err)
	}
}

// TestIssuedSince: the invoices and credit notes the database set aside
// has after the copy's last, which the copy will number again.
func TestIssuedSince(t *testing.T) {
	dir := t.TempDir()
	make := func(name string, invoices, credits []string) string {
		p := filepath.Join(dir, name)
		stmts := []string{"CREATE TABLE invoices (id INTEGER PRIMARY KEY, invoice_no TEXT)", "CREATE TABLE credit_notes (id INTEGER PRIMARY KEY, credit_no TEXT)"}
		for _, no := range invoices {
			stmts = append(stmts, "INSERT INTO invoices (invoice_no) VALUES ('"+no+"')")
		}
		for _, no := range credits {
			stmts = append(stmts, "INSERT INTO credit_notes (credit_no) VALUES ('"+no+"')")
		}
		onFile(t, p, stmts...)
		return p
	}
	copyPath := make("copy", []string{"INV/1", "INV/2"}, nil)
	aside := make("aside", []string{"INV/1", "INV/2", "INV/3", "INV/4"}, []string{"CN/1"})
	invoices, credits, notes := issuedSince(context.Background(), copyPath, aside)
	if len(notes) != 0 {
		t.Fatalf("notes %v", notes)
	}
	if invoices != (Issued{Count: 2, First: "INV/3", Last: "INV/4"}) || invoices.String() != "2, INV/3 to INV/4" {
		t.Errorf("invoices %+v (%s)", invoices, invoices)
	}
	if credits != (Issued{Count: 1, First: "CN/1", Last: "CN/1"}) || credits.String() != "1, CN/1" {
		t.Errorf("credit notes %+v (%s)", credits, credits)
	}
	if (Issued{}).String() != "none" {
		t.Errorf("none: %s", Issued{})
	}
	_, _, notes = issuedSince(context.Background(), copyPath, filepath.Join(dir, "not there"))
	if len(notes) != 2 {
		t.Errorf("against nothing: notes %v, want one for each kind", notes)
	}

	// A copy from before credit notes were kept: every one after it.
	older := filepath.Join(dir, "older")
	onFile(t, older, "CREATE TABLE invoices (id INTEGER PRIMARY KEY, invoice_no TEXT)", "INSERT INTO invoices (invoice_no) VALUES ('INV/1'), ('INV/2')")
	_, credits, notes = issuedSince(context.Background(), older, aside)
	if len(notes) != 0 || credits.Count != 1 {
		t.Errorf("from a copy with no credit notes table: %+v, %v", credits, notes)
	}
}

// TestCopyWholeMakesANewFile: it never writes into, or through, what is
// already at the name it writes: a file, or a link put there to point
// elsewhere.
func TestCopyWholeMakesANewFile(t *testing.T) {
	dir := t.TempDir()
	from, target, at := filepath.Join(dir, "from"), filepath.Join(dir, "target"), filepath.Join(dir, "at")
	for f, content := range map[string]string{from: "the copy", target: "someone else's"} {
		if err := os.WriteFile(f, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(at, []byte("there first"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := copyWhole(from, at, nil); !errors.Is(err, os.ErrExist) {
		t.Errorf("over a file: %v, want it refused", err)
	}
	if raw, _ := os.ReadFile(at); string(raw) != "there first" {
		t.Errorf("the file there first now holds %q", raw)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("no links on this system for this account: %v", err)
	}
	if _, err := copyWhole(from, link, nil); !errors.Is(err, os.ErrExist) {
		t.Errorf("over a link: %v, want it refused", err)
	}
	if raw, _ := os.ReadFile(target); string(raw) != "someone else's" {
		t.Errorf("the file the link points at now holds %q", raw)
	}
}
