//go:build windows

package restore

import "os"

// keepOwner has nothing to do on Windows: the file put back takes the data
// directory's own access list, as every file mez makes in it does
// (ADR-259), and the service can write it.
func keepOwner(os.FileInfo, *os.File) error { return nil }
