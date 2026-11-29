package diskspace

import (
	"fmt"

	"golang.org/x/sys/unix"
)

func of(path string) (Space, error) {
	var fs unix.Statfs_t
	if err := unix.Statfs(path, &fs); err != nil {
		return Space{}, fmt.Errorf("diskspace: reading the disk under %q: %w", path, err)
	}
	// The counts are in fragments where the system says how big one is.
	unit := uint64(fs.Frsize)
	if unit == 0 {
		unit = uint64(fs.Bsize)
	}
	// Bavail, not Bfree: what is kept back for root is not mez's to use.
	return Space{Free: fs.Bavail * unit, Total: fs.Blocks * unit}, nil
}
