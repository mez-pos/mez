package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/auth"
)

// TestUnlockClearsAHardLock: a person locked by too many wrong PINs can be
// unlocked at the machine, and only a locked person can be.
func TestUnlockClearsAHardLock(t *testing.T) {
	ctx := context.Background()
	dir, args := setupArgs(t)
	out := runSetupIn(t, args)
	owner := field(t, out, "Owner")
	d := opened(t, dir)

	var open strings.Builder
	if err := runUnlock([]string{"-data-dir", dir, "-staff", owner}, &open); !errors.Is(err, ErrNotLocked) {
		t.Fatalf("unlocking a person who is not locked: err = %v, want ErrNotLocked", err)
	}

	w := d.Writer()
	if _, err := w.ExecContext(ctx, `UPDATE staff SET locked_at = ?, locked_reason = ? WHERE public_id = ?`,
		time.Now().UTC(), auth.HardLockReason, owner); err != nil {
		t.Fatal(err)
	}
	if _, err := w.ExecContext(ctx, `INSERT INTO staff_lockouts (venue_id, staff_id, at) SELECT venue_id, id, ? FROM staff WHERE public_id = ?`,
		time.Now().UTC(), owner); err != nil {
		t.Fatal(err)
	}

	var printed strings.Builder
	if err := runUnlock([]string{"-data-dir", dir, "-staff", owner}, &printed); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	if got := printed.String(); !strings.Contains(got, "is unlocked") || !strings.Contains(got, "the lock that stays until someone clears it") ||
		!strings.Contains(got, auth.HardLockReason) {
		t.Errorf("printed %q, want it to say the hard lock was cleared, and why it fell", got)
	}
	var lockedAt sql.NullTime
	var cleared int
	if err := w.QueryRowContext(ctx, `SELECT locked_at FROM staff WHERE public_id = ?`, owner).Scan(&lockedAt); err != nil {
		t.Fatal(err)
	}
	if err := w.QueryRowContext(ctx, `SELECT COUNT(*) FROM staff_lockouts WHERE cleared_at IS NOT NULL`).Scan(&cleared); err != nil {
		t.Fatal(err)
	}
	if lockedAt.Valid || cleared != 1 {
		t.Errorf("after unlock: locked_at = %v, cleared lockouts = %d", lockedAt, cleared)
	}

	if err := runUnlock([]string{"-data-dir", dir, "-staff", "stf_NOBODY00"}, &strings.Builder{}); err == nil {
		t.Error("unlock of nobody succeeded, want a refusal")
	}
}

// TestUnlockClearsATimedLock (EO-6): five wrong PINs lock a person for
// fifteen minutes, and `mez unlock` clears that too, saying so and how
// much of it was left; once cleared they are not locked, and the command
// says that.
func TestUnlockClearsATimedLock(t *testing.T) {
	ctx := context.Background()
	dir, args := setupArgs(t)
	out := runSetupIn(t, args)
	owner := field(t, out, "Owner")
	d := opened(t, dir)
	w := d.Writer()

	// Five wrong PINs at the till, the first four minutes ago, and the
	// lockout the fifth records, as a sign-in does.
	first := time.Now().UTC().Add(-4 * time.Minute)
	if _, err := w.ExecContext(ctx, `INSERT INTO devices (public_id, venue_id, name, kind, created_at) SELECT 'dev_TILL0099', venue_id, 'Till', 'terminal', ? FROM staff WHERE public_id = ?`,
		first, owner); err != nil {
		t.Fatal(err)
	}
	for i := range auth.DefaultStaffLockout.MaxFailures {
		if _, err := w.ExecContext(ctx, `INSERT INTO sign_in_attempts (venue_id, device_id, staff_id, staff_ref, at, outcome, via)
			SELECT s.venue_id, d.id, s.id, s.public_id, ?, 'invalid_pin', '' FROM staff s, devices d WHERE s.public_id = ? AND d.public_id = 'dev_TILL0099'`,
			first.Add(time.Duration(i)*time.Minute), owner); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := w.ExecContext(ctx, `INSERT INTO staff_lockouts (venue_id, staff_id, at) SELECT venue_id, id, ? FROM staff WHERE public_id = ?`,
		first.Add(4*time.Minute), owner); err != nil {
		t.Fatal(err)
	}
	row, err := d.Queries().StaffByPublicID(ctx, owner)
	if err != nil {
		t.Fatal(err)
	}
	if left, err := auth.StaffLockLeft(ctx, d.Queries(), row.ID, auth.DefaultStaffLockout, time.Now()); err != nil || left <= 0 {
		t.Fatalf("the five wrong PINs did not lock: %v, %v", left, err)
	}

	var printed strings.Builder
	if err := runUnlock([]string{"-data-dir", dir, "-staff", owner}, &printed); err != nil {
		t.Fatalf("unlock of a timed lock: %v, want it cleared (EO-6)", err)
	}
	if got := printed.String(); !strings.Contains(got, "is unlocked") || !strings.Contains(got, "the 15-minute lock after 5 wrong PINs") ||
		!strings.Contains(got, "11 minutes of it left") {
		t.Errorf("printed %q, want the 15-minute lock named, with 11 minutes left", got)
	}
	if left, err := auth.StaffLockLeft(ctx, d.Queries(), row.ID, auth.DefaultStaffLockout, time.Now()); err != nil || left != 0 {
		t.Errorf("after unlock: %v left (%v), want none", left, err)
	}
	// Said to the person at the machine in its own words, not the database's.
	err = runUnlock([]string{"-data-dir", dir, "-staff", owner}, &strings.Builder{})
	if !errors.Is(err, ErrNotLocked) || strings.Contains(err.Error(), "db:") || !strings.Contains(err.Error(), row.Name) {
		t.Errorf("a second unlock: err = %v, want ErrNotLocked naming them, with no database words", err)
	}
	err = runUnlock([]string{"-data-dir", dir, "-staff", "stf_NOBODY00"}, &strings.Builder{})
	if err == nil || strings.Contains(err.Error(), "db:") || !strings.Contains(err.Error(), "no person has the id") {
		t.Errorf("unlock of nobody: err = %v, want the id refused with no database words", err)
	}
}

// TestUnlockClearsADeviceLock (EO-8): twenty wrong PINs on a till, whoever's,
// lock it; `mez unlock` with no id says what is locked, with the ids to
// clear it by, and `-device` clears it, saying how much was left.
func TestUnlockClearsADeviceLock(t *testing.T) {
	ctx := context.Background()
	dir, args := setupArgs(t)
	runSetupIn(t, args)
	d := opened(t, dir)
	w := d.Writer()

	var listed strings.Builder
	if err := runUnlock([]string{"-data-dir", dir}, &listed); err != nil {
		t.Fatalf("a list with nothing locked: %v", err)
	}
	if !strings.Contains(listed.String(), "Nobody and no device") {
		t.Errorf("listed %q, want it to say nothing is locked", listed.String())
	}

	first := time.Now().UTC().Add(-4 * time.Minute)
	if _, err := w.ExecContext(ctx, `INSERT INTO devices (public_id, venue_id, name, kind, created_at, paired_at) SELECT 'dev_TILL0099', id, 'Till 2', 'terminal', ?, ? FROM venues`,
		first, first); err != nil {
		t.Fatal(err)
	}
	for i := range auth.DefaultDeviceLockout.MaxFailures {
		if _, err := w.ExecContext(ctx, `INSERT INTO sign_in_attempts (venue_id, device_id, staff_id, staff_ref, at, outcome, via)
			SELECT venue_id, id, NULL, 'stf_GUESS', ?, 'unknown_staff', '' FROM devices WHERE public_id = 'dev_TILL0099'`,
			first.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}

	listed.Reset()
	if err := runUnlock([]string{"-data-dir", dir}, &listed); err != nil {
		t.Fatalf("a list: %v", err)
	}
	if got := listed.String(); !strings.Contains(got, "dev_TILL0099") || !strings.Contains(got, "Till 2") || !strings.Contains(got, "11 more minutes") ||
		!strings.Contains(got, "mez unlock -device dev_") {
		t.Errorf("listed %q, want Till 2 by its id, with 11 minutes left and how to clear it", got)
	}

	var printed strings.Builder
	if err := runUnlock([]string{"-data-dir", dir, "-device", "dev_TILL0099"}, &printed); err != nil {
		t.Fatalf("unlock of a locked till: %v", err)
	}
	if got := printed.String(); !strings.Contains(got, "Till 2 (dev_TILL0099) is unlocked") ||
		!strings.Contains(got, "the 15-minute lock after 20 wrong PINs, with 11 minutes of it left") {
		t.Errorf("printed %q, want the till's lock named, with 11 minutes left", got)
	}
	var id int64
	if err := w.QueryRowContext(ctx, `SELECT id FROM devices WHERE public_id = 'dev_TILL0099'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if left, err := auth.DeviceLockLeft(ctx, d.Queries(), id, auth.DefaultDeviceLockout, time.Now()); err != nil || left != 0 {
		t.Errorf("after unlock: %v left (%v), want none", left, err)
	}

	err := runUnlock([]string{"-data-dir", dir, "-device", "dev_TILL0099"}, &strings.Builder{})
	if !errors.Is(err, ErrDeviceNotLocked) || strings.Contains(err.Error(), "db:") || !strings.Contains(err.Error(), "Till 2") {
		t.Errorf("a second unlock: err = %v, want ErrDeviceNotLocked naming it, with no database words", err)
	}
}

// TestUnlockRefusals: each refusal says what is wrong, and what to do.
func TestUnlockRefusals(t *testing.T) {
	dir, args := setupArgs(t)
	runSetupIn(t, args)
	tests := []struct {
		name string
		args []string
		says string
	}{
		{"nobody of that id", []string{"-data-dir", dir, "-staff", "stf_NOBODY00"}, `no person has the id "stf_NOBODY00"`},
		{"no database there", []string{"-data-dir", t.TempDir(), "-staff", "stf_NOBODY00"}, "there is no database at"},
		{"no device of that id", []string{"-data-dir", dir, "-device", "dev_NOBODY00"}, `no device has the id "dev_NOBODY00"`},
		{"a person and a device", []string{"-data-dir", dir, "-staff", "stf_NOBODY00", "-device", "dev_NOBODY00"}, "-staff or -device, not both"},
		{"a stray argument", []string{"-data-dir", dir, "-staff", "stf_NOBODY00", "now"}, "unexpected argument"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := runUnlock(tt.args, &strings.Builder{})
			if err == nil || !strings.Contains(err.Error(), tt.says) {
				t.Errorf("err = %v, want one saying %q", err, tt.says)
			}
		})
	}
}
