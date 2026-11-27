package backup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// aBackupIn makes a folder look as a backup's destination does: the note
// at its top where note is set, and one generation in its database folder.
func aBackupIn(t *testing.T, folder string, note bool) string {
	t.Helper()
	const generation = "20261120T090000Z-a1b2c3"
	for _, dir := range []string{filepath.Join(folder, databaseDir, generation), filepath.Join(folder, photosDir)} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	if note {
		if err := os.WriteFile(filepath.Join(folder, noteName), []byte(noteText), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return generation
}

func TestBackupsNear(t *testing.T) {
	root := t.TempDir()
	venue := filepath.Join(root, "mez-backup")
	generation := aBackupIn(t, venue, true)
	// A backup from before backups left a note, beside a folder that is none.
	twoUp := t.TempDir()
	old := filepath.Join(twoUp, "old-backup")
	aBackupIn(t, old, false)
	other := filepath.Join(twoUp, "other-backup")
	aBackupIn(t, other, true)
	if err := os.MkdirAll(filepath.Join(twoUp, "photos-of-the-cafe"), 0o750); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		folder string
		want   []Near
	}{
		{"the folder it is in", root, []Near{{Folder: venue}}},
		{"its database folder", filepath.Join(venue, databaseDir), []Near{{Folder: venue}}},
		{"its photos folder", filepath.Join(venue, photosDir), []Near{{Folder: venue}}},
		{"a folder under it that is not there", filepath.Join(venue, "mez"), []Near{{Folder: venue}}},
		{"one generation's folder", filepath.Join(venue, databaseDir, generation), []Near{{Folder: venue, Generation: generation}}},
		{"two backups in a folder, one from before the note", twoUp, []Near{{Folder: old}, {Folder: other}}},
		{"the backup itself", venue, nil},
		{"nothing near", t.TempDir(), nil},
		{"a folder not there, nothing near", filepath.Join(t.TempDir(), "unplugged", "mez-backup"), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BackupsNear(tt.folder); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("BackupsNear(%s) = %v, want %v", tt.folder, got, tt.want)
			}
		})
	}
}

// coded is a storage service's refusal, by its code.
type coded string

func (c coded) Error() string     { return "api error " + string(c) }
func (c coded) ErrorCode() string { return string(c) }

// TestADamagedBackupIsToldFromItsDestination: a generation that will not
// restore for what is in it is ErrDamaged; one that failed for the line, the
// key, a full disk, a folder gone or a restore stopped is not (EO-17).
func TestADamagedBackupIsToldFromItsDestination(t *testing.T) {
	folder := Config{Kind: KindFolder, Folder: t.TempDir()}
	gone := Config{Kind: KindFolder, Folder: filepath.Join(t.TempDir(), "unplugged")}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	decode := fmt.Errorf("decode database: decode page 1: read page header 5: %w", io.ErrUnexpectedEOF)
	output := filepath.Join(t.TempDir(), "mez.db")
	// What Windows says of a file another program holds open: no name of
	// mez's, and words of its own.
	held := errors.New("The process cannot access the file because it is being used by another process.")
	bg := context.Background()

	tests := []struct {
		name    string
		ctx     context.Context
		cfg     Config
		err     error
		damaged bool
		is      error
	}{
		{"a file cut short", bg, folder, decode, true, nil},
		{"a file missing from it", bg, folder, &fs.PathError{Op: "open", Path: filepath.Join(folder.Folder, "db", "g", "ltx", "0", "1.ltx"), Err: os.ErrNotExist}, true, nil},
		{"the integrity check", bg, folder, errors.New("post-restore integrity check: *** in database main ***"), true, nil},
		{"a file missing from a bucket", bg, Config{Kind: KindS3}, coded("NoSuchKey"), true, nil},
		{"the line dropped", bg, Config{Kind: KindS3}, &net.OpError{Op: "read", Err: errors.New("connection reset")}, false, nil},
		{"the key refused", bg, Config{Kind: KindS3}, errors.New("operation error S3: GetObject, StatusCode: 403, AccessDenied"), false, nil},
		{"the service asking to slow down", bg, Config{Kind: KindS3}, coded("SlowDown"), false, nil},
		{"the service's own error", bg, Config{Kind: KindS3}, coded("InternalError"), false, nil},
		{"this computer's disk full", bg, folder, errors.New("write mez.db.tmp: There is not enough space on the disk."), false, nil},
		{"the file being written held by another program", bg, folder, fmt.Errorf("create temp database path: %w", &fs.PathError{Op: "open", Path: output + ".tmp", Err: held}), false, nil},
		{"the file being written not put in place", bg, folder, &os.LinkError{Op: "rename", Old: output + ".tmp", New: output, Err: held}, false, nil},
		{"the folder pulled out as it was read", bg, gone, decode, false, ErrDestinationMissing},
		{"the restore stopped", cancelled, folder, decode, false, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := damaged(tt.ctx, tt.cfg, output, tt.err)
			if errors.Is(got, ErrDamaged) != tt.damaged {
				t.Errorf("damaged(%v) = %v, want damaged %v", tt.err, got, tt.damaged)
			}
			if tt.is != nil && !errors.Is(got, tt.is) {
				t.Errorf("damaged(%v) = %v, want %v", tt.err, got, tt.is)
			}
			var d *DamagedError
			if tt.damaged && (!errors.As(got, &d) || d.Err != tt.err) {
				t.Errorf("damaged(%v) = %#v, want Litestream's words kept", tt.err, got)
			}
		})
	}
}
