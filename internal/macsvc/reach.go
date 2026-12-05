package macsvc

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// reachable refuses a path the account with uid and gid could not get to: a
// folder on the way to it that is shut to the account, as a person's home
// folder is to every other account. A folder not there yet passes: the
// install makes it open (giveData). With run, the file itself must be one
// the account may run.
//
// It reads the folders' modes and owners, not their access lists, and on a
// system that does not keep them (Windows, for the tests) it passes.
func reachable(path string, uid, gid int, run bool) error {
	if run {
		info, err := os.Stat(path)
		if err != nil {
			return fmt.Errorf("reading %s: %w", path, err)
		}
		if !allows(info, uid, gid, 0o1) {
			return fmt.Errorf("%s may not run %s: give it a mode others may run (755)", Account, path)
		}
	}
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		info, err := os.Stat(dir)
		switch {
		case err == nil && !allows(info, uid, gid, 0o1):
			return fmt.Errorf("%s could not reach %s: %s is shut to other accounts. Keep mez and its data out of a person's home folder, as the app keeps them in /Applications and /Library", Account, path, dir)
		case err != nil && !errors.Is(err, fs.ErrNotExist):
			return fmt.Errorf("reading %s: %w", dir, err)
		}
		if filepath.Dir(dir) == dir {
			return nil
		}
	}
}

// adminGroup is macOS's admin group, whose members may already become root
// with sudo: a folder it may write in, as /Library/Logs and /Applications
// are, is no more open than root's own.
const adminGroup = 80

// rootsAlone refuses dir when it, or any folder above it, is not root's
// alone: owned by another account, or open to writing by another account,
// or a link. Such a folder could be swapped for a link while root gives
// away what is below it (ADR-734, 9). It reads modes and owners, and on a
// system that does not keep them (Windows, for the tests) it passes.
func rootsAlone(dir string) error {
	for d := dir; ; d = filepath.Dir(d) {
		info, err := os.Lstat(d)
		if err != nil {
			return fmt.Errorf("reading %s: %w", d, err)
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return fmt.Errorf("%s is a link: name the folder it leads to", d)
		}
		if uid, gid, ok := owner(info); ok {
			perm := info.Mode().Perm()
			switch {
			case uid != 0:
				return fmt.Errorf("%s belongs to an account that is not root, which could change what is in it while it is given to %s: keep mez's files in folders of root's, as the app's are in /Library", d, Account)
			case perm&0o002 != 0, perm&0o020 != 0 && gid != 0 && gid != adminGroup:
				return fmt.Errorf("%s may be written by accounts that are not root, which could change what is in it while it is given to %s: keep mez's files in folders of root's, as the app's are in /Library", d, Account)
			}
		}
		if filepath.Dir(d) == d {
			return nil
		}
	}
}

// allows reports whether info's mode lets the account do bit (1 to pass
// through or run, 2 to write, 4 to read) as its owner, its group or anyone.
func allows(info fs.FileInfo, uid, gid int, bit fs.FileMode) bool {
	ownerUID, ownerGID, ok := owner(info)
	if !ok {
		return true
	}
	perm := info.Mode().Perm()
	switch {
	case ownerUID == uid:
		return perm>>6&bit != 0
	case ownerGID == gid:
		return perm>>3&bit != 0
	}
	return perm&bit != 0
}
