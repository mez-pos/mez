//go:build windows

package backup

import (
	"context"
	"encoding/binary"
	"errors"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// ioctlVolumeDiskExtents is IOCTL_VOLUME_GET_VOLUME_DISK_EXTENTS: which
// disks a volume lies on. It asks for no access, so any account may ask
// it.
const ioctlVolumeDiskExtents = 0x00560000

// findPlaces is each drive letter this computer has that a backup could
// go on: sticks and cards, fixed disks, and network drives. A CD drive, a
// RAM disk, and a card reader or stick slot with nothing in it, are not.
// Under the service a network drive the owner mapped is not among them:
// Windows keeps those to the signed-in person's own session.
func findPlaces(ctx context.Context, dataDir string) ([]Place, error) {
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return nil, err
	}
	var roots []string
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) != 0 {
			roots = append(roots, string(rune('A'+i))+`:\`)
		}
	}
	// The volume the data is truly on: through a link or a junction, and
	// on a volume mounted at a folder (C:\data on another disk), not the
	// letter its path begins with.
	at := dataDir
	if real, err := filepath.EvalSymlinks(dataDir); err == nil {
		at = real
	}
	dataVolume := volumeOf(at)
	dataDisks := disksOf(dataVolume)
	dataRoot := strings.ToUpper(filepath.VolumeName(at)) + `\`
	return probeEach(ctx, roots, func(root string) (Place, bool) {
		p, ok := probeDrive(root)
		if !ok || p.Kind == PlaceNetwork {
			return p, ok
		}
		volume := volumeName(root)
		p.SameDisk = (volume != "" && volume == dataVolume) || shareADisk(disksOf(volume), dataDisks) ||
			(dataVolume == "" && strings.EqualFold(root, dataRoot))
		return p, true
	}), nil
}

func probeDrive(root string) (Place, bool) {
	r, err := windows.UTF16PtrFromString(root)
	if err != nil {
		return Place{}, false
	}
	var kind PlaceKind
	switch windows.GetDriveType(r) {
	case windows.DRIVE_REMOVABLE:
		kind = PlaceRemovable
	case windows.DRIVE_FIXED:
		kind = PlaceDisk
	case windows.DRIVE_REMOTE:
		kind = PlaceNetwork
	default:
		return Place{}, false
	}
	// A slot with nothing in it answers "not ready", and is no place. It
	// asks nobody to put a disk in: Go's runtime sets the process to fail
	// such errors rather than show a dialog (SEM_FAILCRITICALERRORS).
	label := make([]uint16, windows.MAX_PATH+1)
	if err := windows.GetVolumeInformation(r, &label[0], uint32(len(label)), nil, nil, nil, nil, 0); err != nil {
		return Place{}, false
	}
	p := Place{Root: root, Name: windows.UTF16ToString(label), Kind: kind}
	var free, total, totalFree uint64
	if err := windows.GetDiskFreeSpaceEx(r, &free, &total, &totalFree); err == nil {
		p.FreeBytes, p.TotalBytes = free, total
	}
	return p, true
}

// volumeOf is the volume a path is on, as Windows names it
// (\\?\Volume{...}\), or "" where it will not say.
func volumeOf(path string) string {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return ""
	}
	mount := make([]uint16, windows.MAX_PATH+1)
	if err := windows.GetVolumePathName(p, &mount[0], uint32(len(mount))); err != nil {
		return ""
	}
	return volumeName(windows.UTF16ToString(mount))
}

// volumeName is the name of the volume mounted at a drive's root or a
// folder (which must end in a backslash), or "".
func volumeName(mountPoint string) string {
	p, err := windows.UTF16PtrFromString(mountPoint)
	if err != nil {
		return ""
	}
	name := make([]uint16, 64)
	if err := windows.GetVolumeNameForVolumeMountPoint(p, &name[0], uint32(len(name))); err != nil {
		return ""
	}
	return windows.UTF16ToString(name)
}

// disksOf is the numbers of the physical disks a volume lies on, or none
// where Windows will not say: two letters on one disk are one disk to
// fail.
func disksOf(volume string) []uint32 {
	if volume == "" {
		return nil
	}
	// The volume itself is opened without the backslash its name ends in.
	name, err := windows.UTF16PtrFromString(strings.TrimSuffix(volume, `\`))
	if err != nil {
		return nil
	}
	h, err := windows.CreateFile(name, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(h) //nolint:errcheck // a handle only asked of
	size := 8 + 24*4
	for try := 0; try < 2; try++ {
		buf := make([]byte, size)
		var n uint32
		err := windows.DeviceIoControl(h, ioctlVolumeDiskExtents, nil, 0, &buf[0], uint32(len(buf)), &n, nil)
		if errors.Is(err, windows.ERROR_MORE_DATA) && n >= 4 {
			// Spread over more disks than there was room for: asked again
			// with room for all of them.
			size = 8 + 24*int(binary.LittleEndian.Uint32(buf[0:4]))
			continue
		}
		if err != nil {
			return nil
		}
		return parseDiskExtents(buf[:n])
	}
	return nil
}

// parseDiskExtents reads VOLUME_DISK_EXTENTS: a count, four bytes kept for
// alignment, then that many DISK_EXTENTs of 24 bytes, each beginning with
// its disk's number.
func parseDiskExtents(buf []byte) []uint32 {
	if len(buf) < 8 {
		return nil
	}
	count := binary.LittleEndian.Uint32(buf[0:4])
	var disks []uint32
	for i := 0; uint32(i) < count && 8+24*(i+1) <= len(buf); i++ {
		disks = append(disks, binary.LittleEndian.Uint32(buf[8+24*i:]))
	}
	return disks
}

func shareADisk(a, b []uint32) bool {
	for _, x := range a {
		for _, y := range b {
			if x == y {
				return true
			}
		}
	}
	return false
}
