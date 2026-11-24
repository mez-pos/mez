//go:build windows

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// readOnlyFix is how an owner clears a file's read-only mark on Windows.
const readOnlyFix = "clear Read-only in the file's Properties"

// driveProblem is a data directory on a drive, or a network folder, this
// computer cannot reach: a USB stick taken out, a letter mistyped, a share
// that is down. Windows says only that the path is not found.
func driveProblem(dir string) string {
	volume := filepath.VolumeName(dir)
	if volume == "" {
		return ""
	}
	_, err := os.Stat(volume + `\`)
	switch {
	case err == nil:
		return ""
	case errors.Is(err, fs.ErrPermission):
		return fmt.Sprintf("this account may not open %s, where the data directory %s is. %s", volume, dir, permissionHint)
	case strings.HasPrefix(volume, `\\`):
		return fmt.Sprintf("the network folder %s, where the data directory %s is, cannot be reached: check that this computer is on the network and the folder is shared with it, %s", volume, dir, otherFolder)
	}
	return fmt.Sprintf("there is no drive %s on this computer for the data directory, %s: plug the drive in, %s", volume, dir, otherFolder)
}

// readOnlyDisk is a write refused because the disk is write-protected.
func readOnlyDisk(err error) bool { return errors.Is(err, windows.ERROR_WRITE_PROTECT) }
