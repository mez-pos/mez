package db

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/mez-pos/mez/internal/diskspace"
)

// DiskFloor is the least room the disk under the database is well with: for
// the log to grow through a busy day between checkpoints, and for the copy an
// upgrade takes first (ADR-552) of a database still small.
const DiskFloor uint64 = 1 << 30

// Disk is what the prober last read of the disk the database is on (EO-11,
// ADR-702), read as Health is, from memory, so that health asks no disk.
type Disk struct {
	// Status is StatusOK while it has the room the database needs,
	// StatusFailing with less or where it cannot be read, and
	// StatusUnknown on a system it is not read on.
	Status string
	// Free is the room this process may still write there, and Need what it
	// is failing below; both bytes, both zero where it was not read.
	Free, Need uint64
	// Error is why it cannot be read, or empty.
	Error     string
	CheckedAt time.Time
}

// diskNeed is the room the database needs: the floor, or twice the database
// and its log where that is more, the copy an upgrade takes and as much again
// for it to grow.
func diskNeed(dbBytes uint64) uint64 { return max(DiskFloor, 2*dbBytes) }

// diskStanding is a reading of the disk in health's words.
func diskStanding(space diskspace.Space, err error, dbBytes uint64) Disk {
	switch {
	case errors.Is(err, diskspace.ErrUnsupported):
		return Disk{Status: StatusUnknown}
	case err != nil:
		return Disk{Status: StatusFailing, Error: err.Error()}
	}
	need := diskNeed(dbBytes)
	status := StatusOK
	if space.Free < need {
		status = StatusFailing
	}
	return Disk{Status: status, Free: space.Free, Need: need}
}

// Disk returns what the prober last read of the disk, touching none.
func (d *DB) Disk() Disk {
	d.healthMu.RLock()
	defer d.healthMu.RUnlock()
	return d.disk
}

// errDiskSilent is a read of the disk still out when the next was due.
var errDiskSilent = errors.New("the disk under the database did not answer a read of its room")

// probeDiskAside reads the disk on a goroutine of its own, so that a disk
// whose read hangs holds up neither the database's own probe, which would
// then go on saying what it last found, nor anything else. A read still out
// when the next is due is an answer in itself: failing.
func (d *DB) probeDiskAside() {
	if !d.diskReading.CompareAndSwap(false, true) {
		d.recordDisk(Disk{Status: StatusFailing, Error: errDiskSilent.Error(), CheckedAt: time.Now().UTC()})
		return
	}
	go func() {
		defer d.diskReading.Store(false)
		d.probeDisk()
	}()
}

// probeDisk reads the room on the disk under the database and records it,
// with the database's size beside it: one system call and two stats, never
// on a request's goroutine. Open calls it once itself, before it returns.
func (d *DB) probeDisk() {
	space, err := diskspace.Of(filepath.Dir(d.path))
	got := diskStanding(space, err, d.bytes())
	got.CheckedAt = time.Now().UTC()
	d.recordDisk(got)
}

// recordDisk keeps a reading, and says when the disk turns short or has
// room again.
func (d *DB) recordDisk(got Disk) {
	d.healthMu.Lock()
	previous := d.disk.Status
	d.disk = got
	d.healthMu.Unlock()

	switch {
	case got.Status == StatusFailing && previous != StatusFailing && got.Error != "":
		d.log.Error("the disk under the database cannot be read", "error", got.Error)
	case got.Status == StatusFailing && previous != StatusFailing:
		d.log.Error("the disk under the database is short of room", "free_bytes", got.Free, "need_bytes", got.Need)
	case got.Status == StatusOK && previous == StatusFailing:
		d.log.Info("the disk under the database has room again", "free_bytes", got.Free)
	}
}

// bytes is the database's size on disk with its log, or what of it could be
// read: a file not there counts nothing.
func (d *DB) bytes() uint64 {
	var n uint64
	for _, p := range []string{d.path, d.path + "-wal"} {
		if info, err := os.Stat(p); err == nil && info.Size() > 0 {
			n += uint64(info.Size())
		}
	}
	return n
}
