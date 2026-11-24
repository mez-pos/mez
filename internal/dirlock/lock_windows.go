//go:build windows

package dirlock

import (
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

// noFollow is nothing on Windows, which has no such flag: a link at the
// lock's name is opened through, and refused before anything is written
// (fitToLock).
const noFollow = 0

// lockAt is the byte locked: one well past any record, because a range
// locked on Windows cannot be read by another process, and the record is
// for others to read. A lock past the end of a file is allowed, and does
// not grow it.
const lockAt = 1 << 20

func lock(f *os.File) (bool, error) {
	ol := &windows.Overlapped{Offset: lockAt}
	err := windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, ol)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, windows.ERROR_LOCK_VIOLATION):
		return false, nil
	default:
		return false, err
	}
}

// unlock is said before the file is closed: closed with a lock on it, a
// file's lock goes when Windows gets to it, and a start just after might
// be refused by a holder that has gone.
func unlock(f *os.File) error {
	ol := &windows.Overlapped{Offset: lockAt}
	return windows.UnlockFileEx(windows.Handle(f.Fd()), 0, 1, 0, ol)
}

func isLink(error) bool { return false }

// cannotLock is a disk that has no locks to give.
func cannotLock(err error) bool {
	return errors.Is(err, windows.ERROR_NOT_SUPPORTED) || errors.Is(err, windows.ERROR_INVALID_FUNCTION)
}

// links is how many names the open file has: one, for a lock of its own.
func links(f *os.File) (uint64, error) {
	var d windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(windows.Handle(f.Fd()), &d); err != nil {
		return 0, err
	}
	return uint64(d.NumberOfLinks), nil
}

// ownLikeDir has nothing to do on Windows: the file takes the directory's
// ACL.
func ownLikeDir(*os.File, os.FileInfo) error { return nil }

// PermissionHint is what to do about a lock, or a data directory, this
// account cannot open or write.
const PermissionHint = "The data directory is the Windows service's and its administrators': run this from a terminal opened as administrator"
