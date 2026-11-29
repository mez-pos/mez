package diskspace

import (
	"errors"
	"path/filepath"
	"testing"
)

// TestTheDiskUnderAFolder: a folder that exists is on a disk with room and a
// size, the room no more than the size; one that does not is an error.
func TestTheDiskUnderAFolder(t *testing.T) {
	got, err := Of(t.TempDir())
	if errors.Is(err, ErrUnsupported) {
		t.Skip("not read on this system")
	}
	if err != nil {
		t.Fatal(err)
	}
	if got.Total == 0 || got.Free > got.Total {
		t.Errorf("space = %+v, want a size and room within it", got)
	}
	if _, err := Of(filepath.Join(t.TempDir(), "not", "there")); err == nil {
		t.Error("read a disk under a folder that does not exist")
	}
}
