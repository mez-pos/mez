package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/backup"
	"github.com/mez-pos/mez/internal/config"
	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/fsperm"
	"github.com/mez-pos/mez/internal/restore"
	"github.com/mez-pos/mez/internal/service/firstrun"
	"github.com/mez-pos/mez/internal/service/restored"
)

// restoreSecretEnv is where `mez restore` reads a bucket's secret from.
// Not a flag: a flag is in the shell's history and in the list of running
// programs for as long as the restore takes.
const restoreSecretEnv = "MEZ_RESTORE_SECRET_ACCESS_KEY"

// ErrVenueThere and ErrStillRunning are the two refusals of a data
// directory. They and the checks that make them are internal/restore's,
// shared with a server that restores itself (ADR-333).
var (
	ErrVenueThere   = restore.ErrVenueThere
	ErrStillRunning = restore.ErrStillRunning
)

// restoreOptions is everything `mez restore` takes.
type restoreOptions struct {
	DataDir    string
	From       string // a folder
	ConfigFile string // a backup.json
	Bucket     backup.S3
	Generation string
	List       bool
}

// runRestore is `mez restore`: a venue brought back from its backup into
// an empty data directory (phase 12 Task 4f, ADR-278).
//
// It is a command and not a screen because the thing it restores is the
// thing a screen would be served by. It never writes over a venue: the
// database in the way may be the only other copy, and whether it is worse
// than the backup is for a person to decide, by moving it aside.
func runRestore(args []string, stdout io.Writer) error {
	opts, err := parseRestoreFlags(args, stdout)
	if err != nil {
		return err
	}
	from, err := opts.destination(os.Getenv)
	if err != nil {
		return err
	}
	ctx := context.Background()
	// Litestream says what it is doing through Go's default logger when
	// it restores, in its own words and its own format, in the middle of
	// what this prints for an owner. This process does nothing else.
	slog.SetDefault(quietLog())

	if opts.List {
		return restoreRefused(opts, from, listGenerations(ctx, stdout, opts, from))
	}

	var shared []string
	if opts.DataDir != "" {
		shared = append(shared, "-data-dir", opts.DataDir)
	}
	cfg, err := config.LoadArgs(shared)
	if err != nil {
		return err
	}
	// A folder to restore from that is the data directory, or in it, is
	// refused as it would be as a destination: it is not a backup of this
	// directory if it is this directory.
	if err := from.Validate(cfg.DataDir); err != nil {
		return fmt.Errorf("restore: -data-dir %s: %w", cfg.DataDir, err)
	}
	// Said before a backup is read, which can take minutes: a directory
	// that cannot be used will not take what it brings back (ES-8).
	if err := replaceableDataDir("mez restore", cfg.DataDir, false); err != nil {
		return err
	}
	dbPath := filepath.Join(cfg.DataDir, db.FileName)
	// Asked now for its refusal alone: a venue here is refused before a
	// backup is read. Whether the install is empty is asked again below,
	// once nothing else can start here, and that answer is the one used.
	if _, err := restore.EmptyInstall(ctx, dbPath); err != nil {
		return err
	}

	generation, found, err := chooseGeneration(ctx, from, opts.Generation)
	if err != nil {
		return restoreRefused(opts, from, err)
	}

	if err := replaceableDataDir("mez restore", cfg.DataDir, true); err != nil {
		return err
	}
	// Held while the venue is written in, so that no server starts on a
	// database half restored, or makes an empty one where it is going;
	// and refused while a server holds it, saying which, before anything
	// here is changed (ADR-556).
	held, err := holdForCommand(cfg.DataDir, "restore")
	if err != nil {
		return err
	}
	// The lock goes with the process in any case.
	defer func() { _ = held.Release() }()
	// Asked again now that nothing else can start here: a server started
	// and stopped since the first look may have made a venue.
	empty, err := restore.EmptyInstall(ctx, dbPath)
	if err != nil {
		return err
	}
	// As the server does on its way up (ADR-259): what is about to be
	// written here is a venue's sales.
	if err := fsperm.Restrict(cfg.DataDir); err != nil {
		fmt.Fprintf(stdout, "  Could not restrict %s to its owner: %v\n", cfg.DataDir, err)
	}

	aside := ""
	if empty {
		if err := restore.NotRunning(ctx, dbPath); err != nil {
			return err
		}
		if aside, err = restore.MoveAside(dbPath, time.Now()); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "A new install with no venue was here. Its empty database is moved to %s\n", aside)
	}

	fmt.Fprintf(stdout, "Restoring from %s\n", from.Destination())
	fmt.Fprintf(stdout, "  The backup begun %s, last written %s\n", localTime(generation.Began), localTime(generation.Last))
	// Word that the venue owes new series, before it is written: a restore
	// cut short from here on is finished by the next start (ADR-688).
	later := laterThan(found, generation)
	if err := restore.OweSeries(cfg.DataDir, restore.SeriesOwed{Generation: generation.Name, Written: generation.Last, Later: later}); err != nil {
		return err
	}
	if err := backup.RestoreGeneration(ctx, from, generation.Name, dbPath); err != nil {
		// Nothing was restored, so nothing is owed: a start before the next
		// restore would start series for a venue that is not here.
		_ = restore.SeriesStarted(cfg.DataDir)
		if errors.Is(err, backup.ErrDamaged) {
			return damagedRefusal(stdout, opts, from, generation, found, err, aside, cfg.DataDir)
		}
		if aside != "" {
			// Said, because the next thing this computer does is start mez,
			// which would make a new empty database and show the wizard.
			return fmt.Errorf("restore: %w. Nothing was restored, and there is now no database in %s: run this again before starting mez", err, cfg.DataDir)
		}
		return restoreRefused(opts, from, fmt.Errorf("restore: %w", err))
	}
	fmt.Fprintf(stdout, "  The database is restored and checked: %s\n", dbPath)
	// Kept now the venue is back, whatever fails after: where it came from,
	// offered and not turned on, and when that last had everything, so the
	// days no backup holds count from then and not from never (ADR-694).
	now := time.Now()
	kept := offerBackup(cfg.DataDir, from, now)
	if err := backup.NoteRestored(cfg.DataDir, backup.Whole{At: generation.Last, Destination: from.Tidy().Destination()}); err != nil {
		fmt.Fprintf(stdout, "  When the backup was last written could not be kept (%v): until this venue backs up again, every day it traded is counted as not backed up.\n", err)
	}

	// From here the venue's sales are back. What follows can fail without
	// taking that away, and says so.
	photos, photosErr := backup.RestorePhotos(ctx, from, filepath.Join(cfg.DataDir, "photos"))
	switch {
	case photosErr != nil:
		fmt.Fprintf(stdout, "  %d menu photos restored, and not all of them: %v\n", photos, photosErr)
	case photos == 0:
		fmt.Fprintln(stdout, "  No menu photos in the backup.")
	default:
		fmt.Fprintf(stdout, "  %d menu photos restored.\n", photos)
	}

	venues, err := summarise(ctx, stdout, dbPath)
	if err != nil {
		var newer *db.NewerError
		if errors.As(err, &newer) {
			return newerRestored(dbPath, newer)
		}
		return fmt.Errorf("restore: the database was restored to %s, and could not be opened to say what is in it: %w", dbPath, err)
	}
	// The backup may be seconds behind the bills printed before the
	// failure: new series, so none of their numbers is issued again. Not
	// started here, they are at mez's next start, which refuses to serve
	// the venue until they are.
	if err := newSeries(ctx, stdout, dbPath, restored.From{Generation: generation.Name, Written: generation.Last, Later: later}, now); err != nil {
		return fmt.Errorf("restore: the database is restored to %s, and new invoice and credit-note series could not be started: %w. "+
			"mez tries again as it starts, and does not serve the venue until they are", dbPath, err)
	}
	if err := restore.SeriesStarted(cfg.DataDir); err != nil {
		fmt.Fprintf(stdout, "  %v: mez starts another pair of series as it starts.\n", err)
	}
	// An unfinished setup here drew a token that opens nothing now that a
	// venue is (EO-19). A backup made before its venue was still needs one.
	if venues > 0 {
		if err := firstrun.RemoveToken(cfg.DataDir); err != nil {
			fmt.Fprintf(stdout, "  The link of the setup that was not finished here could not be removed (%v): mez removes it as it starts.\n", err)
		}
	}

	fmt.Fprint(stdout, "\nStart mez and look at the last invoices before selling on it.\n\n")
	kept.say(stdout, from)
	if photosErr != nil {
		return fmt.Errorf("restore: the database is restored, and the photos are not all: %w", photosErr)
	}
	return nil
}

// offered is what became of the destination a restore came from: kept to
// be offered, not kept because the directory backs up somewhere already,
// or not kept, and why.
type offered struct {
	backsUp bool
	err     error
}

// offerBackup keeps the destination the venue was restored from, to be
// offered on the Backup page and not turned on (Phase 20 Task 42c2,
// ADR-694): ADR-278's reason stands, a copy restored to look at last week
// must not begin a newer backup where the venue, still trading, backs up.
// A bucket's secret is kept with it, as backup.json keeps one, so that it
// is not typed again. An offer an earlier restore here left is never left
// in its place: the page would offer where this venue did not come from.
func offerBackup(dataDir string, from backup.Config, now time.Time) offered {
	if _, err := os.Stat(filepath.Join(dataDir, backup.ConfigFile)); err == nil {
		// A new install on which a backup had already been set: nothing to
		// offer. The start removes one left here too, beside a destination.
		_ = backup.DropOffer(dataDir)
		return offered{backsUp: true}
	}
	if err := backup.SaveOffer(dataDir, backup.Offer{Config: from, RestoredAt: now}); err != nil {
		_ = backup.DropOffer(dataDir)
		return offered{err: err}
	}
	return offered{}
}

// say tells the owner what to do about the backup, which is off.
func (o offered) say(stdout io.Writer, from backup.Config) {
	switch {
	case o.backsUp:
		fmt.Fprintf(stdout, `This directory already has a %s, so this copy backs up to
where that says as soon as mez starts, in a run of its own beside any
other there. Look at Settings, Backup once it is up.
`, backup.ConfigFile)
	case o.err != nil:
		fmt.Fprintf(stdout, `Backups are off on this copy. Turn them on again under Settings, Backup
(where it was restored from could not be kept to offer there: %v).
If the computer this came from is still selling, give this copy a
different folder or bucket.
`, o.err)
	default:
		fmt.Fprintf(stdout, `Backups are off on this copy. Under Settings, Backup, mez offers to back up to
%s again, in one press: take it if the computer this came
from is not selling on it. If it is, give this copy a different folder or
bucket, or the next restore from there may bring back this copy and not the
venue.
`, from.Tidy().Destination())
	}
}

// quietLog is a logger for the databases this command opens. What it
// prints is for an owner, and "migration applied" forty times is not; what
// goes wrong is returned and said once.
func quietLog() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// destination is where to restore from, as the flags, a backup.json or
// both say it.
func (o restoreOptions) destination(getenv func(string) string) (backup.Config, error) {
	given := 0
	for _, set := range []bool{o.From != "", o.ConfigFile != "", o.Bucket.Bucket != ""} {
		if set {
			given++
		}
	}
	if given != 1 {
		return backup.Config{}, errors.New("restore: say where the backup is, one way: -from FOLDER, or -bucket NAME with its flags, or -config with a saved backup.json")
	}

	switch {
	case o.From != "":
		folder, err := filepath.Abs(o.From)
		if err != nil {
			return backup.Config{}, fmt.Errorf("restore: -from %s: %w", o.From, err)
		}
		return backup.Config{Kind: backup.KindFolder, Folder: folder}, nil
	case o.ConfigFile != "":
		// LoadConfig reads the file of that name in a directory, and checks
		// the destination against that directory as the data directory.
		if filepath.Base(o.ConfigFile) != backup.ConfigFile {
			return backup.Config{}, fmt.Errorf("restore: -config must be a file called %s", backup.ConfigFile)
		}
		cfg, err := backup.LoadConfig(filepath.Dir(o.ConfigFile))
		if err != nil {
			return backup.Config{}, fmt.Errorf("restore: %w", err)
		}
		if !cfg.Enabled() {
			return backup.Config{}, fmt.Errorf("restore: %s names no destination", o.ConfigFile)
		}
		return cfg, nil
	default:
		b := o.Bucket
		b.SecretAccessKey = getenv(restoreSecretEnv)
		if b.SecretAccessKey == "" {
			return backup.Config{}, fmt.Errorf("restore: set %s to the bucket's secret access key. It is read from the environment and not from a flag, so that it is not left in the shell's history", restoreSecretEnv)
		}
		return backup.Config{Kind: backup.KindS3, S3: b}, nil
	}
}

// chooseGeneration is the generation named, or the newest that holds
// anything. Which one is taken is always said: generations sort by the
// clock of the machine that began them, and a clock can be wrong.
//
// It returns every generation at the destination too, newest first: a
// restore refused for a damaged one lists the others (EO-17).
func chooseGeneration(ctx context.Context, from backup.Config, name string) (backup.Generation, []backup.Generation, error) {
	found, err := backup.Generations(ctx, from)
	if err != nil {
		return backup.Generation{}, nil, fmt.Errorf("restore: %w", err)
	}
	for _, g := range found {
		switch {
		case name != "" && g.Name == name && g.Empty():
			return backup.Generation{}, found, fmt.Errorf("restore: the backup %s has nothing in it: %w. `mez restore -list` shows the others", name, errEmptyGeneration)
		case name != "" && g.Name == name, name == "" && !g.Empty():
			return g, found, nil
		}
	}
	if name != "" {
		return backup.Generation{}, found, fmt.Errorf("restore: %w: %s. `mez restore -list` shows what is there", backup.ErrNoSuchGeneration, name)
	}
	return backup.Generation{}, found, fmt.Errorf("restore: %w: %s", backup.ErrNothingToRestore, from.Destination())
}

// laterThan is how many generations in found, newest first, were begun after
// taken: those before it in the list, nothing in them or not (Phase 20 Task
// 42c1). Each may be a venue restored and backed up here again, whose series
// the new ones pass over (restored.From.Later). By their names, which are
// the clocks that began them: a clock set wrong can only count one too many
// or too few, and too many costs a series name.
func laterThan(found []backup.Generation, taken backup.Generation) int {
	for i, g := range found {
		if g.Name == taken.Name {
			return i
		}
	}
	return 0
}

// listGenerations prints what a destination holds, newest first.
func listGenerations(ctx context.Context, stdout io.Writer, o restoreOptions, from backup.Config) error {
	found, err := backup.Generations(ctx, from)
	if err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	fmt.Fprintf(stdout, "At %s\n", from.Destination())
	if len(found) == 0 {
		near := ""
		if from.Kind == backup.KindFolder {
			near = nearWords(o, from.Folder)
		}
		if near == "" {
			fmt.Fprintln(stdout, "  There is no backup here.")
		} else {
			fmt.Fprintf(stdout, "  There is no backup here, and %s.\n", near)
		}
		return nil
	}
	fmt.Fprintln(stdout, "  A backup is one unbroken run of backing up. A new one begins when the one")
	fmt.Fprintln(stdout, "  before cannot be carried on: a new drive, a restored venue, a changed folder.")
	fmt.Fprintln(stdout)
	chosen := false
	for _, g := range found {
		switch {
		case g.Empty():
			fmt.Fprintf(stdout, "  %s   begun %s, and nothing in it\n", g.Name, localTime(g.Began))
		case !chosen:
			chosen = true
			fmt.Fprintf(stdout, "  %s   begun %s, last written %s   (the one a restore takes)\n", g.Name, localTime(g.Began), localTime(g.Last))
		default:
			fmt.Fprintf(stdout, "  %s   begun %s, last written %s\n", g.Name, localTime(g.Began), localTime(g.Last))
		}
	}
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, "  To restore one that is not the newest: mez restore -generation NAME ...")
	return nil
}

// newerRestored is a backup a newer mez made, restored and then refused
// by this one (ADR-552). The restore stands: the database is the venue's,
// as it was backed up, and the mez it names opens it.
func newerRestored(dbPath string, e *db.NewerError) error {
	by, install := "a newer mez", "the newest mez"
	if e.By != "" {
		by, install = "mez "+e.By, "mez "+e.By+" or newer"
	}
	this := "this mez"
	if e.This != "" {
		this = "this mez (" + e.This + ")"
	}
	return fmt.Errorf("restore: the backup was made by %s, and %s is older and would misread it, so it has not opened it. "+
		"The database is restored to %s as it was backed up: install %s, then start mez", by, this, dbPath, install)
}

// localTime is a time for a person at this machine. A zero time is not
// known.
func localTime(at time.Time) string {
	if at.IsZero() {
		return "at a time not known"
	}
	return at.Local().Format(dateTimeLayout)
}

// summarise opens the restored database the way the server will, brings
// its schema up to this binary's, and says what is in it: enough for an
// owner to see it is their venue and how recent.
//
// It returns how many venues the database holds.
func summarise(ctx context.Context, stdout io.Writer, dbPath string) (int, error) {
	log := quietLog()
	database, err := db.Open(ctx, db.Options{Path: dbPath, Log: log, Release: buildInfo().Version})
	if err != nil {
		return 0, err
	}
	defer func() {
		if err := database.Close(context.Background()); err != nil {
			log.Warn("closing the restored database", "error", err)
		}
	}()
	if err := database.Migrate(ctx); err != nil {
		return 0, err
	}

	venues, err := database.Queries().ListVenues(ctx)
	if err != nil {
		return 0, err
	}
	if len(venues) == 0 {
		fmt.Fprintln(stdout, "  There is no venue in it yet: it was backed up before the setup wizard was finished.")
		return 0, nil
	}
	for _, v := range venues {
		invoices, err := database.Queries().InvoicesForVenue(ctx, v.ID)
		if err != nil {
			return 0, err
		}
		if len(invoices) == 0 {
			fmt.Fprintf(stdout, "  %s: no invoices yet.\n", v.Name)
			continue
		}
		last := invoices[0]
		for _, inv := range invoices {
			if inv.IssuedAt.After(last.IssuedAt) {
				last = inv
			}
		}
		fmt.Fprintf(stdout, "  %s: %d invoices, the last %s, issued %s.\n", v.Name, len(invoices), last.InvoiceNo, localTime(last.IssuedAt))
	}
	return len(venues), nil
}

// startOwedSeries starts the new series a restored venue owes, where word of
// them is left in dataDir (ADR-688): what the start that adopts a staged
// restore does, and what finishes a `mez restore` cut short. A venue that
// cannot start them is not served: selling on from the old series could
// issue the numbers of bills printed before the failure again.
func startOwedSeries(ctx context.Context, dataDir string, database *db.DB, log *slog.Logger) error {
	owed, err := restore.SeriesOwedIn(dataDir)
	if err != nil || owed == nil {
		return err
	}
	restores, err := restored.NewSeries(ctx, database, time.Now(), restored.From{Generation: owed.Generation, Written: owed.Written, Later: owed.Later})
	if err != nil {
		return fmt.Errorf("the venue was restored from its backup, and its new invoice and credit-note series could not be started. "+
			"It is not served on the old ones, whose next numbers may be on bills printed before the failure: %w", err)
	}
	for _, r := range restores {
		log.Info("the restored venue issues from new series", "venue", r.Venue,
			"last_invoice_in_backup", r.InvoicesWere.No, "next_invoice", r.Invoices.No, "next_credit_note", r.Credits.No,
			"print_jobs_held", r.HeldJobs)
	}
	if err := restore.SeriesStarted(dataDir); err != nil {
		log.Warn("the restored venue's new series are started, and the word of them could not be removed: the next start starts another", "error", err)
	}
	return nil
}

// newSeries starts each venue's new invoice and credit-note series (Phase 20
// Task 42a1, ADR-688), and says what they are and from which number bills
// printed before the failure may exist on paper.
func newSeries(ctx context.Context, stdout io.Writer, dbPath string, from restored.From, now time.Time) error {
	log := quietLog()
	database, err := db.Open(ctx, db.Options{Path: dbPath, Log: log, Release: buildInfo().Version})
	if err != nil {
		return err
	}
	defer func() {
		if err := database.Close(context.Background()); err != nil {
			log.Warn("closing the restored database", "error", err)
		}
	}()
	restores, err := restored.NewSeries(ctx, database, now, from)
	if err != nil {
		return err
	}
	for _, r := range restores {
		fmt.Fprintf(stdout, "\n%s: new series start now, so that the numbers of bills printed before the failure are not issued again.\n", r.Venue)
		for _, s := range []struct {
			what      string
			was, next restored.Series
		}{{"Invoices", r.InvoicesWere, r.Invoices}, {"Credit notes", r.CreditsWere, r.Credits}} {
			if s.was.No == "" {
				fmt.Fprintf(stdout, "  %s: none in the backup; the next is %s.\n", s.what, s.next.No)
				continue
			}
			fmt.Fprintf(stdout, "  %s: the last in the backup is %s; the next is %s.\n", s.what, s.was.No, s.next.No)
		}
		switch {
		case from.Later == 1:
			fmt.Fprintln(stdout, "  This is not the newest backup here: one was begun after it, by a restore perhaps, which may have\n"+
				"  started series of its own. So one series is passed over, and none of its numbers is issued again.")
		case from.Later > 1:
			fmt.Fprintf(stdout, "  This is not the newest backup here: %d were begun after it, by restores perhaps, which may have\n"+
				"  started series of their own. So %d series are passed over, and none of their numbers is issued again.\n", from.Later, from.Later)
		}
		fmt.Fprintf(stdout, "  Bills and credit notes issued after the backup was last written (%s) may be on paper, and are not in mez:\n"+
			"  they keep their numbers, and are in no report or tax file here. Give the paper copies to your accountant.\n", localTime(from.Written))
		if r.TemplateReset {
			fmt.Fprintf(stdout, "  The number format could not tell a new series from the old one: it is now %s.\n", r.Template)
		}
		fmt.Fprintf(stdout, "  The new prefixes can be changed under Settings, Tax and numbering, before the first sale,\n"+
			"  and not back to %s or %s before the next financial year: their next numbers may be on paper.\n", r.InvoicesWere.Prefix, r.CreditsWere.Prefix)
		if r.HeldJobs > 0 {
			fmt.Fprintf(stdout, "  %s not printed in the backup may have printed before the failure, so %s held, not printed again by %s.\n"+
				"  On the till's print queue, Retry prints one again, headed REPEAT; Cancel lets it go.\n",
				printJobs(r.HeldJobs), isAre(r.HeldJobs), itThem(r.HeldJobs))
		}
	}
	return nil
}

// printJobs is "1 print job", "3 print jobs".
func printJobs(n int64) string {
	if n == 1 {
		return "1 print job"
	}
	return fmt.Sprintf("%d print jobs", n)
}

// isAre and itThem agree a sentence with how many jobs it is of.
func isAre(n int64) string {
	if n == 1 {
		return "it is"
	}
	return "they are"
}

func itThem(n int64) string {
	if n == 1 {
		return "itself"
	}
	return "themselves"
}

// parseRestoreFlags reads the command line for restore.
func parseRestoreFlags(args []string, out io.Writer) (restoreOptions, error) {
	var o restoreOptions
	set := flag.NewFlagSet("mez restore", flag.ContinueOnError)
	set.SetOutput(out)
	set.Usage = func() {
		fmt.Fprint(out, strings.TrimLeft(`
mez restore brings a venue back from its backup, into a data directory
with no venue in it. Stop mez first if it is running on that directory.

  mez restore -from D:\mez-backup
  mez restore -from D:\mez-backup -list
  mez restore -from D:\mez-backup -generation 20261120T090000Z-a1b2c3
      (a backup that is not the newest, by its name from -list)
  mez restore -bucket corner-cafe -endpoint https://ACCOUNT.r2.cloudflarestorage.com -access-key-id KEY
      (with `+restoreSecretEnv+` set to the secret)

`, "\n"))
		set.PrintDefaults()
	}
	set.StringVar(&o.DataDir, "data-dir", "", "the directory to restore into (default: as the server resolves it)")
	set.StringVar(&o.From, "from", "", "the folder the backup is in")
	set.StringVar(&o.ConfigFile, "config", "", "a saved backup.json naming the destination, in place of -from or -bucket")
	set.StringVar(&o.Bucket.Bucket, "bucket", "", "the bucket the backup is in")
	set.StringVar(&o.Bucket.Path, "path", "", "the folder in the bucket (default mez)")
	set.StringVar(&o.Bucket.Endpoint, "endpoint", "", "the service's address, for anything but Amazon S3")
	set.StringVar(&o.Bucket.Region, "region", "", "the bucket's region, for Amazon S3")
	set.StringVar(&o.Bucket.AccessKeyID, "access-key-id", "", "the bucket's access key id; the secret is read from "+restoreSecretEnv)
	set.StringVar(&o.Generation, "generation", "", "restore this backup and not the newest, by its name from -list")
	set.BoolVar(&o.List, "list", false, "list the backups at the destination and restore nothing")
	if err := parseCommandFlags(set, args); err != nil {
		return restoreOptions{}, err
	}
	return o, nil
}
