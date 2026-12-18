package update

import (
	"path/filepath"
	"strings"
)

// Kind is how an install is laid out, and so how it updates (decision
// 0012). It is told by where the program is, not by its name: a server
// installed before BRUV Server had a program of its own runs bruv.exe.
type Kind int

const (
	// Machine is BRUV Server, installed for every user in Program Files:
	// only an administrator can write there, so the installer registers
	// a task that installs updates as SYSTEM, and the program starts it.
	Machine Kind = iota
	// PerUser is the desktop app, installed for one user in their own
	// folder: it installs its updates itself, as them, with no task.
	PerUser
)

// KindOf is the kind of the install program is in: per user when it is
// inside the user's own local folder (%LOCALAPPDATA%), else machine-wide.
func KindOf(program, localAppData string) Kind {
	if localAppData != "" && within(program, localAppData) {
		return PerUser
	}
	return Machine
}

// Setup is the installer that updates an install of this kind.
func (k Kind) Setup() string {
	if k == PerUser {
		return DesktopSetup
	}
	return ServerSetup
}

// within is whether path is inside folder, compared as Windows does.
func within(path, folder string) bool {
	rel, err := filepath.Rel(filepath.Clean(folder), filepath.Clean(path))
	if err != nil {
		return false
	}
	return rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}
