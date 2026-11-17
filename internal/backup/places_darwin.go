//go:build darwin

package backup

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/sys/unix"
)

// findPlaces is each volume under /Volumes that a backup could go on: a
// stick, another disk, a network share. The startup disk, which /Volumes
// shows as a link to /, is not.
func findPlaces(ctx context.Context, dataDir string) ([]Place, error) {
	entries, err := os.ReadDir("/Volumes")
	if err != nil {
		return nil, err
	}
	var data unix.Statfs_t
	dataDisk := ""
	if err := unix.Statfs(dataDir, &data); err == nil {
		dataDisk = diskOfDevice(unix.ByteSliceToString(data.Mntfromname[:]))
	}
	var roots []string
	for _, e := range entries {
		// The startup disk is a link to /; a name beginning with a dot is
		// the system's (.timemachine).
		if e.Type()&os.ModeSymlink != 0 || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		roots = append(roots, filepath.Join("/Volumes", e.Name()))
	}
	return probeEach(ctx, roots, func(root string) (Place, bool) {
		var fs unix.Statfs_t
		if err := unix.Statfs(root, &fs); err != nil {
			return Place{}, false
		}
		// A folder an eject left behind is no mount: Statfs answers for
		// the disk under it, the startup disk.
		if unix.ByteSliceToString(fs.Mntonname[:]) != root {
			return Place{}, false
		}
		p := Place{Root: root, Name: filepath.Base(root), FreeBytes: fs.Bavail * uint64(fs.Bsize), TotalBytes: fs.Blocks * uint64(fs.Bsize)}
		disk := diskOfDevice(unix.ByteSliceToString(fs.Mntfromname[:]))
		p.SameDisk = disk != "" && disk == dataDisk
		switch {
		case fs.Flags&unix.MNT_LOCAL == 0:
			p.Kind = PlaceNetwork
		case p.SameDisk:
			p.Kind = PlaceDisk
		default:
			// A Mac has its one disk inside; a volume of another local
			// disk is almost always a stick or a drive plugged in.
			p.Kind = PlaceRemovable
		}
		return p, true
	}), nil
}

var diskPart = regexp.MustCompile(`^/dev/(disk[0-9]+)`)

// diskOfDevice is the disk a volume's device is on ("disk3" for
// /dev/disk3s5), or "" for one that is not a disk of this Mac's.
func diskOfDevice(dev string) string {
	if m := diskPart.FindStringSubmatch(dev); m != nil {
		return m[1]
	}
	return ""
}
