package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	// The pure Go SQLite driver. No cgo, so the binary cross-compiles with
	// CGO_ENABLED=0 and a venue machine needs no toolchain. See ADR-036.
	_ "modernc.org/sqlite"
)

// FileName is the database file inside the data directory.
const FileName = "mez.db"

// driverName is what modernc.org/sqlite registers itself as.
const driverName = "sqlite"

// Connection settings, from docs/03-conventions.md.
//
// WAL so a reader never blocks the writer during service. busy_timeout so a
// locked database waits rather than failing a sale. synchronous=FULL for the
// writer: under WAL, NORMAL keeps the database whole through a power cut but
// can lose its last commits, and an invoice already printed and handed over
// would then have its number given to the next sale; FULL puts each commit's
// log on the disk before it returns, a millisecond on an SSD and about 55 on
// a spinning disk (ADR-562). A reader writes nothing, and keeps NORMAL.
// foreign_keys because an order line with no order is a wrong bill.
const (
	journalMode = "WAL"
	busyTimeout = 5000
	// readSynchronous is the read pool's: a read connection writes nothing.
	readSynchronous = "NORMAL"
	// writeSynchronous is FULL for the one connection that writes: each
	// commit's log is on the disk before the commit returns, so an invoice
	// printed and handed over is not lost to a power cut, and its number not
	// given to the next sale (EO-10, ADR-562).
	writeSynchronous = "FULL"
)

// timeFormat is how the driver writes a time.Time.
//
// Without it the driver uses Go's own time.Time.String, which produces
// "2026-09-18 04:05:06 +0000 UTC": not a format SQLite's date functions
// understand, and not one anything else reads either. "sqlite" writes
// "2026-09-18 04:05:06+00:00", which date(), datetime() and julianday() all
// take, and which the GLOB checks in the schema insist on. See ADR-043.
const timeFormat = "sqlite"

// defaultProbeInterval is how often the background health check runs. Fifteen
// seconds is often enough that an operator watching /api/v1/health sees a
// failure while it is still the thing they are looking at, and rare enough to
// be invisible on a spinning disk.
const defaultProbeInterval = 15 * time.Second

// ErrClosed is returned by the accessors once Close has run.
var ErrClosed = errors.New("database is closed")

// Options configure Open. Only Path is required.
type Options struct {
	// Path is the database file. Its directory is created if missing.
	Path string

	// Log receives the connection and health lines. Nil discards them, which
	// is what a test wants.
	Log *slog.Logger

	// ReadPoolSize is how many concurrent readers are allowed. Zero picks a
	// size from the machine.
	ReadPoolSize int

	// ProbeInterval is how often health is checked in the background. Zero is
	// defaultProbeInterval.
	ProbeInterval time.Duration

	// LogKeptBy is asked, as the database closes, whether something else
	// is reading the write-ahead log and will fold it into the database
	// itself: the backup (ADR-276). When it is, Close leaves the log
	// alone. Nil is nobody.
	LogKeptBy func() bool

	// Release is the mez this binary is, as its health check reports it
	// ("v0.3.0"). Migrate records it beside the version it leaves the
	// database at, and names it when it refuses a newer one (ADR-552).
	// Empty records nothing: a test, or a copy only read.
	Release string

	// NoCopy is for a database that is itself a throwaway copy (the
	// mirror's of a backup): it is migrated with no copy taken first.
	// Every other database with a venue in it is copied beside itself
	// before a migration is applied (EO-2, ADR-553).
	NoCopy bool
}

// DB owns the connections to one SQLite database, and the goroutine that
// watches whether it is still answering.
//
// There are two pools because SQLite has one writer. The writer is capped at a
// single connection so writes queue in Go, where the wait is orderly, instead
// of in SQLite, where it is a busy error in the middle of a sale. The readers
// are a normal pool, opened read only so that a query which should not write
// cannot.
type DB struct {
	write *sql.DB
	read  *sql.DB
	path  string
	log   *slog.Logger

	// health and disk are read by the HTTP handler and written by the
	// prober.
	healthMu sync.RWMutex
	health   Health
	disk     Disk
	// diskReading is a read of the disk's room out now (probeDiskAside).
	diskReading atomic.Bool

	stopProber context.CancelFunc
	proberDone chan struct{}

	logKeptBy func() bool

	// release is Options.Release, and noCopy Options.NoCopy.
	release string
	noCopy  bool

	// now names a copy taken before migrating: the time it was taken.
	now func() time.Time

	closeOnce sync.Once
	closeErr  error
}

// Open connects to the database at opts.Path, applies the connection settings
// and starts the health prober.
//
// It creates the file and its directory if they are missing, which is what a
// venue machine on its first boot needs, and it verifies the connection before
// returning, so a database that cannot be opened is a startup failure with a
// human watching rather than a failure during service.
func Open(ctx context.Context, opts Options) (*DB, error) {
	if opts.Log == nil {
		opts.Log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if opts.ReadPoolSize <= 0 {
		opts.ReadPoolSize = defaultReadPoolSize()
	}
	if opts.ProbeInterval <= 0 {
		opts.ProbeInterval = defaultProbeInterval
	}

	if err := checkPath(opts.Path); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(opts.Path), 0o750); err != nil {
		return nil, fmt.Errorf("db: creating the directory for %s: %w", opts.Path, err)
	}

	// The writer opens first: it is what creates the file, sets WAL on it and
	// leaves the -shm file the read only connections need.
	write, err := sql.Open(driverName, writeDSN(opts.Path))
	if err != nil {
		return nil, fmt.Errorf("db: opening %s for writing: %w", opts.Path, err)
	}
	write.SetMaxOpenConns(1)
	write.SetMaxIdleConns(1)
	write.SetConnMaxLifetime(0)

	if err := write.PingContext(ctx); err != nil {
		write.Close()
		return nil, fmt.Errorf("db: opening %s for writing: %w", opts.Path, err)
	}

	read, err := sql.Open(driverName, readDSN(opts.Path))
	if err != nil {
		write.Close()
		return nil, fmt.Errorf("db: opening %s for reading: %w", opts.Path, err)
	}
	read.SetMaxOpenConns(opts.ReadPoolSize)
	read.SetMaxIdleConns(opts.ReadPoolSize)
	read.SetConnMaxLifetime(0)

	if err := read.PingContext(ctx); err != nil {
		read.Close()
		write.Close()
		return nil, fmt.Errorf("db: opening %s for reading: %w", opts.Path, err)
	}

	d := &DB{
		write:      write,
		read:       read,
		path:       opts.Path,
		log:        opts.Log.With("db_path", opts.Path),
		proberDone: make(chan struct{}),
		logKeptBy:  opts.LogKeptBy,
		release:    opts.Release,
		noCopy:     opts.NoCopy,
		now:        time.Now,
	}

	// Answer once before returning, so the first request to /api/v1/health
	// after startup reports something real rather than "unknown".
	d.probe(ctx)
	d.probeDisk()

	proberCtx, stop := context.WithCancel(context.WithoutCancel(ctx))
	d.stopProber = stop
	go d.proberLoop(proberCtx, opts.ProbeInterval)

	d.log.Info("database open",
		"journal_mode", journalMode,
		"busy_timeout_ms", busyTimeout,
		"synchronous", writeSynchronous,
		"read_pool", opts.ReadPoolSize,
	)

	return d, nil
}

// Writer is the single-connection pool that every write goes through. Prefer
// Tx: a bare write outside a transaction is only correct when it is a single
// statement that stands alone.
func (d *DB) Writer() *sql.DB { return d.write }

// Reader is the pool for queries. It is open read only at the driver, so a
// statement that writes fails here instead of racing the writer.
func (d *DB) Reader() *sql.DB { return d.read }

// Path is the database file, for the log line that tells an operator which
// file the process actually opened.
func (d *DB) Path() string { return d.path }

// Release is the build that opened the database, as Options gave it: what
// a stored derivative of the events, a range's day, is stamped with, so a
// later build sums it again (ADR-566). Empty when none was given.
func (d *DB) Release() string { return d.release }

// Close stops the prober and closes both pools. It is safe to call twice,
// because shutdown must not depend on being reached exactly once.
//
// The signature matches the shutdown stack in cmd/mez: ctx is the whole
// shutdown budget, shared with every other subsystem.
func (d *DB) Close(ctx context.Context) error {
	d.closeOnce.Do(func() {
		if d.stopProber != nil {
			d.stopProber()
			<-d.proberDone
		}

		// Fold the WAL back into the database file. A venue machine is
		// switched off at the wall most nights, and a checkpointed file is one
		// a backup or a support engineer can copy on its own.
		//
		// Unless the backup is reading the log. It copies what is written
		// from the log, and a log emptied here before it has read the last
		// of it is the evening's last sales missing from the backup, with
		// nothing to say so. That happened, in about one stop in ten on a
		// busy machine, until this asked. The backup closes after this
		// does, and its own last connection folds the log in as it goes.
		if d.logKeptBy != nil && d.logKeptBy() {
			d.log.Debug("the write-ahead log is left for the backup to read and fold in")
		} else if err := d.checkpoint(ctx); err != nil {
			d.log.Warn("could not checkpoint the write-ahead log", "error", err)
		}

		d.closeErr = errors.Join(
			wrapClose("read pool", d.read.Close()),
			wrapClose("writer", d.write.Close()),
		)
	})

	return d.closeErr
}

// checkpoint folds the write-ahead log back into the main database file.
func (d *DB) checkpoint(ctx context.Context) error {
	// One connection for both statements: the timeout is per connection.
	conn, err := d.write.Conn(ctx)
	if err != nil {
		return fmt.Errorf("db: checkpointing: %w", err)
	}
	defer conn.Close()

	// A truncating checkpoint waits for whoever else has the WAL open. By
	// now the requests have drained and the read pool is idle, so nobody
	// should, and anybody who does (a `mez pair` at this machine) is not
	// worth half the shutdown: this asks once and takes no for an answer.
	if _, err := conn.ExecContext(ctx, "PRAGMA busy_timeout(0)"); err != nil {
		return fmt.Errorf("db: checkpointing: %w", err)
	}
	var busy, logFrames, checkpointed int
	if err := conn.QueryRowContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &logFrames, &checkpointed); err != nil {
		return fmt.Errorf("db: checkpointing: %w", err)
	}
	if busy != 0 {
		d.log.Debug("the write-ahead log is still held open by another connection; it is folded in when the last one closes")
	}
	return nil
}

func wrapClose(what string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("db: closing the %s: %w", what, err)
}

// checkPath rejects a path SQLite cannot be given.
func checkPath(path string) error {
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("db: no database path given: %w", os.ErrInvalid)
	}
	// The path goes into a DSN, where a question mark starts the driver
	// options. A file called a?b.db would silently become a file called a with
	// a nonsense option, so it is refused rather than mangled.
	if strings.ContainsAny(path, "?#") {
		return fmt.Errorf("db: path %q contains ? or #, which the driver reads as options: %w", path, os.ErrInvalid)
	}
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return fmt.Errorf("db: path %q is a directory: %w", path, os.ErrInvalid)
	}
	return nil
}

// writeDSN is the connection string for the writer.
//
// The settings live in the DSN rather than in a PRAGMA statement after Open
// because all of them except journal_mode are per connection, and database/sql
// opens connections whenever the pool decides to. A pragma run once would
// protect the first connection and nothing else.
//
// _txlock=immediate makes every transaction take the write lock as it begins,
// instead of discovering on its first write that somebody else has it. That
// turns a possible mid-transaction failure into a wait the busy timeout
// already covers.
func writeDSN(path string) string {
	return writeDSNSync(path, writeSynchronous)
}

// writeDSNSync is the writer's connection string with synchronous as given:
// the measurement of what FULL costs against NORMAL opens both (ADR-562).
func writeDSNSync(path, sync string) string {
	return "file:" + path +
		"?_pragma=journal_mode(" + journalMode + ")" +
		"&_pragma=foreign_keys(1)" +
		"&_pragma=busy_timeout(" + fmt.Sprint(busyTimeout) + ")" +
		"&_pragma=synchronous(" + sync + ")" +
		"&_time_format=" + timeFormat +
		"&_txlock=immediate"
}

// readDSN is the connection string for the read pool.
//
// mode=ro is the guard that makes two pools worth having: a query that writes
// fails in SQLite rather than depending on every caller remembering which
// handle they were given. journal_mode is left out because it is stored in the
// file and a read only connection cannot set it anyway.
func readDSN(path string) string {
	return "file:" + path +
		"?mode=ro" +
		"&_pragma=foreign_keys(1)" +
		"&_pragma=busy_timeout(" + fmt.Sprint(busyTimeout) + ")" +
		"&_pragma=synchronous(" + readSynchronous + ")" +
		"&_time_format=" + timeFormat
}

// defaultReadPoolSize picks a pool from the machine. A venue PC has two or
// four cores and a handful of terminals; more connections than cores buys
// nothing against a local file.
func defaultReadPoolSize() int {
	return min(max(runtime.NumCPU(), 2), 8)
}
