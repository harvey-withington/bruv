package app

import (
	"os"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/workspace"
)

// What the desktop shell asks of the service to act on this machine's
// files. These are not API calls: no client can make them, because they
// answer with where things are on disk. The shell is in the same process
// as the service, on the machine the files are on.

// WorkspacePath is the full path of a file or folder in a project's
// workspace; rel "" is the workspace's own folder. It fails for a path
// that leaves the workspace, and for one that isn't there: handing the
// system a missing path gets an error in the system's own words.
func (s *Service) WorkspacePath(repoID, projectID, rel string) (string, error) {
	api, err := s.Repo(repoID)
	if err != nil {
		return "", err
	}
	_, root, err := api.workspaceRoot(projectID)
	if err != nil {
		return "", err
	}
	abs, err := workspace.Resolve(root, rel)
	if err != nil {
		return "", workspaceErr(err)
	}
	if _, err := os.Stat(abs); err != nil {
		if rel == "" {
			return "", core.Errorf(core.ErrNotFound, "the workspace's folder isn't there any more")
		}
		return "", core.Errorf(core.ErrNotFound, "%s isn't in the workspace any more", rel)
	}
	return abs, nil
}

// WorkspaceLaunch is a project's workspace folder and the command its
// settings say opens it. The command is read here, from the vault, so
// what runs is what the settings show and nothing a page handed over.
func (s *Service) WorkspaceLaunch(repoID, projectID string) (root, command string, err error) {
	if root, err = s.WorkspacePath(repoID, projectID, ""); err != nil {
		return "", "", err
	}
	api, err := s.Repo(repoID)
	if err != nil {
		return "", "", err
	}
	w, err := api.workspaceOf(projectID)
	if err != nil {
		return "", "", err
	}
	return root, w.record.LaunchCommand, nil
}
