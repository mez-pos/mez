//go:build windows

package winsvc

import (
	"errors"
	"fmt"

	"golang.org/x/sys/windows"
)

// start asks the Service Control Manager to start the service, with the
// rights that takes and no others (startRights). The service library opens
// the service with the right to stop it as well, which only an administrator
// holds, so through it the person at the till was refused and the shortcut
// asked for an administrator at every start (ADR-731).
//
// A service already running, or on its way up, is not an error: the caller
// wanted it started.
func (s *Service) start() error {
	manager, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return fmt.Errorf("reaching the service manager: %w", err)
	}
	defer windows.CloseServiceHandle(manager) //nolint:errcheck // nothing to do if it fails

	name, err := windows.UTF16PtrFromString(Name)
	if err != nil {
		return err
	}
	handle, err := windows.OpenService(manager, name, startRights)
	if err != nil {
		return err
	}
	defer windows.CloseServiceHandle(handle) //nolint:errcheck // nothing to do if it fails

	if err := windows.StartService(handle, 0, nil); err != nil && !errors.Is(err, windows.ERROR_SERVICE_ALREADY_RUNNING) {
		return err
	}
	return nil
}
