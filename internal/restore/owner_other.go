//go:build !windows

package restore

import (
	"fmt"
	"os"
	"syscall"
)

// keepOwner gives the file at path the owner and permissions of the one it
// is to replace, was: `mez go-back` run with sudo would otherwise put back
// a database owned by root, which the service's own user cannot open. One
// that cannot be given them is refused before anything is cleared: run as
// the service's user, or with sudo.
func keepOwner(was os.FileInfo, path string) error {
	if st, ok := was.Sys().(*syscall.Stat_t); ok {
		if err := os.Chown(path, int(st.Uid), int(st.Gid)); err != nil {
			return fmt.Errorf("restore: the copy cannot be given to the user the database belongs to (%w). Run go-back as that user (sudo -u mez mez go-back ...), or with sudo", err)
		}
	}
	if err := os.Chmod(path, was.Mode().Perm()); err != nil {
		return fmt.Errorf("restore: the copy cannot be given the database's permissions: %w", err)
	}
	return nil
}
