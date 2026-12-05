//go:build !windows

package winsvc

// start is the service library's own, off Windows.
func (s *Service) start() error { return s.svc.Start() }
