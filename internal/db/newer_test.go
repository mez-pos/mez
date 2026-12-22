package db

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// An older mez on a database a newer one migrated (EO-1, ADR-552).

// openAs opens the database at path as the mez release names, its log in
// logs when that is given.
func openAs(t *testing.T, path, release string, logs ...*bytes.Buffer) *DB {
	t.Helper()
	opts := Options{Path: path, Release: release}
	if len(logs) > 0 {
		opts.Log = slog.New(slog.NewTextHandler(logs[0], nil))
	}
	d, err := Open(context.Background(), opts)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		if err := d.Close(context.Background()); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return d
}

// newestMigration is the newest migration this binary carries, as goose
// reads it.
func newestMigration(t *testing.T, d *DB) int64 {
	t.Helper()
	provider, err := d.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	_, newest, err := provider.GetVersions(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return newest
}

// exec runs statements on the writer, failing the test on an error.
func exec(t *testing.T, d *DB, query string, args ...any) {
	t.Helper()
	if _, err := d.Writer().ExecContext(context.Background(), query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

// asANewerMez leaves the database as a mez with a migration past this
// one's would: a row in goose's own table, as the audit did by hand, and
// the newer mez's release beside it when by is not empty.
func asANewerMez(t *testing.T, d *DB, version int64, by string) {
	t.Helper()
	exec(t, d, "INSERT INTO goose_db_version (version_id, is_applied) VALUES (?, 1)", version)
	if by != "" {
		exec(t, d, "INSERT INTO schema_releases (version, release) VALUES (?, ?)", version, by)
	}
}

// migrated is a database at path with the schema applied, opened as no
// release, and the newest migration this binary carries.
func migrated(t *testing.T, path string) (*DB, int64) {
	t.Helper()
	d := openAs(t, path, "")
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return d, newestMigration(t, d)
}

// counts is how many rows goose's table and the releases hold, to show a
// refusal wrote nothing.
func counts(t *testing.T, d *DB) (versions, releases int) {
	t.Helper()
	ctx := context.Background()
	if err := d.Reader().QueryRowContext(ctx, "SELECT count(*) FROM goose_db_version").Scan(&versions); err != nil {
		t.Fatal(err)
	}
	if err := d.Reader().QueryRowContext(ctx, "SELECT count(*) FROM schema_releases").Scan(&releases); err != nil {
		t.Fatal(err)
	}
	return versions, releases
}

// TestANewerDatabaseIsRefused: a database past the newest migration this
// mez carries is refused before anything is applied or written, in words
// naming who upgraded it where that is known, that nothing was changed,
// how to carry on and what going back costs.
func TestANewerDatabaseIsRefused(t *testing.T) {
	tests := []struct {
		name     string
		this, by string
		ahead    int64
		named    string // the release the refusal names, "" for none
		says     []string
	}{
		{"named, by a release that recorded itself", "v0.2.0", "v0.3.0", 1, "v0.3.0", []string{
			"db: this venue's data was upgraded by mez v0.3.0, and this mez (v0.2.0) is older",
			"it would misread what the newer one wrote, so it has not opened it, and nothing is changed",
			"Install mez v0.3.0 or newer again.",
			"To go back to v0.2.0 instead, put back a copy of the data directory from before the upgrade, and what was sold since is lost",
			"(schema version {v}; this mez reads up to {n})",
		}},
		{"a newer mez that recorded nothing, or a table changed by hand", "v0.2.0", "", 1, "", []string{
			"upgraded by a newer mez, and this mez (v0.2.0) is older", "Install the newest mez again.",
		}},
		{"a name recorded that is no release", "v0.2.0", "dev", 1, "", []string{
			"upgraded by a newer mez", "Install the newest mez again.",
		}},
		{"several migrations ahead, this release not given", "", "v0.5.1", 4, "v0.5.1", []string{
			"upgraded by mez v0.5.1, and this mez is older", "Install mez v0.5.1 or newer again.",
			"To go back to this version instead", "(schema version {v}; this mez reads up to {n})",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), FileName)
			first, newest := migrated(t, path)
			asANewerMez(t, first, newest+tt.ahead, tt.by)
			versions, releases := counts(t, first)

			d := openAs(t, path, tt.this)
			err := d.Migrate(ctx)
			var refused *NewerError
			if !errors.As(err, &refused) {
				t.Fatalf("Migrate on a database at %d, past the newest %d: %v; want a *NewerError", newest+tt.ahead, newest, err)
			}
			want := NewerError{Version: newest + tt.ahead, Newest: newest, By: tt.named, This: tt.this}
			if *refused != want {
				t.Errorf("refused %+v, want %+v", *refused, want)
			}
			figures := strings.NewReplacer("{v}", strconv.FormatInt(newest+tt.ahead, 10), "{n}", strconv.FormatInt(newest, 10))
			for _, s := range tt.says {
				if s = figures.Replace(s); !strings.Contains(err.Error(), s) {
					t.Errorf("the refusal says %q; want it to say %q", err, s)
				}
			}
			if v, r := counts(t, d); v != versions || r != releases {
				t.Errorf("a refusal wrote: %d version rows and %d releases, from %d and %d", v, r, versions, releases)
			}
			// Asked again, the same: a refusal leaves nothing that lets the
			// next start through.
			if err := d.Migrate(ctx); !errors.As(err, &refused) {
				t.Errorf("a second start: %v; want it refused too", err)
			}
		})
	}
}

// TestARefusalThatCannotReadTheReleaseStands: a newer mez that changed the
// releases table, against its migration's rule, is refused all the same,
// in the words for a newer mez, and the log says why it is not named.
func TestARefusalThatCannotReadTheReleaseStands(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	first, newest := migrated(t, path)
	asANewerMez(t, first, newest+1, "")
	exec(t, first, "DROP TABLE schema_releases")

	var logs bytes.Buffer
	err := openAs(t, path, "v0.2.0", &logs).Migrate(context.Background())
	var refused *NewerError
	if !errors.As(err, &refused) || refused.By != "" || !strings.Contains(err.Error(), "upgraded by a newer mez") {
		t.Fatalf("Migrate: %v; want it refused, upgraded by a newer mez", err)
	}
	if !strings.Contains(logs.String(), "reading which mez upgraded the database") {
		t.Errorf("the log does not say why the release is not named:\n%s", logs.String())
	}
}

// TestTheReleaseIsRecordedBesideTheVersion: each start records its release
// beside the version it leaves the database at, keeping the first: the
// oldest release that reads it, the one a refusal names. A start given no
// release, or a name that is no release's, records nothing.
func TestTheReleaseIsRecordedBesideTheVersion(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), FileName)
	release := func(d *DB) string {
		t.Helper()
		got, err := d.Queries().SchemaReleaseAt(ctx, newestMigration(t, d))
		if errors.Is(err, sql.ErrNoRows) {
			return ""
		}
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	for _, name := range []string{"", "dev", "unknown"} {
		d := openAs(t, path, name)
		if err := d.Migrate(ctx); err != nil {
			t.Fatalf("Migrate as %q: %v", name, err)
		}
		if got := release(d); got != "" {
			t.Errorf("a start as %q recorded %q", name, got)
		}
	}

	first := openAs(t, path, "v0.2.0")
	if err := first.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if got := release(first); got != "v0.2.0" {
		t.Errorf("recorded %q, want v0.2.0", got)
	}

	later := openAs(t, path, "v0.2.1")
	if err := later.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if got := release(later); got != "v0.2.0" {
		t.Errorf("after a later release at the same version, %q; want the first, v0.2.0", got)
	}
}

// TestAnUpgradeRecordsItsRelease: a database a release before this one
// left at its newest (no releases table) is migrated, and the release that
// migrated it is recorded at the new version.
func TestAnUpgradeRecordsItsRelease(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), FileName)
	old := openAs(t, path, "")
	provider, err := old.migrationProvider()
	if err != nil {
		t.Fatal(err)
	}
	newest := newestMigration(t, old)
	if _, err := provider.UpTo(ctx, newest-1); err != nil {
		t.Fatalf("migrating to %d, as the release before left it: %v", newest-1, err)
	}

	d := openAs(t, path, "v0.2.1")
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if got, err := d.Queries().SchemaReleaseAt(ctx, newest); err != nil || got != "v0.2.1" {
		t.Errorf("at %d: %q, %v; want v0.2.1", newest, got, err)
	}
}

// TestARecordThatCannotBeWrittenDoesNotStopAStart: the record only names a
// release in a refusal. A start that cannot write it says so in the log and
// opens all the same: the till sells.
func TestARecordThatCannotBeWrittenDoesNotStopAStart(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	first, _ := migrated(t, path)
	exec(t, first, "CREATE TRIGGER no_releases BEFORE INSERT ON schema_releases BEGIN SELECT RAISE(ABORT, 'refused by the test'); END")

	var logs bytes.Buffer
	if err := openAs(t, path, "v0.2.0", &logs).Migrate(context.Background()); err != nil {
		t.Fatalf("Migrate: %v; want the start to go on", err)
	}
	if !strings.Contains(logs.String(), "could not be recorded") || !strings.Contains(logs.String(), "refused by the test") {
		t.Errorf("the log does not say the release was not recorded:\n%s", logs.String())
	}
}

// TestNewerReadsAFileAsItLies: a restore asks of a staged file, before it
// is this binary's to migrate, whether a newer mez wrote it; nothing is
// written to it.
func TestNewerReadsAFileAsItLies(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), FileName)
	d, newest := migrated(t, path)
	if got, err := NewestMigration(); err != nil || got != newest {
		t.Fatalf("NewestMigration() = %d, %v; goose reads %d", got, err, newest)
	}
	if err := Newer(ctx, d.Reader()); err != nil {
		t.Fatalf("Newer at this mez's own version: %v", err)
	}

	asANewerMez(t, d, newest+2, "v0.4.0")
	err := Newer(ctx, d.Reader())
	var refused *NewerError
	if !errors.As(err, &refused) {
		t.Fatalf("Newer: %v; want a *NewerError", err)
	}
	if want := (NewerError{Version: newest + 2, Newest: newest, By: "v0.4.0"}); *refused != want {
		t.Errorf("refused %+v, want %+v", *refused, want)
	}

	exec(t, d, "DROP TABLE schema_releases")
	err = Newer(ctx, d.Reader())
	if !errors.As(err, &refused) || refused.By != "" || !strings.Contains(err.Error(), "reading which mez upgraded the database") {
		t.Errorf("Newer with no releases table: %v; want the refusal, joined with why it names no release", err)
	}
}

func TestIsRelease(t *testing.T) {
	for s, want := range map[string]bool{
		"v0.3.0": true, "v0.2.0-beta.4-19-gdc00e516-dirty+devclock": true, "v1": true,
		"": false, "v": false, "dev": false, "unknown": false, "0.3.0": false, "vX": false,
		"v0.3.0 and more": false, "v0.3.0\n": false, `v0.3"0`: false, "v" + strings.Repeat("1", 64): false,
	} {
		if got := isRelease(s); got != want {
			t.Errorf("isRelease(%q) = %v, want %v", s, got, want)
		}
	}
}

// decided is, for each version of the order projection since ADR-552, the
// marker migration an older mez is refused by: the migration added for a
// change it would misread, or the one before it where the change was
// decided to need none (ADR-552, 2). A new entry is a decision, with its
// reason beside it.
var decided = map[int]int64{
	13: 72, // ADR-546's choice below zero and ADR-548's cash rule: 00072
	// ADR-597's remake: an older mez reads it as a plain recall and shows the ticket's dishes done, a mark on a
	// screen, no money and no rule; not worth refusing a step back to it, so no marker. 14 makes this build fold
	// again an order an older one snapshotted meanwhile.
	14: 74,
	// ADR-627's packing: an older mez would price a packed takeaway line without its packing. No line has one
	// until its dish does, and the migration that gives the dish its column, 00080, is what an older mez is
	// refused by.
	15: 80,
	// ADR-633's buyer: an older mez does not know buyer.set or buyer.cleared and cannot open an order that has
	// one, and would reprint an invoice to a registered buyer without the buyer. 00081 is the marker, added with
	// the server that first writes either (Phase 20 Task 36b2, ADR-635).
	16: 81,
	// ADR-644's join: an older mez does not know order.joined_into, order.took_in, line.carried or ticket.carried.
	// It would stop at a bill that took another in, the table neither added to nor paid, and read an order that
	// joined another's bill as open with nothing on it. 00084 is the marker, added with the events themselves
	// (Phase 20 Task 37c, ADR-647): no server writes one before 37d.
	17: 84,
	// ADR-695's round-off booked back on the credit note that takes a rounded bill to nothing: an older mez does
	// not know round_off, and would read the bill as owing its round-off, put it in the Z-report's Other, and
	// balance the note's Tally voucher against Customer credit. 00087 is the marker, added with the server that
	// first writes one (Phase 20 Task 2b).
	18: 87,
	// ADR-716's invoice date on a credit note: an older mez ignores against_invoice_at, a field it does not know,
	// and folds every order to the same money; it would print and file a note by its invoice's number alone, as
	// it always did. Nothing misread, so no marker; 19 makes this build fold again an order an older one
	// snapshotted meanwhile, without the invoice's time.
	19: 89,
	// ADR-718's Invoice.Rounding: worked out from events every mez already writes and reads, so an older mez
	// folds every order to the same money; it would count a payment taken again's round-off as Other on a
	// Z-report it builds, as it always did. Nothing misread, so no marker; 20 makes this build fold again an
	// order an older one snapshotted meanwhile, without the invoice's round-off.
	20: 89,
	// ADR-742's portions: an older mez does not know a ticket.line_done's unit. It reads the first portion made as
	// the whole line, and stops at the second as a line done already, so the order can be neither read nor paid.
	// 00091 is the marker.
	21: 91,
}

// TestAChangeAnOlderMezMisreadsIsMarked: a change to how an order is read
// (order.ProjectionVersion moved) may be one an older mez misreads with no
// schema change to stop it. The guard compares schema versions only, so
// this fails until whoever moved the projection has decided.
func TestAChangeAnOlderMezMisreadsIsMarked(t *testing.T) {
	at, ok := decided[order.ProjectionVersion]
	if !ok {
		t.Fatalf("order.ProjectionVersion is %d, and nothing is decided for it. "+
			"If an older mez would misread an order this one writes (a field it does not know, a rule it reads another way), "+
			"add a marker migration (make migrate-new, a file of comments naming the change, ADR-552, 2) and add %d to decided with its version; "+
			"if it would not, add %d with the newest migration and the reason.", order.ProjectionVersion, order.ProjectionVersion, order.ProjectionVersion)
	}
	newest, err := NewestMigration()
	if err != nil {
		t.Fatal(err)
	}
	for v, m := range decided {
		if m < 1 || m > newest {
			t.Errorf("decided[%d] = %d, which is no migration (the newest is %d)", v, m, newest)
		}
	}
	if at > newest {
		t.Fatalf("the marker for projection %d is %d, past the newest migration, %d", order.ProjectionVersion, at, newest)
	}
}
