package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	ft "github.com/harvey-withington/bruv-2.0/app/internal/foldertemplate"
	"github.com/harvey-withington/bruv-2.0/app/internal/workspace"
)

// A project's workspace: a folder of real files connected to it, on the
// machine the vault is served from. A project has one or none. The
// vault keeps the record (which folder, how it is published) and an
// index of the folder; the files stay where they are.

const (
	// TopicWorkspaceChanged: a project's workspace was connected or
	// disconnected, its record or index changed, or a file in it was
	// written through BRUV. Reload what is shown of it.
	TopicWorkspaceChanged = "workspace.changed"
	// TopicFolderTemplatesChanged: a folder template was imported,
	// changed or deleted. Reload the list.
	TopicFolderTemplatesChanged = "foldertemplates.changed"
)

// WorkspaceChanged is TopicWorkspaceChanged's payload.
type WorkspaceChanged struct {
	ProjectID string `json:"project_id"`
}

// FolderTemplatesChanged is TopicFolderTemplatesChanged's payload:
// nothing but the fact.
type FolderTemplatesChanged struct{}

// WorkspaceState is what a project's workspace panel opens with. A
// project with no workspace is Attached false and nothing else.
type WorkspaceState struct {
	Attached  bool               `json:"attached"`
	Workspace *core.Workspace    `json:"workspace,omitempty"`
	Index     *WorkspaceOverview `json:"index,omitempty"`
}

// WorkspaceOverview is a workspace's index without its tree, which can
// run to thousands of entries: GetWorkspaceIndex has the whole of it,
// and ListWorkspaceDir a folder at a time.
type WorkspaceOverview struct {
	GeneratedAt time.Time         `json:"generated_at"`
	Adapter     string            `json:"adapter"`
	Summary     string            `json:"summary"`
	Details     map[string]string `json:"details"`
	Warnings    []string          `json:"warnings"`
	// Entries is how many files and folders the index lists.
	Entries int `json:"entries"`
}

// WorkspaceEdit changes a workspace's record. Nil fields are left alone.
type WorkspaceEdit struct {
	// LaunchCommand is what "open workspace in…" runs on a device.
	LaunchCommand *string `json:"launch_command,omitempty"`
	// CommitOnSave makes every write BRUV makes to a published workspace
	// a commit, so the folder stays clean and pushes keep being taken.
	CommitOnSave *bool `json:"commit_on_save,omitempty"`
	// Published true publishes the folder as a git repository other
	// devices can clone; false stops, leaving the repository as it is.
	// Publishing goes on after the call returns: the record's git_serve
	// says how far it is, and each step is a TopicWorkspaceChanged.
	Published *bool `json:"published,omitempty"`
}

// WorkspaceLocation says which project a workspace belongs to.
type WorkspaceLocation struct {
	ProjectID string         `json:"project_id"`
	Workspace core.Workspace `json:"workspace"`
}

// workspaceAt is a project's workspace and where both are.
type workspaceAt struct {
	project projectAt
	record  *core.Workspace
}

// root is the folder the workspace's files are in on this machine.
func (w workspaceAt) root() (string, error) {
	if w.record.Origin.Kind != core.OriginLocal {
		return "", core.Errorf(core.ErrUnavailable, "this workspace's files are not on the machine serving the vault (origin %q)", w.record.Origin.Kind)
	}
	return w.record.Origin.URL, nil
}

// folder opens the workspace's folder.
func (w workspaceAt) folder() (*workspace.Folder, error) {
	root, err := w.root()
	if err != nil {
		return nil, err
	}
	f, err := workspace.OpenFolder(root)
	if err != nil {
		return nil, core.Errorf(core.ErrUnavailable, "the workspace's folder can't be opened: %v", err)
	}
	return f, nil
}

// workspaceOf is the workspace of the project with this id.
func (a *RepoAPI) workspaceOf(projectID string) (workspaceAt, error) {
	project, err := a.v.project(projectID)
	if err != nil {
		return workspaceAt{}, err
	}
	record, err := a.v.repo.GetWorkspace(project.brand, project.stream, project.Slug)
	if err != nil {
		if core.CodeOf(err) == core.ErrNotFound {
			return workspaceAt{}, core.Errorf(core.ErrNotFound, "the project %q has no workspace", project.Name)
		}
		return workspaceAt{}, err
	}
	return workspaceAt{project: project, record: record}, nil
}

// workspaceRoot is the folder of a project's workspace on this machine.
func (a *RepoAPI) workspaceRoot(projectID string) (workspaceAt, string, error) {
	w, err := a.workspaceOf(projectID)
	if err != nil {
		return w, "", err
	}
	root, err := w.root()
	return w, root, err
}

func (a *RepoAPI) workspaceChanged(projectID string) {
	a.v.hub.Publish(TopicWorkspaceChanged, WorkspaceChanged{ProjectID: projectID})
}

// workspaceErr gives a failure from the workspace's files the kind a
// client can act on. Anything else passes as it is.
func workspaceErr(err error) error {
	var known *core.Error
	var invalid *ft.ValidationError
	var refusal *ft.Refusal
	switch {
	case err == nil, errors.As(err, &known):
		return err
	case errors.Is(err, workspace.ErrPathEscapes):
		return core.Errorf(core.ErrInvalid, "that path is outside the workspace")
	case errors.Is(err, workspace.ErrExists):
		return core.Errorf(core.ErrConflict, "%v", err)
	case errors.Is(err, workspace.ErrNotText), errors.Is(err, fs.ErrInvalid), errors.As(err, &invalid), errors.As(err, &refusal),
		errors.Is(err, ft.ErrBinaryContent), errors.Is(err, ft.ErrContentTooLarge):
		return core.Errorf(core.ErrInvalid, "%v", err)
	case errors.Is(err, ft.ErrNotATemplate):
		return core.Errorf(core.ErrNotFound, "that is not a folder template")
	case errors.Is(err, fs.ErrNotExist):
		return core.Errorf(core.ErrNotFound, "%v", pathless(err))
	case errors.Is(err, fs.ErrPermission):
		return core.Errorf(core.ErrUnavailable, "%v", pathless(err))
	}
	return err
}

// pathless is err without the absolute path the OS put in it: a client
// asked by a relative path and has no use for where that is on disk.
func pathless(err error) error {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) && filepath.IsAbs(pathErr.Path) {
		return fmt.Errorf("%s: %w", filepath.Base(pathErr.Path), pathErr.Err)
	}
	return err
}

// GetWorkspace returns a project's workspace and an overview of its
// index. A project without one is not an error: Attached is false.
func (a *RepoAPI) GetWorkspace(projectID string) (WorkspaceState, error) {
	w, err := a.workspaceOf(projectID)
	if core.CodeOf(err) == core.ErrNotFound {
		if _, perr := a.v.project(projectID); perr != nil {
			return WorkspaceState{}, perr
		}
		return WorkspaceState{}, nil
	}
	if err != nil {
		return WorkspaceState{}, err
	}
	state := WorkspaceState{Attached: true, Workspace: w.record}
	if idx, err := a.v.repo.GetWorkspaceIndex(w.project.brand, w.project.stream, w.project.Slug); err == nil {
		state.Index = &WorkspaceOverview{
			GeneratedAt: idx.GeneratedAt, Adapter: idx.Adapter, Summary: idx.Summary,
			Details: idx.Details, Warnings: idx.Warnings, Entries: len(idx.Tree),
		}
		if state.Index.Details == nil {
			state.Index.Details = map[string]string{}
		}
		if state.Index.Warnings == nil {
			state.Index.Warnings = []string{}
		}
	}
	return state, nil
}

// CreateWorkspace connects a folder to a project as its workspace. dir
// is a folder on the machine the vault is served from, by its full
// path; that is not always the machine the user is at.
func (a *RepoAPI) CreateWorkspace(ctx context.Context, projectID, dir string) (*core.Workspace, error) {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	project, err := a.v.project(projectID)
	if err != nil {
		return nil, err
	}
	return a.attach(ctx, project, dir)
}

// attach is CreateWorkspace's body; the caller holds the write lock.
func (a *RepoAPI) attach(ctx context.Context, project projectAt, dir string) (*core.Workspace, error) {
	if a.v.repo.HasWorkspace(project.brand, project.stream, project.Slug) {
		return nil, core.Errorf(core.ErrConflict, "the project %q already has a workspace; disconnect it first", project.Name)
	}
	if !filepath.IsAbs(dir) {
		return nil, core.Errorf(core.ErrInvalid, "a workspace folder is given by its full path")
	}
	folder, err := workspace.OpenFolder(dir)
	if err != nil {
		// Say whose disk was looked on: "no such folder" otherwise reads
		// as "your folder is missing" to someone whose folder is right
		// there on their own machine.
		host, _ := os.Hostname()
		if host == "" {
			host = "the machine serving this vault"
		}
		if errors.Is(err, fs.ErrNotExist) {
			return nil, core.Errorf(core.ErrNotFound, "%s has no folder at %s; the path must exist on %s, where this vault is served from", host, dir, host)
		}
		return nil, core.Errorf(core.ErrInvalid, "couldn't open the folder on %s: %v", host, err)
	}
	adapter, err := workspace.Detect(ctx, folder)
	if err != nil {
		return nil, fmt.Errorf("scan workspace folder: %w", err)
	}
	record := &core.Workspace{
		ID:        uuid.NewString(),
		ProjectID: project.ID,
		Origin:    core.WorkspaceOrigin{Kind: core.OriginLocal, URL: folder.Dir()},
		Adapter:   adapter,
	}
	if err := a.v.repo.SaveWorkspace(project.brand, project.stream, project.Slug, record); err != nil {
		return nil, err
	}
	// The workspace is connected whether or not its first index works:
	// the panel offers a refresh.
	if _, err := a.reindex(ctx, workspaceAt{project: project, record: record}); err != nil {
		a.workspaceChanged(project.ID)
	}
	return record, nil
}

// DeleteWorkspace disconnects a project's workspace. Only the vault's
// record and index go: the folder and every copy of it are untouched.
func (a *RepoAPI) DeleteWorkspace(projectID string) error {
	a.v.write.Lock()
	defer a.v.write.Unlock()
	w, err := a.workspaceOf(projectID)
	if err != nil {
		return err
	}
	if err := a.v.repo.DeleteWorkspace(w.project.brand, w.project.stream, w.project.Slug); err != nil {
		return err
	}
	a.workspaceChanged(projectID)
	return nil
}

// UpdateWorkspace changes a workspace's launch command, whether BRUV
// commits what it writes, or whether the folder is published.
func (a *RepoAPI) UpdateWorkspace(projectID string, edit WorkspaceEdit) (*core.Workspace, error) {
	w, err := a.workspaceOf(projectID)
	if err != nil {
		return nil, err
	}
	root := ""
	if edit.Published != nil || edit.CommitOnSave != nil {
		// Both are about the files, which have to be on this machine.
		if root, err = w.root(); err != nil {
			return nil, err
		}
	}
	if edit.Published != nil && *edit.Published {
		if !workspace.GitAvailable() {
			return nil, core.Errorf(core.ErrUnavailable, "git is not installed on the machine holding these files; install it there to publish them")
		}
	}
	record, err := a.editWorkspace(w.project, func(ws *core.Workspace) {
		set(&ws.LaunchCommand, edit.LaunchCommand)
		set(&ws.CommitOnSave, edit.CommitOnSave)
		if edit.Published != nil && !*edit.Published {
			ws.GitServe, ws.GitServeError = core.GitServeOff, ""
		}
	})
	if err != nil {
		return nil, err
	}
	if edit.Published != nil && *edit.Published {
		return a.publish(w.project, record, root)
	}
	a.workspaceChanged(projectID)
	return record, nil
}

// editWorkspace changes a workspace's record on a fresh read of it, so
// two changes at once don't undo each other.
func (a *RepoAPI) editWorkspace(project projectAt, edit func(ws *core.Workspace)) (*core.Workspace, error) {
	return a.v.repo.UpdateWorkspace(project.brand, project.stream, project.Slug, func(ws *core.Workspace) error {
		edit(ws)
		return nil
	})
}

// GetWorkspaceIndex returns a workspace's index as last made: the whole
// tree and its summary. It is what a model is shown; a person browses
// with ListWorkspaceDir.
func (a *RepoAPI) GetWorkspaceIndex(projectID string) (*core.WorkspaceIndex, error) {
	w, err := a.workspaceOf(projectID)
	if err != nil {
		return nil, err
	}
	idx, err := a.v.repo.GetWorkspaceIndex(w.project.brand, w.project.stream, w.project.Slug)
	if err != nil {
		if core.CodeOf(err) == core.ErrNotFound {
			return nil, core.Errorf(core.ErrNotFound, "the workspace of %q has not been indexed yet", w.project.Name)
		}
		return nil, err
	}
	if idx.Tree == nil {
		idx.Tree = []core.WorkspaceEntry{}
	}
	return idx, nil
}

// UpdateWorkspaceIndex reads the workspace's folder again and returns
// the fresh index.
func (a *RepoAPI) UpdateWorkspaceIndex(ctx context.Context, projectID string) (*core.WorkspaceIndex, error) {
	w, err := a.workspaceOf(projectID)
	if err != nil {
		return nil, err
	}
	return a.reindex(ctx, w)
}

// reindex makes and stores a workspace's index, and says it changed.
func (a *RepoAPI) reindex(ctx context.Context, w workspaceAt) (*core.WorkspaceIndex, error) {
	folder, err := w.folder()
	if err != nil {
		return nil, err
	}
	idx, err := workspace.Index(ctx, folder, w.record.Adapter)
	if err != nil {
		return nil, fmt.Errorf("index workspace: %w", err)
	}
	idx.WorkspaceID = w.record.ID
	idx.GeneratedAt = time.Now().UTC()
	if err := a.v.repo.SaveWorkspaceIndex(w.project.brand, w.project.stream, w.project.Slug, idx); err != nil {
		return nil, err
	}
	a.workspaceChanged(w.project.ID)
	return idx, nil
}

// GetWorkspaceLocation finds the project a workspace belongs to. A
// Workspace Files block carries only the workspace's id, and may be on
// a card filed anywhere.
func (a *RepoAPI) GetWorkspaceLocation(workspaceID string) (WorkspaceLocation, error) {
	w, err := a.workspaceByID(workspaceID)
	if err != nil {
		return WorkspaceLocation{}, err
	}
	return WorkspaceLocation{ProjectID: w.project.ID, Workspace: *w.record}, nil
}

// workspaceByID looks through every project for the workspace. There
// is at most one a project, so the walk is short.
func (a *RepoAPI) workspaceByID(workspaceID string) (workspaceAt, error) {
	h, err := a.v.loaded()
	if err != nil {
		return workspaceAt{}, err
	}
	for _, project := range h.projects {
		record, err := a.v.repo.GetWorkspace(project.brand, project.stream, project.Slug)
		if err == nil && record.ID == workspaceID {
			return workspaceAt{project: project, record: record}, nil
		}
	}
	return workspaceAt{}, core.Errorf(core.ErrNotFound, "no workspace with id %q; it may have been disconnected", workspaceID)
}
