package escpos

import (
	"bytes"
	"testing"
)

// TestDrawerKick: the drawer opens once, and no paper moves: no text, no
// feed, no cut, only the reset every stream starts with and the kick.
func TestDrawerKick(t *testing.T) {
	data, err := DrawerKick()
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{0x1B, '@', 0x1B, 't', 0, 0x10, 0x14, 1, 0, 2}
	if !bytes.Equal(data, want) {
		t.Errorf("DrawerKick() = % x, want % x", data, want)
	}
	page, err := Replay(data)
	if err != nil {
		t.Fatal(err)
	}
	if page.Kicks != 1 || len(page.Lines) != 0 || len(page.Cuts) != 0 || len(page.Codes) != 0 {
		t.Errorf("replayed: %+v", page)
	}
}
