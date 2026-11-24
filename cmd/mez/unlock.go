package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/config"
	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/logging"
)

// ErrNotLocked is `mez unlock` asked to clear a person's lock that is not there.
var ErrNotLocked = errors.New("that person is not locked")

// ErrDeviceNotLocked is `mez unlock` asked to clear a device's lock that is
// not there.
var ErrDeviceNotLocked = errors.New("that device is not locked")

// unlockOptions is everything `mez unlock` takes.
type unlockOptions struct {
	DataDir string
	Staff   string
	// Device is a device's id, dev_..., to clear its lock instead (ADR-610).
	Device string
}

// runUnlock is `mez unlock`: a person's lock cleared at the machine itself.
//
// Five wrong PINs lock a person for fifteen minutes, and the third such
// lockout in a day locks them until someone with staff.manage clears it in
// the back office (ADR-260). Anyone at a till can lock a named colleague
// that way, the owner included, and if every person who could clear a lock
// is locked there is no screen left to do it from. Being sat at the machine
// is the trust `mez pair` relies on, so the same door is open here, and no
// more of it: this clears one person's lock, either kind (EO-6), or one
// device's (`-device`, EO-8), and changes nothing else. With neither it
// lists what is locked, with the ids to clear it by (unlock_device.go).
func runUnlock(args []string, stdout io.Writer) error {
	opts, err := parseUnlockFlags(args, stdout)
	if err != nil {
		return err
	}

	var shared []string
	if opts.DataDir != "" {
		shared = append(shared, "-data-dir", opts.DataDir)
	}
	cfg, err := config.LoadArgs(shared)
	if err != nil {
		return err
	}
	path := filepath.Join(cfg.DataDir, db.FileName)
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("unlock: there is no database at %s: run `mez setup` first, or pass -data-dir", path)
		}
		return fmt.Errorf("unlock: %w", err)
	}

	ctx := context.Background()
	log := logging.Bootstrap()
	// A sim build's moved clock, if it has one (ADR-538).
	now, err := openClock(log, "")
	if err != nil {
		return err
	}
	database, err := db.Open(ctx, db.Options{Path: path, Log: log, Release: buildInfo().Version})
	if err != nil {
		return err
	}
	defer func() {
		if err := database.Close(context.Background()); err != nil {
			log.Warn("closing the database", "error", err)
		}
	}()
	if err := database.Migrate(ctx); err != nil {
		return err
	}

	switch {
	case opts.Device != "":
		done, err := unlockDevice(ctx, database, opts.Device, now.Now())
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "  %s (%s) is unlocked: PINs can be typed on it again.\n  Cleared: %s.\n", done.Name, opts.Device, done.what())
	case opts.Staff != "":
		done, err := unlockStaff(ctx, database, opts.Staff, now.Now())
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "  %s (%s) is unlocked and can sign in again.\n  Cleared: %s.\n", done.Name, opts.Staff, done.what())
	default:
		// Listing is the first step and not a mistake: it changes nothing.
		return writeLocked(ctx, stdout, database, now.Now())
	}
	return nil
}

// parseUnlockFlags reads the command line for unlock.
func parseUnlockFlags(args []string, out io.Writer) (unlockOptions, error) {
	var o unlockOptions
	set := flag.NewFlagSet("mez unlock", flag.ContinueOnError)
	set.SetOutput(out)
	set.StringVar(&o.DataDir, "data-dir", "", "directory holding the database (default: as the server resolves it)")
	set.StringVar(&o.Staff, "staff", "", "a person's id, stf_..., to clear their lock (with neither, what is locked is listed)")
	set.StringVar(&o.Device, "device", "", "a device's id, dev_..., to clear the lock wrong PINs set on it")
	if err := set.Parse(args); err != nil {
		return unlockOptions{}, err
	}
	if set.NArg() > 0 {
		return unlockOptions{}, fmt.Errorf("unlock: unexpected argument %q", set.Arg(0))
	}
	if o.Staff != "" && o.Device != "" {
		return unlockOptions{}, errors.New("unlock: give -staff or -device, not both: one lock at a time")
	}
	return o, nil
}

// unlocked is what `mez unlock` cleared, for its answer.
type unlocked struct {
	Name string
	// HardReason is why the lock that stays until cleared fell, when there
	// was one: it is said rather than the timed lock under it.
	HardReason string
	// Left is what was left of the timed lock, when there was no hard one.
	Left time.Duration
}

// what says which lock was cleared.
func (u unlocked) what() string {
	if u.HardReason != "" {
		return fmt.Sprintf("the lock that stays until someone clears it (%s)", u.HardReason)
	}
	p := auth.DefaultStaffLockout
	return fmt.Sprintf("the %d-minute lock after %d wrong PINs, with %s of it left", int(p.Window/time.Minute), p.MaxFailures, minutesText(u.Left))
}

// minutesText is a wait in whole minutes, rounded up: a lock with seconds
// left still has a minute to wait out.
func minutesText(d time.Duration) string {
	n := int((d + time.Minute - 1) / time.Minute)
	if n == 1 {
		return "1 minute"
	}
	return fmt.Sprintf("%d minutes", n)
}

// unlockStaff clears one person's lock in one transaction, the hard one or
// the timed one five wrong PINs set (EO-6), as the back office's Unlock
// does (auth.ClearStaffLock), and says which. A person under neither is
// ErrNotLocked. The sessions a hard lock ended stay ended: the person signs
// in afresh.
//
// A refusal meant for the person at the machine (nobody of that id, nobody
// locked) leaves the transaction as nothing written and is returned after
// it, so it is said in its own words and not the database's.
func unlockStaff(ctx context.Context, database *db.DB, publicID string, now time.Time) (unlocked, error) {
	var done unlocked
	var refused error
	err := database.WriteTx(ctx, func(q *gen.Queries) error {
		row, err := q.StaffByPublicID(ctx, publicID)
		if errors.Is(err, sql.ErrNoRows) {
			refused = fmt.Errorf("unlock: no person has the id %q", publicID)
			return nil
		}
		if err != nil {
			return fmt.Errorf("unlock: reading %s: %w", publicID, err)
		}
		done = unlocked{Name: row.Name}
		if row.LockedAt.Valid {
			done.HardReason = row.LockedReason
			if done.HardReason == "" {
				done.HardReason = auth.HardLockReason
			}
		} else {
			left, err := auth.StaffLockLeft(ctx, q, row.ID, auth.DefaultStaffLockout, now)
			if err != nil {
				return fmt.Errorf("unlock: reading %s's lock: %w", publicID, err)
			}
			if left <= 0 {
				refused = fmt.Errorf("unlock: %w: %s can sign in", ErrNotLocked, row.Name)
				return nil
			}
			done.Left = left
		}
		if err := auth.ClearStaffLock(ctx, q, row.VenueID, row.ID, now); err != nil {
			return fmt.Errorf("unlock: clearing %s's lock: %w", publicID, err)
		}
		return nil
	})
	if err == nil {
		err = refused
	}
	return done, err
}
