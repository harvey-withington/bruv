package update

import (
	"errors"
	"os"
	"path/filepath"
)

// ErrNoTask is why a machine-wide install BRUV runs can't update itself:
// the task the installer registers isn't there (a copy run from
// elsewhere, or one installed before the installer registered it).
var ErrNoTask = errors.New("the updater task isn't set up: install BRUV Server with its installer once")

// System is this computer's updater, as the app reaches it: the task the
// server's installer registered, or for the desktop app installed per
// user, a copy of the program; and the progress it writes beside program.
type System struct {
	Program string
	Kind    Kind
}

// ThisProgram is the updater for the program running now.
func ThisProgram() (*System, error) {
	program, err := os.Executable()
	if err == nil {
		program, err = filepath.EvalSymlinks(program)
	}
	if err != nil {
		return nil, err
	}
	return &System{Program: program, Kind: KindOf(program, os.Getenv("LOCALAPPDATA"))}, nil
}

// Ready is nil when an update can be installed here, else why not:
// ErrUnsupported or ErrNoTask.
func (s *System) Ready() error {
	if err := Supported(); err != nil {
		return err
	}
	if s.Kind == Machine && !TaskInstalled() {
		return ErrNoTask
	}
	return nil
}

// Start starts the updater; it returns once it has started.
func (s *System) Start() error {
	if s.Kind == PerUser {
		return handOver(s.Program)
	}
	return StartTask()
}

// Setup is the installer that updates this install.
func (s *System) Setup() string { return s.Kind.Setup() }

// Progress is what the updater last said.
func (s *System) Progress() (Progress, bool) { return ReadProgress(Folder(s.Program)) }
