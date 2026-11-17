package backup

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestPlacesAreOfferedSticksFirstAndTheDatasOwnDiskLast(t *testing.T) {
	p := []Place{
		{Root: `N:\`, Kind: PlaceNetwork},
		{Root: `C:\`, Kind: PlaceDisk, SameDisk: true},
		{Root: `F:\`, Kind: PlaceRemovable},
		{Root: `D:\`, Kind: PlaceDisk},
		{Root: `E:\`, Kind: PlaceRemovable},
		{Root: `G:\`, Kind: PlaceDisk, SameDisk: true},
	}
	sortPlaces(p)
	var got []string
	for _, x := range p {
		got = append(got, x.Root)
	}
	if want := []string{`E:\`, `F:\`, `D:\`, `N:\`, `C:\`, `G:\`}; strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("the order is %v, want %v", got, want)
	}
}

// TestAPlaceThatDoesNotAnswerIsLeftOut: a network drive whose computer is
// off can hold a look for a minute; the step is shown what answered.
func TestAPlaceThatDoesNotAnswerIsLeftOut(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	stuck := make(chan struct{})
	defer close(stuck)
	started := time.Now()
	got := probeEach(ctx, []string{"a", "quiet", "b", "gone"}, func(root string) (Place, bool) {
		switch root {
		case "quiet":
			<-stuck
		case "gone":
			return Place{}, false
		}
		return Place{Root: root}, true
	})
	if took := time.Since(started); took > 2*time.Second {
		t.Errorf("the look took %s, want it given up at its time", took)
	}
	if len(got) != 2 || got[0].Root != "a" || got[1].Root != "b" {
		t.Errorf("got %+v, want a and b, in the order asked", got)
	}

	// Looked at again while the quiet one is still being asked: it is not
	// asked a second time, so the stuck asks do not pile up.
	again := 0
	got = probeEach(context.Background(), []string{"quiet", "c"}, func(root string) (Place, bool) {
		if root == "quiet" {
			again++
		}
		return Place{Root: root}, true
	})
	if again != 0 || len(got) != 1 || got[0].Root != "c" {
		t.Errorf("asked the quiet one %d times more and got %+v, want it left out and c", again, got)
	}
}

func TestAFolderThatHoldsABackupIsSaid(t *testing.T) {
	dir := t.TempDir()
	if holdsBackup(filepath.Join(dir, placeFolder)) {
		t.Error("a folder that is not there holds a backup")
	}
	folder := filepath.Join(dir, placeFolder)
	if err := os.MkdirAll(folder, 0o750); err != nil {
		t.Fatal(err)
	}
	if holdsBackup(folder) {
		t.Error("an empty folder holds a backup")
	}
	if err := os.WriteFile(filepath.Join(folder, noteName), []byte("mez point of sale"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !holdsBackup(folder) {
		t.Error("a folder with a backup's note does not hold a backup")
	}
}

// TestThePlacesOfThisComputer: what the step would be shown here. On
// Windows the data's own drive is always among them, said to be its disk.
func TestThePlacesOfThisComputer(t *testing.T) {
	dataDir := t.TempDir()
	places, err := Places(context.Background(), dataDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range places {
		t.Logf("%-12s %-9s %-14q free %d of %d, same disk %v, holds a backup %v, suggests %s", p.Root, p.Kind, p.Name, p.FreeBytes, p.TotalBytes, p.SameDisk, p.HoldsBackup, p.Folder)
		if p.Folder != filepath.Join(p.Root, placeFolder) {
			t.Errorf("%s suggests %s, want %s", p.Root, p.Folder, filepath.Join(p.Root, placeFolder))
		}
	}
	if runtime.GOOS != "windows" {
		return
	}
	own := strings.ToUpper(filepath.VolumeName(dataDir)) + `\`
	for _, p := range places {
		if strings.EqualFold(p.Root, own) {
			if !p.SameDisk || p.TotalBytes == 0 {
				t.Errorf("the data's own drive is %+v, want it said to be the same disk, with its size", p)
			}
			return
		}
	}
	t.Errorf("the data's own drive %s is not among %+v", own, places)
}
