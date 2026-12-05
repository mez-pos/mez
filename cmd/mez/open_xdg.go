//go:build !windows && !darwin

package main

import "os/exec"

// openBrowser hands the address to the desktop.
func openBrowser(url string, _ bool) error {
	return exec.Command("xdg-open", url).Start()
}

// alertBox has no box to show: the error is printed.
func alertBox(string) {}

// noConsole is a Windows and Mac matter: elsewhere mez is started from a
// terminal, which reads what is printed.
func noConsole() bool { return false }
