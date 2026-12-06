//go:build windows

package daemon

import (
	"errors"
	"os"
	"syscall"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc/mgr"
)

// updateInstalled points the installed service at this program and these
// arguments, in place. Removing it and installing afresh would set the
// account it logs on as back to LocalSystem, undoing an operator's choice
// at every update. existed is false when no such service is installed.
func updateInstalled(args []string) (account string, existed bool, err error) {
	exe, err := os.Executable()
	if err != nil {
		return "", false, err
	}
	m, err := mgr.Connect()
	if err != nil {
		return "", false, err
	}
	defer m.Disconnect()
	s, err := m.OpenService(Name)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	defer s.Close()
	cfg, err := s.Config()
	if err != nil {
		return "", true, err
	}
	account = cfg.ServiceStartName
	cfg.BinaryPathName = commandLine(exe, args)
	cfg.DisplayName = displayName
	cfg.Description = description
	// Empty means unchanged: the account and its password stay as set.
	cfg.ServiceStartName = ""
	cfg.Password = ""
	return account, true, s.UpdateConfig(cfg)
}

// installedArgs is the arguments the installed service is started with
// (its program left out), or nil when none is installed. It asks only to
// read the service's configuration, which any account may, so a program
// run by someone who isn't an administrator can find the server.
func installedArgs() ([]string, error) {
	scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return nil, err
	}
	defer windows.CloseServiceHandle(scm)
	name, err := windows.UTF16PtrFromString(Name)
	if err != nil {
		return nil, err
	}
	handle, err := windows.OpenService(scm, name, windows.SERVICE_QUERY_CONFIG)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s := &mgr.Service{Name: Name, Handle: handle}
	defer s.Close()
	cfg, err := s.Config()
	if err != nil {
		return nil, err
	}
	line, err := windows.DecomposeCommandLine(cfg.BinaryPathName)
	if err != nil || len(line) == 0 {
		return nil, err
	}
	return line[1:], nil
}

// commandLine quotes the program and its arguments as a fresh install
// does.
func commandLine(exe string, args []string) string {
	line := syscall.EscapeArg(exe)
	for _, arg := range args {
		line += " " + syscall.EscapeArg(arg)
	}
	return line
}
