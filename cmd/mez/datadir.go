package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/dirlock"
)

// The data directory's own refusals (ES-8). A drive taken out, a file where
// the folder should be, a folder or a database this account may not write:
// each reached an owner as the operating system's words or SQLite's, inside
// a log line, and some as the wrong words. A path that is a file was "The
// system cannot find the path specified."; a database marked read-only
// started the server half way and stopped it at its first write, "attempt
// to write a readonly database (8)". They are judged here, before the lock
// or the database is touched, and said as what is wrong and what to do.

// otherFolder ends a refusal whose trouble is the folder itself.
const otherFolder = "or give mez another folder with -data-dir, or data_dir in config.toml"

// permissionHint is what to do about a folder or a file this account may
// not write: the lock's own words, so the two say one thing.
const permissionHint = dirlock.PermissionHint

// writeCheck is the name of the file made and removed to learn whether a
// folder can be written. A folder's mode says nothing of its ACL.
const writeCheck = ".mez-write-check-*"

// readyDataDir makes the data directory when it is not there, as the
// server, setup and service install do, and refuses one that cannot be
// used, its database included.
func readyDataDir(command, dir string) error {
	return usable(command, dir, check{create: true, database: true})
}

// usableDataDir refuses a data directory that cannot be used, its database
// included, and makes nothing: one not there yet is the caller's to say.
func usableDataDir(command, dir string) error {
	return usable(command, dir, check{database: true})
}

// replaceableDataDir is for a command that puts another database in place,
// restore and go-back: the folder is judged, and the database there is not,
// since it is replaced by a rename, which its being read-only does not stop
// on Linux. With create, the folder is made when it is not there.
func replaceableDataDir(command, dir string, create bool) error {
	return usable(command, dir, check{create: create})
}

// check is what dataDirProblem judges besides the folder being there.
type check struct {
	// create makes the folder when it is not there.
	create bool
	// database judges mez.db as well, for a command that writes it.
	database bool
}

func usable(command, dir string, c check) error {
	if problem := dataDirProblem(dir, c); problem != "" {
		return &refusal{command: command, reason: problem}
	}
	return nil
}

// venueDatabase is the database of a venue made already, for a command
// that opens it to change it: the directory's trouble said, and one with no
// database told to run setup. db.Open would make an empty one, and a
// mistyped -data-dir would be told there is no venue instead.
func venueDatabase(command, dir string) (string, error) {
	if err := usableDataDir(command, dir); err != nil {
		return "", err
	}
	path := filepath.Join(dir, db.FileName)
	switch _, err := os.Stat(path); {
	case errors.Is(err, fs.ErrNotExist):
		return "", &refusal{command: command,
			reason: fmt.Sprintf(`there is no database at %s: run "mez setup" first, or pass -data-dir with the venue's folder`, path)}
	case err != nil:
		return "", fmt.Errorf("%s: %w", strings.TrimPrefix(command, "mez "), err)
	}
	return path, nil
}

// dataDirProblem is what makes dir unusable as a data directory, as a
// sentence with what to do, or "" when it can be used. A directory not
// there is made with c.create, and left for the caller without. Each
// sentence names the path as it was given, once.
func dataDirProblem(dir string, c check) string {
	if problem := driveProblem(dir); problem != "" {
		return problem
	}
	info, err := os.Stat(dir)
	switch {
	case err == nil && !info.IsDir():
		return fmt.Sprintf("the data directory %s is a file, not a folder: move the file, %s", dir, otherFolder)
	case err != nil:
		// A path through a file is "not found" on Windows and "not a
		// directory" on Linux: the file in the way is what to say.
		if file := fileAbove(dir); file != "" {
			return fmt.Sprintf("there can be no data directory at %s: %s is a file, not a folder: move the file, %s", dir, file, otherFolder)
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return openProblem(dir, err)
		}
		if !c.create {
			return ""
		}
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return makeProblem(dir, err)
		}
	}
	if problem := writableProblem(dir); problem != "" {
		return problem
	}
	if !c.database {
		return ""
	}
	return databaseProblem(filepath.Join(dir, db.FileName))
}

// fileAbove is the nearest folder above dir that is there, when it is a
// file, or "".
func fileAbove(dir string) string {
	for at := filepath.Dir(dir); ; at = filepath.Dir(at) {
		info, err := os.Stat(at)
		switch {
		case err == nil && !info.IsDir():
			return at
		case err == nil:
			return ""
		}
		if filepath.Dir(at) == at {
			return ""
		}
	}
}

// openProblem is a data directory that is there and could not be looked at.
func openProblem(dir string, err error) string {
	if errors.Is(err, fs.ErrPermission) {
		return fmt.Sprintf("this account may not open the data directory %s. %s", dir, permissionHint)
	}
	return fmt.Sprintf("the data directory %s cannot be opened: %v", dir, osWords(err))
}

// makeProblem is a data directory that could not be made.
func makeProblem(dir string, err error) string {
	switch {
	case errors.Is(err, fs.ErrPermission):
		return fmt.Sprintf("this account may not make the data directory %s. %s", dir, permissionHint)
	case readOnlyDisk(err):
		return fmt.Sprintf("the data directory %s is on a disk that cannot be written (write-protected, or mounted read-only): %s", dir, otherFolder)
	}
	return fmt.Sprintf("the data directory %s cannot be made: %v", dir, osWords(err))
}

// writableProblem makes a file in dir and removes it: the one sure test
// that the database can make its journal there, whatever the folder's
// mode or ACL says. A check that a killed process left behind is swept
// first. One that cannot be removed (an antivirus reading it) is left: it
// was made, which is what was asked.
func writableProblem(dir string) string {
	if left, err := filepath.Glob(filepath.Join(dir, writeCheck)); err == nil {
		for _, name := range left {
			_ = os.Remove(name)
		}
	}
	f, err := os.CreateTemp(dir, writeCheck)
	if err != nil {
		return writeProblem(dir, err)
	}
	_ = f.Close()
	_ = os.Remove(f.Name())
	return ""
}

// writeProblem is a folder that could not be written.
func writeProblem(dir string, err error) string {
	switch {
	case errors.Is(err, fs.ErrPermission):
		return fmt.Sprintf("this account may not write in the data directory %s. %s", dir, permissionHint)
	case readOnlyDisk(err):
		return fmt.Sprintf("the data directory %s is on a disk that cannot be written (write-protected, or mounted read-only): %s", dir, otherFolder)
	}
	return fmt.Sprintf("the data directory %s cannot be written: %v", dir, osWords(err))
}

// databaseProblem is a database file that is there and cannot be written,
// or "": one not there yet is made by db.Open. It is opened to write and
// closed, which a server holding it allows: both share.
func databaseProblem(path string) string {
	info, err := os.Stat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return ""
	case errors.Is(err, fs.ErrPermission):
		return fmt.Sprintf("this account may not read the venue's database %s. %s", path, permissionHint)
	case err != nil:
		return fmt.Sprintf("the venue's database %s cannot be read: %v", path, osWords(err))
	case info.IsDir():
		return fmt.Sprintf("%s is a folder, and the venue's database is a file of that name: move the folder out of the data directory", path)
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err == nil {
		_ = f.Close()
		return ""
	}
	switch {
	case errors.Is(err, fs.ErrPermission) && info.Mode().Perm()&0o200 == 0:
		return fmt.Sprintf("the venue's database %s is marked read-only, and mez must write it: %s, then try again", path, readOnlyFix)
	case errors.Is(err, fs.ErrPermission):
		return fmt.Sprintf("this account may not write the venue's database %s. %s", path, permissionHint)
	case readOnlyDisk(err):
		return fmt.Sprintf("the venue's database %s is on a disk that cannot be written (write-protected, or mounted read-only): %s", path, otherFolder)
	}
	return fmt.Sprintf("the venue's database %s cannot be written: %v", path, osWords(err))
}

// osWords is the system's own reason without the operation and the path it
// puts before it, which the sentence around it has said already.
func osWords(err error) error {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return pathErr.Err
	}
	return err
}
