package backup

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// PlaceKind is what sort of place a backup can go on.
type PlaceKind string

const (
	// PlaceRemovable is a USB stick or a memory card.
	PlaceRemovable PlaceKind = "removable"
	// PlaceDisk is a disk in or on this computer that stays there.
	PlaceDisk PlaceKind = "disk"
	// PlaceNetwork is a drive another computer shares.
	PlaceNetwork PlaceKind = "network"
)

// PlaceKinds is every kind, for the generated API types.
func PlaceKinds() []PlaceKind { return []PlaceKind{PlaceRemovable, PlaceDisk, PlaceNetwork} }

// Place is somewhere this computer has that a backup could go (ADR-557):
// what the wizard's backup step offers, so an owner picks a stick by its
// name rather than typing a path.
type Place struct {
	// Root is where it is: E:\, or /media/usb.
	Root string
	// Name is what it is called, its label, or empty where it has none.
	Name string
	Kind PlaceKind
	// FreeBytes and TotalBytes are its space; zero where it would not say.
	FreeBytes, TotalBytes uint64
	// Folder is the folder on it to suggest: mez-backup at its root.
	Folder string
	// SameDisk is the disk the venue's data is on (the very drive, or
	// another part of the same disk where that can be told): a backup
	// there goes with the data if that disk fails.
	SameDisk bool
	// HoldsBackup says Folder holds a mez backup already: another venue's,
	// or this one's from before.
	HoldsBackup bool
}

// Places is where on this computer this venue's backup could go.
func (m *Manager) Places(ctx context.Context) ([]Place, error) {
	return Places(ctx, m.opts.DataDir)
}

// placeFolder is the folder suggested on a place.
const placeFolder = "mez-backup"

// placesTimeout is how long the places are looked for. A drive that does
// not answer in it (a network drive whose computer is off, a card reader
// thinking) is left out rather than waited on: somebody is looking at the
// step.
const placesTimeout = 3 * time.Second

// Places is every place this computer has that a backup could go on,
// sticks first, then disks, then network drives, and the data's own disk
// last.
func Places(ctx context.Context, dataDir string) ([]Place, error) {
	abs, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, placesTimeout)
	defer cancel()
	found, err := findPlaces(ctx, abs)
	if err != nil {
		return nil, err
	}
	sortPlaces(found)
	return found, nil
}

// holdsBackup says a folder holds a mez backup: the note every backup
// leaves at the top of its destination.
func holdsBackup(folder string) bool {
	_, err := os.Stat(filepath.Join(folder, noteName))
	return err == nil
}

var kindOrder = map[PlaceKind]int{PlaceRemovable: 0, PlaceDisk: 1, PlaceNetwork: 2}

func sortPlaces(p []Place) {
	sort.SliceStable(p, func(i, j int) bool {
		if p[i].SameDisk != p[j].SameDisk {
			return !p[i].SameDisk
		}
		if kindOrder[p[i].Kind] != kindOrder[p[j].Kind] {
			return kindOrder[p[i].Kind] < kindOrder[p[j].Kind]
		}
		return strings.ToLower(p[i].Root) < strings.ToLower(p[j].Root)
	})
}

// probing is the roots being asked now. A probe stuck in the system (a
// share gone quiet, which no deadline reaches) holds a thread until it
// answers; a root still being asked is not asked again, so looking at the
// step again and again does not stack them up.
var probing = struct {
	sync.Mutex
	roots map[string]bool
}{roots: map[string]bool{}}

// probeEach asks probe of each root at once, with the folder it would
// suggest there, and keeps what answered before ctx ended, in the order
// the roots were given. A root still being asked from before is left out.
// One that does not answer is left to finish on its own: its answer has
// room to land, and nobody waits for it.
func probeEach(ctx context.Context, roots []string, probe func(root string) (Place, bool)) []Place {
	type answer struct {
		at    int
		place Place
		ok    bool
	}
	answers := make(chan answer, len(roots))
	asked := 0
	for i, root := range roots {
		probing.Lock()
		busy := probing.roots[root]
		probing.roots[root] = true
		probing.Unlock()
		if busy {
			continue
		}
		asked++
		go func() {
			defer func() {
				probing.Lock()
				delete(probing.roots, root)
				probing.Unlock()
			}()
			p, ok := probe(root)
			if ok {
				// Asked here, in the time the look has: the folder is on
				// the place, and a place slow to answer is slow to this.
				p.Folder = filepath.Join(p.Root, placeFolder)
				p.HoldsBackup = holdsBackup(p.Folder)
			}
			answers <- answer{at: i, place: p, ok: ok}
		}()
	}
	got := make([]*Place, len(roots))
	take := func(a answer) {
		if a.ok {
			got[a.at] = &a.place
		}
	}
	for n := 0; n < asked; n++ {
		select {
		case a := <-answers:
			take(a)
		case <-ctx.Done():
			// What landed as the time ran out is kept.
			for {
				select {
				case a := <-answers:
					take(a)
				default:
					return keep(got)
				}
			}
		}
	}
	return keep(got)
}

func keep(got []*Place) []Place {
	out := []Place{}
	for _, p := range got {
		if p != nil {
			out = append(out, *p)
		}
	}
	return out
}
