package macsvc

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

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
	// leads: the link itself is root's folder's, and nothing in it.
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return fmt.Errorf("reading %s: %w", dir, err)
	}
	if err := givable(root, dir); err != nil {
		return err
	}
	err = filepath.WalkDir(root, func(path string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		return s.mac.lchown(path, uid, gid)
	})
	if err != nil {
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
			return fmt.Errorf("%s has another name elsewhere on the disk (a hard link): mez gives no such file to %s. Remove it and install again", path, Account)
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

// giveLog makes the folder launchd keeps the server's standard error in,
// root's, and the file in it the account's: launchd may open it as either,
// and the account can write to that file and put nothing else beside it.
// Anything there that is not a plain file was not left by mez, and is taken
// away rather than followed.
func (s *Service) giveLog(uid, gid int) error {
	if err := os.MkdirAll(filepath.Dir(s.errorLog), 0o755); err != nil {
		return fmt.Errorf("making %s: %w", filepath.Dir(s.errorLog), err)
	}
	if info, err := os.Lstat(s.errorLog); err == nil && !info.Mode().IsRegular() {
		if err := os.Remove(s.errorLog); err != nil {
			return fmt.Errorf("taking away %s, which is not a file: %w", s.errorLog, err)
		}
	}
	f, err := os.OpenFile(s.errorLog, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("making %s: %w", s.errorLog, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("making %s: %w", s.errorLog, err)
	}
	if err := s.mac.lchown(s.errorLog, uid, gid); err != nil {
		return fmt.Errorf("giving %s to %s: %w", s.errorLog, Account, err)
	}
	if err := os.Chmod(s.errorLog, 0o644); err != nil {
		return fmt.Errorf("making %s: %w", s.errorLog, err)
	}
	return nil
}

// giveConfig gives the account the config.toml the server will read: it
// holds the relay's key and the gateway's secret and is kept from other
// accounts (ADR-259), so left root's the server could not read it and would
// fail every start. One in the data directory was given with it, by its
// name there. A link is refused, not followed: the file itself is named.
func (s *Service) giveConfig(uid, gid int) error {
	file := s.opts.ConfigFile
	if file == "" || inside(file, s.opts.DataDir) {
		return nil
	}
	info, err := os.Lstat(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reading %s: %w", file, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is a link or not a file: name the file itself with -config", file)
	}
	if links(info) > 1 {
		return fmt.Errorf("%s has another name elsewhere on the disk (a hard link): mez gives no such file to %s", file, Account)
	}
	if err := s.mac.lchown(file, uid, gid); err != nil {
		return fmt.Errorf("giving %s to %s: %w", file, Account, err)
	}
	return nil
}

// inside reports whether path is in dir or a folder below it.
func inside(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}
