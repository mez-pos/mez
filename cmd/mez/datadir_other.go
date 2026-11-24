//go:build !windows

package main

import (
	"errors"
	"syscall"
)

// readOnlyFix is how a file's read-only mode is cleared where modes are
// what marks it.
const readOnlyFix = "give its owner write on it (chmod u+w)"

// driveProblem is nothing here: a mount that is not there is a folder like
// any other, and a missing one is made, or said not to be there.
func driveProblem(string) string { return "" }

// readOnlyDisk is a write refused because the file system is mounted
// read-only.
func readOnlyDisk(err error) bool { return errors.Is(err, syscall.EROFS) }
