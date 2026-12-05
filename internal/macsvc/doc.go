// Package macsvc runs the server as a macOS LaunchDaemon: loaded with the
// Mac before anyone signs in, started again by launchd when it dies, and run
// as an account of its own (ADR-732, 4 and 5).
//
// It writes the daemon's plist itself and asks launchctl and dscl for the
// rest, each through a function the tests stand in for: no machine that
// builds or tests mez here is a Mac, and the service library writes a plist
// only on one (ADR-734). So it builds and is tested on every system, and
// cmd/mez uses it on a Mac alone.
//
// Imports: the standard library. Nothing imports it except the entrypoint.
package macsvc
