package bridge

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"

	"github.com/harvey-withington/bruv-2.0/app/internal/checkout"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/device"
	"github.com/harvey-withington/bruv-2.0/app/internal/workspace"
)

// This computer's own copies of workspaces on another server. With the
// app's own server the files are already here, and there is nothing to
// copy; with another, the server publishes a workspace over git and this
// computer clones it. The clone, and every get and send after it, runs
// here: the server is never a go-between for the files.

// WorkspaceCheckoutDraft is a copy to make on this computer.
type WorkspaceCheckoutDraft struct {
	RepoID      string `json:"repo_id"`
	WorkspaceID string `json:"workspace_id"`
	// Name is what to call the copy's folder: the project's name.
	Name string `json:"name"`
	// Parent is the folder to make it in; empty, the one last chosen,
	// or bruv-workspaces in the user's home.
	Parent string `json:"parent"`
}

// source is a workspace on the server in use, and this device's way in.
// ok is false with the app's own server, whose files are already here.
func (s *Shell) source(repoID, workspaceID string) (src checkout.Source, ok bool, err error) {
	active, err := s.servers.Active()
	if err != nil || active == nil {
		return checkout.Source{}, false, err
	}
	return checkout.Source{ConnectionID: active.ID, RepoID: repoID, WorkspaceID: workspaceID, URL: active.URL, Token: active.DeviceToken}, true, nil
}

// remoteSource is source, refusing the app's own server.
func (s *Shell) remoteSource(repoID, workspaceID string) (checkout.Source, error) {
	src, ok, err := s.source(repoID, workspaceID)
	if err != nil {
		return src, err
	}
	if !ok {
		return src, core.Errorf(core.ErrInvalid, "this workspace's files are already on this computer: a copy is for a workspace on another server")
	}
	return src, nil
}

// GetWorkspaceCheckout reports whether this computer has its own copy of a workspace on the server in use, and how the copy stands: cloning, what is not committed, what is still to send and to get. It asks nothing of the server.
func (s *Shell) GetWorkspaceCheckout(repoID, workspaceID string) (checkout.WorkspaceCheckout, error) {
	src, ok, err := s.source(repoID, workspaceID)
	if err != nil {
		return checkout.WorkspaceCheckout{}, err
	}
	if !ok {
		// No connection is in the key, so nothing is ever recorded under it.
		src = checkout.Source{RepoID: repoID, WorkspaceID: workspaceID}
	}
	return s.copies.Get(context.Background(), src), nil
}

// CreateWorkspaceCheckout starts cloning a published workspace onto this computer and returns at once; GetWorkspaceCheckout follows how far it is.
func (s *Shell) CreateWorkspaceCheckout(draft WorkspaceCheckoutDraft) (checkout.WorkspaceCheckout, error) {
	src, err := s.remoteSource(draft.RepoID, draft.WorkspaceID)
	if err != nil {
		return checkout.WorkspaceCheckout{}, err
	}
	if err := s.copies.Clone(src, draft.Name, draft.Parent); err != nil {
		return checkout.WorkspaceCheckout{}, err
	}
	return s.copies.Get(context.Background(), src), nil
}

// ApplyWorkspaceCheckoutPull brings this computer's copy up to date with the server. When both have changed nothing is moved, and the answer says so.
func (s *Shell) ApplyWorkspaceCheckoutPull(repoID, workspaceID string) (checkout.WorkspaceSync, error) {
	src, err := s.remoteSource(repoID, workspaceID)
	if err != nil {
		return checkout.WorkspaceSync{}, err
	}
	return s.copies.Pull(context.Background(), src)
}

// ApplyWorkspaceCheckoutPush sends this computer's copy to the server, committing its edits first. The server refuses while it has commits or edits of its own, and the answer says which.
func (s *Shell) ApplyWorkspaceCheckoutPush(repoID, workspaceID string) (checkout.WorkspaceSync, error) {
	src, err := s.remoteSource(repoID, workspaceID)
	if err != nil {
		return checkout.WorkspaceSync{}, err
	}
	return s.copies.Push(context.Background(), src)
}

// ApplyWorkspaceCheckoutMerge merges the server's commits into this computer's copy, once both have changed. A merge that conflicts is undone, and the answer names the files.
func (s *Shell) ApplyWorkspaceCheckoutMerge(repoID, workspaceID string) (checkout.WorkspaceSync, error) {
	src, err := s.remoteSource(repoID, workspaceID)
	if err != nil {
		return checkout.WorkspaceSync{}, err
	}
	return s.copies.Merge(context.Background(), src)
}

// copyPath is where a file or folder of this computer's copy of a
// workspace is; rel "" is the copy's own folder. It fails for a path that
// leaves the copy, and for one the copy doesn't have: a file made on the
// server since the copy last got its changes.
func (s *Shell) copyPath(repoID, workspaceID, rel string) (string, error) {
	src, err := s.remoteSource(repoID, workspaceID)
	if err != nil {
		return "", err
	}
	dir, err := s.copies.Path(src)
	if err != nil {
		return "", err
	}
	abs, err := workspace.Resolve(dir, rel)
	if errors.Is(err, workspace.ErrPathEscapes) {
		return "", core.Errorf(core.ErrInvalid, "that path is outside the workspace")
	}
	if err == nil {
		_, err = os.Stat(abs)
	}
	if err != nil {
		if rel == "" {
			return "", core.Errorf(core.ErrNotFound, "the folder of this computer's copy isn't there any more")
		}
		return "", core.Errorf(core.ErrNotFound, "%s isn't in this computer's copy: get the server's changes first", rel)
	}
	return abs, nil
}

// ApplyWorkspaceCheckoutOpen opens a file or folder of this computer's copy of a workspace in the program this computer uses for it. An empty path opens the copy's own folder.
func (s *Shell) ApplyWorkspaceCheckoutOpen(repoID, workspaceID, path string) error {
	abs, err := s.copyPath(repoID, workspaceID, path)
	if err != nil {
		return err
	}
	return s.start(device.Open(runtime.GOOS, abs))
}

// ApplyWorkspaceCheckoutReveal shows a file of this computer's copy of a workspace in this computer's file manager.
func (s *Shell) ApplyWorkspaceCheckoutReveal(repoID, workspaceID, path string) error {
	abs, err := s.copyPath(repoID, workspaceID, path)
	if err != nil {
		return err
	}
	return s.start(device.Reveal(runtime.GOOS, abs, filepath.Dir(abs)))
}

// DeleteWorkspaceCheckout forgets this computer's copy of a workspace. The folder and everything in it stay where they are.
func (s *Shell) DeleteWorkspaceCheckout(repoID, workspaceID string) error {
	src, err := s.remoteSource(repoID, workspaceID)
	if err != nil {
		return err
	}
	return s.copies.Forget(src)
}
