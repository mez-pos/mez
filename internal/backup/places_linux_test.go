//go:build linux

package backup

import (
	"strings"
	"testing"
)

// A mount table as a small server under the systemd unit has it: a stick,
// a second disk given to the unit, a share, the system's own, the unit's
// private /tmp and its data directory, and what ProtectSystem made read
// only.
const mountinfo = `22 1 8:2 / / ro,relatime shared:1 - ext4 /dev/sda2 rw
23 22 8:1 / /boot/efi ro,relatime shared:2 - vfat /dev/sda1 rw
24 22 0:21 / /proc rw,nosuid shared:3 - proc proc rw
25 22 0:22 / /sys rw,nosuid shared:4 - sysfs sysfs rw
26 22 0:5 / /dev rw,nosuid shared:5 - devtmpfs udev rw
27 22 0:25 / /run rw,nosuid shared:6 - tmpfs tmpfs rw
28 22 7:0 / /snap/core22/1380 ro,nodev shared:7 - squashfs /dev/loop0 ro
29 22 8:17 / /media/priya/KINGSTON\040USB rw,nosuid shared:8 - vfat /dev/sdb1 rw
30 22 8:33 / /srv/backups rw,relatime shared:9 - ext4 /dev/sdc1 rw
31 22 0:40 / /mnt/nas rw,relatime shared:10 - cifs //nas/shared rw
32 22 0:41 / /var/lib/docker/overlay2/abc/merged rw shared:11 - overlay overlay rw
33 22 8:49 / /run/media/priya/CARD rw shared:12 - exfat /dev/sdd1 rw
34 22 8:2 /home /home ro,relatime shared:1 - ext4 /dev/sda2 rw
35 22 8:2 /tmp/systemd-private-abc-mez.service-xyz/tmp /tmp rw,relatime shared:13 - ext4 /dev/sda2 rw
36 22 8:2 /var/tmp/systemd-private-abc-mez.service-xyz/tmp /var/tmp rw,relatime shared:14 - ext4 /dev/sda2 rw
37 22 8:2 /var/lib/mez /var/lib/mez rw,relatime shared:15 - ext4 /dev/sda2 rw
38 22 8:65 / /mnt/old ro,relatime shared:16 - ext4 /dev/sde1 rw
39 22 8:81 / /mnt/usb rw,relatime shared:17 - vfat /dev/sdf1 rw
40 39 8:97 / /mnt/usb rw,relatime shared:18 - exfat /dev/sdg1 rw
41 22 8:33 / /srv/backups-again rw,relatime shared:9 - ext4 /dev/sdc1 rw
42 22 8:113 / /sysbackup rw,relatime shared:19 - ext4 /dev/sdh1 rw
`

func TestTheMountTableAsPlaces(t *testing.T) {
	got := placeMounts(parseMountinfo(strings.NewReader(mountinfo)), "/var/lib/mez")
	want := []struct {
		point, source string
		kind          PlaceKind
	}{
		{"/media/priya/KINGSTON USB", "/dev/sdb1", PlaceRemovable},
		{"/srv/backups", "/dev/sdc1", PlaceDisk},
		{"/mnt/nas", "//nas/shared", PlaceNetwork},
		{"/run/media/priya/CARD", "/dev/sdd1", PlaceRemovable},
		// Mounted over: the one on top, the one seen there.
		{"/mnt/usb", "/dev/sdg1", PlaceDisk},
		{"/sysbackup", "/dev/sdh1", PlaceDisk},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v,\nwant %+v", got, want)
	}
	for i, w := range want {
		if got[i].point != w.point || got[i].source != w.source || got[i].kind != w.kind {
			t.Errorf("place %d is %+v, want %+v", i, got[i], w)
		}
	}
}

func TestTheDiskADeviceIsPartOf(t *testing.T) {
	tests := []struct{ at, want string }{
		{"/sys/devices/pci0000:00/0000:00:17.0/ata1/host0/target0:0:0/0:0:0:0/block/sda/sda2", "sda"},
		{"/sys/devices/pci0000:00/0000:00:1d.0/nvme/nvme0/nvme0n1/nvme0n1p3", "nvme0n1"},
		{"/sys/devices/virtual/block/dm-0", "dm-0"},
		{"/sys/devices/pci0000:00/usb1/1-1/host6/target6:0:0/6:0:0:0/block/sdb", "sdb"},
	}
	for _, tt := range tests {
		if got := diskOfSysPath(tt.at); got != tt.want {
			t.Errorf("diskOfSysPath(%s) = %s, want %s", tt.at, got, tt.want)
		}
	}
}
