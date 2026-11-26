package backup

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"strings"
	"syscall"
	"testing"
)

// apiError is a storage service's refusal, as its SDK hands one over: an
// error with a code of the service's own.
type apiError struct{ code string }

func (e apiError) Error() string     { return "api error " + e.code + ": refused" }
func (e apiError) ErrorCode() string { return e.code }

// timeout is a network error that did not answer in time.
type timeout struct{}

func (timeout) Error() string   { return "i/o timeout" }
func (timeout) Timeout() bool   { return true }
func (timeout) Temporary() bool { return true }

// TestCauseOf (Phase 20 Task 43a, ADR-660): why a backup is not reaching
// its destination, as a word a screen can say something useful of. The
// same fault reads the same on Windows and on Linux, wrapped or not, and a
// fault mez cannot name is "other", never a guess.
func TestCauseOf(t *testing.T) {
	path := func(op string, err error) error { return &fs.PathError{Op: op, Path: `E:\mez-backup`, Err: err} }
	tests := []struct {
		name string
		goos string
		err  error
		want Cause
	}{
		{"no error", "linux", nil, CauseNone},

		{"a folder that is not there, Linux", "linux", path("mkdir", syscall.ENOENT), CauseGone},
		{"the same, wrapped twice", "linux", fmt.Errorf("backup: %w", fmt.Errorf("reach: %w", path("open", syscall.ENOENT))), CauseGone},
		{"fs.ErrNotExist itself", "windows", fs.ErrNotExist, CauseGone},
		{"a drive letter with nothing in it, Windows", "windows", path("mkdir", syscall.Errno(3)), CauseGone},
		{"a card reader with no card, Windows", "windows", path("mkdir", syscall.Errno(21)), CauseGone},
		{"a network path that is not found, Windows", "windows", path("mkdir", syscall.Errno(53)), CauseGone},
		{"a file where the folder was, Linux", "linux", path("mkdir", syscall.ENOTDIR), CauseGone},
		{"a stale handle on a share that went, Linux", "linux", path("open", syscall.ESTALE), CauseGone},
		{"an input/output error, a stick pulled or a disk failing, Linux", "linux", path("write", syscall.EIO), CauseOther},
		{"a share whose computer went off, Windows", "windows", path("mkdir", syscall.Errno(64)), CauseGone},
		{"a share that timed out, Windows", "windows", path("mkdir", syscall.Errno(121)), CauseGone},
		{"an unexpected network error on a share, Windows", "windows", path("mkdir", syscall.Errno(59)), CauseGone},
		{"a sharing violation, Windows: not the network", "windows", path("open", syscall.Errno(32)), CauseOther},
		{"a failing device, Windows: not the network", "windows", path("write", syscall.Errno(1117)), CauseOther},
		{"a name Windows will not take: not the network", "windows", path("mkdir", syscall.Errno(123)), CauseOther},
		{"busy, Linux: not the network", "linux", path("open", syscall.EBUSY), CauseOther},
		{"a bare number nobody named, wrapped", "linux", fmt.Errorf("sync: %w", syscall.EMFILE), CauseOther},

		{"not allowed to write, Linux", "linux", path("open", syscall.EACCES), CauseDenied},
		{"fs.ErrPermission itself", "linux", fs.ErrPermission, CauseDenied},
		{"access is denied, Windows", "windows", path("open", syscall.Errno(5)), CauseDenied},
		{"a read-only disk, Linux", "linux", path("mkdir", syscall.EROFS), CauseDenied},
		{"a write-protected stick, Windows", "windows", path("mkdir", syscall.Errno(19)), CauseDenied},

		{"no space left, Linux", "linux", path("write", syscall.ENOSPC), CauseFull},
		{"over its quota, Linux", "linux", path("write", syscall.EDQUOT), CauseFull},
		{"the disk is full, Windows", "windows", path("write", syscall.Errno(112)), CauseFull},
		{"the disk is full on a handle, Windows", "windows", path("write", syscall.Errno(39)), CauseFull},

		{"no answer in time", "linux", context.DeadlineExceeded, CauseUnreached},
		{"a timeout on the wire", "linux", &net.OpError{Op: "dial", Net: "tcp", Err: timeout{}}, CauseUnreached},
		{"a name that does not resolve", "linux", &net.DNSError{Err: "no such host", Name: "s3.example.com", IsNotFound: true}, CauseUnreached},
		{"a connection refused", "linux", &net.OpError{Op: "dial", Net: "tcp", Err: os.NewSyscallError("connect", syscall.ECONNREFUSED)}, CauseUnreached},

		{"a key the service does not know", "linux", apiError{"InvalidAccessKeyId"}, CauseKey},
		{"a secret that does not sign", "linux", fmt.Errorf("list: %w", apiError{"SignatureDoesNotMatch"}), CauseKey},
		{"a key that may not write here", "linux", apiError{"AccessDenied"}, CauseKey},
		{"a bucket that is not there", "linux", apiError{"NoSuchBucket"}, CauseBucketGone},
		{"a refusal of another kind", "linux", apiError{"SlowDown"}, CauseOther},

		{"words alone, Windows' for a missing path", "windows", errors.New(`mkdir E:\mez-backup: The system cannot find the path specified.`), CauseGone},
		{"words alone, Linux' for a missing folder", "linux", errors.New("open /media/usb/mez-backup/db: no such file or directory"), CauseGone},
		{"words alone, a full disk", "linux", errors.New("write /mnt/b/x: no space left on device"), CauseFull},
		{"words alone, Windows' for a full disk", "windows", errors.New(`write E:\x: There is not enough space on the disk.`), CauseFull},
		{"words alone, denied", "windows", errors.New(`open E:\x: Access is denied.`), CauseDenied},
		{"words alone, a key refused", "linux", errors.New("operation error S3: ListObjectsV2, https response error StatusCode: 403, api error InvalidAccessKeyId: The key does not exist"), CauseKey},
		{"words alone, no such bucket", "linux", errors.New("api error NoSuchBucket: The specified bucket does not exist"), CauseBucketGone},
		{"words alone, no such host", "linux", errors.New("dial tcp: lookup s3.example.com: no such host"), CauseUnreached},
		{"words mez cannot name", "linux", errors.New("unexpected end of stream"), CauseOther},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := causeOn(tt.goos, tt.err); got != tt.want {
				t.Errorf("causeOn(%s, %v) = %q, want %q", tt.goos, tt.err, got, tt.want)
			}
		})
	}
}

// TestLocalCause (ADR-661): an error Litestream logs about the venue's own
// disk (its working folder, the database) is not the destination's, and is
// not given the destination's advice.
func TestLocalCause(t *testing.T) {
	meta, db := `C:\ProgramData\mez\.mez.db-litestream`, `C:\ProgramData\mez\mez.db`
	full := &fs.PathError{Op: "write", Path: `C:\ProgramData\mez\.mez.db-litestream\x.ltx`, Err: syscall.Errno(112)}
	tests := []struct {
		name string
		err  error
		msg  string
		want Cause
	}{
		{"the venue's own disk full", full, full.Error(), CauseOther},
		{"the same, in other case", full, strings.ToUpper(full.Error()), CauseOther},
		{"words alone about the venue's own folder", nil, `open c:\programdata\mez\.mez.db-litestream: Access is denied.`, CauseOther},
		{"the database's write-ahead log", nil, `sync C:\ProgramData\mez\mez.db-wal: There is not enough space on the disk.`, CauseOther},
		// The second reader's case: a folder beside the data directory, whose path starts with its name.
		{"a destination beside the data directory", nil, `open C:\ProgramData\mez-backup\db\x: The system cannot find the path specified.`, CauseGone},
		{"the destination's folder", nil, `mkdir E:\mez-backup: The system cannot find the path specified.`, CauseGone},
		{"no folder known for the venue", nil, `write E:\x: There is not enough space on the disk.`, CauseFull},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			local := []string{meta, db}
			if tt.name == "no folder known for the venue" {
				local = nil
			}
			if got := localCause(tt.err, tt.msg, local...); got != tt.want {
				t.Errorf("localCause = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestCausesAreAVocabulary: every cause a status can carry is in Causes,
// which the API's generated types are made from, and none is said twice.
func TestCausesAreAVocabulary(t *testing.T) {
	seen := map[Cause]bool{}
	for _, c := range Causes() {
		if c == CauseNone {
			t.Error("no cause is not a cause to list")
		}
		if seen[c] {
			t.Errorf("%q is listed twice", c)
		}
		seen[c] = true
	}
	for _, c := range []Cause{CauseGone, CauseDenied, CauseFull, CauseUnreached, CauseKey, CauseBucketGone, CauseLost, CausePhotos, CauseQuiet, CauseOther} {
		if !seen[c] {
			t.Errorf("%q is not in Causes", c)
		}
	}
}

// TestFolderThere (Phase 20 Task 43b, ADR-661): whether a folder is there
// to back up into, as the Backup page asks before mez makes one. A file
// in its place is not a folder; an empty name is not asked about.
func TestFolderThere(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	file := dir + string(os.PathSeparator) + "a-file"
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		folder string
		want   bool
	}{
		{"a folder that is there", dir, true},
		{"one that is not", dir + string(os.PathSeparator) + "mez-bakup", false},
		{"two levels that are not", dir + string(os.PathSeparator) + "a" + string(os.PathSeparator) + "b", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FolderThere(ctx, tt.folder)
			if err != nil || got != tt.want {
				t.Errorf("FolderThere(%q) = %v, %v; want %v", tt.folder, got, err, tt.want)
			}
		})
	}
	if _, err := FolderThere(ctx, ""); err == nil {
		t.Error("an empty folder was looked for")
	}
	// A file in its place is not "not there": it cannot be made.
	if there, err := FolderThere(ctx, file); err == nil || there {
		t.Errorf("a file where the folder should be: %v, %v; want an error", there, err)
	}
}
