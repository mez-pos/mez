package main

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/db"
)

// writeFile makes a file at path, for a data directory to find in its way.
func writeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("not a folder\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// readOnly marks path read-only, as an owner's "Read-only" box or a copy
// off a CD does, and clears it again after the test so it can be removed.
func readOnly(t *testing.T, path string) {
	t.Helper()
	if err := os.Chmod(path, 0o444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o644) })
}

// TestADataDirectoryThatCannotBeUsed (ES-8): each way a data directory
// cannot be used, said as what is wrong with it and what to do, with the
// path as it was given and not the operating system's or SQLite's words.
func TestADataDirectoryThatCannotBeUsed(t *testing.T) {
	tests := []struct {
		name string
		// dir makes the trouble under base and returns the data directory.
		dir    func(t *testing.T, base string) string
		create bool
		says   []string
	}{
		{
			name: "a file where the folder should be",
			dir: func(t *testing.T, base string) string {
				path := filepath.Join(base, "mez-data")
				writeFile(t, path)
				return path
			},
			create: true,
			says:   []string{"is a file, not a folder: move the file, or give mez another folder with -data-dir"},
		},
		{
			name: "a file above it",
			dir: func(t *testing.T, base string) string {
				writeFile(t, filepath.Join(base, "mez-data"))
				return filepath.Join(base, "mez-data", "venue")
			},
			create: true,
			says:   []string{"there can be no data directory at ", "venue", "mez-data is a file, not a folder"},
		},
		{
			name: "a file above it, for a command that makes nothing",
			dir: func(t *testing.T, base string) string {
				writeFile(t, filepath.Join(base, "mez-data"))
				return filepath.Join(base, "mez-data", "venue")
			},
			says: []string{"there can be no data directory at ", "mez-data is a file, not a folder"},
		},
		{
			name: "a folder where the database should be",
			dir: func(t *testing.T, base string) string {
				if err := os.Mkdir(filepath.Join(base, db.FileName), 0o750); err != nil {
					t.Fatal(err)
				}
				return base
			},
			create: true,
			says:   []string{db.FileName + " is a folder, and the venue's database is a file of that name: move the folder out of the data directory"},
		},
		{
			name: "a database marked read-only",
			dir: func(t *testing.T, base string) string {
				if os.Geteuid() == 0 {
					t.Skip("root writes a file marked read-only")
				}
				path := filepath.Join(base, db.FileName)
				writeFile(t, path)
				readOnly(t, path)
				return base
			},
			create: true,
			says:   []string{"the venue's database ", db.FileName + " is marked read-only, and mez must write it: " + readOnlyFix},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := tt.dir(t, t.TempDir())
			problem := dataDirProblem(dir, check{create: tt.create, database: true})
			for _, want := range tt.says {
				if !strings.Contains(problem, want) {
					t.Errorf("said %q, want it to say %q", problem, want)
				}
			}
			if strings.Contains(problem, "The system cannot") || strings.Contains(problem, "mkdir") || strings.Contains(problem, "readonly database") {
				t.Errorf("said the operating system's words: %q", problem)
			}
		})
	}
}

// TestADataDirectoryThatCanBeUsed: one not there yet is made when asked,
// and left alone when not; one there, and its database, are fine; the
// check leaves nothing behind in it.
func TestADataDirectoryThatCanBeUsed(t *testing.T) {
	base := t.TempDir()
	fresh := filepath.Join(base, "new", "mez")
	if problem := dataDirProblem(fresh, check{database: true}); problem != "" {
		t.Errorf("not there, nothing made: %q", problem)
	}
	if _, err := os.Stat(fresh); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a check that makes nothing made %s (%v)", fresh, err)
	}
	if problem := dataDirProblem(fresh, check{create: true, database: true}); problem != "" {
		t.Errorf("not there, made: %q", problem)
	}
	if info, err := os.Stat(fresh); err != nil || !info.IsDir() {
		t.Fatalf("not made: %v", err)
	}
	writeFile(t, filepath.Join(fresh, db.FileName))
	if problem := dataDirProblem(fresh, check{database: true}); problem != "" {
		t.Errorf("there, with its database: %q", problem)
	}
	// A check a killed process left behind is swept by the next.
	writeFile(t, filepath.Join(fresh, ".mez-write-check-123"))
	if problem := dataDirProblem(fresh, check{database: true}); problem != "" {
		t.Errorf("there, with a check left behind: %q", problem)
	}
	left, err := os.ReadDir(fresh)
	if err != nil || len(left) != 1 {
		t.Errorf("the check left %v in the directory (%v), want only %s", left, err, db.FileName)
	}
}

// TestACommandThatReplacesTheDatabase: restore and go-back put another
// database in place, so the one there being read-only is not theirs to
// refuse; a file in the folder's way still is.
func TestACommandThatReplacesTheDatabase(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes a file marked read-only")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, db.FileName)
	writeFile(t, path)
	readOnly(t, path)
	if err := replaceableDataDir("mez go-back", dir, false); err != nil {
		t.Errorf("a read-only database to be replaced: %v", err)
	}
	if err := usableDataDir("mez pair", dir); err == nil {
		t.Error("a read-only database to be written was not refused")
	}
	file := filepath.Join(t.TempDir(), "mez-data")
	writeFile(t, file)
	if err := replaceableDataDir("mez go-back", file, false); err == nil || !strings.Contains(err.Error(), "is a file, not a folder") {
		t.Errorf("a file for the folder: %v", err)
	}
}

// TestADriveThatIsNotThere: a data directory on a drive this computer
// does not have, a USB stick taken out, is said as that, not as a path
// the system cannot find.
func TestADriveThatIsNotThere(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("drive letters are Windows'")
	}
	letter := ""
	for c := 'Z'; c >= 'D'; c-- {
		if _, err := os.Stat(string(c) + `:\`); err != nil {
			letter = string(c) + ":"
			break
		}
	}
	if letter == "" {
		t.Skip("every drive letter is in use")
	}
	dir := letter + `\mez`
	problem := dataDirProblem(dir, check{create: true, database: true})
	want := "there is no drive " + letter + ` on this computer for the data directory, ` + dir + ": plug the drive in, or give mez another folder"
	if !strings.Contains(problem, want) {
		t.Errorf("said %q, want %q", problem, want)
	}
}

// TestAFolderThisAccountMayNotWrite: the data directory is another
// account's, as a service's is to a person's terminal.
func TestAFolderThisAccountMayNotWrite(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a folder's write is refused by its ACL on Windows; the words are tested by TestWriteProblem")
	}
	if os.Geteuid() == 0 {
		t.Skip("root writes in any folder")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	if problem := dataDirProblem(dir, check{create: true, database: true}); !strings.Contains(problem, "this account may not write in the data directory "+dir) {
		t.Errorf("said %q", problem)
	}
}

// TestWriteProblem: what a refused write says, by what refused it.
func TestWriteProblem(t *testing.T) {
	refused := &fs.PathError{Op: "open", Path: `D:\mez\.mez-write-check`, Err: fs.ErrPermission}
	if got := writeProblem(`D:\mez`, refused); !strings.Contains(got, `this account may not write in the data directory D:\mez. `+permissionHint) {
		t.Errorf("permission: %q", got)
	}
	other := &fs.PathError{Op: "open", Path: `D:\mez\.mez-write-check`, Err: errors.New("The device is not ready.")}
	if got := writeProblem(`D:\mez`, other); got != `the data directory D:\mez cannot be written: The device is not ready.` {
		t.Errorf("another: %q", got)
	}
}

// TestCommandsSayAnUnusableDataDirectory (ES-8): the server and every
// command that opens the database refuse a data directory that is a file
// in one plain line, exit 1, before anything is made or held.
func TestCommandsSayAnUnusableDataDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mez-data")
	writeFile(t, path)
	runs := map[string]func() error{
		"mez": func() error {
			// Refused before the port: none is bound.
			return run(context.Background(), []string{"-data-dir", path, "-listen-addr", "127.0.0.1:7999"}, runOptions{stdout: io.Discard})
		},
		"mez setup": func() error {
			return runSetup([]string{"-data-dir", path, "-name", "Cafe", "-owner", "Priya", "-timezone", "Asia/Kolkata"}, io.Discard)
		},
		"mez pair":        func() error { return runPair([]string{"-data-dir", path}, io.Discard) },
		"mez unlock":      func() error { return runUnlock([]string{"-data-dir", path, "-staff", "stf_NOBODY00"}, io.Discard) },
		"mez reset-pin":   func() error { return runResetPIN([]string{"-data-dir", path, "-staff", "stf_NOBODY00"}, io.Discard) },
		"mez table-codes": func() error { return runTableCodes([]string{"-data-dir", path}, io.Discard) },
		"mez go-back":     func() error { return runGoBack([]string{"-data-dir", path}, io.Discard) },
	}
	for command, runIt := range runs {
		t.Run(command, func(t *testing.T) {
			err := runIt()
			var stderr strings.Builder
			code := exitCode(err, &stderr, func(err error) { t.Errorf("logged: %v", err) })
			want := command + ": the data directory " + path + " is a file, not a folder: "
			if code != 1 || !strings.HasPrefix(stderr.String(), want) || strings.Count(stderr.String(), "\n") != 1 {
				t.Errorf("exit %d, said %q; want exit 1 and one line starting %q", code, stderr.String(), want)
			}
			if raw, err := os.ReadFile(path); err != nil || string(raw) != "not a folder\n" {
				t.Errorf("the file in the way was changed: %q, %v", raw, err)
			}
		})
	}
}

// TestACommandWithNoDatabaseSaysSo: a folder with no venue in it is told
// to run setup, as one plain line, not a failure logged.
func TestACommandWithNoDatabaseSaysSo(t *testing.T) {
	dir := t.TempDir()
	err := runPair([]string{"-data-dir", dir}, io.Discard)
	var stderr strings.Builder
	code := exitCode(err, &stderr, func(err error) { t.Errorf("logged: %v", err) })
	want := `mez pair: there is no database at ` + filepath.Join(dir, db.FileName) + `: run "mez setup" first, or pass -data-dir with the venue's folder.` + "\n"
	if code != 1 || stderr.String() != want {
		t.Errorf("exit %d, said %q; want %q", code, stderr.String(), want)
	}
}
