//go:build !windows

package dirlock

import (
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

// noLocks is what a disk with no locks to give answers flock with.
var noLocks error = unix.ENOLCK

func ownerOf(info os.FileInfo) [2]int {
	st := info.Sys().(*syscall.Stat_t)
	return [2]int{int(st.Uid), int(st.Gid)}
}
