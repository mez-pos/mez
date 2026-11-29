// Package diskspace reads how much room a disk has: the one under a path,
// as the user mez runs as may fill it (EO-11, ADR-702). It is one system
// call and touches no file, but a disk that hangs can hang it, so it is
// asked from a background prober and never from a request.
package diskspace

import "errors"

// Space is a disk's room, in bytes: Free is what this process may still
// write, past any share kept back for the system; Total is its size.
type Space struct {
	Free, Total uint64
}

// ErrUnsupported is a system mez is not released for, which is not asked.
var ErrUnsupported = errors.New("diskspace: not read on this system")

// Of is the room on the disk that holds path, which must exist.
func Of(path string) (Space, error) { return of(path) }
