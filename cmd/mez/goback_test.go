package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/restore"
)

// TestGoBackSaysWhatItDid: `mez go-back -list` names the copies and the one
// it would take; `mez go-back` puts it back and says what to do next; with
// no copy, it says so (ADR-554).
func TestGoBackSaysWhatItDid(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	var said bytes.Buffer
	if err := runGoBack([]string{"-data-dir", dataDir}, &said); !errors.Is(err, restore.ErrNoCopy) {
		t.Fatalf("with no copy: %v, want ErrNoCopy", err)
	}

	dbPath := filepath.Join(dataDir, db.FileName)
	d, err := db.Open(ctx, db.Options{Path: dbPath})
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	const at = "2026-11-17 09:00:00+00:00"
	if _, err := d.Writer().ExecContext(ctx, "INSERT INTO venues (id, public_id, name, currency, timezone, created_at, updated_at) VALUES (1, 'ven_A1B2C3D4', 'The Corner Cafe', 'INR', 'Asia/Kolkata', ?, ?)", at, at); err != nil {
		t.Fatal(err)
	}
	newest, err := db.NewestMigration()
	if err != nil {
		t.Fatal(err)
	}
	name := "mez.db.before-upgrade-schema" + strconv.FormatInt(newest, 10) + "-20261117T091312Z"
	if _, err := d.Writer().ExecContext(ctx, "VACUUM INTO ?", filepath.Join(dataDir, name)); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(ctx); err != nil {
		t.Fatal(err)
	}

	// A later release's copy beside it first: listed, and not the one taken.
	later := "mez.db.before-upgrade-schema999-20261118T091312Z"
	if err := os.WriteFile(filepath.Join(dataDir, later), []byte("a later release's"), 0o600); err != nil {
		t.Fatal(err)
	}
	said.Reset()
	if err := runGoBack([]string{"-data-dir", dataDir, "-list"}, &said); err != nil {
		t.Fatalf("-list: %v", err)
	}
	for _, want := range []string{"Copies from before an upgrade, beside " + dbPath, name + "   schema version " + strconv.FormatInt(newest, 10), "(the one go-back takes)", later, "mez go-back -copy NAME"} {
		if !strings.Contains(said.String(), want) {
			t.Errorf("-list did not say %q; it said:\n%s", want, said.String())
		}
	}
	if strings.Contains(said.String(), later+"   schema version 999, taken 18 Nov 2026") && strings.Count(said.String(), "(the one go-back takes)") != 1 {
		t.Errorf("-list marks more than one:\n%s", said.String())
	}
	for _, line := range strings.Split(said.String(), "\n") {
		if strings.Contains(line, later) && strings.Contains(line, "the one go-back takes") {
			t.Errorf("-list marks the later release's copy: %s", line)
		}
	}

	said.Reset()
	if err := runGoBack([]string{"-data-dir", dataDir, "-copy", name}, &said); err != nil {
		t.Fatalf("go-back: %v\n%s", err, said.String())
	}
	for _, want := range []string{"Put back the copy of The Corner Cafe from before the upgrade:", name, "The upgraded database is set aside", dbPath + ".upgraded-", "Now install the release you had before the upgrade"} {
		if !strings.Contains(said.String(), want) {
			t.Errorf("go-back did not say %q; it said:\n%s", want, said.String())
		}
	}
	if err := runGoBack([]string{"-data-dir", dataDir, "-copy", "mez.db.nothing"}, &said); !errors.Is(err, restore.ErrNotACopy) {
		t.Errorf("a copy not there: %v, want ErrNotACopy", err)
	}

	// Going back moved the later release's copy beside the database set
	// aside, as an earlier state of it.
	if _, err := os.Stat(filepath.Join(dataDir, later)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the later release's copy is still among the copies: %v", err)
	}

	// Only a later release's copy beside it: listed, and said that none is
	// one go-back takes.
	if err := os.Remove(filepath.Join(dataDir, name)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, later), []byte("a later release's"), 0o600); err != nil {
		t.Fatal(err)
	}
	said.Reset()
	if err := runGoBack([]string{"-data-dir", dataDir, "-list"}, &said); err != nil {
		t.Fatalf("-list with only a later release's: %v", err)
	}
	for _, want := range []string{later, "None of them is one go-back takes", "later release's data"} {
		if !strings.Contains(said.String(), want) {
			t.Errorf("-list did not say %q; it said:\n%s", want, said.String())
		}
	}
}
