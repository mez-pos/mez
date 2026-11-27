package backup

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestAnOfferIsKeptBesideTheVenue (Phase 20 Task 42c2, ADR-694): the
// destination a venue was restored from is kept whole, a bucket's secret
// with it and owner-only, read back as it was, and never printed.
func TestAnOfferIsKeptBesideTheVenue(t *testing.T) {
	const secret = "wJalrXUtnFEMI-kept-not-shown"
	at := time.Date(2026, 11, 27, 15, 44, 0, 0, time.FixedZone("IST", 5*3600+1800))
	for _, cfg := range []Config{
		{Kind: KindFolder, Folder: filepath.Join(t.TempDir(), "mez-backup")},
		{Kind: KindS3, S3: S3{Bucket: "corner-cafe", Endpoint: "https://abc.r2.cloudflarestorage.com", AccessKeyID: "AKID", SecretAccessKey: secret}},
	} {
		t.Run(string(cfg.Kind), func(t *testing.T) {
			dataDir := t.TempDir()
			if _, found, err := LoadOffer(dataDir); found || err != nil {
				t.Fatalf("an offer where none was kept: %v %v", found, err)
			}
			if err := SaveOffer(dataDir, Offer{Config: cfg, RestoredAt: at}); err != nil {
				t.Fatal(err)
			}
			got, found, err := LoadOffer(dataDir)
			if err != nil || !found {
				t.Fatalf("the offer kept: %v %v", found, err)
			}
			if got.Config != cfg || !got.RestoredAt.Equal(at) || got.RestoredAt.Location() != time.UTC {
				t.Errorf("read back %+v at %v, want %+v at %v in UTC", got.Config, got.RestoredAt, cfg, at)
			}
			info, err := os.Stat(filepath.Join(dataDir, OfferFile))
			if err != nil {
				t.Fatal(err)
			}
			if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
				t.Errorf("the offer is %v, want 0600: it may hold a secret", info.Mode().Perm())
			}

			var logged bytes.Buffer
			slog.New(slog.NewJSONHandler(&logged, nil)).Info("offer", "offer", got)
			for _, p := range []string{logged.String(), fmt.Sprintf("%v", got), fmt.Sprintf("%+v", got)} {
				if strings.Contains(p, secret) {
					t.Errorf("the secret was printed: %s", p)
				}
			}

			if err := DropOffer(dataDir); err != nil {
				t.Fatal(err)
			}
			if _, found, err := LoadOffer(dataDir); found || err != nil {
				t.Errorf("after DropOffer: %v %v", found, err)
			}
			if err := DropOffer(dataDir); err != nil {
				t.Errorf("dropping an offer twice: %v", err)
			}
		})
	}
}

// TestAnOfferIsADestinationForThisVenue: an offer is held to the rules a
// destination is, kept or read; one that is not is no offer.
func TestAnOfferIsADestinationForThisVenue(t *testing.T) {
	dataDir := t.TempDir()
	for _, cfg := range []Config{
		{},
		{Kind: KindFolder, Folder: filepath.Join(dataDir, "inside")},
		{Kind: KindS3, S3: S3{Bucket: "corner-cafe", Endpoint: "https://r2.example", AccessKeyID: "AKID"}},
	} {
		if err := SaveOffer(dataDir, Offer{Config: cfg}); !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("SaveOffer(%+v) = %v, want ErrInvalidConfig", cfg, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dataDir, OfferFile)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a refused offer left a file: %v", err)
	}

	for name, body := range map[string]string{
		"not JSON":        "{",
		"no destination":  `{"config":{"kind":""}}`,
		"inside the data": `{"config":{"kind":"folder","folder":` + quoted(filepath.Join(dataDir, "inside")) + `}}`,
	} {
		if err := os.WriteFile(filepath.Join(dataDir, OfferFile), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, found, err := LoadOffer(dataDir); found || !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("%s: found %v, %v; want no offer and ErrInvalidConfig", name, found, err)
		}
	}
}

// quoted is a string as JSON writes it, backslashes and all.
func quoted(s string) string { return fmt.Sprintf("%q", s) }

// TestTheManagerSpendsTheOffer: the Manager offers what `mez restore` kept,
// keeps offering it while the backup is off and is saved off, and lets it go
// once a destination is saved, the offered one or another, file and all. A
// destination already saved when it starts spends one left beside it.
func TestTheManagerSpendsTheOffer(t *testing.T) {
	ctx := context.Background()
	offered := Config{Kind: KindFolder, Folder: filepath.Join(t.TempDir(), "mez-backup")}
	elsewhere := Config{Kind: KindFolder, Folder: filepath.Join(t.TempDir(), "elsewhere")}
	at := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)

	for _, tt := range []struct {
		name  string
		saved Config
	}{{"the offered one saved", offered}, {"another saved", elsewhere}} {
		t.Run(tt.name, func(t *testing.T) {
			dataDir := t.TempDir()
			if err := SaveOffer(dataDir, Offer{Config: offered, RestoredAt: at}); err != nil {
				t.Fatal(err)
			}
			m, err := NewManager(ManagerOptions{DataDir: dataDir, DBPath: filepath.Join(dataDir, "mez.db")})
			if err != nil {
				t.Fatal(err)
			}
			if got, ok := m.Offered(); !ok || got.Config != offered || !got.RestoredAt.Equal(at) {
				t.Fatalf("Offered = %+v %v, want %+v", got, ok, offered)
			}
			// Off is no destination: still offered.
			if _, err := m.Set(ctx, Config{}); err != nil {
				t.Fatal(err)
			}
			if _, ok := m.Offered(); !ok {
				t.Error("saving off spent the offer")
			}
			if _, err := m.Set(ctx, tt.saved); err != nil {
				t.Fatal(err)
			}
			if got, ok := m.Offered(); ok {
				t.Errorf("after a destination was saved, still offered: %+v", got)
			}
			if _, err := os.Stat(filepath.Join(dataDir, OfferFile)); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("the offer's file after a destination was saved: %v", err)
			}
		})
	}

	t.Run("a destination saved before the start", func(t *testing.T) {
		dataDir := t.TempDir()
		if err := SaveConfig(dataDir, elsewhere); err != nil {
			t.Fatal(err)
		}
		if err := SaveOffer(dataDir, Offer{Config: offered, RestoredAt: at}); err != nil {
			t.Fatal(err)
		}
		m, err := NewManager(ManagerOptions{DataDir: dataDir, DBPath: filepath.Join(dataDir, "mez.db")})
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := m.Offered(); ok {
			t.Errorf("offered beside a saved destination: %+v", got)
		}
		if _, err := os.Stat(filepath.Join(dataDir, OfferFile)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("the spent offer's file: %v", err)
		}
	})

	t.Run("an offer that cannot be read", func(t *testing.T) {
		dataDir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dataDir, OfferFile), []byte("{"), 0o600); err != nil {
			t.Fatal(err)
		}
		var logged bytes.Buffer
		m, err := NewManager(ManagerOptions{DataDir: dataDir, DBPath: filepath.Join(dataDir, "mez.db"), Log: slog.New(slog.NewTextHandler(&logged, nil))})
		if err != nil {
			t.Fatalf("a venue stopped for an offer it cannot make: %v", err)
		}
		if _, ok := m.Offered(); ok {
			t.Error("an offer that cannot be read is offered")
		}
		if !strings.Contains(logged.String(), "not offered") {
			t.Errorf("not said: %s", logged.String())
		}
	})
}

// TestARestoredVenueCountsFromItsBackup (ADR-694): a venue restored with its
// backup off is not told every day it ever traded is at risk: the backup it
// came from had everything until it was last written. A time not known
// writes nothing, and removes a record from before.
func TestARestoredVenueCountsFromItsBackup(t *testing.T) {
	dataDir := t.TempDir()
	if err := NoteRestored(dataDir, Whole{Destination: `D:\mez-backup`}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dataDir, WholeFile)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a time not known was written down: %v", err)
	}
	written := time.Date(2026, 11, 27, 15, 40, 12, 0, time.FixedZone("IST", 5*3600+1800))
	if err := NoteRestored(dataDir, Whole{At: written, Destination: `D:\mez-backup`}); err != nil {
		t.Fatal(err)
	}
	m, err := NewManager(ManagerOptions{DataDir: dataDir, DBPath: filepath.Join(dataDir, "mez.db")})
	if err != nil {
		t.Fatal(err)
	}
	if got := m.LastWhole(); !got.At.Equal(written) || got.Destination != `D:\mez-backup` {
		t.Errorf("LastWhole = %+v, want %v at the backup restored from", got, written)
	}

	// Restored again from a backup whose time is not known: the record of
	// the one before is another copy's, and goes.
	if err := NoteRestored(dataDir, Whole{Destination: `E:\other`}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dataDir, WholeFile)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a record from before left beside a restore whose time is not known: %v", err)
	}
}

// TestAnOfferIsTidiedAsASaveIs (the second reader): a bucket restored with
// its endpoint pasted with a slash on the end, or a space round a name, is
// kept as the page will send it back, so that the save of it matches and the
// secret is lent. The secret is as given.
func TestAnOfferIsTidiedAsASaveIs(t *testing.T) {
	dataDir := t.TempDir()
	given := S3{Bucket: " corner-cafe ", Path: " venues/corner ", Endpoint: " https://abc.r2.cloudflarestorage.com/ ", AccessKeyID: " AKID ", SecretAccessKey: " secret with spaces "}
	if err := SaveOffer(dataDir, Offer{Config: Config{Kind: KindS3, S3: given}}); err != nil {
		t.Fatal(err)
	}
	got, found, err := LoadOffer(dataDir)
	want := S3{Bucket: "corner-cafe", Path: "venues/corner", Endpoint: "https://abc.r2.cloudflarestorage.com", AccessKeyID: "AKID", SecretAccessKey: " secret with spaces "}
	if err != nil || !found || got.Config.S3 != want {
		t.Errorf("kept %+v (%v %v), want %+v", got.Config.S3, found, err, want)
	}
}

// TestASpentOfferDoesNotComeBack (the second reader): its file is removed at
// every save that leaves none offered, so a removal that failed once is not
// left to bring the offer back at the start after the backup is saved off.
func TestASpentOfferDoesNotComeBack(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	m, err := NewManager(ManagerOptions{DataDir: dataDir, DBPath: filepath.Join(dataDir, "mez.db")})
	if err != nil {
		t.Fatal(err)
	}
	// As a removal that failed leaves it: spent in memory, still on disk.
	if err := SaveOffer(dataDir, Offer{Config: Config{Kind: KindFolder, Folder: filepath.Join(t.TempDir(), "mez-backup")}}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Set(ctx, Config{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dataDir, OfferFile)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a spent offer's file after saving off: %v", err)
	}
	again, err := NewManager(ManagerOptions{DataDir: dataDir, DBPath: filepath.Join(dataDir, "mez.db")})
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := again.Offered(); ok {
		t.Errorf("a spent offer came back at the next start: %+v", got)
	}
}
