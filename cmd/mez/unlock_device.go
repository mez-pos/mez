package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
)

// A device's lock at the machine (Phase 20 Task 30c, EO-8, ADR-610): twenty
// wrong PINs on one device, whoever's, lock it for fifteen minutes, and a
// till locked by a guesser at the counter is a till nobody can sell on.
// `mez unlock -device` clears it as the Devices screen's Unlock does; with
// neither -staff nor -device, `mez unlock` says what is locked, with the ids
// to clear it by, since the screens show no device's id.

// unlockedDevice is what `mez unlock -device` cleared, for its answer.
type unlockedDevice struct {
	Name string
	Left time.Duration
}

// what says which lock was cleared and how much of it was left.
func (u unlockedDevice) what() string {
	p := auth.DefaultDeviceLockout
	return fmt.Sprintf("the %d-minute lock after %d wrong PINs, with %s of it left", int(p.Window/time.Minute), p.MaxFailures, minutesText(u.Left))
}

// unlockDevice clears one device's lock in one transaction, as the back
// office's Unlock does (auth.ClearDeviceLock). A device not locked is
// ErrDeviceNotLocked. Refusals meant for the person at the machine are
// returned after the transaction, in their own words, as unlockStaff's are.
func unlockDevice(ctx context.Context, database *db.DB, publicID string, now time.Time) (unlockedDevice, error) {
	var done unlockedDevice
	var refused error
	err := database.WriteTx(ctx, func(q *gen.Queries) error {
		row, err := q.DeviceForUnlock(ctx, publicID)
		if errors.Is(err, sql.ErrNoRows) {
			refused = fmt.Errorf("unlock: no device has the id %q: run `mez unlock` alone to see what is locked", publicID)
			return nil
		}
		if err != nil {
			return fmt.Errorf("unlock: reading %s: %w", publicID, err)
		}
		done = unlockedDevice{Name: row.Name}
		left, err := auth.DeviceLockLeft(ctx, q, row.ID, auth.DefaultDeviceLockout, now)
		if err != nil {
			return fmt.Errorf("unlock: reading %s's lock: %w", publicID, err)
		}
		if left <= 0 {
			refused = fmt.Errorf("unlock: %w: PINs can be typed on %s", ErrDeviceNotLocked, row.Name)
			return nil
		}
		done.Left = left
		if err := auth.ClearDeviceLock(ctx, q, row.VenueID, row.ID, now); err != nil {
			return fmt.Errorf("unlock: clearing %s's lock: %w", publicID, err)
		}
		return nil
	})
	if err == nil {
		err = refused
	}
	return done, err
}

// lockedLine is one thing locked, as the list shows it.
type lockedLine struct {
	ID, Name, Lock string
}

// writeLocked lists the venue's people and devices locked now, with the id
// each is cleared by and how long is left. It changes nothing.
func writeLocked(ctx context.Context, w io.Writer, database *db.DB, now time.Time) error {
	q := database.Queries()
	venues, err := q.ListVenues(ctx)
	if err != nil {
		return fmt.Errorf("unlock: reading the venue: %w", err)
	}
	if len(venues) == 0 {
		return ErrNoVenue
	}
	venue := venues[0]
	people, err := lockedPeople(ctx, q, venue.ID, now)
	if err != nil {
		return err
	}
	devices, err := lockedDevices(ctx, q, venue.ID, now)
	if err != nil {
		return err
	}
	if len(people) == 0 && len(devices) == 0 {
		fmt.Fprintf(w, "\n  Nobody and no device at %s is locked now.\n\n", venue.Name)
		return nil
	}
	fmt.Fprintf(w, "\n  Locked at %s now:\n\n", venue.Name)
	for _, l := range append(people, devices...) {
		fmt.Fprintf(w, "    %-14s %-20s %s\n", l.ID, l.Name, l.Lock)
	}
	fmt.Fprintf(w, "\n  To clear one:  mez unlock -staff stf_...   or   mez unlock -device dev_...\n\n")
	return nil
}

// lockedPeople is the active people under either lock.
func lockedPeople(ctx context.Context, q *gen.Queries, venueID int64, now time.Time) ([]lockedLine, error) {
	staff, err := q.StaffForVenue(ctx, venueID)
	if err != nil {
		return nil, fmt.Errorf("unlock: reading who works here: %w", err)
	}
	var out []lockedLine
	for _, s := range staff {
		if !s.Active || s.Cloud {
			continue
		}
		if s.LockedAt.Valid {
			out = append(out, lockedLine{ID: s.PublicID, Name: s.Name, Lock: "until someone clears it"})
			continue
		}
		left, err := auth.StaffLockLeft(ctx, q, s.ID, auth.DefaultStaffLockout, now)
		if err != nil {
			return nil, fmt.Errorf("unlock: reading %s's lock: %w", s.PublicID, err)
		}
		if left > 0 {
			out = append(out, lockedLine{ID: s.PublicID, Name: s.Name, Lock: moreText(left)})
		}
	}
	return out, nil
}

// lockedDevices is the devices in service under their lock.
func lockedDevices(ctx context.Context, q *gen.Queries, venueID int64, now time.Time) ([]lockedLine, error) {
	devices, err := q.DevicesForVenue(ctx, venueID)
	if err != nil {
		return nil, fmt.Errorf("unlock: reading the devices: %w", err)
	}
	var out []lockedLine
	for _, d := range devices {
		if d.RevokedAt.Valid || d.Cloud {
			continue
		}
		left, err := auth.DeviceLockLeft(ctx, q, d.ID, auth.DefaultDeviceLockout, now)
		if err != nil {
			return nil, fmt.Errorf("unlock: reading %s's lock: %w", d.PublicID, err)
		}
		if left > 0 {
			out = append(out, lockedLine{ID: d.PublicID, Name: d.Name, Lock: moreText(left) + " (a device)"})
		}
	}
	return out, nil
}

// moreText is how long a lock has left, in whole minutes rounded up, as the
// list says it: "11 more minutes", "1 more minute".
func moreText(d time.Duration) string {
	n := int((d + time.Minute - 1) / time.Minute)
	if n == 1 {
		return "1 more minute"
	}
	return fmt.Sprintf("%d more minutes", n)
}
