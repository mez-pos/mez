package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/backup"
	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/restore"
)

// olderGeneration is the name a copy of a backup's generation is given, to
// stand for one begun before it: names sort as they began.
const olderGeneration = "20200101T000000Z-0a0b0c"

// onlyGeneration is the one generation a backed up venue has.
func onlyGeneration(t *testing.T, to backup.Config) string {
	t.Helper()
	found, err := backup.Generations(context.Background(), to)
	if err != nil || len(found) != 1 {
		t.Fatalf("Generations = %v, %v; want one", found, err)
	}
	return found[0].Name
}

// copyTree copies the folder from to the folder to, files and all.
func copyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(to, rel), 0o750)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(to, rel), raw, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// damage cuts every file of a generation to half its length, as copies cut
// short by a drive pulled out leave them. Every one: a restore reads the
// snapshot and the files after it, and not a file the snapshot replaced.
func damage(t *testing.T, generationDir string) {
	t.Helper()
	cut := 0
	err := filepath.WalkDir(generationDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		cut++
		return os.Truncate(path, info.Size()/2)
	})
	if err != nil || cut == 0 {
		t.Fatalf("no file to damage in %s: %v", generationDir, err)
	}
}

// refusedPlainly checks err is said as a refusal, a plain line and not a
// failure logged in the system's words.
func refusedPlainly(t *testing.T, err error) *refusal {
	t.Helper()
	var r *refusal
	if !errors.As(err, &r) {
		t.Fatalf("restore = %v (%T), want a refusal", err, err)
	}
	for _, system := range []string{"GetFileAttributesEx", "cannot find the", "no such file or directory", "lstat ", "CreateFile"} {
		if strings.Contains(r.reason, system) {
			t.Errorf("the refusal is in the system's words (%q): %s", system, r.reason)
		}
	}
	return r
}

// TestARestoreRefusesADamagedBackup: the newest backup has a file cut short
// (EO-17). The restore refuses it, restores nothing, lists the older one and
// gives the command that restores it; that command does.
func TestARestoreRefusesADamagedBackup(t *testing.T) {
	_, to, _ := backedUpVenue(t)
	newest := onlyGeneration(t, to)
	dbDir := filepath.Join(to.Folder, "db")
	copyTree(t, filepath.Join(dbDir, newest), filepath.Join(dbDir, olderGeneration))
	damage(t, filepath.Join(dbDir, newest))

	into := filepath.Join(t.TempDir(), "new-machine")
	var said bytes.Buffer
	err := runRestore([]string{"-data-dir", into, "-from", to.Folder}, &said)
	if !errors.Is(err, backup.ErrDamaged) {
		t.Fatalf("restore = %v, want ErrDamaged\n%s", err, said.String())
	}
	r := refusedPlainly(t, err)
	if !strings.Contains(r.reason, newest) || !strings.Contains(r.reason, "Nothing was restored") {
		t.Errorf("the refusal: %s", r.reason)
	}
	out := said.String()
	again := "mez restore -data-dir " + shellWord(into) + " -from " + shellWord(to.Folder) + " -generation " + olderGeneration
	for _, want := range []string{"damaged or missing", olderGeneration, again} {
		if !strings.Contains(out, want) {
			t.Errorf("the restore did not say %q:\n%s", want, out)
		}
	}
	// Nothing restored, and nothing owed by a venue that is not here.
	if _, err := os.Stat(filepath.Join(into, db.FileName)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a database was left behind: %v", err)
	}
	if owed, err := restore.SeriesOwedIn(into); err != nil || owed != nil {
		t.Errorf("new series still owed after nothing was restored: %v, %v", owed, err)
	}

	// The command it gave restores the older one. The damaged one may be a
	// venue restored from it, which took INV2 and CN2: those are passed over.
	said.Reset()
	if err := runRestore([]string{"-data-dir", into, "-from", to.Folder, "-generation", olderGeneration}, &said); err != nil {
		t.Fatalf("%s: %v\n%s", again, err, said.String())
	}
	for _, want := range []string{"The Corner Cafe", "This is not the newest backup here", "the next is INV3/26-27/000001", "the next is CN3/26-27/000001"} {
		if !strings.Contains(said.String(), want) {
			t.Errorf("the older backup restored without %q:\n%s", want, said.String())
		}
	}

	t.Run("with no other backup", func(t *testing.T) {
		_, to, _ := backedUpVenue(t)
		damage(t, filepath.Join(to.Folder, "db", onlyGeneration(t, to)))
		var said bytes.Buffer
		err := runRestore([]string{"-data-dir", filepath.Join(t.TempDir(), "into"), "-from", to.Folder}, &said)
		if !errors.Is(err, backup.ErrDamaged) {
			t.Fatalf("restore = %v, want ErrDamaged\n%s", err, said.String())
		}
		refusedPlainly(t, err)
		if !strings.Contains(said.String(), "There is no other backup here") || strings.Contains(said.String(), "-generation") {
			t.Errorf("the restore said:\n%s", said.String())
		}
	})
}

// TestARestoreSaysAFolderInWords: a folder that is not there, or one level
// from the backup, is said as what to look at, with the command that
// restores from the backup that is there (EO-19).
func TestARestoreSaysAFolderInWords(t *testing.T) {
	_, to, _ := backedUpVenue(t)
	generation := onlyGeneration(t, to)
	into := filepath.Join(t.TempDir(), "into")
	from := func(folder, generation string) string {
		return restoreOptions{DataDir: into}.commandFor(folder, generation)
	}

	tests := []struct {
		name string
		from string
		is   error
		says []string
		// near is the command given for the backup one level off, "" none.
		near string
	}{
		{name: "not there", from: filepath.Join(t.TempDir(), "unplugged"), is: backup.ErrDestinationMissing,
			says: []string{"there is no folder", "plugged in"}},
		{name: "the folder the backup is in", from: filepath.Dir(to.Folder), is: backup.ErrNothingToRestore,
			says: []string{"there is no backup in " + filepath.Dir(to.Folder), "a folder in it, is a backup"}, near: from(to.Folder, "")},
		{name: "its database folder", from: filepath.Join(to.Folder, "db"), is: backup.ErrNothingToRestore,
			says: []string{"the folder it is in, is a backup"}, near: from(to.Folder, "")},
		{name: "a folder under it that is not there", from: filepath.Join(to.Folder, "mez"), is: backup.ErrDestinationMissing,
			says: []string{"there is no folder", "the folder it is in, is a backup"}, near: from(to.Folder, "")},
		{name: "one generation's folder", from: filepath.Join(to.Folder, "db", generation), is: backup.ErrNothingToRestore,
			says: []string{"one of the backups in " + to.Folder}, near: from(to.Folder, generation)},
		{name: "a folder with nothing near", from: t.TempDir(), is: backup.ErrNothingToRestore,
			says: []string{"there is no backup in", "Settings, Backup"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, list := range []bool{false, true} {
				args := []string{"-data-dir", into, "-from", tt.from}
				if list {
					args = append(args, "-list")
				}
				var said bytes.Buffer
				err := runRestore(args, &said)
				if list && errors.Is(tt.is, backup.ErrNothingToRestore) {
					// A list of a folder with nothing in it says so, and is no
					// refusal; with a backup one level off, where it is.
					if err != nil {
						t.Errorf("restore -list = %v", err)
					}
					if out := said.String(); !strings.Contains(out, "There is no backup here") || !strings.Contains(out, tt.near) {
						t.Errorf("restore -list said:\n%s\nwant %q in it", out, tt.near)
					}
					continue
				}
				if !errors.Is(err, tt.is) {
					t.Fatalf("restore (list %v) = %v, want %v\n%s", list, err, tt.is, said.String())
				}
				r := refusedPlainly(t, err)
				for _, want := range append(tt.says, tt.near) {
					if !strings.Contains(r.reason, want) {
						t.Errorf("restore (list %v) said %q, want %q in it", list, r.reason, want)
					}
				}
			}
		})
	}

	t.Run("a drive that is not there", func(t *testing.T) {
		if runtime.GOOS != "windows" {
			t.Skip("drives are Windows'")
		}
		drive := ""
		for c := 'Z'; c >= 'D'; c-- {
			if _, err := os.Stat(string(c) + `:\`); err != nil {
				drive = string(c) + ":"
				break
			}
		}
		if drive == "" {
			t.Skip("every drive letter is taken")
		}
		var said bytes.Buffer
		err := runRestore([]string{"-data-dir", into, "-from", drive + `\mez-backup`}, &said)
		r := refusedPlainly(t, err)
		if !strings.Contains(r.reason, "there is no drive "+drive) || !strings.Contains(r.reason, "plug in") {
			t.Errorf("the refusal: %s", r.reason)
		}
	})

	t.Run("main says it as a plain line", func(t *testing.T) {
		var stderr bytes.Buffer
		err := runRestore([]string{"-data-dir", into, "-from", filepath.Join(to.Folder, "db")}, io.Discard)
		code := exitCode(err, &stderr, func(err error) { t.Errorf("logged as a failure: %v", err) })
		if code != 1 || !strings.HasPrefix(stderr.String(), "mez restore: there is no backup in") {
			t.Errorf("exit %d, said %q", code, stderr.String())
		}
	})
}
