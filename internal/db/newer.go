package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"strings"

	"github.com/mez-pos/mez/internal/db/gen"
)

// NewerError is a database a newer mez has migrated: its schema version is
// past the newest migration this binary carries (EO-1, ADR-552). Migrate
// refuses it before anything is applied or written. What a newer mez wrote
// may mean something this one would read another way (a bill paid 137.00
// read as owing 0.50 back), and a server that misreads its own bills does
// more harm than one that does not start.
//
// The same holds for a change that came with no schema of its own: such a
// change brings a marker migration, a file that changes nothing but the
// version, so this one comparison covers it too (ADR-552, 2).
type NewerError struct {
	// Version is the database's schema version, and Newest the newest this
	// binary carries.
	Version, Newest int64
	// By is the release that brought the database to Version, or "" where
	// none is recorded: a mez from before ADR-552, a migration that failed
	// partway, or a version table changed by hand.
	By string
	// This is this binary's release, or "" where it was not given.
	This string
	// Copy is the newest copy beside the database from before an upgrade
	// that this binary reads (ADR-553), or "" where there is none.
	Copy string
}

// Error is the refusal in words an owner can act on, in the log and the
// Windows event log: who upgraded the data, that nothing was changed, how
// to carry on, and what going back costs. The versions come last, for
// whoever helps them.
func (e *NewerError) Error() string {
	by, again := "a newer mez", "the newest mez"
	if e.By != "" {
		by, again = "mez "+e.By, "mez "+e.By+" or newer"
	}
	this, back := "this mez", "this version"
	if e.This != "" {
		this, back = "this mez ("+e.This+")", e.This
	}
	goBack := "put back a copy of the data directory from before the upgrade, and what was sold since is lost"
	if e.Copy != "" {
		goBack = "run `mez go-back`: it puts back the copy from before the upgrade, " + e.Copy +
			", and sets this data aside, with what was sold since"
	}
	return fmt.Sprintf("db: this venue's data was upgraded by %s, and %s is older: it would misread what the newer one wrote, "+
		"so it has not opened it, and nothing is changed. Install %s again. To go back to %s instead, %s "+
		"(schema version %d; this mez reads up to %d)",
		by, this, again, back, goBack, e.Version, e.Newest)
}

// NewestMigration is the newest schema version this binary carries.
func NewestMigration() (int64, error) {
	entries, err := fs.ReadDir(migrationFS, migrationDir)
	if err != nil {
		return 0, fmt.Errorf("db: reading embedded migrations: %w", err)
	}
	var newest int64
	for _, entry := range entries {
		number, _, ok := strings.Cut(entry.Name(), "_")
		if !ok {
			continue
		}
		version, err := strconv.ParseInt(number, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("db: the migration %s is not numbered: %w", entry.Name(), err)
		}
		newest = max(newest, version)
	}
	if newest == 0 {
		return 0, errors.New("db: no migrations are embedded")
	}
	return newest, nil
}

// Newer is a *NewerError for the database read through conn when its
// schema is past NewestMigration, and nil when it is not. It is for a file
// read as it lies, before it is this binary's to migrate: a restore staged
// from a backup (ADR-552). It writes nothing. Where the release that
// upgraded it cannot be read, the refusal stands, joined with why.
func Newer(ctx context.Context, conn *sql.DB) error {
	newest, err := NewestMigration()
	if err != nil {
		return err
	}
	var version int64
	err = conn.QueryRowContext(ctx, versionQuery).Scan(&version)
	if err != nil {
		return fmt.Errorf("db: reading the schema version: %w", err)
	}
	if version <= newest {
		return nil
	}
	refused := &NewerError{Version: version, Newest: newest}
	refused.By, err = releaseAt(ctx, gen.New(conn), version)
	if err != nil {
		return errors.Join(refused, fmt.Errorf("db: reading which mez upgraded the database: %w", err))
	}
	return refused
}

// refuseNewer is the NewerError for a database at version, naming the
// release that brought it there where one is recorded.
func (d *DB) refuseNewer(ctx context.Context, version, newest int64) error {
	refused := &NewerError{Version: version, Newest: newest, This: d.release, Copy: d.copyFor(newest)}
	by, err := releaseAt(ctx, d.Queries(), version)
	if err != nil {
		// The refusal stands either way; only the release it names is
		// lost. A newer mez that changed the table, against the rule its
		// migration states, lands here.
		d.log.Warn("db: reading which mez upgraded the database", "version", version, "error", err)
	}
	refused.By = by
	return refused
}

// releaseAt is the release recorded beside version, or "" where none is
// or what is there is not a release's name.
func releaseAt(ctx context.Context, q *gen.Queries, version int64) (string, error) {
	by, err := q.SchemaReleaseAt(ctx, version)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return "", nil
	case err != nil:
		return "", err
	case !isRelease(by):
		return "", nil
	}
	return by, nil
}

// isRelease is whether s names a release as the build stamps one ("v0.3.0",
// "v0.2.0-beta.4-19-gdc00e516"): a v, a digit, and nothing a sentence
// would trip on. "dev" and "unknown", a build with no tag to describe it,
// name nothing an owner could install, and are neither recorded nor said.
func isRelease(s string) bool {
	if len(s) < 2 || len(s) > 64 || s[0] != 'v' || s[1] < '0' || s[1] > '9' {
		return false
	}
	for _, c := range s {
		if c <= ' ' || c > '~' || c == '"' || c == '\\' {
			return false
		}
	}
	return true
}

// recordRelease writes this binary's release beside the version it leaves
// the database at, where none is recorded yet (ADR-552). It is read first,
// so a start writes only once per version. A failure is said and not
// fatal: the record only names a release in a refusal, and a till that
// cannot write its name still sells.
func (d *DB) recordRelease(ctx context.Context, version int64) {
	if !isRelease(d.release) {
		return
	}
	_, err := d.Queries().SchemaReleaseAt(ctx, version)
	if err == nil {
		return
	}
	if errors.Is(err, sql.ErrNoRows) {
		err = d.WriteTx(ctx, func(q *gen.Queries) error {
			return q.RecordSchemaRelease(ctx, gen.RecordSchemaReleaseParams{Version: version, Release: d.release})
		})
	}
	if err != nil {
		d.log.Warn("db: this release could not be recorded beside the schema version; an older mez refusing this database will not name it",
			"release", d.release, "version", version, "error", err)
	}
}
