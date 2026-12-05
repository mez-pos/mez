package macsvc

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// What the install gives away, it gives through the file it has open, never
// by a name: a name can be pointed elsewhere, by a link or a folder swapped
// for one, between the look and the giving, and root would then hand the
// account whatever it points at (a server not to be trusted, left running
// past its stop, could do it to its own folder during an upgrade). A folder
// is walked through os.Root, which follows no name out of it, and each file
// in it is given by its open descriptor once that descriptor is known for a
// folder or a file with no other name (ADR-734, 9).

// openToGive is how a file is opened to be given: to read, so a folder
// opens too, and without waiting, so a pipe left in the folder cannot hold
// the install.
const openToGive = os.O_RDONLY | syscall.O_NONBLOCK

// giveData makes the data directory if it is not there and gives it, with
// everything in it, to the account, closed to every other but root. A venue
// made by `sudo mez setup` before the install is root's, and a server run as
// the account could not open its database.
//
// Everything is looked at before anything is given, so a refusal leaves
// the folder as it was.
func (s *Service) giveData(uid, gid int) error {
	dir := s.opts.DataDir
	// The folders above it are made open to pass through: one made 0700
	// here would shut the account out of its own data.
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return fmt.Errorf("making %s: %w", dir, err)
	}
	if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("making %s: %w", dir, err)
	}
	// A data directory that is a link to another disk is given where it
	// leads, and the folders above where it leads must be root's alone:
	// one another account may change could be swapped for a link between
	// here and the walk, and the walk would give away wherever it led.
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return fmt.Errorf("reading %s: %w", dir, err)
	}
	if err := s.mac.trust(filepath.Dir(root)); err != nil {
		return err
	}
	if err := givable(root, dir); err != nil {
		return err
	}
	if err := s.giveTree(root, uid, gid); err != nil {
		return fmt.Errorf("giving %s to %s: %w", dir, Account, err)
	}
	if err := os.Chmod(root, 0o700); err != nil {
		return fmt.Errorf("closing %s to other accounts: %w", dir, err)
	}
	return s.giveConfig(uid, gid)
}

// givable refuses a folder that is not the venue's alone to give: a file in
// its place; a folder that holds things and no venue, such as
// "/Library/Application Support" named with its "mez" forgotten, which
// given whole would be taken from every program that keeps its data there;
// and any file in it with a second name elsewhere on the disk, which given
// away here is given away there too (a server not to be trusted could link
// a file of root's into its own folder for the next install to hand it).
// named is the folder as it was named, for the words.
//
// It is the look before anything is given, so that a refusal changes
// nothing; giveTree looks again at each file it gives, through the file.
func givable(root, named string) error {
	info, err := os.Stat(root)
	if err != nil {
		return fmt.Errorf("reading %s: %w", named, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is a file, not a folder: give mez another with -data-dir", named)
	}
	if err := holdsAVenue(root, named); err != nil {
		return err
	}
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("reading %s: %w", named, err)
		}
		info, err := d.Info()
		if err != nil {
			return fmt.Errorf("reading %s: %w", path, err)
		}
		if info.Mode().IsRegular() && links(info) > 1 {
			return secondName(path)
		}
		return nil
	})
}

// holdsAVenue refuses a folder that holds anything and no venue. Empty, or
// with nothing but the note Finder leaves in a folder it has shown, it is
// mez's to have.
func holdsAVenue(root, named string) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		return fmt.Errorf("reading %s: %w", named, err)
	}
	others := 0
	for _, e := range entries {
		switch e.Name() {
		case VenueFile:
			return nil
		case ".DS_Store":
		default:
			others++
		}
	}
	if others > 0 {
		return fmt.Errorf("%s holds other things and no venue (no %s in it), so it is not given to %s: name an empty folder, or the one the venue is in", named, VenueFile, Account)
	}
	return nil
}

// giveTree gives the folder at root and everything in it to the account,
// each through the file it opens (the note at the top). A link is not
// given: what it points at is in the folder, and given there by its own
// name, or is outside it, and not the account's.
func (s *Service) giveTree(root string, uid, gid int) error {
	r, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer r.Close()
	return fs.WalkDir(r.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		f, err := r.OpenFile(name, openToGive, 0)
		if err != nil {
			return err
		}
		defer f.Close()
		return s.give(f, uid, gid)
	})
}

// give gives the open file f to the account: a folder, or a plain file
// with no name but the one it was opened by. A pipe or a socket is nothing
// mez keeps, and is left as it is.
func (s *Service) give(f *os.File, uid, gid int) error {
	info, err := f.Stat()
	if err != nil {
		return err
	}
	switch {
	case info.IsDir():
	case !info.Mode().IsRegular():
		return nil
	case links(info) > 1:
		return secondName(f.Name())
	}
	return s.mac.chown(f, uid, gid)
}

func secondName(path string) error {
	return fmt.Errorf("%s has another name elsewhere on the disk (a hard link): mez gives no such file to %s. Remove it and install again", path, Account)
}

// giveLog makes the folder launchd keeps the server's standard error in,
// root's, and the file in it the account's: launchd may open it as either,
// and the account can write to that file and put nothing else beside it.
// Anything there that is not a plain file was not left by mez, and is taken
// away rather than followed.
func (s *Service) giveLog(uid, gid int) error {
	dir, name := filepath.Split(s.errorLog)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("making %s: %w", dir, err)
	}
	if err := s.mac.trust(dir); err != nil {
		return err
	}
	r, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("opening %s: %w", dir, err)
	}
	defer r.Close()
	if info, err := r.Lstat(name); err == nil && !info.Mode().IsRegular() {
		if err := r.Remove(name); err != nil {
			return fmt.Errorf("taking away %s, which is not a file: %w", s.errorLog, err)
		}
	}
	f, err := r.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_APPEND|syscall.O_NONBLOCK, 0o644)
	if err != nil {
		return fmt.Errorf("making %s: %w", s.errorLog, err)
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil {
		return fmt.Errorf("making %s: %w", s.errorLog, err)
	} else if !info.Mode().IsRegular() || links(info) > 1 {
		return fmt.Errorf("%s is not a plain file of its own: take it away and install again", s.errorLog)
	}
	if err := f.Chmod(0o644); err != nil {
		return fmt.Errorf("making %s: %w", s.errorLog, err)
	}
	if err := s.mac.chown(f, uid, gid); err != nil {
		return fmt.Errorf("giving %s to %s: %w", s.errorLog, Account, err)
	}
	return nil
}

// giveConfig gives the account the config.toml the server will read: it
// holds the relay's key and the gateway's secret and is kept from other
// accounts (ADR-259), so left root's the server could not read it and would
// fail every start. One in the data directory was given with it. One
// elsewhere is given only from a folder that is root's alone, through the
// file opened there; a link is refused, not followed: the file itself is
// named.
func (s *Service) giveConfig(uid, gid int) error {
	file := s.opts.ConfigFile
	if file == "" || inside(file, s.opts.DataDir) {
		return nil
	}
	if _, err := os.Lstat(file); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return fmt.Errorf("reading %s: %w", file, err)
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(file))
	if err != nil {
		return fmt.Errorf("reading %s: %w", file, err)
	}
	if err := s.mac.trust(dir); err != nil {
		return err
	}
	r, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("opening %s: %w", dir, err)
	}
	defer r.Close()
	name := filepath.Base(file)
	if info, err := r.Lstat(name); err != nil {
		return fmt.Errorf("reading %s: %w", file, err)
	} else if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is a link or not a file: name the file itself with -config", file)
	}
	f, err := r.OpenFile(name, openToGive, 0)
	if err != nil {
		return fmt.Errorf("reading %s: %w", file, err)
	}
	defer f.Close()
	if err := s.give(f, uid, gid); err != nil {
		return fmt.Errorf("giving %s to %s: %w", file, Account, err)
	}
	return nil
}

// inside reports whether path is in dir or a folder below it.
func inside(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}
