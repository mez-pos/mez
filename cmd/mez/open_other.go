//go:build !windows

package main

import (
	"errors"
	"io"
)

// elevateServiceStart is a Windows matter.
func elevateServiceStart() error { return errors.New("there is no Windows service on this system") }

// elevatePair is a Windows matter: elsewhere mez is started from a
// terminal, where `mez pair` is the way (ADR-729, 4).
func elevatePair([]string) (elevated, error) {
	return nil, errors.New("asking an administrator's leave is a Windows matter")
}

// doubleClicked is a Windows matter: elsewhere the server runs as usual,
// and a Mac's app runs `mez open` itself (ADR-732, 3).
func doubleClicked(io.Writer) (bool, error) { return false, nil }

// hideOwnConsole has no console to hide.
func hideOwnConsole() {}
