package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
)

// A person has two locks (ADR-260). The timed one is not stored: it is the
// venue's wrong PINs since their last success or the last clear, counted
// against a LockoutPolicy each time it is asked. The hard one is
// staff.locked_at. StaffLockLeft reads the first the way a sign-in does, for
// the screens and the command line that show it (EO-6, EB-15), and
// ClearStaffLock lifts both, as every way of unlocking someone does.
//
// A device has one: its latest wrong PINs, whoever's, since it was last
// cleared (devices.lock_cleared_at, ADR-610). A success does not reset it,
// as one person signing in says nothing of the guesses at another's name.
// DeviceLockLeft and ClearDeviceLock are its two.

// StaffLockLeft is how long a person's timed lock at the venue has left
// under a policy: zero when there is none. It reads and records nothing,
// so it may run outside a transaction or inside one.
func StaffLockLeft(ctx context.Context, q *gen.Queries, staffID int64, p LockoutPolicy, now time.Time) (time.Duration, error) {
	since, err := strikes(ctx, q, staffID, viaVenue, p.MaxFailures)
	if err != nil {
		return 0, err
	}
	return lockRemaining(since, p, now), nil
}

// ClearStaffLock lifts a person's hard lock and stamps the lockouts that led
// to it, or to the timed lock, as cleared now. A wrong PIN typed before now
// then counts toward nothing: the timed lock is gone at once, and the next
// lockout is the first of a day. Run it inside the caller's transaction.
//
// The clear is read back from the stamp (strikes, LastStaffLockClear), so
// there must be one. A timed lock whose lockout row was never written (the
// fifth wrong PIN recorded, the process gone before its lockout was) has
// nothing to stamp, and nor has a person not locked at all: then the clear
// records a lockout of its own, cleared as it is made, and says nothing
// else by it (CountStaffLockoutsSince counts only those not cleared).
func ClearStaffLock(ctx context.Context, q *gen.Queries, venueID, staffID int64, now time.Time) error {
	at := now.UTC()
	if _, err := q.ClearStaffHardLock(ctx, gen.ClearStaffHardLockParams{Now: at, VenueID: venueID, ID: staffID}); err != nil {
		return fmt.Errorf("auth: clearing a hard lock: %w", err)
	}
	stamp := gen.ClearStaffLockoutsParams{Now: sql.NullTime{Time: at, Valid: true}, StaffID: staffID}
	if err := q.ClearStaffLockouts(ctx, stamp); err != nil {
		return fmt.Errorf("auth: clearing lockouts: %w", err)
	}
	last, err := q.LastStaffLockClear(ctx, staffID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("auth: reading the clear back: %w", err)
	}
	if last.Valid && !last.Time.Before(at) {
		return nil
	}
	if err := q.RecordStaffLockout(ctx, gen.RecordStaffLockoutParams{VenueID: venueID, StaffID: staffID, At: at}); err != nil {
		return fmt.Errorf("auth: marking the clear: %w", err)
	}
	if err := q.ClearStaffLockouts(ctx, stamp); err != nil {
		return fmt.Errorf("auth: marking the clear: %w", err)
	}
	return nil
}

// strikes is a staff member's wrong PINs that still count, newest first, of
// those that arrived one way, looking at their latest limit attempts. A
// success resets the count, and so does a lock cleared: only wrong PINs
// since the later of the two are returned. Fewer than limit can lock
// nothing, so they are returned without asking when a lock was cleared.
func strikes(ctx context.Context, q *gen.Queries, staffID int64, via string, limit int) ([]time.Time, error) {
	verdicts, err := q.RecentStaffVerdicts(ctx, gen.RecentStaffVerdictsParams{
		StaffID: sql.NullInt64{Int64: staffID, Valid: true}, Via: via, Limit: int64(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("auth: reading sign-in attempts: %w", err)
	}
	var since []time.Time
	for _, v := range verdicts {
		if v.Outcome == outcomeSuccess {
			break
		}
		since = append(since, v.At)
	}
	if len(since) < limit {
		return since, nil
	}
	// Read only when there may be a lock to lift: almost every attempt has none.
	cleared, err := q.LastStaffLockClear(ctx, staffID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !cleared.Valid) {
		return since, nil
	}
	if err != nil {
		return nil, fmt.Errorf("auth: reading when a lock was cleared: %w", err)
	}
	return after(since, cleared.Time), nil
}

// after is the times, newest first, that came after a clear.
func after(times []time.Time, cleared time.Time) []time.Time {
	var out []time.Time
	for _, at := range times {
		if !at.After(cleared) {
			break
		}
		out = append(out, at)
	}
	return out
}

// DeviceLockLeft is how long a device's own lock has left under a policy:
// zero when there is none. It reads and records nothing.
func DeviceLockLeft(ctx context.Context, q *gen.Queries, deviceID int64, p LockoutPolicy, now time.Time) (time.Duration, error) {
	failures, err := q.RecentDeviceFailures(ctx, gen.RecentDeviceFailuresParams{DeviceID: deviceID, Limit: int64(p.MaxFailures)})
	if err != nil {
		return 0, fmt.Errorf("auth: reading sign-in attempts: %w", err)
	}
	if len(failures) < p.MaxFailures {
		return 0, nil
	}
	// Read only when there may be a lock to lift, as strikes does.
	cleared, err := q.DeviceLockCleared(ctx, deviceID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("auth: reading when a device's lock was cleared: %w", err)
	}
	if cleared.Valid {
		failures = after(failures, cleared.Time)
	}
	return lockRemaining(failures, p, now), nil
}

// ClearDeviceLock clears a device's lock now: the wrong PINs typed on it
// before now count toward nothing. A device of another venue is
// ErrDeviceNotFound. Run it inside the caller's transaction.
func ClearDeviceLock(ctx context.Context, q *gen.Queries, venueID, deviceID int64, now time.Time) error {
	n, err := q.ClearDeviceLock(ctx, gen.ClearDeviceLockParams{
		ClearedAt: sql.NullTime{Time: now.UTC(), Valid: true}, VenueID: venueID, ID: deviceID,
	})
	if err != nil {
		return fmt.Errorf("auth: clearing a device's lock: %w", err)
	}
	if n != 1 {
		return fmt.Errorf("%w: %d", ErrDeviceNotFound, deviceID)
	}
	return nil
}
