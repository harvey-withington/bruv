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

// commandLine quotes the program and its arguments as a fresh install
// does.
func commandLine(exe string, args []string) string {
	line := syscall.EscapeArg(exe)
	for _, arg := range args {
		line += " " + syscall.EscapeArg(arg)
	}
	return line
}
