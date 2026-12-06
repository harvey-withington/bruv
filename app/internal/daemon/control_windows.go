//go:build windows

package daemon

import (
	"errors"
	"fmt"
	"time"

	"golang.org/x/sys/windows"
)

// controlWait is how long a stop or a start is waited for: a stop gives
// the server stopTimeout to close its vaults.
const controlWait = stopTimeout + 10*time.Second

// errNoRights is what Windows' "access denied" means here.
var errNoRights = errors.New("this account isn't allowed to control BRUV Server; the account that installed it is, or an administrator")

// openService opens the installed service asking for these rights and no
// more: a program run by someone who isn't an administrator has only
// those the install gave.
func openService(access uint32) (windows.Handle, error) {
	scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return 0, err
	}
	defer windows.CloseServiceHandle(scm)
	name, err := windows.UTF16PtrFromString(Name)
	if err != nil {
		return 0, err
	}
	handle, err := windows.OpenService(scm, name, access)
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		return 0, errNoRights
	}
	return handle, err
}

// QueryService is where the installed service is.
func QueryService() (ServiceState, error) {
	handle, err := openService(windows.SERVICE_QUERY_STATUS)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return NotInstalled, nil
	}
	if err != nil {
		return NotInstalled, err
	}
	defer windows.CloseServiceHandle(handle)
	return queryState(handle)
}

func queryState(handle windows.Handle) (ServiceState, error) {
	var status windows.SERVICE_STATUS
	if err := windows.QueryServiceStatus(handle, &status); err != nil {
		return NotInstalled, err
	}
	switch status.CurrentState {
	case windows.SERVICE_RUNNING:
		return Running, nil
	case windows.SERVICE_START_PENDING, windows.SERVICE_CONTINUE_PENDING:
		return Starting, nil
	case windows.SERVICE_STOP_PENDING, windows.SERVICE_PAUSE_PENDING:
		return Stopping, nil
	}
	return Stopped, nil
}

// StartService starts the installed service and waits until it runs.
// Running already is what was wanted.
func StartService() error {
	handle, err := openService(windows.SERVICE_START | windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return err
	}
	defer windows.CloseServiceHandle(handle)
	if err := windows.StartService(handle, 0, nil); err != nil && !errors.Is(err, windows.ERROR_SERVICE_ALREADY_RUNNING) {
		return plain(err)
	}
	return waitFor(handle, Running)
}

// StopService stops the installed service and waits until it has.
// Stopped already is what was wanted.
func StopService() error {
	handle, err := openService(windows.SERVICE_STOP | windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return err
	}
	defer windows.CloseServiceHandle(handle)
	var status windows.SERVICE_STATUS
	if err := windows.ControlService(handle, windows.SERVICE_CONTROL_STOP, &status); err != nil && !errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) {
		return plain(err)
	}
	return waitFor(handle, Stopped)
}

// RestartService stops the installed service and starts it again.
func RestartService() error {
	if err := StopService(); err != nil {
		return err
	}
	return StartService()
}

// waitFor waits until the service is in a state, or says where it
// stayed.
func waitFor(handle windows.Handle, want ServiceState) error {
	deadline := time.Now().Add(controlWait)
	for {
		state, err := queryState(handle)
		if err != nil {
			return err
		}
		if state == want {
			return nil
		}
		if time.Now().After(deadline) || (want == Running && state == Stopped) {
			return fmt.Errorf("it is %s, not %s", state, want)
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// plain is a service manager's refusal in words.
func plain(err error) error {
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		return errNoRights
	}
	return err
}
