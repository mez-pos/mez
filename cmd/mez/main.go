// Command mez is the mez server. One binary on the venue's own
// computer: HTTP API, the three SPA bundles, the WebSocket hub, the print queue
// and the scheduler.
//
// It must boot on a bare machine with no external services and keep selling
// with no internet connection.
package main

import (
	"context"
	"crypto/ed25519"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/mez-pos/mez/internal/api"
	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/backup"
	"github.com/mez-pos/mez/internal/cloud"
	"github.com/mez-pos/mez/internal/config"
	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/dbhealth"
	"github.com/mez-pos/mez/internal/device/announce"
	"github.com/mez-pos/mez/internal/device/discover"
	"github.com/mez-pos/mez/internal/device/escpos"
	"github.com/mez-pos/mez/internal/device/printq"
	"github.com/mez-pos/mez/internal/dirlock"
	"github.com/mez-pos/mez/internal/fsperm"
	"github.com/mez-pos/mez/internal/gateway"
	"github.com/mez-pos/mez/internal/gateway/razorpay"
	"github.com/mez-pos/mez/internal/gateway/stripe"
	"github.com/mez-pos/mez/internal/hub"
	"github.com/mez-pos/mez/internal/logging"
	"github.com/mez-pos/mez/internal/restore"
	"github.com/mez-pos/mez/internal/service/audit"
	"github.com/mez-pos/mez/internal/service/charges"
	"github.com/mez-pos/mez/internal/service/cloudpair"
	"github.com/mez-pos/mez/internal/service/cloudrecover"
	"github.com/mez-pos/mez/internal/service/cloudsignin"
	"github.com/mez-pos/mez/internal/service/firstrun"
	"github.com/mez-pos/mez/internal/service/floor"
	"github.com/mez-pos/mez/internal/service/health"
	"github.com/mez-pos/mez/internal/service/menus"
	svcorder "github.com/mez-pos/mez/internal/service/order"
	"github.com/mez-pos/mez/internal/service/people"
	"github.com/mez-pos/mez/internal/service/printers"
	"github.com/mez-pos/mez/internal/service/reports"
	"github.com/mez-pos/mez/internal/service/settings"
	svcshift "github.com/mez-pos/mez/internal/service/shift"
	svcstock "github.com/mez-pos/mez/internal/service/stock"
	"github.com/mez-pos/mez/internal/service/tablecodes"
	"github.com/mez-pos/mez/internal/service/tidy"
	"github.com/mez-pos/mez/internal/tunnel"
	"github.com/mez-pos/mez/web"
)

// shutdownTimeout bounds the whole shutdown, not one subsystem of it. Ten
// seconds is long enough to finish a card payment that is already talking to a
// terminal, and short enough that a Windows Service restart does not look hung.
// The requests in flight get the first half to drain (drainTimeout) and the
// subsystems the rest, so the two together are the ten and not twice it.
const (
	shutdownTimeout = 10 * time.Second
	drainTimeout    = shutdownTimeout / 2
	closeTimeout    = shutdownTimeout - drainTimeout
)

// readHeaderTimeout keeps a half-open connection from holding a goroutine
// forever. The register is on a venue's own LAN, but the guest ordering page is
// reachable through the relay, so the server is not among friends.
const readHeaderTimeout = 10 * time.Second

// idleTimeout closes a keep-alive connection that has sent nothing for two
// minutes. Browsers hold a pool of them open and a relay holds more, and
// without this each one is a goroutine and a file descriptor for as long as
// the far end feels like keeping it. It is the only whole-connection timeout
// the server sets: a read or write deadline would cut off the WebSocket
// stream and the long downloads, which are meant to go on for hours.
const idleTimeout = 120 * time.Second

func main() {
	// The subcommands are read before the flags: each takes its own, and
	// the server's parser refuses a positional argument.
	if len(os.Args) > 1 {
		name := os.Args[1]
		if isVersionFlag(name) {
			name = "version"
		}
		if c, ok := findCommand(name); ok {
			if name == "open" {
				// From a shortcut there is nobody at the console it was
				// given, and a black box over the till is not wanted.
				hideOwnConsole()
			}
			exit(exitCode(c.run(os.Args[2:], os.Stdout), os.Stderr, failed(name+" failed")))
			return
		}
	}

	// A printer test, before the server's flags: it needs no venue, no
	// database and no server, so an owner can run it on day one.
	if isTestPrint(os.Args[1:]) {
		exit(exitCode(runTestPrint(os.Args[1:], os.Stdout, time.Now(), escpos.Send), os.Stderr, failed("test print failed")))
		return
	}

	// Double-clicked on a computer where mez is the Windows service, this
	// is someone wanting the till, not a second server (ADR-366).
	if len(os.Args) == 1 {
		if handled, err := doubleClicked(os.Stdout); handled {
			if err != nil {
				os.Exit(1)
			}
			return
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := runUntilStopped(ctx, os.Args[1:], runOptions{stdout: os.Stdout})
	stop()
	// -h is a question, not a failure. The flag package's own output is
	// captured so that a bad flag comes back as an error rather than being
	// printed from inside a library, which means the usage text has to be
	// asked for and printed here. This and a mistyped flag are the places
	// the server writes without going through slog: each is an answer to
	// the operator, not a log line.
	if errors.Is(err, flag.ErrHelp) {
		writeHelp(os.Stdout)
		return
	}
	var flagErr *config.FlagError
	if errors.As(err, &flagErr) {
		err = serverUsageError(flagErr, os.Args[1:])
	}
	exit(exitCode(err, os.Stderr, failed("startup failed")))
}

// failed logs a command's failure, as every failure always was: the log is
// where an owner's helper looks, and it is the server's own words.
func failed(msg string) func(error) {
	return func(err error) { logging.Bootstrap().Error(msg, "error", err) }
}

// exit ends the process with code, unless it is 0, when main returns as
// it would have.
func exit(code int) {
	if code != 0 {
		os.Exit(code)
	}
}

// runOptions is what differs between the server a person starts in a
// terminal and the one the Service Control Manager starts.
type runOptions struct {
	launchTill bool
	// stdout takes the log beside the file. A service has no console and
	// passes io.Discard.
	stdout io.Writer
	// system is the operating system's log, the Windows event log under a
	// service, or nil.
	system logging.SystemLog
	// held is the data directory's lock, when runUntilStopped holds it
	// across starts; run takes one of its own without it.
	held *dirlock.Lock
}

// run is main with errors instead of exits, so every path below unwinds through
// the same shutdown. It serves until ctx is cancelled: by Ctrl-C in a
// terminal, by a stop from the Service Control Manager under a service.
func run(ctx context.Context, args []string, opts runOptions) (err error) {
	cfg, err := config.LoadArgs(args)
	if err != nil {
		return err
	}

	// The log directory is created by logging.Setup; this is the parent that
	// the database and the backups also want, and a directory that cannot
	// be used is said here, in words, rather than by the database's open or
	// its first write half way through the start (ES-8).
	if err := readyDataDir("mez", cfg.DataDir); err != nil {
		return err
	}
	// One server to a data directory (ADR-556), held before anything in it
	// is touched, so that a start refused changes nothing: not the log, not
	// the database, not the port. runUntilStopped holds it for the life of
	// the process; a run on its own, or on another directory than the one
	// the process holds, takes its own.
	if !opts.held.Holds(cfg.DataDir) {
		held, err := holdDataDir(cfg.DataDir, opts)
		if err != nil {
			return err
		}
		// Last of all on the way out: the deferred shutdown below closes
		// the database and the backup first. The lock goes with the
		// process in any case, so letting it go cannot fail in a way
		// that matters.
		defer func() { _ = held.Release() }()
		opts.held = held
	}
	// The mode above means nothing on Windows, where the directory inherits
	// an ACL that lets any user read it (ADR-259). Restricted before the
	// logs are opened, so they inherit the restriction; a failure is said
	// once there is a log to say it in, and the server starts regardless.
	restricted := fsperm.Restrict(cfg.DataDir)

	log, logFile, err := logging.Setup(cfg, opts.stdout, logging.WithSystemLog(opts.system))
	if err != nil {
		return err
	}
	if restricted != nil {
		log.Warn("could not restrict the data directory to its owner", "path", cfg.DataDir, "error", restricted)
	}
	restrictConfig(log, runtime.GOOS, binaryDir())

	var running stack

	// What the server serves under, so that it can be asked to stop serving
	// and start again without the process being asked to stop (ADR-334).
	serving, startAgain := restartable(ctx)
	defer serving.stop()

	// Shutdown runs on the way out of every return below, including the
	// failures, and its errors join whatever sent us here. The log file is
	// closed last of all, after shutdown has written its final lines: on
	// the stack it was closed first, and "subsystem closed" went to a
	// closed file.
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), closeTimeout)
		defer cancel()
		err = errors.Join(err, running.shutdown(ctx, log))
		if cerr := logFile.Close(); cerr != nil {
			err = errors.Join(err, fmt.Errorf("closing the log: %w", cerr))
		}
	}()

	build := buildInfo()

	// The venue's pairing to mez Cloud, if it has one (ADR-318). It is
	// where the relay is and the key to it, so it is read before anything
	// asks whether there is a relay (ADR-319).
	pairing, err := loadPairing(cfg.DataDir)
	if err != nil {
		return err
	}
	// What the settings file itself says, before the pairing is laid over
	// it: whether it names a relay decides whether the venue may be paired
	// while it runs, and its public_url stands over any pairing's.
	relayInSettings, settingsPublicURL := cfg.RelayEnabled(), cfg.PublicURL
	cfg, paired := withPairing(cfg, pairing)
	link := newVenueLink(settingsPublicURL, pairing, paired)
	switch paired {
	case pairingInUse:
		log.Info("this venue is paired to mez Cloud", "pairing", *pairing, "public_url", cfg.PublicURL)
	case pairingSetAside:
		log.Warn("this venue is paired to mez Cloud, and relay_url is set as well: the settings are what is used, and the pairing is not. Remove relay_url and relay_key to use the pairing",
			"pairing", *pairing)
	}

	log.Info("starting",
		"version", build.Version,
		"commit", build.Commit,
		"build_date", build.BuildDate,
		"listen_addr", cfg.ListenAddr,
		"data_dir", cfg.DataDir,
		"log_level", cfg.LogLevel.String(),
		"timezone", cfg.Timezone.String(),
		"relay_enabled", cfg.RelayEnabled(),
	)

	// The clock the venue's business runs on: the PC's, or in a sim build
	// one a file moves, refused here, before the port is bound, unless only
	// this computer can reach it: no LAN address, no relay, no gateway
	// (ADR-538).
	venueClock, err := openClock(log, cfg.ListenAddr)
	if err != nil {
		return err
	}
	moved := clockMoved(venueClock)
	if moved {
		if err := movedClockAlone(cfg); err != nil {
			return err
		}
	}

	// Bind before announcing anything. A port already in use is the single most
	// likely startup failure on a machine that has the old version still
	// running, and it belongs here, at the top, not inside a goroutine.
	// An address of this computer's that it does not have yet, under a
	// service started before the network is, is waited for (ADR-366).
	listener, err := bindPatiently(ctx, log, cfg.ListenAddr, listenPatience, listenPause)
	if err != nil {
		return err
	}
	// Every return between here and serve is a startup failure, and the port
	// must not stay bound through it. After a clean shutdown the server has
	// already closed it, and closing a closed listener is nothing.
	defer func() { _ = listener.Close() }()
	// For a second start to name, so that whoever made it can open this one.
	if err := opts.held.Serving(listener.Addr().String()); err != nil {
		log.Warn("could not write where this server serves into the data directory's lock; a second start is still refused, and is not told the address", "error", err)
	}

	// The server's name on the venue's network (ADR-379), answered for as
	// long as it serves. A machine that refuses the multicast socket serves
	// without one, and the pairing screen shows the addresses alone. A
	// moved clock serves this computer only, so it is not named on the
	// network at all (ADR-538). Nor is a container: its multicast reaches
	// Docker's network, not the venue's, and its devices open the address
	// lan_url gives (ADR-741).
	announcer := announce.New(log)
	named := func() string { return "" }
	switch {
	case cfg.Container && cfg.LANURL == "":
		log.Info("in a container mez has no name on the venue's network, and cannot see the address devices open it at: set lan_url (MEZ_LAN_URL) to this computer's address, like http://192.168.1.20:7777, for Pair a device to show it")
	case cfg.Container:
		log.Info("in a container mez has no name on the venue's network; devices open it at lan_url", "lan_url", cfg.LANURL)
	}
	if !moved && !cfg.Container {
		if err := announcer.Start(ctx); err != nil {
			log.Warn("the server has no name on the network; devices open it by address", "error", err)
		} else {
			running.push("announcer", announcer.Close)
			if _, port, err := net.SplitHostPort(listener.Addr().String()); err == nil {
				if n, err := strconv.Atoi(port); err == nil {
					named = func() string { return announce.URL(n) }
				}
			}
		}
	}

	// A venue brought back by "I had mez before" waits beside the database
	// for this moment: this process has not opened the database yet, and
	// Adopt asks whether any other has (ADR-333). Whatever goes wrong, the
	// start goes on with the database that is there.
	adopted, err := restore.Adopt(ctx, cfg.DataDir, time.Now())
	switch {
	case err != nil && adopted == nil:
		log.Warn("a restored venue was waiting and was not put in place", "error", err)
	case err != nil:
		log.Warn("a restored venue was put in place, and not tidily", "restore", *adopted, "error", err)
	case adopted != nil:
		log.Info("a restored venue was put in place: this start is its first on this computer", "restore", *adopted)
	}

	// Where the backup goes, read before the database is opened: a file
	// that names a destination and cannot be read as one stops the start,
	// as a relay that cannot be used does (ADR-019). The owner who wrote
	// it believes the venue is being backed up.
	dbPath := filepath.Join(cfg.DataDir, db.FileName)
	photosDir := filepath.Join(cfg.DataDir, "photos")
	backups, err := backup.NewManager(backup.ManagerOptions{
		DataDir: cfg.DataDir, DBPath: dbPath, PhotosDir: photosDir, Log: log, SyncInterval: cfg.BackupSyncInterval,
		SyncFloor: link.syncFloor,
	})
	if err != nil {
		return err
	}
	// On the stack under the database, so that it closes after it:
	// Litestream's last act is to copy what the database wrote last
	// (ADR-273). It starts further down, once there is a schema to copy.
	running.push("backup", backups.Close)

	// The database opens before anything is served. A file that cannot be
	// opened is a startup failure with a human watching, which is a far better
	// place to find out than the first sale of the day.
	database, err := db.Open(ctx, db.Options{
		Path: dbPath,
		Log:  log,
		// The log is the backup's to fold in while one runs.
		LogKeptBy: backups.Running,
		// Recorded beside the schema, and named to an older mez that
		// refuses it (ADR-552).
		Release: buildInfo().Version,
	})
	if err != nil {
		return err
	}
	running.push("database", database.Close)

	// Migrate before serving, never alongside it. A half-migrated database
	// serving requests writes rows the next version cannot read, and this is
	// the one moment where failing to start is the correct outcome.
	if err := database.Migrate(ctx); err != nil {
		return err
	}

	// A venue brought back from its backup issues from new series, so no
	// number of a bill printed in the seconds the backup was behind is
	// issued again (ADR-688). Word is left for it until they are started,
	// by the start that adopts a staged restore or by `mez restore`, so one
	// cut short is finished here. A venue that cannot start them does not
	// sell on the old ones: the start stops, saying why.
	if err := startOwedSeries(ctx, cfg.DataDir, database, log); err != nil {
		return err
	}

	// A destination that cannot be reached does not stop the start, or a
	// sale: the backup says it is failing and keeps trying.
	if err := backups.Start(ctx); err != nil {
		return err
	}

	bundles, err := web.Bundles()
	if err != nil {
		return err
	}
	if web.Placeholder() {
		// Worth saying out loud. A venue machine showing a paragraph of text
		// instead of a register is a binary built without the frontends, and
		// this line is the difference between a five-minute diagnosis and an
		// afternoon.
		log.Warn("serving placeholder frontends",
			"hint", "rebuild with -tags frontend once web/*/dist exists")
	}

	// The hub is a subsystem with goroutines of its own, so it shuts down
	// with everything else rather than being left to the process exiting.
	events, err := hub.New(hub.Options{Source: database, Log: log, Origins: cfg.StreamOrigins()})
	if err != nil {
		return err
	}
	running.push("hub", events.Close)

	// A revoked device's stream is cut as it is revoked: a socket opened
	// while it was paired would otherwise carry the venue's every event to
	// it for as long as it stayed open.
	devices, err := auth.NewDevices(auth.DevicesOptions{DB: database, Log: log, OnRevoke: events.Disconnect, Now: venueClock.Now})
	if err != nil {
		return err
	}

	staff, err := auth.NewStaffAuth(auth.StaffOptions{DB: database, Log: log, Now: venueClock.Now})
	if err != nil {
		return err
	}
	// A venue paired before the cloud could sign anyone in has nobody for
	// it to be (ADR-323).
	ensureCloudOwner(ctx, database, staff, link.inUse(), log)

	// The wizard's way to what `mez setup` does, from a browser on this
	// machine and nowhere else (ADR-266).
	firstRun, err := firstrun.New(database, devices, venueClock)
	if err != nil {
		return err
	}
	// And what a browser must hold to use it (ADR-270): a token in the data
	// directory, which is not every user's to read.
	setupNeeded, err := firstRun.Needed(ctx)
	if err != nil {
		return err
	}
	setupToken, err := firstrun.OpenToken(cfg.DataDir, setupNeeded)
	if err != nil {
		return err
	}
	if setupNeeded {
		log.Info("this machine has no venue yet: the setup wizard is open to whoever holds the setup token", "hint", "run `mez setup-link` for the address")
		announceSetupLink(opts.stdout, listener.Addr().String(), cfg.DataDir, setupToken)
	}

	// The print queue sends whatever is waiting, including what a crash left
	// half printed, from the moment the server is up. It stops before the
	// database closes: the stack unwinds in reverse.
	// A job that moves is announced on the stream, as an order event is.
	prints, err := printq.New(printq.Options{DB: database, Log: log, OnChange: events.Notify, Clock: venueClock})
	if err != nil {
		return err
	}
	if err := prints.Start(ctx); err != nil {
		return err
	}
	running.push("print queue", prints.Close)

	orders, err := svcorder.New(svcorder.Options{
		DB: database, Log: log, Publisher: publisher(events), Prints: prints, OnChange: events.Notify, Clock: venueClock,
		// Where the owner says guests pay first, they do only if there is a
		// gateway for them to pay through (ADR-225).
		CanCharge: cfg.GatewayEnabled(),
		// An invoice's receipt carries its e-bill where guests reach the
		// venue from outside (Phase 19 Task 15d2a).
		GuestApp: guestAppAt(link.publicURL),
	})
	if err != nil {
		return err
	}

	// The housekeeping: what the database sheds once a day (ADR-372). It
	// stops with the rest, before the database closes.
	tidier, err := tidy.New(tidy.Options{DB: database, Log: log, Clock: venueClock})
	if err != nil {
		return err
	}
	if err := tidier.Start(ctx); err != nil {
		return err
	}
	running.push("housekeeping", tidier.Close)

	// It can look for printers: its own LAN and this computer (ADR-268).
	printerSettings, err := printers.New(database, prints, venueClock, build.Version, printers.WithFinder(&discover.Finder{}))
	if err != nil {
		return err
	}

	venueSettings, err := settings.New(settings.Options{DB: database, OnChange: events.Notify, Backups: backups, Clock: venueClock})
	if err != nil {
		return err
	}

	photos, err := menus.NewPhotoStore(photosDir)
	if err != nil {
		return err
	}
	// A station is not retired while dishes on open orders still wait to go to it (BO-56, ADR-534).
	menuEditor, err := menus.New(menus.Options{DB: database, OnChange: events.Notify, Photos: photos, Unsent: orders.UnsentAt, Clock: venueClock})
	if err != nil {
		return err
	}

	stockBook, err := svcstock.New(database, venueClock, events.Notify)
	if err != nil {
		return err
	}

	staffBook, err := people.New(database, venueClock)
	if err != nil {
		return err
	}

	trail, err := audit.New(database, orders)
	if err != nil {
		return err
	}

	rangeReports, err := reports.New(database)
	if err != nil {
		return err
	}
	// The range reports' stored days, summed behind each close on a
	// goroutine of their own (ADR-567). They stop with the rest, before
	// the database closes.
	daysBehind, err := reports.NewBehind(rangeReports, log)
	if err != nil {
		return err
	}
	if err := daysBehind.Start(); err != nil {
		return err
	}
	running.push("stored days", daysBehind.Close)

	floorPlan, err := floor.New(floor.Options{DB: database, Orders: orders, OnChange: events.Notify, Clock: venueClock})
	if err != nil {
		return err
	}

	shifts, err := svcshift.New(svcshift.Options{
		DB: database, Log: log, Prints: prints, OnChange: events.Notify, Clock: venueClock, Closed: daysBehind.Ask,
	})
	if err != nil {
		return err
	}

	// The tunnel serves guests by calling the server's handler, and the
	// server reports the tunnel's health, so each needs the other. The
	// server is built first and reads the tunnel through link, which holds
	// whichever tunnel the venue has now: the one it started with, or the
	// one a pairing made while it ran gave it (ADR-320).
	var srv *api.Server
	// What the venue says of its own health, to a relay that asks for it
	// (ADR-361): read from its records, never from its printers.
	venueHealth, err := health.New(health.Options{DB: database, Backups: backups, Now: venueClock.Now})
	if err != nil {
		return err
	}
	dial := func(relayURL, key string, backOffice bool) (*tunnel.Client, error) {
		return tunnel.New(tunnel.Options{
			RelayURL: relayURL,
			Key:      key,
			Handler:  srv.Handler(),
			Mount:    web.MountGuest,
			// Off unless the venue wrote remote_backoffice = true or is
			// paired, and refused on a key the relay did not issue for it
			// (ADR-306).
			BackOffice: backOffice,
			Log:        log,
			Health:     venueHealth.Summary,
		})
	}

	// Pairing to a mez Cloud account from the back office. Nothing is sent
	// to the cloud until someone types a code.
	exchange, err := cloud.NewClient(cfg.CloudURL)
	if err != nil {
		return err
	}
	pairer, err := cloudpair.New(cloudpair.Options{
		DB: database, DataDir: cfg.DataDir, Version: build.Version, Cloud: exchange, Backups: backups,
		RelayInSettings: relayInSettings, Log: log,
		Owner: func(ctx context.Context, venueID int64, name string) error {
			_, err := staff.PairCloudOwner(ctx, venueID, name)
			return err
		},
		Apply: func(ctx context.Context, p cloud.Pairing) (bool, error) {
			// A moved clock takes no relay while it runs either; the
			// pairing is kept, and the next start refuses it (ADR-538).
			if moved {
				return false, fmt.Errorf("%w: a pairing to mez Cloud is not put to use on a moved clock", errMovedClockOutside)
			}
			return link.apply(ctx, p, func(p cloud.Pairing) (*tunnel.Client, error) { return dial(p.Relay.URL, p.Relay.Key, true) })
		},
	})
	if err != nil {
		return err
	}

	// The owner, signed in on mez Cloud's word (ADR-323, ADR-324). The key
	// is the pairing's as it stands when it is asked for, and the cloud's
	// next is kept in the file and then in memory (ADR-345).
	cloudIn, err := cloudsignin.New(cloudsignin.Options{
		DB: database, Staff: staff, Key: link.cloudKey, Log: log,
		Learn: func(_ context.Context, held, next ed25519.PublicKey) (bool, error) {
			kept, err := pairer.LearnKey(held, next)
			if err == nil && kept {
				link.learnKey(held, next)
			}
			return kept, err
		},
	})
	if err != nil {
		return err
	}

	guestCodes, err := tablecodes.New(database, venueClock.Now, nil)
	if err != nil {
		return err
	}

	// Guests paying online (ADR-220, ADR-221). With no gateway set, which is
	// the normal state, nothing here exists and nothing calls the internet.
	var payOnline api.Charges // nil with no gateway: no route, and no bill offers it
	if cfg.GatewayEnabled() {
		// A gateway that is set but cannot be used stops the start, as a
		// relay does (ADR-019): the owner believes guests can pay.
		provider, err := newGateway(cfg)
		if err != nil {
			return err
		}
		// With the webhook's secret set, the gateway's calls are taken as
		// hints to ask it now (ADR-224). Without it, the sweep asks.
		var notices gateway.Notified
		if n, ok := provider.(gateway.Notified); ok && cfg.GatewayWebhookSecret != "" {
			notices = n
		}
		online, err := charges.New(charges.Options{
			DB: database, Orders: orders, Log: log, OnChange: events.Notify, Notices: notices, Clock: venueClock,
			Gateways: func(context.Context, int64) (gateway.Gateway, error) { return provider, nil },
		})
		if err != nil {
			return err
		}
		payOnline = online
		running.push("charges", online.StartSweeper(charges.DefaultSweepEvery).Close)
		log.Info("guests can pay online", "gateway", provider.Name())
	}

	// "I had mez before" (ADR-332 to ADR-335): the service that stages a
	// venue for the next start to adopt, and the place for what a start
	// that adopted one has to say, which is filled further down.
	recoverer, err := cloudrecover.New(cloudrecover.Options{
		Cloud: exchange, DataDir: cfg.DataDir, Needed: firstRun.Needed, StartAgain: startAgain, Log: log,
	})
	if err != nil {
		return err
	}
	arrived := &arrivalSlot{}

	srv = api.New(cfg, log, build,
		api.WithClock(venueClock.Now),
		api.WithStatic(bundles),
		api.WithDBCheck(dbhealth.Check(database)),
		api.WithDiskCheck(dbhealth.Disk(database)),
		api.WithPrinterCheck(printerCheck(prints)),
		api.WithBackupCheck(backupCheck(backups)),
		api.WithVenue(venueAtStart(ctx, database, log)),
		api.WithTunnel(link.status),
		api.WithPairing(link.pairedTo),
		api.WithPublicURL(link.publicURL),
		api.WithCloudPairing(pairer),
		api.WithCloudSignIn(cloudIn),
		api.WithDevices(devices),
		api.WithFirstRun(firstRun),
		api.WithSetupToken(setupToken),
		api.WithRecovery(recoverer, arrived),
		// Where a second device opens this server, for whoever is pairing one.
		api.WithAddresses(func() ([]discover.Address, error) { return (&discover.Addresser{}).Addresses(listener.Addr().String()) }),
		api.WithNamedAddress(named),
		api.WithListenAddr(listener.Addr().String),
		api.WithTabletApp(carriedApp(log)),
		api.WithStaff(staff),
		api.WithOrders(orders),
		api.WithMenus(database),
		api.WithStream(events),
		api.WithPrints(prints),
		api.WithPrinters(printerSettings),
		api.WithSettings(venueSettings),
		api.WithMenuEditor(menuEditor),
		api.WithStock(stockBook),
		api.WithPeople(staffBook),
		api.WithAudit(trail),
		api.WithReports(rangeReports),
		api.WithFloor(floorPlan),
		api.WithShifts(shifts),
		api.WithGuests(guestCodes, web.MountGuest),
		api.WithTableCodes(guestCodes, cfg.PublicURL),
		api.WithGuestOrders(orders),
		api.WithGuestRequests(orders),
		api.WithCharges(payOnline, cfg.PublicURL),
	)

	if err := remoteNeedsRelay(cfg); err != nil {
		return err
	}
	if cfg.RelayEnabled() {
		// A relay that is set but cannot be used is a setting the owner
		// believes took, so it stops the start (ADR-019). A relay that is
		// merely unreachable stops nothing: Start returns at once and the
		// counter opens whether or not the internet is there.
		guests, err := dial(cfg.RelayURL, cfg.RelayKey, cfg.RemoteBackoffice)
		if err != nil {
			return err
		}
		if guests.BackOffice() {
			log.Info("the back office is reachable through the relay", "public_url", cfg.PublicURL)
		}
		link.connect(guests)
	}
	// Whether or not there is a tunnel now: one may be started later, and
	// is stopped here all the same.
	running.push("tunnel", link.Close)

	// What follows from this start having adopted a venue (ADR-334). Only
	// now: pairing dials the tunnel, and the tunnel is handed the server
	// built above. Nothing is served until below, so no request finds the
	// place for it empty that should not.
	if arrival := arrive(ctx, database, adopted, pairer.Pair, devices, log); arrival != nil {
		running.push("arrival", arrival.Close)
		arrived.set(arrival)
	}

	// The tunnel is handed the handler as it is. What arrives on the socket
	// is told apart from it here.
	if opts.launchTill {
		base, err := localURL(listener.Addr().String())
		if err != nil {
			return err
		}
		target := base
		if setupNeeded {
			token, err := firstrun.ReadToken(cfg.DataDir)
			if err != nil {
				return err
			}
			if !setupToken.Valid(token) {
				return errors.New("the setup link is no longer valid")
			}
			target = firstrun.SetupLink(base, token)
		}
		// The listener is bound by this process. The browser can connect
		// immediately while Serve starts accepting requests.
		go func() {
			if err := openBrowser(target, false); err != nil {
				alertBox("Open mez in your browser at " + target)
			}
		}()
	}
	if err := serve(serving.ctx, log, listener, fromTheNetwork(srv.Handler()), drainTimeout); err != nil {
		return err
	}
	if serving.again(ctx) {
		log.Info("starting again, as asked")
		return errStartAgain
	}
	return nil
}

// remoteNeedsRelay stops a venue that asked for the back office from
// outside and set no relay to carry it. Without one the setting does
// nothing, and an owner who wrote it believes it does (ADR-019).
func remoteNeedsRelay(cfg config.Config) error {
	if cfg.RemoteBackoffice && !cfg.RelayEnabled() {
		return errors.New("remote_backoffice is true but relay_url is not set: the back office is reached from outside through a relay, so set relay_url and relay_key, or set remote_backoffice to false")
	}
	return nil
}

// tunnelStatus puts the tunnel client's status into the API's words.
//
// The two packages name the same states, and this is the one place allowed
// to know both, so the mapping is written out and not left to the strings
// happening to match. internal/api must not import internal/tunnel. A venue
// with no relay has no client, and is off.
func tunnelStatus(guests *tunnel.Client) api.TunnelStatus {
	if guests == nil {
		return api.TunnelStatus{State: api.TunnelOff}
	}
	st := guests.Status()
	out := api.TunnelStatus{
		State:      translateTunnelState(st.State),
		Since:      st.Since,
		RetryAt:    st.RetryAt,
		Detail:     st.LastError,
		BackOffice: guests.BackOffice(),
	}
	if s := st.Standing; s != nil {
		out.Cloud = &api.TunnelCloud{
			State: s.State, PaidUntil: s.PaidUntil, Until: s.Until, BackOffice: s.BackOffice, Reason: s.Reason,
			LastReport: s.LastReport, MessagesURL: s.MessagesURL,
			NewestVersion: s.NewestVersion, NewestURL: s.NewestURL,
		}
	}
	return out
}

// backupCheck is the backup in health's three words (ADR-660), a read of
// what the backup already knows.
func backupCheck(backups interface{ Status() backup.Status }) func() string {
	return func() string { return translateBackupState(backups.Status().State) }
}

// printerCheck is the printers in health's three words (ADR-702), the
// print queue's last word of them, which it keeps in memory.
func printerCheck(prints interface{ Standing() printq.Standing }) func() string {
	return func() string { return translatePrinterStanding(prints.Standing()) }
}

// translatePrinterStanding puts the queue's word into health's. The two
// share their words today; written out so neither has to keep to the other.
func translatePrinterStanding(standing printq.Standing) string {
	switch standing {
	case printq.StandingOK:
		return api.CheckOK
	case printq.StandingFailing:
		return api.CheckFailing
	default:
		return api.CheckUnknown
	}
}

// translateBackupState puts the backup's state into health's words. The
// question health answers is whether what the venue sells is copied
// somewhere else: a backup that cannot reach its destination and a venue
// with none set are both no, so both are failing. Starting is not yet
// known either way.
func translateBackupState(state backup.State) string {
	switch state {
	case backup.StateOK:
		return api.CheckOK
	case backup.StateOff, backup.StateFailing:
		return api.CheckFailing
	default:
		return api.CheckUnknown
	}
}

func translateTunnelState(state tunnel.State) api.TunnelState {
	switch state {
	case tunnel.StateConnecting:
		return api.TunnelConnecting
	case tunnel.StateConnected:
		return api.TunnelConnected
	case tunnel.StateWaiting:
		return api.TunnelWaiting
	case tunnel.StateRefused:
		return api.TunnelRefused
	case tunnel.StateNotEntitled:
		return api.TunnelNotEntitled
	case tunnel.StateReplaced:
		return api.TunnelReplaced
	default:
		return api.TunnelStopped
	}
}

// publisher adapts the order service's publisher to the hub.
//
// The change itself is not passed on. The hub reads what it sends from the
// database, so all it needs is to be told that a venue has moved: that way
// a client that reconnects and a client that is already connected go down
// the same path, and neither can be sent an event that is not on disk.
func publisher(events *hub.Hub) svcorder.Publisher {
	return svcorder.PublisherFunc(func(_ context.Context, c svcorder.Change) {
		events.Notify(c.VenueID)
	})
}

// serve runs the HTTP server until ctx is cancelled, then stops accepting and
// lets the requests already in flight finish within timeout.
//
// The drain is the point. A cashier who hits Charge as the machine is being
// restarted must see that payment complete or fail, never vanish.
func serve(ctx context.Context, log *slog.Logger, listener net.Listener, h http.Handler, timeout time.Duration) error {
	srv := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: readHeaderTimeout,
		IdleTimeout:       idleTimeout,
		// net/http logs its own accept and TLS errors through a *log.Logger.
		// Routing it into slog keeps one stream instead of two.
		ErrorLog: slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}

	serving := make(chan error, 1)
	go func() { serving <- srv.Serve(listener) }()

	log.Info("listening", "addr", listener.Addr().String())

	select {
	case err := <-serving:
		// Serve stopped on its own: the listener died, which is a real failure.
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serving: %w", err)
		}
		return nil
	case <-ctx.Done():
	}

	log.Info("shutdown requested, draining requests", "timeout", timeout)

	// Not ctx: it is already cancelled, and the drain needs its own clock.
	drain, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := srv.Shutdown(drain); err != nil {
		return fmt.Errorf("draining requests after %s: %w", timeout, err)
	}

	// Serve has returned by now; take it so the goroutine does not outlive us.
	<-serving

	log.Info("stopped accepting requests")
	return nil
}

// newGateway builds the payment gateway the configuration names. It calls
// nobody: keys that are wrong are found out by the first charge. Nothing
// it returns or says carries the secret.
func newGateway(cfg config.Config) (gateway.Gateway, error) {
	switch cfg.Gateway {
	case config.GatewayRazorpay:
		if cfg.GatewayKeyID == "" || cfg.GatewayKeySecret == "" {
			return nil, errors.New("gateway is razorpay, and gateway_key_id and gateway_key_secret are not both set")
		}
		return razorpay.New(razorpay.Options{KeyID: cfg.GatewayKeyID, KeySecret: cfg.GatewayKeySecret, WebhookSecret: cfg.GatewayWebhookSecret})
	case config.GatewayStripe:
		if cfg.GatewayKeySecret == "" {
			return nil, errors.New("gateway is stripe, and gateway_key_secret, its secret key, is not set")
		}
		// Stripe makes no payment page with nowhere to send the guest back
		// to, so without this every charge would be refused.
		if cfg.PublicURL == "" {
			return nil, errors.New("gateway is stripe, and public_url is not set: stripe needs the address to send a guest back to")
		}
		return stripe.New(stripe.Options{SecretKey: cfg.GatewayKeySecret, WebhookSecret: cfg.GatewayWebhookSecret})
	default:
		return nil, fmt.Errorf("gateway %q: this build has no adapter for it", cfg.Gateway)
	}
}
