//go:build darwin

package backup

import "testing"

func TestTheDiskAVolumeIsOn(t *testing.T) {
	tests := []struct{ dev, want string }{
		{"/dev/disk3s5", "disk3"},
		{"/dev/disk12s1", "disk12"},
		{"/dev/disk4", "disk4"},
		{"//priya@nas/shared", ""},
		{"map auto_home", ""},
	}
	for _, tt := range tests {
		if got := diskOfDevice(tt.dev); got != tt.want {
			t.Errorf("diskOfDevice(%q) = %q, want %q", tt.dev, got, tt.want)
		}
	}
}
