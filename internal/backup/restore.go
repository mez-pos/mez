package backup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/benbjohnson/litestream"
)

// ErrNothingToRestore is a destination with no backup in it.
var ErrNothingToRestore = errors.New("there is no backup at the destination")

// ErrDestinationMissing is a destination that is not there to restore
// from: a drive not plugged in, a share not mounted. Not the same as one
// that is there and empty.
var ErrDestinationMissing = errors.New("the backup destination cannot be found")

// ErrWouldOverwrite is a restore asked to write where a file already is.
var ErrWouldOverwrite = errors.New("a file is already there, and a restore does not write over one")

// ErrDamaged is a generation that cannot be restored because of what is in
// it: a file cut short, changed, or missing from it (EO-17). It is not the
// destination's fault, a drive unplugged or a line that dropped, which a try
// again can mend: this generation will not restore, and another may.
var ErrDamaged = errors.New("a file in this backup is damaged or missing")

// DamagedError is ErrDamaged with what Litestream said of it, for whoever
// helps to search for.
type DamagedError struct{ Err error }

func (e *DamagedError) Error() string { return ErrDamaged.Error() + ": " + e.Err.Error() }

func (e *DamagedError) Is(target error) bool { return target == ErrDamaged }

func (e *DamagedError) Unwrap() error { return e.Err }

// Restore writes the most recent state held at the destination to a new
// database file at outputPath, and checks it before returning.
//
// It never writes over a file. The database it would replace may be the
// only other copy of the venue, and whether it is worse than the backup is
// for a person to decide, by moving it aside.
func Restore(ctx context.Context, cfg Config, outputPath string) error {
	if !cfg.Enabled() {
		return ErrOff
	}
	if outputPath == "" {
		return errors.New("backup: no path to restore to")
	}
	if _, err := os.Stat(outputPath); err == nil {
		return fmt.Errorf("backup: restoring to %s: %w", outputPath, ErrWouldOverwrite)
	}
	// The same checks a running backup gets: a bucket with no key would
	// send the SDK looking through the environment for one.
	if err := cfg.Validate(filepath.Dir(outputPath)); err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	if err := destinationThere(cfg); err != nil {
		return err
	}

	// The newest generation with a whole copy in it. One begun and never
	// finished (the line dropped as the first copy went) has nothing to
	// restore, and the one before it is the venue's backup still.
	listCtx, cancel := context.WithTimeout(ctx, listPhotosTimeout)
	found, err := generations(listCtx, cfg)
	cancel()
	if err != nil {
		return fmt.Errorf("backup: restoring from %s: %w", cfg.Destination(), err)
	}
	for _, generation := range found {
		err := restoreGeneration(ctx, cfg, generation, outputPath)
		if errors.Is(err, ErrNothingToRestore) {
			continue
		}
		if err != nil {
			return fmt.Errorf("backup: restoring from %s: %w", cfg.Destination(), err)
		}
		return nil
	}
	return fmt.Errorf("backup: restoring from %s: %w", cfg.Destination(), ErrNothingToRestore)
}

func restoreGeneration(ctx context.Context, cfg Config, generation, outputPath string) error {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	replica := litestream.NewReplicaWithClient(nil, newDestination(cfg, generation, log).client)
	opt := litestream.NewRestoreOptions()
	opt.OutputPath = outputPath
	// The whole of it. A restore is rare, and a restored database that is
	// quietly damaged is worse than one that is known to be missing.
	opt.IntegrityCheck = litestream.IntegrityCheckFull

	if err := replica.Restore(ctx, opt); err != nil {
		if errors.Is(err, litestream.ErrNoSnapshots) || errors.Is(err, litestream.ErrTxNotAvailable) {
			// Nothing in it is a generation begun and never written to, and
			// the one before it is the venue's backup still. Files in it and
			// nothing to restore from them is a run with a file missing from
			// it: the generation `mez restore -list` showed, damaged, not
			// one to pass by for an older one without a word.
			if _, last, boundsErr := replica.TimeBounds(ctx); boundsErr == nil && !last.IsZero() && ctx.Err() == nil {
				return &DamagedError{Err: err}
			}
			return ErrNothingToRestore
		}
		return damaged(ctx, cfg, outputPath, err)
	}
	return nil
}

// damaged is why a generation did not restore: ErrDamaged where it was the
// generation's own fault (Phase 20 Task 42c1, EO-17), and err as it is where
// the fault has a name of the destination's or of this computer's (a line
// that dropped, a key refused, a disk full, a folder it may not read, a
// storage service's own refusal), where it was in the files this computer
// writes beside outputPath (a virus scanner holding the one being written,
// a failing disk), where the restore was stopped, or where the destination
// is no longer there. Litestream says a damaged file in its own words
// ("decode database: decode page 1: read page header 5: unexpected EOF", a
// checksum, the integrity check), and a file missing from a generation as a
// file not found in a folder that is.
func damaged(ctx context.Context, cfg Config, outputPath string, err error) error {
	if ctx.Err() != nil || writing(err, outputPath) {
		return err
	}
	switch causeOf(err) {
	case CauseUnreached, CauseKey, CauseBucketGone, CauseDenied, CauseFull:
		return err
	}
	// A service's code is the service speaking (slow down, try later, an
	// error of its own), and not a file of the backup, unless the code is
	// that the file is not there.
	var coded interface{ ErrorCode() string }
	if errors.As(err, &coded) && coded.ErrorCode() != "NoSuchKey" {
		return err
	}
	// A drive pulled out as it was read is the drive, not the backup on it.
	if gone := destinationThere(cfg); gone != nil {
		return gone
	}
	return &DamagedError{Err: err}
}

// writing reports whether err is about a file in the folder a restore
// writes to, the database's: then it is this computer's, whatever it says.
func writing(err error, outputPath string) bool {
	if outputPath == "" {
		return false
	}
	dir := filepath.Dir(outputPath)
	var pe *fs.PathError
	if errors.As(err, &pe) && within(pe.Path, dir) {
		return true
	}
	var le *os.LinkError
	return errors.As(err, &le) && (within(le.Old, dir) || within(le.New, dir))
}
