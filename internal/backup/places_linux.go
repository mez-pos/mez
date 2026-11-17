//go:build linux

package backup

import (
	"bufio"
	"context"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// findPlaces is each filesystem mounted on this computer that a backup
// could go on: a stick under /media or /run/media, another disk mounted
// anywhere, and a network share. The system's own (/, /boot, /tmp, a
// container's layers, a snap) are not, nor one this process can only read
// (under the systemd unit, all but the paths it is given), nor the data
// directory and what is in it.
func findPlaces(ctx context.Context, dataDir string) ([]Place, error) {
	f, err := os.Open("/proc/self/mountinfo")
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // read only
	mounts := placeMounts(parseMountinfo(f), dataDir)
	var dataDev uint64
	var st unix.Stat_t
	if err := unix.Stat(dataDir, &st); err == nil {
		dataDev = uint64(st.Dev)
	}
	dataDisks := disksOfDev(dataDev)
	roots := make([]string, len(mounts))
	byRoot := map[string]mount{}
	for i, m := range mounts {
		roots[i] = m.point
		byRoot[m.point] = m
	}
	return probeEach(ctx, roots, func(root string) (Place, bool) {
		m := byRoot[root]
		var fs unix.Statfs_t
		if err := unix.Statfs(root, &fs); err != nil {
			return Place{}, false
		}
		unit := uint64(fs.Frsize)
		if unit == 0 {
			unit = uint64(fs.Bsize)
		}
		p := Place{Root: root, Name: filepath.Base(root), Kind: m.kind, FreeBytes: fs.Bavail * unit, TotalBytes: fs.Blocks * unit}
		var at unix.Stat_t
		if err := unix.Stat(root, &at); err == nil {
			dev := uint64(at.Dev)
			disks := disksOfDev(dev)
			p.SameDisk = (dataDev != 0 && dev == dataDev) || shareAName(disks, dataDisks)
			if p.Kind == PlaceDisk && anyRemovable(disks) {
				p.Kind = PlaceRemovable
			}
		}
		return p, true
	}), nil
}

// mount is a line of /proc/self/mountinfo, as much of it as is asked.
type mount struct {
	dev, root, point, options, fstype, source string
	kind                                      PlaceKind
}

// parseMountinfo reads the mount table (proc(5)): the device is the third
// field, the root within it the fourth, the mount point the fifth and its
// options the sixth; the filesystem and its source follow the lone "-".
func parseMountinfo(r io.Reader) []mount {
	var out []mount
	s := bufio.NewScanner(r)
	for s.Scan() {
		fields := strings.Fields(s.Text())
		dash := -1
		for i, f := range fields {
			if f == "-" {
				dash = i
				break
			}
		}
		if len(fields) < 6 || dash < 6 || dash+2 >= len(fields) {
			continue
		}
		out = append(out, mount{dev: fields[2], root: unescapeMount(fields[3]), point: unescapeMount(fields[4]), options: fields[5],
			fstype: fields[dash+1], source: fields[dash+2]})
	}
	return out
}

// unescapeMount undoes the octal escapes the kernel writes for a space,
// a tab, a newline and a backslash in a mount point.
func unescapeMount(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) {
			if n, err := strconv.ParseUint(s[i+1:i+4], 8, 8); err == nil {
				b.WriteByte(byte(n))
				i += 3
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

var networkFS = map[string]bool{"nfs": true, "nfs4": true, "cifs": true, "smb3": true, "smb": true, "fuse.sshfs": true, "ceph": true}

// placeMounts keeps the mounts a backup could go on, each once, with its
// kind. A point mounted over twice is the last mount, the one seen there;
// a filesystem mounted at two points (a bind) is the first point.
func placeMounts(all []mount, dataDir string) []mount {
	last := map[string]int{}
	for i, m := range all {
		last[m.point] = i
	}
	var out []mount
	seen := map[string]bool{}
	for i, m := range all {
		// The data directory's own mount (the systemd unit's
		// StateDirectory), and one inside it, are no place to back it up to.
		if last[m.point] != i || systemMount(m.point) || within(m.point, dataDir) || readOnly(m.options) {
			continue
		}
		switch {
		case networkFS[m.fstype]:
			m.kind = PlaceNetwork
		case !strings.HasPrefix(m.source, "/dev/") || m.fstype == "squashfs":
			continue
		case strings.HasPrefix(m.point, "/media/") || strings.HasPrefix(m.point, "/run/media/"):
			m.kind = PlaceRemovable
		default:
			m.kind = PlaceDisk
		}
		same := m.dev + " " + m.root
		if seen[same] {
			continue
		}
		seen[same] = true
		out = append(out, m)
	}
	return out
}

func readOnly(options string) bool {
	for _, o := range strings.Split(options, ",") {
		if o == "ro" {
			return true
		}
	}
	return false
}

// systemMount is a mount that is the system's own, and no place for a
// backup even when it is a disk.
func systemMount(point string) bool {
	for _, p := range []string{"/", "/boot", "/home", "/var", "/usr", "/tmp", "/var/tmp", "/etc"} {
		if point == p {
			return true
		}
	}
	for _, under := range []string{"/boot", "/proc", "/sys", "/dev", "/snap", "/var/lib/docker", "/var/lib/containers", "/etc", "/tmp", "/var/tmp"} {
		if strings.HasPrefix(point, under+"/") || point == under {
			return true
		}
	}
	return point == "/run" || (strings.HasPrefix(point, "/run/") && !strings.HasPrefix(point, "/run/media/"))
}

// disksOfDev is the disks a filesystem's device is on, as /sys says them:
// "sda" for sda2, "nvme0n1" for nvme0n1p3, and for a volume of LVM or a
// RAID, the disks under it. None where /sys will not say.
func disksOfDev(dev uint64) []string {
	if dev == 0 || unix.Major(dev) == 0 {
		return nil
	}
	link := "/sys/dev/block/" + strconv.FormatUint(uint64(unix.Major(dev)), 10) + ":" + strconv.FormatUint(uint64(unix.Minor(dev)), 10)
	at, err := filepath.EvalSymlinks(link)
	if err != nil {
		return nil
	}
	return disksUnder(diskOfSysPath(at), 0)
}

// disksUnder is name, or the disks under it where it is built on others
// (/sys/block/NAME/slaves: dm-0 on sda3, md0 on sdb1 and sdc1).
func disksUnder(name string, depth int) []string {
	slaves, err := os.ReadDir(filepath.Join("/sys/block", name, "slaves"))
	if err != nil || len(slaves) == 0 || depth > 4 {
		return []string{name}
	}
	var out []string
	for _, s := range slaves {
		at, err := filepath.EvalSymlinks(filepath.Join("/sys/block", name, "slaves", s.Name()))
		if err != nil {
			continue
		}
		out = append(out, disksUnder(diskOfSysPath(at), depth+1)...)
	}
	return out
}

// diskOfSysPath is the disk a /sys device path names: its parent where
// the device is a partition, itself where it is the whole disk.
func diskOfSysPath(at string) string {
	parent := filepath.Base(filepath.Dir(at))
	if parent == "block" {
		return filepath.Base(at)
	}
	return parent
}

// anyRemovable is a disk the kernel says can be taken out.
func anyRemovable(disks []string) bool {
	for _, d := range disks {
		raw, err := os.ReadFile(filepath.Join("/sys/block", d, "removable"))
		if err == nil && strings.TrimSpace(string(raw)) == "1" {
			return true
		}
	}
	return false
}

func shareAName(a, b []string) bool {
	for _, x := range a {
		for _, y := range b {
			if x == y {
				return true
			}
		}
	}
	return false
}
