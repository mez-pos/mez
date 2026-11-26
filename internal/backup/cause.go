package backup

import (
	"context"
	"errors"
	"io/fs"
	"net"
	"runtime"
	"strings"
	"syscall"
)

// Cause is why a backup is not reaching its destination, as far as mez can
// tell (Phase 20 Task 43a, ADR-660): a word a screen switches on, to say
// what someone at the venue can do about it. The destination's own words
// stay beside it (Status.Error), for whoever helps to search for.
type Cause string

const (
	// CauseNone is a backup with nothing wrong, or none at all.
	CauseNone Cause = ""
	// CauseGone is a folder that is not there or has stopped answering: a
	// stick pulled out, a drive not plugged in, a share whose computer is
	// off.
	CauseGone Cause = "gone"
	// CauseDenied is a folder mez may not write to, or a disk that takes
	// no writes.
	CauseDenied Cause = "denied"
	// CauseFull is a destination with no room left.
	CauseFull Cause = "full"
	// CauseUnreached is a destination across a network that did not
	// answer: no internet, a name that does not resolve, a timeout.
	CauseUnreached Cause = "unreached"
	// CauseKey is a storage service refusing the key.
	CauseKey Cause = "key_refused"
	// CauseBucketGone is a bucket that is not there.
	CauseBucketGone Cause = "bucket_gone"
	// CauseLost is a destination that no longer holds what was sent to it
	// (another drive in the old one's place, files removed).
	CauseLost Cause = "lost"
	// CausePhotos is the sales safe and the menu's photos not.
	CausePhotos Cause = "photos"
	// CauseQuiet is nothing reaching the destination in the time it should
	// have, and nothing said of why.
	CauseQuiet Cause = "quiet"
	// CauseOther is a fault mez cannot name: the destination's own words
	// are all there is.
	CauseOther Cause = "other"
)

// Causes is every Cause a failing backup can carry, for the API's
// vocabulary.
func Causes() []Cause {
	return []Cause{CauseGone, CauseDenied, CauseFull, CauseUnreached, CauseKey, CauseBucketGone, CauseLost, CausePhotos, CauseQuiet, CauseOther}
}

// causeOf names the cause of err on this computer.
func causeOf(err error) Cause { return causeOn(runtime.GOOS, err) }

// causeOn names the cause of err as the system goos reports faults. It
// reads the error itself before its words: the system's number for it, the
// portable kinds the standard library sorts those into, a storage
// service's own code. Words are the last resort, for an error that reached
// mez as a line in a log. What none of them names is CauseOther: a screen
// then says the destination's words and guesses nothing.
func causeOn(goos string, err error) Cause {
	if err == nil {
		return CauseNone
	}
	var en syscall.Errno
	if errors.As(err, &en) {
		if c := errnoCause(goos, en); c != CauseNone {
			return c
		}
	}
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return CauseGone
	case errors.Is(err, fs.ErrPermission):
		return CauseDenied
	}
	var coded interface{ ErrorCode() string }
	if errors.As(err, &coded) {
		switch coded.ErrorCode() {
		case "InvalidAccessKeyId", "SignatureDoesNotMatch", "AccessDenied", "InvalidToken", "ExpiredToken", "Forbidden":
			return CauseKey
		case "NoSuchBucket":
			return CauseBucketGone
		}
		// A refusal of the service's own that is none of those is not
		// read again as words: its code said what it is.
		return CauseOther
	}
	var wire net.Error
	if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &wire) {
		return CauseUnreached
	}
	return causeOfWords(err.Error())
}

// errnoCause reads the system's own number for a fault. Windows' numbers
// are its own; elsewhere the names are shared and their numbers are not,
// so they are compared by name.
func errnoCause(goos string, en syscall.Errno) Cause {
	if goos == "windows" {
		switch uintptr(en) {
		case 2, 3, 15, 21, 53, 67: // file, path, drive not found; device not ready; network path, name not found
			return CauseGone
		case 5, 19: // access denied; write protected
			return CauseDenied
		case 39, 112: // disk full, on a handle and on a disk
			return CauseFull
		}
		return CauseNone
	}
	switch en {
	// ENOTDIR: something that is not a folder stands where the folder was.
	case syscall.ENOENT, syscall.ENOTDIR, syscall.ESTALE, syscall.EIO, syscall.ENODEV, syscall.ENXIO:
		return CauseGone
	case syscall.EACCES, syscall.EPERM, syscall.EROFS:
		return CauseDenied
	case syscall.ENOSPC, syscall.EDQUOT:
		return CauseFull
	}
	return CauseNone
}

// The words each system and service uses for a fault, lower case. A
// service's codes come first: "AccessDenied" is a key refused, and is not
// to be read as a folder's "access is denied".
var causeWords = []struct {
	cause Cause
	any   []string
}{
	{CauseKey, []string{"invalidaccesskeyid", "signaturedoesnotmatch", "accessdenied", "invalidtoken", "expiredtoken", "statuscode: 403"}},
	{CauseBucketGone, []string{"nosuchbucket"}},
	{CauseFull, []string{"not enough space", "no space left", "quota exceeded", "disk quota"}},
	{CauseDenied, []string{"access is denied", "permission denied", "read-only file system", "write protected", "write-protected"}},
	{CauseGone, []string{
		"cannot find the path", "cannot find the file", "cannot find the drive", "no such file or directory", "device is not ready",
		"network path was not found", "network name cannot be found", "input/output error", "stale file handle", "no such device",
		"not a directory",
	}},
	{CauseUnreached, []string{
		"no such host", "connection refused", "connection reset", "i/o timeout", "deadline exceeded", "network is unreachable",
		"tls handshake", "did not answer",
	}},
}

// causeOfWords names a cause from an error's words alone.
func causeOfWords(msg string) Cause {
	low := strings.ToLower(msg)
	for _, w := range causeWords {
		for _, s := range w.any {
			if strings.Contains(low, s) {
				return w.cause
			}
		}
	}
	return CauseOther
}
