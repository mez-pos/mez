//go:build !windows && !linux && !darwin

package backup

import "context"

// findPlaces finds none on a system mez is not released for: the owner
// types a folder.
func findPlaces(context.Context, string) ([]Place, error) { return nil, nil }
