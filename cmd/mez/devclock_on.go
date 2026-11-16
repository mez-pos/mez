//go:build devclock

package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/mez-pos/mez/internal/devclock"
)

// devClockBuild is true in a sim build, `make sim-build` (ADR-538). No
// release, installer or image is built with the tag.
const devClockBuild = true

// openClock is the clock a command runs on. With MEZ_DEV_CLOCK_FILE unset it
// is the PC's. serving is the server's listen address, or "" for a command
// that serves nothing; a moved clock is served on loopback only.
func openClock(log *slog.Logger, serving string) (clock, error) {
	path := os.Getenv(devclock.EnvVar)
	if path == "" {
		return pcClock{}, nil
	}
	if serving != "" {
		if err := devclock.ServeOn(serving); err != nil {
			return nil, err
		}
	}
	moved, err := devclock.Open(devclock.Options{Path: path, Log: log})
	if err != nil {
		return nil, fmt.Errorf("the sim build's clock: %w", err)
	}
	log.Warn("this is a sim build and the venue's clock is moved: never trade on it",
		"clock_file", path, "offset", moved.Offset().String(), "venue_time", moved.Now().UTC())
	return moved, nil
}
