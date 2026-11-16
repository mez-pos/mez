package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/mez-pos/mez/internal/config"
)

// clock is what the venue's business runs on: its orders, shifts, sign-ins,
// prints and codes. It is the PC's clock, except in a sim build with
// MEZ_DEV_CLOCK_FILE set, where it is moved (ADR-538). What deals with the
// world outside (the backup, mez Cloud, the tunnel, a restore's file names)
// keeps the PC's clock whatever the build.
type clock interface{ Now() time.Time }

// pcClock is the computer's own clock.
type pcClock struct{}

func (pcClock) Now() time.Time { return time.Now() }

// clockMoved reports whether c is a sim build's moved clock. In every other
// build openClock gives the PC's, and this is always false.
func clockMoved(c clock) bool {
	_, pc := c.(pcClock)
	return !pc
}

// errMovedClockOutside is a moved clock asked to deal with someone who keeps
// real time, and whose guests or payments would land on the wrong day.
var errMovedClockOutside = errors.New("a moved clock deals with nobody outside this computer")

// movedClockAlone refuses what a server on a moved clock cannot run with
// (ADR-538): a relay, from relay_url or a pairing to mez Cloud, which would
// bring guests and the back office in from outside past the loopback fence,
// and a payment gateway, whose links expire on real time.
func movedClockAlone(cfg config.Config) error {
	if cfg.RelayEnabled() {
		return fmt.Errorf("%w: this venue has a relay (relay_url, or its pairing to mez Cloud) that guests would reach it through; run the simulation in a data directory that is not paired and has no relay_url, or unset MEZ_DEV_CLOCK_FILE", errMovedClockOutside)
	}
	if cfg.GatewayEnabled() {
		return fmt.Errorf("%w: a payment gateway is set (gateway = %q), and its links expire on real time; remove it, or unset MEZ_DEV_CLOCK_FILE", errMovedClockOutside, cfg.Gateway)
	}
	return nil
}

// withBuildMark adds the sim build's mark to a version, so that a binary
// whose clock can be moved never reports itself as a release.
func withBuildMark(version string) string {
	if devClockBuild {
		return version + "+devclock"
	}
	return version
}
