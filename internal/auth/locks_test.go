package auth

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
)

// TestADeviceLockIsReadAndCleared (EO-8): twenty wrong PINs on a till,
// whoever's, lock the till; the roster says until when, and a clear lifts
// it at once, the wrong PINs before it counting toward nothing.
func TestADeviceLockIsReadAndCleared(t *testing.T) {
	w := newStaffWorld(t)
	ctx := context.Background()
	p := DefaultDeviceLockout
	left := func(deviceID int64) time.Duration {
		t.Helper()
		d, err := DeviceLockLeft(ctx, w.db.Queries(), deviceID, p, w.clock.now())
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	lockedUntil := func(deviceID int64) *time.Time {
		t.Helper()
		roster, err := w.devs.Roster(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range roster.Devices {
			if r.ID == deviceID {
				return r.LockedUntil
			}
		}
		t.Fatalf("device %d is not on the roster", deviceID)
		return nil
	}
	guess := func(n int) {
		t.Helper()
		for i := range n {
			w.clock.advance(time.Second)
			// Names nobody has: the till's count, and no person's.
			if _, err := w.auth.SignIn(ctx, w.till, fmt.Sprintf("stf_GUESS%03d", i), "0000"); err == nil {
				t.Fatal("a guess signed in")
			}
		}
	}

	guess(p.MaxFailures)
	firstFailure := start.Add(time.Second)
	want := firstFailure.Add(p.Window).Sub(w.clock.now())
	if got := left(w.till.ID); got != want {
		t.Errorf("the till: %v left, want %v", got, want)
	}
	if got := lockedUntil(w.till.ID); got == nil || !got.Equal(firstFailure.Add(p.Window)) || got.Location() != time.UTC {
		t.Errorf("the roster: the till locked until %v, want %v in UTC", got, firstFailure.Add(p.Window))
	}
	if got := lockedUntil(w.bar.ID); got != nil || left(w.bar.ID) != 0 {
		t.Errorf("the bar, never guessed on: locked until %v", got)
	}
	var locked *LockedError
	if _, err := w.auth.SignIn(ctx, w.till, "stf_RAVI0001", "1357"); !errors.As(err, &locked) || locked.Scope != "device" {
		t.Fatalf("Ravi on the locked till: err = %v, want the device's lock", err)
	}

	w.clock.advance(time.Second)
	err := w.db.WriteTx(ctx, func(q *gen.Queries) error {
		return ClearDeviceLock(ctx, q, 1, w.till.ID, w.clock.now())
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := left(w.till.ID); got != 0 {
		t.Errorf("after a clear: %v left, want none", got)
	}
	if got := lockedUntil(w.till.ID); got != nil {
		t.Errorf("after a clear, the roster: locked until %v", got)
	}
	w.clock.advance(time.Second)
	if _, err := w.auth.SignIn(ctx, w.till, "stf_RAVI0001", "1357"); err != nil {
		t.Errorf("Ravi on the cleared till: %v", err)
	}
	// Nineteen more are no lock: the count starts again from the clear.
	guess(p.MaxFailures - 1)
	if got := left(w.till.ID); got != 0 {
		t.Errorf("nineteen wrong PINs after a clear: %v left", got)
	}
	// Another venue's device is not this venue's to clear.
	err = w.db.WriteTx(ctx, func(q *gen.Queries) error {
		return ClearDeviceLock(ctx, q, 1, w.other.ID, w.clock.now())
	})
	if !errors.Is(err, ErrDeviceNotFound) {
		t.Errorf("clearing another venue's device: err = %v, want ErrDeviceNotFound", err)
	}
}

// TestAStaffLockIsReadAndCleared (EO-6, EB-15): the lock five wrong PINs
// set is read from outside a sign-in as the sign-in reads it, and a clear
// lifts it at once, as it lifts the hard lock.
func TestAStaffLockIsReadAndCleared(t *testing.T) {
	w := newStaffWorld(t)
	ctx := context.Background()
	p := DefaultStaffLockout
	left := func(staffID int64) time.Duration {
		t.Helper()
		d, err := StaffLockLeft(ctx, w.db.Queries(), staffID, p, w.clock.now())
		if err != nil {
			t.Fatal(err)
		}
		return d
	}

	if got := left(w.asha.ID); got != 0 {
		t.Fatalf("before any wrong PIN: %v left, want none", got)
	}
	for range p.MaxFailures {
		w.clock.advance(time.Minute)
		_, _ = w.auth.SignIn(ctx, w.till, "stf_ASHA0001", "0000")
	}
	firstFailure := start.Add(time.Minute)
	if got, want := left(w.asha.ID), firstFailure.Add(p.Window).Sub(w.clock.now()); got != want {
		t.Errorf("locked: %v left, want %v, what the sign-in says", got, want)
	}
	if got := left(w.ravi.ID); got != 0 {
		t.Errorf("Ravi, never wrong: %v left", got)
	}

	clear := func(staffID int64) {
		t.Helper()
		err := w.db.WriteTx(ctx, func(q *gen.Queries) error {
			return ClearStaffLock(ctx, q, 1, staffID, w.clock.now())
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	w.clock.advance(time.Second)
	clear(w.asha.ID)
	if got := left(w.asha.ID); got != 0 {
		t.Errorf("after a clear: %v left, want none", got)
	}
	w.clock.advance(time.Second)
	if _, err := w.auth.SignIn(ctx, w.till, "stf_ASHA0001", "2468"); err != nil {
		t.Errorf("after a clear, the right PIN: %v", err)
	}

	// A lock no one clears lifts by itself when its window passes.
	for range p.MaxFailures {
		w.clock.advance(time.Second)
		_, _ = w.auth.SignIn(ctx, w.till, "stf_ASHA0001", "0000")
	}
	if left(w.asha.ID) == 0 {
		t.Fatal("five more wrong PINs did not lock")
	}
	w.clock.advance(p.Window)
	if got := left(w.asha.ID); got != 0 {
		t.Errorf("a window later: %v left, want none", got)
	}

	// A lock whose lockout row was never written (the fifth wrong PIN
	// recorded, the process gone before its lockout was) has no row to
	// stamp; the clear still lifts it.
	for range p.MaxFailures {
		w.clock.advance(time.Second)
		_, _ = w.auth.SignIn(ctx, w.till, "stf_ASHA0001", "0000")
	}
	if _, err := w.db.Writer().ExecContext(ctx, `DELETE FROM staff_lockouts WHERE staff_id = ? AND cleared_at IS NULL`, w.asha.ID); err != nil {
		t.Fatal(err)
	}
	if left(w.asha.ID) == 0 {
		t.Fatal("five wrong PINs with no lockout row did not lock")
	}
	w.clock.advance(time.Second)
	clear(w.asha.ID)
	if got := left(w.asha.ID); got != 0 {
		t.Errorf("a lock with no lockout row, cleared: %v left, want none", got)
	}

	// The same clear lifts a hard lock.
	if _, err := w.db.Writer().ExecContext(ctx, `UPDATE staff SET locked_at = ?, locked_reason = ? WHERE id = ?`,
		w.clock.now().UTC(), HardLockReason, w.ravi.ID); err != nil {
		t.Fatal(err)
	}
	clear(w.ravi.ID)
	if locked, _ := hardLocked(t, w, "stf_RAVI0001"); locked {
		t.Error("the clear left Ravi's hard lock")
	}
}
