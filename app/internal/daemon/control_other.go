//go:build !windows

package daemon

import "errors"

// errNotHere is controlling the service from the tray outside Windows,
// which has no tray: `bruv service start` does it there.
var errNotHere = errors.New("only Windows controls BRUV Server from the tray")

// QueryService knows of no service outside Windows.
func QueryService() (ServiceState, error) { return NotInstalled, nil }

// StartService isn't done from here outside Windows.
func StartService() error { return errNotHere }

// StopService isn't done from here outside Windows.
func StopService() error { return errNotHere }

// RestartService isn't done from here outside Windows.
func RestartService() error { return errNotHere }
