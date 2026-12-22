//go:build !windows

package main

import (
	"syscall"
	"time"
)

// portPatience is how long a taken port is waited for: not at all here,
// where a port is free as soon as its holder closes it.
const portPatience time.Duration = 0

// keepPort is a Windows matter (ADR-746): Linux refuses a second listener
// on a port a server holds on every address, and a Mac refuses one from
// another account.
func keepPort(_, _ string, _ syscall.RawConn) error { return nil }
