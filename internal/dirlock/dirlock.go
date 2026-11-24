// Package dirlock gives a venue's data directory to one mez at a time: the
// server for as long as its process lives, or a command that puts another
// database in place for as long as it works (ADR-556).
//
// The lock is the operating system's, taken on a file in the directory, so
// it goes with the process however the process ends: a crash, a kill or a
// power cut leaves nothing to clear by hand. It is on the file and not on
// a name for the directory, so two spellings of one directory (a relative
// path, a link, another case on Windows) are one lock. In the same file
// the holder writes who it is, and whoever is refused is told.
package dirlock

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// FileName is the lock's file, in the data directory. It is never
// removed: a start that opened it as another removed it would lock a file
// no longer there, beside a third start locking the new one.
const FileName = "mez.lock"

// recordLimit is the most of the file read as the holder's record. A
// record is a few hundred bytes, and nothing longer is one.
const recordLimit = 4096

// ErrHeld is a data directory another process holds. A *HeldError says
// who.
var ErrHeld = errors.New("the data directory is in use")

// What started a server, when something did.
const (
	ServiceWindows = "windows"
	ServiceSystemd = "systemd"
	// ServiceContainer is a container (Docker, Podman), whose name is
	// the holder's Host.
	ServiceContainer = "container"
)

// Holder is who holds a data directory, as it writes itself into the lock.
type Holder struct {
	// PID is the holder's process, on Host.
	PID  int    `json:"pid"`
	Host string `json:"host,omitempty"`
	// Release is the holder's mez, "v0.3.0".
	Release string `json:"release,omitempty"`
	// Command is what holds it: empty for the server, or the command
	// putting another database in place ("go-back", "restore").
	Command string `json:"command,omitempty"`
	// Service is what started a server, when something did:
	// ServiceWindows or ServiceSystemd. Empty is a person.
	Service string    `json:"service,omitempty"`
	Started time.Time `json:"started"`
	// Address is where a server serves, once its port is bound.
	Address string `json:"address,omitempty"`
}

// Lock is a data directory held. It must stay reachable for as long as it
// is meant to hold: a lock nothing refers to is closed by the collector,
// and the directory let go with it.
type Lock struct {
	mu     sync.Mutex
	file   *os.File
	dir    os.FileInfo
	holder Holder
}

// Take holds dir for h, or says who holds it already, as a *HeldError. It
// does not wait: a holder lets go when it stops, and the refused one is
// started again. now is when h began, as the record says it.
func Take(dir string, h Holder, now time.Time) (*Lock, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("dirlock: %w", err)
	}
	path := filepath.Join(dir, FileName)
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|noFollow, 0o600)
	if err != nil {
		return nil, openError(path, err)
	}
	if err := fitToLock(f, info); err != nil {
		_ = f.Close()
		return nil, err
	}
	got, err := lock(f)
	if err != nil {
		_ = f.Close()
		return nil, lockError(path, err)
	}
	if !got {
		holder, unread := readRecord(f)
		_ = f.Close()
		host, _ := os.Hostname() // Only to say whether the holder is elsewhere.
		return nil, &HeldError{Dir: dir, Holder: holder, Unread: unread, Wanted: h.Command, Now: now, host: host}
	}

	// What the last holder wrote goes first: a process killed outright
	// leaves its record, and a start refused before this one writes its own
	// would name the dead one as running.
	if err := f.Truncate(0); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("dirlock: clearing %s: %w", path, err)
	}
	h.PID = os.Getpid()
	if h.Host == "" {
		// A name to tell a holder on another computer by, sharing the
		// directory over the network. Without one, the process says it.
		h.Host, _ = os.Hostname()
	}
	h.Started = now.UTC()
	l := &Lock{file: f, dir: info, holder: h}
	if err := l.write(); err != nil {
		_ = l.Release()
		return nil, err
	}
	return l, nil
}

// openError is a lock file that cannot be opened.
func openError(path string, err error) error {
	switch {
	case errors.Is(err, fs.ErrPermission):
		return fmt.Errorf("dirlock: this account cannot open %s (%w). %s", path, err, permissionHint)
	case isLink(err):
		return fmt.Errorf("dirlock: %s is a link, and mez does not follow one to lock it (%w). Nothing is changed. Remove the link, and start this again", path, err)
	default:
		// A directory at the name is refused here, by the open itself.
		return fmt.Errorf("dirlock: opening %s: %w. Nothing is changed", path, err)
	}
}

// fitToLock refuses a lock's name that is not a plain file of its own: a
// link, which an account that writes in the data directory could point at
// another file for a `sudo mez go-back` to write and cut as root; or a
// directory, a device or a pipe, which a record would harm or hang on. It
// asks of the name after the open, so a name changed between the two is
// caught as well, and before anything is written. It gives the file to the
// data directory's owner when root has it.
func fitToLock(f *os.File, dir os.FileInfo) error {
	opened, err := f.Stat()
	if err != nil {
		return fmt.Errorf("dirlock: %w", err)
	}
	named, err := os.Lstat(f.Name())
	if err != nil {
		return fmt.Errorf("dirlock: %w", err)
	}
	switch {
	case named.Mode()&os.ModeSymlink != 0:
		return fmt.Errorf("dirlock: %s is a link, and mez does not follow one to lock it. Nothing is changed. Remove the link, and start this again", f.Name())
	case !named.Mode().IsRegular() || !os.SameFile(opened, named):
		return fmt.Errorf("dirlock: %s is not a file, and so is not mez's lock. Nothing is changed. Move it away, and start this again", f.Name())
	}
	// A second name for another file (a hard link) passes everything
	// above, and is that file.
	n, err := links(f)
	if err != nil {
		return fmt.Errorf("dirlock: counting the names of %s: %w", f.Name(), err)
	}
	if n != 1 {
		return fmt.Errorf("dirlock: %s is another file's second name (a hard link), and so is not mez's lock. Nothing is changed. Remove it, and start this again", f.Name())
	}
	if err := ownLikeDir(f, dir); err != nil {
		return fmt.Errorf("dirlock: giving %s to the data directory's owner, so that the service can open it: %w", f.Name(), err)
	}
	return nil
}

// lockError is a lock the disk would not give.
func lockError(path string, err error) error {
	if cannotLock(err) {
		return fmt.Errorf("dirlock: the disk %s is on cannot lock a file (%w), as a network share or a folder shared into a virtual machine may not. mez keeps a venue's data on a disk of the computer it runs on, which can: move the data directory to one (-data-dir), and start this again", filepath.Dir(path), err)
	}
	return fmt.Errorf("dirlock: locking %s: %w", path, err)
}

// errNoRecord is a holder that has not written who it is: it took the
// lock a moment ago, or could not write.
var errNoRecord = errors.New("it has not written who it is")

// errNotRecord is a lock's file that holds something other than a record:
// read as it was being written, or written by something else.
var errNotRecord = errors.New("what it wrote is not a record")

// Address is where the server holding dir serves, as it wrote in the lock
// once its port was bound, the port it was given by flag included. It is
// "" when no server has said: none has started here, one stopped and
// cleared its record, one has not bound its port yet, or the holder is a
// command. It reads the record without taking the lock, so that asking
// never refuses a server starting at that moment. A server killed outright
// leaves its record, and the address is where it served last, which is
// where it is started again.
func Address(dir string) (string, error) {
	f, err := os.OpenFile(filepath.Join(dir, FileName), os.O_RDONLY|noFollow, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("dirlock: reading where the server serves: %w", err)
	}
	defer func() { _ = f.Close() }()
	h, err := readRecord(f)
	switch {
	case errors.Is(err, errNoRecord), errors.Is(err, errNotRecord):
		return "", nil
	case err != nil:
		return "", fmt.Errorf("dirlock: reading where the server serves: %w", err)
	}
	return h.Address, nil
}

// readRecord is who holds the lock, as it wrote itself there.
func readRecord(f *os.File) (*Holder, error) {
	buf := make([]byte, recordLimit)
	n, err := f.ReadAt(buf, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("reading who holds it: %w", err)
	}
	if n == 0 {
		return nil, errNoRecord
	}
	var h Holder
	if err := json.Unmarshal(buf[:n], &h); err != nil {
		return nil, fmt.Errorf("%w: %w", errNotRecord, err)
	}
	return &h, nil
}

// write puts the holder's record in the lock's file, over the last one,
// and cuts what is left of that one. A refused start reading between the
// two reads bytes that are not a record, and says so.
func (l *Lock) write() error {
	raw, err := json.Marshal(l.holder)
	if err != nil {
		return fmt.Errorf("dirlock: %w", err)
	}
	if _, err := l.file.WriteAt(raw, 0); err != nil {
		return fmt.Errorf("dirlock: writing who holds %s: %w", l.file.Name(), err)
	}
	if err := l.file.Truncate(int64(len(raw))); err != nil {
		return fmt.Errorf("dirlock: writing who holds %s: %w", l.file.Name(), err)
	}
	return nil
}

// Serving records where the server serves, once its port is bound, for a
// start that is refused to name.
func (l *Lock) Serving(addr string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return errors.New("dirlock: the lock is let go")
	}
	l.holder.Address = addr
	return l.write()
}

// Holds reports whether this lock is dir's: the same directory, however
// it is spelled. A nil lock holds nothing.
func (l *Lock) Holds(dir string) bool {
	if l == nil {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return false
	}
	info, err := os.Stat(dir)
	return err == nil && os.SameFile(l.dir, info)
}

// Release lets the directory go. Its record is cleared first, so that no
// later refusal names a holder that has gone. Released twice, it does
// nothing the second time. The lock goes with the process in any case:
// an error here is not a directory left held.
func (l *Lock) Release() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	f := l.file
	l.file = nil
	return errors.Join(f.Truncate(0), unlock(f), f.Close())
}
