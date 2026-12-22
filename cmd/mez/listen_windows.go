//go:build windows

package main

import (
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

// portPatience is how long a taken port is waited for. Windows does not
// always free a port kept to one program the moment its holder closes it:
// not while a connection that holder took is still closing. A mez stopping
// to start again, in this process or the service's next, is given this long.
const portPatience = 3 * time.Second

// soExclusiveAddrUse is Winsock's SO_EXCLUSIVEADDRUSE, which x/sys does not
// name: the complement of SO_REUSEADDR.
const soExclusiveAddrUse = ^windows.SO_REUSEADDR

// keepPort keeps the port to this socket (ADR-746). Without it Windows lets
// any other program on the computer bind the same port at an address of its
// own, 127.0.0.1 under a server on every address, and sends that address's
// callers to it: the till at localhost, and the PINs typed there.
func keepPort(_, _ string, c syscall.RawConn) error {
	var opErr error
	err := c.Control(func(fd uintptr) {
		opErr = windows.SetsockoptInt(windows.Handle(fd), windows.SOL_SOCKET, soExclusiveAddrUse, 1)
	})
	if err != nil {
		return err
	}
	return opErr
}
