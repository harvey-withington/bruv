package bridge

import (
	"path/filepath"
	"runtime"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/device"
	"github.com/harvey-withington/bruv-2.0/app/internal/update"
)

// What the shell does on the machine its user is sitting at. In the
// desktop app that is also the machine the vaults are on, so a
// workspace's files are right here.

// picker asks the user for a path in the system's own dialog: the
// window's, once it is up. A dialog the user closed answers "".
type picker interface {
	folder(title string) (string, error)
}

// start runs a command; a seam for tests, which must not open anything.
func (s *Shell) start(c device.Command) error {
	if s.run != nil {
		return s.run(c)
	}
	if err := device.Start(c); err != nil {
		return core.Errorf(core.ErrUnavailable, "this computer couldn't start %s: %v", c.Name, err)
	}
	return nil
}

// ApplyWorkspaceOpen opens a file or folder of a project's workspace in the program this computer uses for it. An empty path opens the workspace's own folder.
func (s *Shell) ApplyWorkspaceOpen(repoID, projectID, path string) error {
	abs, err := s.svc.WorkspacePath(repoID, projectID, path)
	if err != nil {
		return err
	}
	return s.start(device.Open(runtime.GOOS, abs))
}

// ApplyWorkspaceReveal shows a file of a project's workspace in this computer's file manager.
func (s *Shell) ApplyWorkspaceReveal(repoID, projectID, path string) error {
	abs, err := s.svc.WorkspacePath(repoID, projectID, path)
	if err != nil {
		return err
	}
	return s.start(device.Reveal(runtime.GOOS, abs, filepath.Dir(abs)))
}

// ApplyWorkspaceLaunch runs the launch command in a workspace's settings, in the workspace's folder.
func (s *Shell) ApplyWorkspaceLaunch(repoID, projectID string) error {
	root, command, err := s.svc.WorkspaceLaunch(repoID, projectID)
	if err != nil {
		return err
	}
	c, err := device.Launch(runtime.GOOS, root, command)
	if err != nil {
		return core.Errorf(core.ErrInvalid, "%v: set one in the workspace's settings", err)
	}
	return s.start(c)
}

// ApplyDataFolderOpen opens the folder BRUV keeps its own files in on this computer: settings, the list of vaults, paired devices.
func (s *Shell) ApplyDataFolderOpen() error {
	return s.start(device.Open(runtime.GOOS, s.data.Root()))
}

// GetFolderChoice asks the user for a folder on this computer, in the system's own dialog. It returns "" when the dialog is closed without choosing.
func (s *Shell) GetFolderChoice(title string) (string, error) {
	if s.pick == nil {
		return "", core.Errorf(core.ErrUnavailable, "the window isn't ready to ask for a folder yet")
	}
	return s.pick.folder(title)
}

// GetUpdateCheck asks the releases page whether a newer BRUV is out. It is asked only when the user asks: BRUV never checks on its own. Nothing is downloaded.
func (s *Shell) GetUpdateCheck() update.UpdateCheck {
	if s.check != nil {
		return s.check(app.Version)
	}
	return update.Check(app.Version)
}
