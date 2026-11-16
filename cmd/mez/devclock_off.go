//go:build !devclock

package main

import "log/slog"

// devClockBuild is false in every build a venue runs (ADR-538): the clock
// cannot be moved, and MEZ_DEV_CLOCK_FILE means nothing.
const devClockBuild = false

// openClock is the PC's clock, whatever the environment says.
func openClock(*slog.Logger, string) (clock, error) { return pcClock{}, nil }
