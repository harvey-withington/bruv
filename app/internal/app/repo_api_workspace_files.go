package app

import (
	"context"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/workspace"
)

// The files of a workspace, as the file tree and the document editor
// use them. Every path is relative to the workspace's folder and is
// refused if it leads out of it (workspace.Resolve).

// ListWorkspaceDir returns what one folder of a workspace holds; path
// "" is the workspace's own folder. It reads the disk each time, one
// level at a time, so it is never stale and a huge folder costs nothing
// until it is opened.
func (a *RepoAPI) ListWorkspaceDir(ctx context.Context, projectID, path string) ([]core.WorkspaceEntry, error) {
	w, err := a.workspaceOf(projectID)
	if err != nil {
		return nil, err
	}
	folder, err := w.folder()
	if err != nil {
		return nil, err
	}
	entries, err := folder.ListDir(ctx, path)
	return entries, workspaceErr(err)
}

// GetWorkspaceFile returns a text file's content and the stamp to hand
// back when saving it. A binary, and a file over 10 MB, are refused:
// those open in their own program.
func (a *RepoAPI) GetWorkspaceFile(projectID, path string) (*core.WorkspaceFileContent, error) {
	_, root, err := a.workspaceRoot(projectID)
	if err != nil {
		return nil, err
	}
	content, stamp, err := workspace.ReadText(root, path)
	if err != nil {
		return nil, workspaceErr(err)
	}
	return &core.WorkspaceFileContent{Content: content, Stamp: stamp}, nil
}

// GetWorkspaceFileStamp returns a text file's stamp as it is on disk
// now. The editor asks when its window gets the focus back, to notice
// an edit made in another program.
func (a *RepoAPI) GetWorkspaceFileStamp(projectID, path string) (*core.WorkspaceFileStamp, error) {
	file, err := a.GetWorkspaceFile(projectID, path)
	if err != nil {
		return nil, err
	}
	return &file.Stamp, nil
}

// UpdateWorkspaceFile saves a text file. expectedHash is the hash of
// the stamp the editor holds: if the file has changed since, nothing is
// written and the result says Diverged, with the file's stamp as it is
// now. An empty expectedHash overwrites whatever is there.
func (a *RepoAPI) UpdateWorkspaceFile(ctx context.Context, projectID, path, content, expectedHash string) (*core.WorkspaceSaveResult, error) {
	w, root, err := a.workspaceRoot(projectID)
	if err != nil {
		return nil, err
	}
	abs, err := workspace.Resolve(root, path)
	if err != nil {
		return nil, workspaceErr(err)
	}
	path = workspace.Rel(root, abs)
	result, err := workspace.SaveText(root, path, content, expectedHash)
	if err != nil {
		return nil, workspaceErr(err)
	}
	if !result.Diverged {
		a.commitIfEnabled(ctx, w, root, path, "Update "+path+" (BRUV)")
		a.workspaceChanged(projectID)
	}
	return &result, nil
}

// CreateWorkspaceDir makes a folder in a workspace, with any folders
// missing above it, and returns its path.
func (a *RepoAPI) CreateWorkspaceDir(projectID, path string) (string, error) {
	_, root, err := a.workspaceRoot(projectID)
	if err != nil {
		return "", err
	}
	// Git keeps no empty folder, so there is nothing to commit yet.
	created, err := workspace.CreateDir(root, path)
	if err != nil {
		return "", workspaceErr(err)
	}
	a.workspaceChanged(projectID)
	return created, nil
}

// CreateWorkspaceFile makes an empty file in a workspace, with any
// folders missing above it, and returns its path. A path already taken
// is refused, never overwritten.
func (a *RepoAPI) CreateWorkspaceFile(ctx context.Context, projectID, path string) (string, error) {
	w, root, err := a.workspaceRoot(projectID)
	if err != nil {
		return "", err
	}
	created, err := workspace.CreateFile(root, path)
	if err != nil {
		return "", workspaceErr(err)
	}
	a.commitIfEnabled(ctx, w, root, created, "Create "+created+" (BRUV)")
	a.workspaceChanged(projectID)
	return created, nil
}
