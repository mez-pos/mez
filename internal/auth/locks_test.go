package auth

import (
	"context"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
)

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
