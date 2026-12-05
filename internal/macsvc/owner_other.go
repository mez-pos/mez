//go:build !unix

package macsvc

import "io/fs"

// owner is not known where a file has no owner by number, as on Windows,
// where only the tests run this package.
func owner(fs.FileInfo) (uid, gid int, ok bool) { return 0, 0, false }

// links is one where it is not known.
func links(fs.FileInfo) uint64 { return 1 }
