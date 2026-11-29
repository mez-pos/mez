//go:build !windows && !linux && !darwin

package diskspace

func of(string) (Space, error) { return Space{}, ErrUnsupported }
