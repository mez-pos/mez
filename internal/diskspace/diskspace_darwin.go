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
	// Bavail, not Bfree: what is kept back for root is not mez's to use.
	return Space{Free: fs.Bavail * uint64(fs.Bsize), Total: fs.Blocks * uint64(fs.Bsize)}, nil
}
