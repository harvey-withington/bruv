package update

import (
	"errors"
	"os"
	"path/filepath"
)

// ErrNoTask is why an install BRUV runs can't update itself: the task
// the installer registers isn't there (a copy run from elsewhere, or
// one installed before the installer registered it).
var ErrNoTask = errors.New("the updater task isn't set up: install BRUV with its installer once")

// System is this computer's updater, as the app reaches it: the task the
// installer registered, and the progress it writes beside program.
type System struct {
	Program string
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
	return &System{Program: program}, nil
}

// Ready is nil when an update can be installed here, else why not:
// ErrUnsupported or ErrNoTask.
func (s *System) Ready() error {
	if err := Supported(); err != nil {
		return err
	}
	if !TaskInstalled() {
		return ErrNoTask
	}
	return nil
}

// Start starts the updater; it returns once it has started.
func (s *System) Start() error { return StartTask() }

// Progress is what the updater last said.
func (s *System) Progress() (Progress, bool) { return ReadProgress(Folder(s.Program)) }
