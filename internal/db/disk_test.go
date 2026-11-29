package db

import (
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/diskspace"
)

// TestTheRoomADatabaseNeeds (EO-11, ADR-702): ok with a gigabyte free, or
// twice the database where that is more; failing short of it, and where the
// disk cannot be read; unknown where it is not read at all.
func TestTheRoomADatabaseNeeds(t *testing.T) {
	const gib = DiskFloor
	tests := []struct {
		name    string
		free    uint64
		err     error
		dbBytes uint64
		want    string
		need    uint64
	}{
		{"plenty, a small database", 50 * gib, nil, 20 << 20, StatusOK, gib},
		{"a gigabyte exactly", gib, nil, 20 << 20, StatusOK, gib},
		{"a byte short of it", gib - 1, nil, 20 << 20, StatusFailing, gib},
		{"room for a small database, not a big one", 3 * gib, nil, 2 * gib, StatusFailing, 4 * gib},
		{"twice a big database", 4 * gib, nil, 2 * gib, StatusOK, 4 * gib},
		{"nothing there yet", gib, nil, 0, StatusOK, gib},
		{"the disk not read", 0, errors.New("diskspace: reading the disk: the device is not ready"), 20 << 20, StatusFailing, 0},
		{"a system it is not read on", 0, diskspace.ErrUnsupported, 20 << 20, StatusUnknown, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := diskStanding(diskspace.Space{Free: tt.free, Total: 100 * gib}, tt.err, tt.dbBytes)
			if got.Status != tt.want || got.Need != tt.need {
				t.Errorf("got %s needing %d, want %s needing %d", got.Status, got.Need, tt.want, tt.need)
			}
			if (got.Error != "") != (tt.err != nil && !errors.Is(tt.err, diskspace.ErrUnsupported)) {
				t.Errorf("error %q for %v", got.Error, tt.err)
			}
		})
	}
}

// TestTheDiskIsReadBeforeAnybodyAsks: Open reads it once, as it does the
// database's health, so the first health answer after startup is real.
func TestTheDiskIsReadBeforeAnybodyAsks(t *testing.T) {
	d := testDB(t)
	got := d.Disk()
	if got.Status == StatusUnknown {
		if _, err := diskspace.Of(t.TempDir()); errors.Is(err, diskspace.ErrUnsupported) {
			t.Skip("not read on this system")
		}
		t.Fatalf("Disk() = %+v, want it read", got)
	}
	if got.CheckedAt.IsZero() || got.Need < DiskFloor || (got.Status == StatusOK && got.Free < got.Need) {
		t.Errorf("Disk() = %+v", got)
	}
}

// TestADiskThatDoesNotAnswerIsFailing: the disk is read aside from the
// database's probe, so a read that hangs holds that probe up in nothing,
// and a read still out when the next is due is itself failing; one that
// comes back puts it right.
func TestADiskThatDoesNotAnswerIsFailing(t *testing.T) {
	d := testDB(t)
	read := d.Disk().Status
	if read == StatusUnknown {
		t.Skip("not read on this system")
	}
	d.diskReading.Store(true) // a read out, and not back
	d.probeDiskAside()
	if got := d.Disk(); got.Status != StatusFailing || got.Error != errDiskSilent.Error() {
		t.Errorf("with a read still out: %+v, want failing for it", got)
	}
	if h := d.Health(); h.Status != StatusOK {
		t.Errorf("the database's own health with the disk's read out: %+v", h)
	}
	d.diskReading.Store(false)
	d.probeDisk()
	if got := d.Disk(); got.Status != read {
		t.Errorf("read again: %s, want %s as before", got.Status, read)
	}
}
