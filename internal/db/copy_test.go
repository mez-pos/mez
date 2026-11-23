package db

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// A copy before migrating, and the words when an upgrade fails (EO-2,
// ADR-553).

// atVersion is a database at path migrated only as far as version, as an
// older release left it, with a venue in it when venue is true.
func atVersion(t *testing.T, path string, version int64, venue bool) *DB {
	t.Helper()
	d := openAs(t, path, "")
	provider, err := d.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(context.Background(), version); err != nil {
		t.Fatalf("migrating to %d: %v", version, err)
	}
	if venue {
		seedVenue(t, d)
	}
	return d
}

// copiesBeside is the copies beside the database at path, as prune orders
// them: the highest version first.
func copiesBeside(t *testing.T, path string) []string {
	t.Helper()
	copies, err := copiesOf(path)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, c := range copies {
		paths = append(paths, c.path)
	}
	return paths
}

// fileAt writes a stand-in file at path.
func fileAt(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// newest is NewestMigration, for a test.
func newest(t *testing.T) int64 {
	t.Helper()
	n, err := NewestMigration()
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// says fails the test for each of want that got does not say.
func says(t *testing.T, got error, want ...string) {
	t.Helper()
	for _, s := range want {
		if got == nil || !strings.Contains(got.Error(), s) {
			t.Errorf("the words are %q; want %q", got, s)
		}
	}
}

func num(v int64) string { return strconv.FormatInt(v, 10) }

// TestACopyIsTakenBeforeAnUpgrade: a database with a venue, an older
// release's schema, is copied beside itself before it is migrated: a
// sound database at the version it was, with the venue in it, named by
// that version and the time. Once the upgrade is done, the word it left
// is cleared.
func TestACopyIsTakenBeforeAnUpgrade(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), FileName)
	top := newest(t)
	atVersion(t, path, top-1, true)

	var logs bytes.Buffer
	d := openAs(t, path, "v0.2.1", &logs)
	at := time.Date(2026, 11, 17, 9, 13, 12, 0, time.UTC)
	d.now = func() time.Time { return at }
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	want := path + ".before-upgrade-schema" + num(top-1) + "-20261117T091312Z"
	if got := copiesBeside(t, path); len(got) != 1 || got[0] != want {
		t.Fatalf("copies %v, want %s", got, want)
	}
	if err := checkCopy(ctx, want, top-1); err != nil {
		t.Errorf("the copy: %v", err)
	}
	var venue string
	if err := openAs(t, want, "").Reader().QueryRowContext(ctx, "SELECT name FROM venues").Scan(&venue); err != nil || venue != "Filter Coffee House" {
		t.Errorf("the copy's venue: %q, %v", venue, err)
	}
	if v, err := d.Version(ctx); err != nil || v != top {
		t.Errorf("the database after: version %d, %v; want %d", v, err, top)
	}
	if !strings.Contains(logs.String(), "a copy of the database was taken before upgrading it") {
		t.Errorf("the log does not say a copy was taken:\n%s", logs.String())
	}
	if _, err := os.Stat(path + upgradingSuffix); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the word of an upgrade under way is still there after it: %v", err)
	}
}

// TestNoCopyWhereThereIsNothingToKeep: a new database, one never set up,
// one already at this release's version, and the mirror's own copy of a
// backup are migrated with no copy taken.
func TestNoCopyWhereThereIsNothingToKeep(t *testing.T) {
	top := newest(t)
	tests := []struct {
		name    string
		prepare func(t *testing.T, path string)
		noCopy  bool
	}{
		{"a new database", func(*testing.T, string) {}, false},
		{"an older one with no venue", func(t *testing.T, path string) { atVersion(t, path, top-1, false) }, false},
		{"a venue already at this version", func(t *testing.T, path string) { atVersion(t, path, top, true) }, false},
		{"the mirror's copy of a backup", func(t *testing.T, path string) { atVersion(t, path, top-1, true) }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), FileName)
			tt.prepare(t, path)
			d, err := Open(context.Background(), Options{Path: path, NoCopy: tt.noCopy})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = d.Close(context.Background()) })
			if err := d.Migrate(context.Background()); err != nil {
				t.Fatalf("Migrate: %v", err)
			}
			if got := copiesBeside(t, path); len(got) != 0 {
				t.Errorf("copies %v, want none", got)
			}
		})
	}
}

// TestWhichCopiesAreKept: one copy at each of the three highest versions,
// the one just taken always among them, whatever the clock says. A file
// beside the database not named as a copy is left alone.
func TestWhichCopiesAreKept(t *testing.T) {
	top := newest(t)
	when := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name   string
		before []beforeUpgrade // versions and times of the copies there already
		now    time.Time
		kept   []int64 // the versions kept after, the highest first
		gone   []int   // which of before are removed
	}{
		{"three earlier upgrades, and a fourth", []beforeUpgrade{
			{version: 60, taken: when}, {version: 61, taken: when.Add(time.Hour)}, {version: 62, taken: when.Add(2 * time.Hour)},
		}, when.AddDate(0, 0, 16), []int64{top - 1, 62, 61}, []int{0}},
		{"a clock set back: the new copy is kept all the same", []beforeUpgrade{
			{version: 60, taken: when}, {version: 61, taken: when}, {version: 62, taken: when},
		}, when.AddDate(-3, 0, 0), []int64{top - 1, 62, 61}, []int{0}},
		{"a copy far in the future does not hold its place", []beforeUpgrade{
			{version: 60, taken: when.AddDate(10, 0, 0)}, {version: 61, taken: when}, {version: 62, taken: when},
		}, when.AddDate(0, 0, 16), []int64{top - 1, 62, 61}, []int{0}},
		{"an earlier copy at the same version gives way to the new one", []beforeUpgrade{
			{version: top - 1, taken: when.AddDate(1, 0, 0)}, {version: 62, taken: when},
		}, when, []int64{top - 1, 62}, []int{0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), FileName)
			atVersion(t, path, top-1, true)
			var there []string
			for _, c := range tt.before {
				p := copyName(path, c.version, c.taken)
				fileAt(t, p, "an earlier copy")
				there = append(there, p)
			}
			others := []string{path + ".before-upgrade-schemaX-20261101T100000Z", path + ".before-upgrade-schema61-yesterday",
				copyName(path, 61, when) + "-wal", path + ".empty-20261101T100000Z"}
			for _, p := range others {
				fileAt(t, p, "not a copy")
			}
			if err := os.Mkdir(copyName(path, 59, when), 0o700); err != nil {
				t.Fatal(err)
			}

			d := openAs(t, path, "")
			d.now = func() time.Time { return tt.now }
			if err := d.Migrate(context.Background()); err != nil {
				t.Fatalf("Migrate: %v", err)
			}
			copies, err := copiesOf(path)
			if err != nil {
				t.Fatal(err)
			}
			var kept []int64
			for _, c := range copies {
				kept = append(kept, c.version)
			}
			if !slices.Equal(kept, tt.kept) || copies[0].path != copyName(path, top-1, tt.now) {
				t.Errorf("kept %v (%v), want %v with the new one first", kept, copiesBeside(t, path), tt.kept)
			}
			for _, i := range tt.gone {
				if _, err := os.Stat(there[i]); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("%s: %v; want it removed", there[i], err)
				}
			}
			for _, p := range append(others, copyName(path, 59, when)) {
				if _, err := os.Stat(p); err != nil {
					t.Errorf("%s: %v; it is not a copy, and is left alone", p, err)
				}
			}
		})
	}
}

// TestACopyThatCannotBeTakenStopsTheUpgrade: no copy, no upgrade. The
// database stays at its version, nothing beside it is overwritten, and
// the words give the cause first, then that nothing is changed and what
// to do.
func TestACopyThatCannotBeTakenStopsTheUpgrade(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), FileName)
	top := newest(t)
	atVersion(t, path, top-1, true)
	at := time.Date(2026, 11, 17, 9, 13, 12, 0, time.UTC)
	there := copyName(path, top-1, at)
	fileAt(t, there, "a file already where the copy would go")

	d := openAs(t, path, "")
	d.now = func() time.Time { return at }
	err := d.Migrate(ctx)
	var refused *CopyError
	if !errors.As(err, &refused) {
		t.Fatalf("Migrate: %v; want a *CopyError", err)
	}
	says(t, err,
		"db: this venue's data was not upgraded, because a copy of it could not be taken first: "+there+" is already there. ",
		"Nothing is changed, and this mez will not upgrade data it has no copy of.",
		"If the disk is full, free about ", " MB beside "+path+" and start mez again",
		"or install the mez you had (schema version "+num(top-1)+")")
	if v, err := d.Version(ctx); err != nil || v != top-1 {
		t.Errorf("the database after: version %d, %v; want it left at %d", v, err, top-1)
	}
	if raw, err := os.ReadFile(there); err != nil || string(raw) != "a file already where the copy would go" {
		t.Errorf("the file where the copy would go: %q, %v; want it as it was", raw, err)
	}
}

// TestAFailedMigrationSaysWhatWasNotChanged: an upgrade that stops partway
// says which migrations were applied and which were not, that no sale was
// lost, and where the copy from before it is. Tried again as it stands, it
// names that copy still, and takes none of the data upgraded part of the
// way; mended, it goes through and clears the word it left.
//
// It fails migration 00075 by name, not the newest, so a migration added
// after it does not have to mend this test.
func TestAFailedMigrationSaysWhatWasNotChanged(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), FileName)
	top := newest(t)
	// 00075 adds this column (ADR-600): there already, it fails with
	// "duplicate column name", as in the audit (EO-2). The upgrade starts
	// two before it, so one migration goes through first.
	const fails = 75
	old := atVersion(t, path, fails-2, true)
	exec(t, old, "ALTER TABLE guest_rounds ADD COLUMN notes TEXT NOT NULL DEFAULT ''")

	d := openAs(t, path, "")
	err := d.Migrate(ctx)
	var failed *MigrationError
	if !errors.As(err, &failed) {
		t.Fatalf("Migrate: %v; want a *MigrationError", err)
	}
	copies := copiesBeside(t, path)
	if len(copies) != 1 {
		t.Fatalf("copies %v, want the one from before", copies)
	}
	first := copies[0]
	if want := (MigrationError{From: fails - 2, Reached: fails - 1, Failed: fails, Newest: top, Copy: first, Err: failed.Err}); *failed != want {
		t.Errorf("failed %+v, want %+v", *failed, want)
	}
	notApplied := num(fails) + " was not."
	if fails < top {
		notApplied = num(fails) + " and after were not."
	}
	says(t, err,
		"db: the upgrade of this venue's data stopped at migration "+num(fails)+" of "+num(top)+" (", "duplicate column name",
		"migration "+num(fails-1)+" was applied, and "+notApplied,
		"Each is applied whole or not at all, so the failed one left nothing, and no sale, bill or payment is lost.",
		"This mez will not start on data upgraded part of the way.",
		"run `mez go-back`: it puts back the copy taken before the upgrade, "+first+", and sets this data aside; then install the mez you had.")
	if v, err := d.Version(ctx); err != nil || v != fails-1 {
		t.Errorf("the database after: version %d, %v; want %d, where it stopped", v, err, fails-1)
	}

	// Started again, as a service set to restart does: the same copy, and
	// no other.
	for range 3 {
		err = openAs(t, path, "").Migrate(ctx)
		if !errors.As(err, &failed) || failed.Copy != first || failed.From != fails-1 {
			t.Fatalf("tried again: %v (%+v); want it to name %s", err, failed, first)
		}
	}
	if got := copiesBeside(t, path); len(got) != 1 || got[0] != first {
		t.Errorf("after trying again, copies %v; want only %s", got, first)
	}

	exec(t, d, "ALTER TABLE guest_rounds DROP COLUMN notes")
	if err := openAs(t, path, "").Migrate(ctx); err != nil {
		t.Fatalf("mended and tried again: %v", err)
	}
	if _, err := os.Stat(path + upgradingSuffix); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the word of the upgrade is still there once it is done: %v", err)
	}
	if got := copiesBeside(t, path); len(got) != 1 || got[0] != first {
		t.Errorf("once done, copies %v; want %s", got, first)
	}
}

// TestTheWordAnUpgradeLeftIsReadWithCare: it names the copy to keep only
// for a try that stopped past where it began. A venue that went back to a
// copy since, a word that cannot be read, and a copy no longer there each
// have a copy taken afresh.
func TestTheWordAnUpgradeLeftIsReadWithCare(t *testing.T) {
	top := newest(t)
	tests := []struct {
		name string
		word func(t *testing.T, path string) string
	}{
		{"went back to the copy since", func(t *testing.T, path string) string {
			was := copyName(path, top-1, time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC))
			fileAt(t, was, "the copy the venue went back to")
			return `{"from":` + num(top-1) + `,"copy":"` + filepath.ToSlash(was) + `"}`
		}},
		{"a word that cannot be read", func(*testing.T, string) string { return "not json" }},
		{"its copy gone", func(_ *testing.T, path string) string {
			return `{"from":` + num(top-2) + `,"copy":"` + filepath.ToSlash(path) + `.gone"}`
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), FileName)
			atVersion(t, path, top-1, true)
			fileAt(t, path+upgradingSuffix, tt.word(t, path))
			d := openAs(t, path, "")
			at := time.Date(2026, 11, 17, 9, 13, 12, 0, time.UTC)
			d.now = func() time.Time { return at }
			if err := d.Migrate(context.Background()); err != nil {
				t.Fatalf("Migrate: %v", err)
			}
			if got := copiesBeside(t, path); len(got) == 0 || got[0] != copyName(path, top-1, at) {
				t.Errorf("copies %v; want one taken afresh", got)
			}
		})
	}
}

// TestSettlePutsTheWriterBack: what a migration outside goose's
// transaction leaves open when it fails is undone.
func TestSettlePutsTheWriterBack(t *testing.T) {
	ctx := context.Background()
	d := migratedDB(t)
	exec(t, d, "PRAGMA foreign_keys = OFF")
	exec(t, d, "BEGIN")
	d.settle(ctx)
	exec(t, d, "BEGIN")
	exec(t, d, "ROLLBACK")
	var on int
	if err := d.Writer().QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&on); err != nil || on != 1 {
		t.Errorf("foreign keys %d, %v; want them on", on, err)
	}
	d.settle(ctx) // with nothing open: nothing to undo
}

// TestACopyIsReadBack: one that is not sound, or not at the version it
// should be, is no copy.
func TestACopyIsReadBack(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, FileName)
	d, top := migrated(t, path)
	good := filepath.Join(dir, "good")
	exec(t, d, "VACUUM INTO ?", good)
	if err := checkCopy(ctx, good, top); err != nil {
		t.Errorf("a good copy: %v", err)
	}
	if err := checkCopy(ctx, good, top-1); err == nil || !strings.Contains(err.Error(), "not "+num(top-1)) {
		t.Errorf("a copy at another version: %v", err)
	}
	torn := filepath.Join(dir, "torn")
	raw, err := os.ReadFile(good)
	if err != nil {
		t.Fatal(err)
	}
	fileAt(t, torn, string(raw[:len(raw)/3]))
	if err := checkCopy(ctx, torn, top); err == nil {
		t.Error("a copy cut short read back sound")
	}
}

// TestMigrationErrorWords: the parts of a failure's words that the runs
// above do not reach.
func TestMigrationErrorWords(t *testing.T) {
	tests := []struct {
		name string
		e    MigrationError
		says []string
		not  string
	}{
		{"none applied, several after", MigrationError{From: 59, Reached: 59, Failed: 60, Newest: 72, Err: errors.New("duplicate column name")},
			[]string{"stopped at migration 60 of 72 (duplicate column name)", "no migration was applied, and 60 and after were not.",
				"Send this to whoever supports your mez"}, "go-back"},
		{"several applied", MigrationError{From: 59, Reached: 70, Failed: 71, Newest: 72, Copy: "mez.db.before-upgrade-schema59-20261117T091312Z", Err: errors.New("x")},
			[]string{"migrations 60 to 70 were applied, and 71 and after were not.", "mez.db.before-upgrade-schema59-20261117T091312Z"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			says(t, &tt.e, tt.says...)
			if tt.not != "" && strings.Contains(tt.e.Error(), tt.not) {
				t.Errorf("%q says %q, with no copy to put back", tt.e.Error(), tt.not)
			}
		})
	}
	// A failure goose does not give as one migration's.
	says(t, failedUpgrade(errors.New("database is locked"), 70, 72, "mez.db.before-upgrade-schema70-x"),
		"db: applying migrations (a copy from before is at mez.db.before-upgrade-schema70-x): database is locked")
	says(t, failedUpgrade(errors.New("database is locked"), 70, 72, ""), "db: applying migrations: database is locked")
}

// TestTheRefusalNamesTheCopy: an older mez refusing a database a newer one
// upgraded names the copy taken before that upgrade, the highest version
// it can read, and not one a newer mez took of its own newer data.
func TestTheRefusalNamesTheCopy(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), FileName)
	top := newest(t)
	atVersion(t, path, top-1, true)
	upgraded := openAs(t, path, "")
	if err := upgraded.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	copies := copiesBeside(t, path)
	if len(copies) != 1 {
		t.Fatalf("copies %v", copies)
	}
	asANewerMez(t, upgraded, top+1, "v0.4.0")
	fileAt(t, copyName(path, top+1, time.Now().Add(time.Hour)), "a newer mez's copy, of data this one cannot read")

	err := openAs(t, path, "v0.2.1").Migrate(ctx)
	var refused *NewerError
	if !errors.As(err, &refused) {
		t.Fatalf("Migrate: %v; want it refused", err)
	}
	if refused.Copy != copies[0] {
		t.Errorf("the refusal names %q; want %s", refused.Copy, copies[0])
	}
	says(t, err, "To go back to v0.2.1 instead, run `mez go-back`: it puts back the copy from before the upgrade, "+copies[0]+", and sets this data aside, with what was sold since")
}
