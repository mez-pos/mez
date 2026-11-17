//go:build windows

package dirlock

import (
	"os"

	"golang.org/x/sys/windows"
)

// noLocks is what a disk with no locks to give answers LockFileEx with.
var noLocks error = windows.ERROR_NOT_SUPPORTED

func ownerOf(os.FileInfo) [2]int { return [2]int{} }
