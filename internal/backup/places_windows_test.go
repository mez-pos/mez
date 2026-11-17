//go:build windows

package backup

import (
	"encoding/binary"
	"testing"
)

func TestTheDisksAVolumeLiesOn(t *testing.T) {
	extents := func(count uint32, disks ...uint32) []byte {
		buf := make([]byte, 8+24*len(disks))
		binary.LittleEndian.PutUint32(buf[0:4], count)
		for i, d := range disks {
			binary.LittleEndian.PutUint32(buf[8+24*i:], d)
			binary.LittleEndian.PutUint64(buf[8+24*i+8:], 1<<20)  // starting offset
			binary.LittleEndian.PutUint64(buf[8+24*i+16:], 1<<30) // length
		}
		return buf
	}
	tests := []struct {
		name string
		buf  []byte
		want []uint32
	}{
		{"one disk", extents(1, 0), []uint32{0}},
		{"spread over two", extents(2, 1, 3), []uint32{1, 3}},
		{"cut short: what is whole is read", extents(3, 2, 4)[:8+24*2], []uint32{2, 4}},
		{"nothing", nil, nil},
		{"a count and no room", []byte{1, 0, 0, 0}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseDiskExtents(tt.buf)
			if len(got) != len(tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("got %v, want %v", got, tt.want)
				}
			}
		})
	}
}
