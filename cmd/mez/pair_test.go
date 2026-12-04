package main

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/db"
)

// runPairIn runs the command and returns what it printed.
func runPairIn(t *testing.T, args ...string) string {
	t.Helper()
	var out strings.Builder
	if err := runPair(args, &out); err != nil {
		t.Fatalf("pair: %v\n%s", err, out.String())
	}
	return out.String()
}

// TestPairMakesACodeThatPairs: the point of the command. A venue set up with
// a till has no screen to reach the back office from, and this is the way.
func TestPairMakesACodeThatPairs(t *testing.T) {
	ctx := context.Background()
	dir, args := setupArgs(t) // the first device is a terminal

	runSetupIn(t, args)
	out := runPairIn(t, "-data-dir", dir, "-device-kind", "back_office", "-device-name", "Office")

	d := opened(t, dir)
	devices, err := auth.NewDevices(auth.DevicesOptions{DB: d})
	if err != nil {
		t.Fatal(err)
	}
	paired, err := devices.Redeem(ctx, field(t, out, "Pairing code"))
	if err != nil {
		t.Fatalf("redeeming the printed code: %v", err)
	}
	if paired.Device.Name != "Office" || paired.Device.Kind != auth.KindBackOffice {
		t.Errorf("paired = %+v", paired.Device)
	}
	if !strings.Contains(out, "/backoffice/") {
		t.Errorf("the summary does not say where the back office is:\n%s", out)
	}
}

// TestPairWritesItsCodeToAFile: `mez open` runs pair as an administrator
// for a venue nothing has paired with, and reads the code back from the
// file it names (ADR-729, 4): the code printed, whole, and nothing left
// beside it.
func TestPairWritesItsCodeToAFile(t *testing.T) {
	ctx := context.Background()
	dir, args := setupArgs(t)
	runSetupIn(t, args)
	file := filepath.Join(t.TempDir(), "code")
	// -first, as mez open asks it: nothing has paired with the venue yet.
	out := runPairIn(t, "-data-dir", dir, "-first", "-code-file", file)

	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("the code's file: %v", err)
	}
	code := strings.TrimSpace(string(raw))
	if code != field(t, out, "Pairing code") || string(raw) != code+"\n" {
		t.Errorf("the file holds %q, and the summary %q", raw, field(t, out, "Pairing code"))
	}
	if _, err := os.Stat(file + ".part"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the part file is left: %v", err)
	}
	devices, err := auth.NewDevices(auth.DevicesOptions{DB: opened(t, dir)})
	if err != nil {
		t.Fatal(err)
	}
	if paired, err := devices.Redeem(ctx, code); err != nil || paired.Device.Name != "Counter" || paired.Device.Kind != auth.KindTerminal {
		t.Errorf("the file's code paired %+v, %v", paired.Device, err)
	}
}

// TestPairFirstIsTheFirstDevicesOnly: -first, which mez open asks with an
// administrator's leave, makes no code once a device has paired with the
// venue: a venue paired between its question and the leave is given none
// (ADR-729, 4).
func TestPairFirstIsTheFirstDevicesOnly(t *testing.T) {
	ctx := context.Background()
	dir, args := setupArgs(t)
	runSetupIn(t, args)
	first := runPairIn(t, "-data-dir", dir)
	devices, err := auth.NewDevices(auth.DevicesOptions{DB: opened(t, dir)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := devices.Redeem(ctx, field(t, first, "Pairing code")); err != nil {
		t.Fatalf("Redeem: %v", err)
	}
	var out strings.Builder
	file := filepath.Join(t.TempDir(), "code")
	if err := runPair([]string{"-data-dir", dir, "-first", "-code-file", file}, &out); !errors.Is(err, ErrPairedAlready) {
		t.Fatalf("-first once a device paired: %v, want ErrPairedAlready", err)
	}
	if strings.Contains(out.String(), "Pairing code") {
		t.Errorf("a code was made: %s", out.String())
	}
	if _, err := os.Stat(file); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a code's file was written: %v", err)
	}
}

// TestACodeFileIsNeverWrittenOver: run as an administrator, pair writes
// where it is told; a file already there is someone else's, and is left as
// it was, and nothing is left beside it.
func TestACodeFileIsNeverWrittenOver(t *testing.T) {
	file := filepath.Join(t.TempDir(), "code")
	if err := os.WriteFile(file, []byte("someone else's"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeCodeFile(file, "ABCD-2345"); err == nil {
		t.Fatal("wrote over a file that was there")
	}
	if raw, _ := os.ReadFile(file); string(raw) != "someone else's" {
		t.Errorf("the file now holds %q", raw)
	}
	if _, err := os.Stat(file + ".part"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a part file is left: %v", err)
	}
	// Nor into a folder that is a link to somewhere else, where one can be made.
	real := t.TempDir()
	link := filepath.Join(t.TempDir(), "swapped")
	if err := os.Symlink(real, link); err != nil {
		t.Logf("no symlink on this system (%v): the folder check is not exercised", err)
		return
	}
	if err := writeCodeFile(filepath.Join(link, "code"), "ABCD-2345"); err == nil {
		t.Error("wrote into a linked folder")
	}
	if entries, _ := os.ReadDir(real); len(entries) != 0 {
		t.Errorf("the folder linked to holds %d files", len(entries))
	}
}

// TestPairNamesADeviceByItsKind: the name is optional.
func TestPairNamesADeviceByItsKind(t *testing.T) {
	tests := []struct {
		kind auth.DeviceKind
		name string
	}{
		{auth.KindTerminal, "Counter"},
		{auth.KindKitchen, "Kitchen"},
		{auth.KindBackOffice, "Back office"},
	}
	for _, tt := range tests {
		t.Run(string(tt.kind), func(t *testing.T) {
			dir, args := setupArgs(t)
			runSetupIn(t, args)
			out := runPairIn(t, "-data-dir", dir, "-device-kind", string(tt.kind))

			d := opened(t, dir)
			devices, err := auth.NewDevices(auth.DevicesOptions{DB: d})
			if err != nil {
				t.Fatal(err)
			}
			paired, err := devices.Redeem(context.Background(), field(t, out, "Pairing code"))
			if err != nil {
				t.Fatal(err)
			}
			if paired.Device.Name != tt.name || paired.Device.Kind != tt.kind {
				t.Errorf("paired = %+v, want %q, %s", paired.Device, tt.name, tt.kind)
			}
		})
	}
}

// TestPairCanBeRunAgain: unlike setup, it is meant to be run again, and each
// run is a code of its own.
func TestPairCanBeRunAgain(t *testing.T) {
	dir, args := setupArgs(t)
	runSetupIn(t, args)
	first := field(t, runPairIn(t, "-data-dir", dir), "Pairing code")
	second := field(t, runPairIn(t, "-data-dir", dir), "Pairing code")
	if first == second {
		t.Errorf("two runs made the same code %s", first)
	}
}

// TestExpiryIsWrittenAsEveryScreenWritesATime (ES-4, ADR-617): the code
// the back office says "runs out at 5:15 PM" was "expires 17:15 IST" here.
func TestExpiryIsWrittenAsEveryScreenWritesATime(t *testing.T) {
	kolkata, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	for at, want := range map[time.Time]string{
		time.Date(2026, 11, 24, 11, 45, 0, 0, time.UTC): "5:15 PM IST",
		time.Date(2026, 11, 24, 18, 35, 0, 0, time.UTC): "12:05 AM IST",
	} {
		if got := expiryIn(auth.PairingCode{ExpiresAt: at}, kolkata); got != want {
			t.Errorf("expiryIn(%v) = %q, want %q", at, got, want)
		}
	}
	if got := localTime(time.Date(2026, 11, 24, 9, 5, 0, 0, time.Local)); got != "24 Nov 2026, 9:05 AM" {
		t.Errorf("localTime = %q", got)
	}
}

// TestPairExpiryIsOnTheVenuesClock: a Docker container is on UTC, and a code
// that says 08:40 for a cafe in Bengaluru sends the owner to the wrong minute.
func TestPairExpiryIsOnTheVenuesClock(t *testing.T) {
	dir, args := setupArgs(t) // Asia/Kolkata
	runSetupIn(t, args)
	if out := runPairIn(t, "-data-dir", dir); !strings.Contains(out, "IST") {
		t.Errorf("the expiry is not in the venue's zone:\n%s", out)
	}
}

func TestPairRefusals(t *testing.T) {
	t.Run("no database leaves none behind", func(t *testing.T) {
		dir := t.TempDir()
		err := runPair([]string{"-data-dir", dir}, &strings.Builder{})
		if err == nil || !strings.Contains(err.Error(), `run "mez setup" first`) {
			t.Fatalf("err = %v", err)
		}
		if _, statErr := os.Stat(filepath.Join(dir, db.FileName)); !errors.Is(statErr, os.ErrNotExist) {
			t.Errorf("a refused pair made a database: %v", statErr)
		}
	})

	t.Run("a database with no venue", func(t *testing.T) {
		dir := t.TempDir()
		d, err := db.Open(context.Background(), db.Options{Path: filepath.Join(dir, db.FileName)})
		if err != nil {
			t.Fatal(err)
		}
		if err := d.Migrate(context.Background()); err != nil {
			t.Fatal(err)
		}
		if err := d.Close(context.Background()); err != nil {
			t.Fatal(err)
		}
		err = runPair([]string{"-data-dir", dir}, &strings.Builder{})
		if !errors.Is(err, ErrNoVenue) {
			t.Errorf("err = %v, want ErrNoVenue", err)
		}
	})

	t.Run("flags", func(t *testing.T) {
		dir, args := setupArgs(t)
		runSetupIn(t, args)
		tests := []struct {
			name  string
			extra []string
			says  string
		}{
			{"a device that cannot be paired", []string{"-device-kind", "guest"}, "cannot be a"},
			{"a name too long", []string{"-device-name", strings.Repeat("x", 200)}, "1 to 64 characters"},
			{"an argument that is not a flag", []string{"today"}, "unexpected argument"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				err := runPair(append([]string{"-data-dir", dir}, tt.extra...), &strings.Builder{})
				if err == nil || !strings.Contains(err.Error(), tt.says) {
					t.Errorf("err = %v, want one mentioning %q", err, tt.says)
				}
			})
		}
	})
}
