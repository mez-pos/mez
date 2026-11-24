//go:build !windows

package dirlock

import (
	"errors"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

// noFollow keeps the lock's name from being a link: an account that writes
// in the data directory could otherwise point it at another file, and a
// `sudo mez go-back` would lock, write and cut that file as root.
const noFollow = unix.O_NOFOLLOW

// lock is flock, the whole file and advisory: the record can be read by
// anyone while it is held. It belongs to the open file, not the process,
// so a second open in one process is refused as another process is; and
// it is not handed to a program mez starts, which Go opens files for.
func lock(f *os.File) (bool, error) {
	for {
		err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
		switch {
		case err == nil:
			return true, nil
		case errors.Is(err, unix.EINTR):
			continue
		case errors.Is(err, unix.EWOULDBLOCK):
			return false, nil
		default:
			return false, err
		}
	}
}

func unlock(f *os.File) error {
	return unix.Flock(int(f.Fd()), unix.LOCK_UN)
}

// isLink is an open refused because the name is a link (ELOOP; EMLINK on
// FreeBSD).
func isLink(err error) bool {
	return errors.Is(err, unix.ELOOP) || errors.Is(err, unix.EMLINK)
}

// cannotLock is a disk that has no locks to give: a network share without
// them, or a folder shared into a virtual machine.
func cannotLock(err error) bool {
	return errors.Is(err, unix.ENOLCK) || errors.Is(err, unix.ENOTSUP) || errors.Is(err, unix.EOPNOTSUPP) || errors.Is(err, unix.ENOSYS)
}

// links is how many names the open file has: one, for a lock of its own.
func links(f *os.File) (uint64, error) {
	info, err := f.Stat()
	if err != nil {
		return 0, err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, errors.New("no count of the file's names on this system")
	}
	return uint64(st.Nlink), nil
}

// ownLikeDir gives the lock's file to the data directory's owner when root
// made it or has it: `sudo mez go-back` would otherwise leave a file the
// service's own account cannot open, and the service could not start. It
// works through the handle (fchown), never the name. Where root cannot
// give a file away (a share that maps root to nobody, a container's own
// users), root is the account mez runs as there, and nothing is lost.
func ownLikeDir(f *os.File, dir os.FileInfo) error {
	if os.Geteuid() != 0 {
		return nil
	}
	want, ok := dir.Sys().(*syscall.Stat_t)
	if !ok {
		return nil
	}
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if have, ok := info.Sys().(*syscall.Stat_t); ok && have.Uid == want.Uid && have.Gid == want.Gid {
		return nil
	}
	err = f.Chown(int(want.Uid), int(want.Gid))
	if errors.Is(err, unix.EPERM) || errors.Is(err, unix.EINVAL) || errors.Is(err, unix.ENOTSUP) || errors.Is(err, unix.EROFS) {
		return nil
	}
	return err
}

// PermissionHint is what to do about a lock, or a data directory, this
// account cannot open or write.
const PermissionHint = "It is another account's: the one mez runs as (run this as it: sudo -u mez ...), or root's, if a mez was run with sudo (give it back: sudo chown mez:mez on it)"
