package daemon

import (
	"path/filepath"
)

// Controlling the installed service from a program on this computer (the
// tray) as whoever is signed in: only with the rights the install gave
// (rights.go), never asking for an administrator.

// ServiceState is where the installed service is.
type ServiceState int

const (
	NotInstalled ServiceState = iota
	Stopped
	Starting
	Stopping
	Running
)

func (s ServiceState) String() string {
	switch s {
	case Stopped:
		return "stopped"
	case Starting:
		return "starting"
	case Stopping:
		return "stopping"
	case Running:
		return "running"
	}
	return "not installed"
}

// InstalledDataFolder is the installed service's data folder: its -data
// argument, or, for a service installed without one, the machine-wide
// folder an install on Windows gives it (%PROGRAMDATA%\bruv-2). "" when
// no service is installed, or neither is known.
func InstalledDataFolder(getenv func(string) string) (string, error) {
	args, err := installedArgs()
	if err != nil || args == nil {
		return "", err
	}
	return dataFolderOf(args, getenv), nil
}

// dataFolderOf is the data folder of a service started with these
// arguments.
func dataFolderOf(args []string, getenv func(string) string) string {
	if data := flagIn(args, "data", "config"); data != "" {
		return data
	}
	if machine := getenv("PROGRAMDATA"); machine != "" {
		return filepath.Join(machine, machineFolder)
	}
	return ""
}
