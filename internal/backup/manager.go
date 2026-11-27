package backup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

// ManagerOptions configure a Manager. DataDir and DBPath are required.
type ManagerOptions struct {
	// DataDir is where backup.json is kept.
	DataDir string
	// DBPath is the database being backed up.
	DBPath string
	// PhotosDir is the menu's photos folder. Empty copies none.
	PhotosDir string
	// Log receives the backup's lines. Nil discards them.
	Log *slog.Logger
	// ProbeEvery is how often the destination is looked at. Zero is the
	// destination's own pace.
	ProbeEvery time.Duration
	// SyncInterval is how often what changed is sent. Zero is
	// DefaultSyncInterval.
	SyncInterval time.Duration
	// SyncFloor, when set, is asked the fastest a backup to a destination
	// may send, each time one is started. A destination somebody else pays
	// for the requests of is not sent to as fast as one's own (ADR-315).
	// Zero from it is no floor.
	SyncFloor func(Config) time.Duration
	// WholeEvery is how often the last whole copy is written down. Zero
	// is every five minutes.
	WholeEvery time.Duration
}

// Manager is the venue's backup for as long as the server runs: the
// destination in backup.json, the Engine copying to it, and the changing of
// one for another when the owner saves a new destination.
//
// A new destination takes effect at once where that is safe, and at the
// next start where it is not (ADR-276). Stopping Litestream closes its
// handle on the database file, and on every system but Windows closing any
// handle on a file drops every lock the process holds on it: the server
// would go on writing a database it no longer has locked, and the next
// `mez pair` at that machine could take the log out from under it. So off
// Windows a running backup is never stopped while the server runs. A
// backup that is off has nothing to stop, and starts at once anywhere.
type Manager struct {
	opts ManagerOptions
	// swapsLive says whether a running backup may be stopped and another
	// started under the open database.
	swapsLive bool

	// saving is held across the whole of Set, so two saves cannot cross:
	// a channel of one and not a mutex, so that a shutdown waiting on a
	// save that is waiting on a dead share can stop waiting.
	saving chan struct{}
	// lastAgain is when a backup was last started again for a destination
	// that had lost what it had.
	lastAgain time.Time

	mu sync.RWMutex
	// saved is what backup.json holds; running is what the engine was
	// started with. They differ while a restart is owed.
	saved, running Config
	// offer is the destination the venue was restored from, offered and not
	// in use (OfferFile), until a destination is saved; nil where there is
	// none.
	offer   *Offer
	engine  *Engine
	started bool
	closed  bool
	// whole is the last whole copy written down (WholeFile), and noting
	// is held while it is, so two writers cannot leave the older on disk.
	whole  Whole
	noting sync.Mutex
	// stopNoting ends the turn that writes it down, and noted is closed
	// once it has.
	stopNoting context.CancelFunc
	noted      chan struct{}
}

// NewManager reads the destination kept in the data directory. It starts
// nothing. A file that cannot be read as a destination is an error: the
// owner who wrote it believes the venue is being backed up.
func NewManager(opts ManagerOptions) (*Manager, error) {
	if opts.DataDir == "" || opts.DBPath == "" {
		return nil, errors.New("backup: a data directory and a database path are required")
	}
	if opts.Log == nil {
		opts.Log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	cfg, err := LoadConfig(opts.DataDir)
	if err != nil {
		return nil, err
	}
	// A record that cannot be read costs a count of days, not the start:
	// said, and taken as never.
	whole, err := loadWhole(opts.DataDir)
	if err != nil {
		opts.Log.Warn("could not read when the backup last had everything; every day is counted as at risk until it has again", "error", err)
	}
	return &Manager{opts: opts, swapsLive: runtime.GOOS == "windows", saved: cfg, running: cfg, saving: make(chan struct{}, 1), whole: whole,
		offer: loadOffer(opts.DataDir, cfg, opts.Log)}, nil
}

// loadOffer is the destination the venue was restored from, to be offered
// (ADR-694), or nil. One that cannot be read is said and not offered; one
// kept beside a destination already saved is spent, and goes.
func loadOffer(dataDir string, saved Config, log *slog.Logger) *Offer {
	offer, found, err := LoadOffer(dataDir)
	switch {
	case err != nil:
		log.Warn("the destination this venue was restored from could not be read, and is not offered on the Backup page", "error", err)
		return nil
	case !found:
		return nil
	case saved.Enabled():
		dropOffer(dataDir, log)
		return nil
	}
	return &offer
}

// dropOffer removes the offer's file, and says so where it cannot: the next
// start, with a destination saved, removes it then.
func dropOffer(dataDir string, log *slog.Logger) {
	if err := DropOffer(dataDir); err != nil {
		log.Warn("the destination this venue was restored from is no longer offered, and its file could not be removed", "error", err)
	}
}

// Offered is the destination the venue was restored from, secret and all,
// and whether there is one (ADR-694): kept to be offered, never backed up to
// until it is saved as the destination. It goes once any destination is.
func (m *Manager) Offered() (Offer, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.offer == nil {
		return Offer{}, false
	}
	return *m.offer, true
}

// Start begins backing up to the saved destination. Call it once the
// database is migrated; see Engine for why Close comes after the
// database's own.
func (m *Manager) Start(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.started {
		return errors.New("backup: already started")
	}
	if m.closed {
		return ErrStopping
	}
	engine, err := m.startEngine(ctx, m.saved)
	if err != nil {
		return err
	}
	m.engine, m.running, m.started = engine, m.saved, true
	every := m.opts.WholeEvery
	if every <= 0 {
		every = wholeEvery
	}
	noting, stop := context.WithCancel(context.Background())
	m.stopNoting, m.noted = stop, make(chan struct{})
	go m.keepNoting(noting, every, m.noted)
	return nil
}

func (m *Manager) startEngine(ctx context.Context, cfg Config) (*Engine, error) {
	return Start(ctx, Options{
		DBPath: m.opts.DBPath, Config: cfg, Log: m.opts.Log, PhotosDir: m.opts.PhotosDir,
		OnLost: m.startAgain, ProbeEvery: m.opts.ProbeEvery, SyncInterval: m.syncInterval(cfg),
	})
}

// syncInterval is the pace a backup to cfg runs at: the one asked for, or
// the destination's floor if that is slower.
func (m *Manager) syncInterval(cfg Config) time.Duration {
	interval := m.opts.SyncInterval
	if m.opts.SyncFloor == nil {
		return interval
	}
	floor := m.opts.SyncFloor(cfg)
	if floor <= 0 {
		return interval
	}
	if interval <= 0 {
		interval = DefaultSyncInterval
	}
	if interval < floor {
		m.opts.Log.Info("the backup sends more slowly than it was set to: this destination is not sent to faster",
			"set", interval.String(), "runs_at", floor.String())
		return floor
	}
	return interval
}

// startAgain replaces a backup whose destination has lost what was sent
// to it (a new drive in the old one's place, an emptied bucket) with a
// new one to the same destination, which sends the whole database.
//
// Only where a running backup may be stopped. Elsewhere it waits for the
// restart, and Status says so in the meantime.
func (m *Manager) startAgain() {
	if !m.swapsLive {
		return
	}
	ctx := context.Background()
	if !m.lock(ctx) {
		return
	}
	defer m.unlock()

	m.mu.RLock()
	old, cfg, closed := m.engine, m.running, m.closed
	m.mu.RUnlock()
	// Asked of the engine as it stands now: a save may have replaced the
	// one that called while this waited its turn.
	if closed || !old.Lost() {
		return
	}
	// Not over and over. Each time is the whole database sent again, to
	// a bucket somebody pays for, and a destination that loses what it is
	// sent every minute is not one that sending again will mend.
	if !m.lastAgain.IsZero() && time.Since(m.lastAgain) < againAtMost {
		m.opts.Log.Warn("the backup's destination has lost what it was sent again, too soon after the last time; it stays failing until mez is restarted or the destination is saved again")
		return
	}
	m.lastAgain = time.Now()
	if err := old.Close(ctx); err != nil {
		m.opts.Log.Warn("could not stop the backup to start it again", "error", err)
		return
	}
	engine, err := m.startEngine(ctx, cfg)
	if err != nil {
		m.opts.Log.Error("could not start the backup again; it is off until mez is restarted", "error", err)
		engine, _ = m.startEngine(ctx, Config{})
		cfg = Config{}
	}
	m.mu.Lock()
	m.engine, m.running = engine, cfg
	m.mu.Unlock()
}

// Config is the destination as saved, secret and all. It is for the
// service that shows it to decide what of it to show.
func (m *Manager) Config() Config {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.saved
}

// RestartNeeded says whether the saved destination is waiting on a
// restart of the server to take effect.
func (m *Manager) RestartNeeded() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.started && m.saved != m.running
}

// Status is how the running backup is doing. While a restart is owed it
// is the old destination's status: that is what is being copied to.
func (m *Manager) Status() Status {
	return m.current().Status()
}

// SyncInterval is how often the running backup sends what changed. Zero
// with none running.
func (m *Manager) SyncInterval() time.Duration {
	return m.current().SyncInterval()
}

// Running reports whether a backup is running, reaching its destination
// or not. It is what the database asks as it closes: a running backup
// reads the write-ahead log, and the log is then its to fold in.
func (m *Manager) Running() bool {
	if m == nil {
		return false
	}
	return m.current().Running()
}

// BackUpNow copies everything to the running destination now.
func (m *Manager) BackUpNow(ctx context.Context) error {
	return m.current().BackUpNow(ctx)
}

func (m *Manager) current() *Engine {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.engine
}

// Set saves a new destination and, where it is safe, starts copying to
// it. The destination is checked first, by writing to it; one that cannot
// be written to is refused and nothing changes.
//
// It reports whether the server must be restarted for the change to take
// effect.
func (m *Manager) Set(ctx context.Context, cfg Config) (restartNeeded bool, err error) {
	if !m.lock(ctx) {
		return false, fmt.Errorf("backup: saving the destination: %w", ctx.Err())
	}
	defer m.unlock()

	if err := Check(ctx, cfg, m.opts.DataDir); err != nil {
		return false, err
	}
	// From here on it is not the caller's to cancel. A browser that goes
	// away mid-save must not cut short the old backup's last copy, or
	// leave the venue between two destinations.
	ctx = context.WithoutCancel(ctx)

	m.mu.RLock()
	closed := m.closed
	m.mu.RUnlock()
	if closed {
		return false, ErrStopping
	}

	m.mu.RLock()
	started, running, old := m.started, m.running, m.engine
	m.mu.RUnlock()

	if err := SaveConfig(m.opts.DataDir, cfg); err != nil {
		return false, err
	}
	// A destination saved, the offered one or another, spends the offer
	// (ADR-694). Off is no destination, and leaves it offered. With none
	// offered, its file is removed at every save: a removal that failed
	// before would otherwise bring a spent offer back, secret and all, at
	// the first start after the backup is saved off.
	m.mu.Lock()
	m.saved = cfg
	if cfg.Enabled() {
		m.offer = nil
	}
	spent := m.offer == nil
	m.mu.Unlock()
	if spent {
		dropOffer(m.opts.DataDir, m.opts.Log)
	}
	// Named field by field. The whole Config would log safely too (its
	// LogValue leaves the secret out), but a line that cannot carry the
	// secret is better than one that relies on not doing so.
	m.opts.Log.Info("the backup's destination was changed", "kind", string(cfg.Kind), "destination", cfg.Destination())

	switch {
	case !started:
		// Saved before Start, which will read it.
		m.mu.Lock()
		m.running = cfg
		m.mu.Unlock()
		return false, nil
	case cfg == running:
		return false, nil
	case running.Enabled() && !m.swapsLive:
		// A running Litestream that must not be stopped here.
		return true, nil
	}

	// Stop the old before starting the new: two Litestreams on one
	// database would each believe the log was theirs. The old one's last
	// act is to copy what it has, so the destination being left is whole,
	// and that is written down before it is let go.
	if err := old.Close(ctx); err != nil {
		return false, fmt.Errorf("backup: stopping the old backup: %w", err)
	}
	m.noteWhole()
	engine, err := m.startEngine(ctx, cfg)
	if err != nil {
		// Validated and checked, so not expected. The venue is left with
		// no backup running and is told so; the saved file is the new one
		// and the next start will try it again.
		off, _ := m.startEngine(ctx, Config{})
		m.mu.Lock()
		m.engine, m.running = off, Config{}
		m.mu.Unlock()
		return true, fmt.Errorf("backup: starting the new backup: %w", err)
	}
	m.mu.Lock()
	m.engine, m.running = engine, cfg
	m.mu.Unlock()
	return false, nil
}

// Close stops the running backup. Safe on a Manager that was never
// started, and on a nil one.
func (m *Manager) Close(ctx context.Context) error {
	if m == nil {
		return nil
	}
	// Said first, so that a save still trying its destination gives up
	// when it comes to the swap.
	m.mu.Lock()
	m.closed = true
	m.mu.Unlock()
	// A save in the middle of its swap is waited for, or the engine it
	// starts would outlive this; but only for as long as the shutdown has.
	if m.lock(ctx) {
		defer m.unlock()
	}
	m.mu.RLock()
	stop, noted := m.stopNoting, m.noted
	m.mu.RUnlock()
	if stop != nil {
		stop()
		select {
		case <-noted:
		case <-ctx.Done():
		}
	}
	// Written down on the way out, after the last copy, which the close
	// makes: a stop between two turns loses nothing of it.
	err := m.current().Close(ctx)
	m.noteWhole()
	return err
}

// lock takes the manager's turn, or gives up when ctx does.
func (m *Manager) lock(ctx context.Context) bool {
	select {
	case m.saving <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	}
}

func (m *Manager) unlock() { <-m.saving }

// againAtMost is how often a backup is started again by itself for a
// destination that has lost what it had.
const againAtMost = 10 * time.Minute

// DataDir is where this Manager's backup.json is.
func (m *Manager) DataDir() string { return filepath.Clean(m.opts.DataDir) }
