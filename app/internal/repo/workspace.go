package repo

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// Repo-side workspace persistence: workspace.json (config) and index.json
// (adapter output) under the owning project's workspace/ directory. The
// device-side pieces (localPath, snapshot.json, the working copy) are NOT
// stored here — see core.Workspace for the split.

const (
	workspaceDir       = "workspace"
	workspaceFile      = "workspace.json"
	workspaceIndexFile = "index.json"
)

func (r *Repository) workspacePath(brandSlug, streamSlug, projectSlug string) string {
	return filepath.Join(r.projectPath(brandSlug, streamSlug, projectSlug), workspaceDir)
}

func (r *Repository) workspaceFilePath(brandSlug, streamSlug, projectSlug string) string {
	return filepath.Join(r.workspacePath(brandSlug, streamSlug, projectSlug), workspaceFile)
}

func (r *Repository) workspaceIndexFilePath(brandSlug, streamSlug, projectSlug string) string {
	return filepath.Join(r.workspacePath(brandSlug, streamSlug, projectSlug), workspaceIndexFile)
}

// HasWorkspace reports whether the project has a workspace attached.
func (r *Repository) HasWorkspace(brandSlug, streamSlug, projectSlug string) bool {
	return fileExists(r.workspaceFilePath(brandSlug, streamSlug, projectSlug))
}

// GetWorkspace reads the project's workspace config.
func (r *Repository) GetWorkspace(brandSlug, streamSlug, projectSlug string) (*core.Workspace, error) {
	path := r.workspaceFilePath(brandSlug, streamSlug, projectSlug)
	if !fileExists(path) {
		return nil, core.Errorf(core.ErrNotFound, "project %q has no workspace", projectSlug)
	}
	var ws core.Workspace
	if err := readJSON(path, &ws); err != nil {
		return nil, err
	}
	return &ws, nil
}

// SaveWorkspace writes the workspace config, stamping UpdatedAt. The owning
// project must exist. A blind replace — for a read-modify-write of an
// existing workspace use UpdateWorkspace so concurrent edits aren't lost.
func (r *Repository) SaveWorkspace(brandSlug, streamSlug, projectSlug string, ws *core.Workspace) error {
	unlock := lockPath(r.workspaceFilePath(brandSlug, streamSlug, projectSlug))
	defer unlock()
	return r.saveWorkspaceLocked(brandSlug, streamSlug, projectSlug, ws)
}

// UpdateWorkspace applies fn to a fresh read of the project's workspace
// config under its file lock and saves the result (stamping UpdatedAt).
// ErrNoChange from fn skips the write; any other error aborts it. Errors
// when the project has no workspace (it was detached).
func (r *Repository) UpdateWorkspace(brandSlug, streamSlug, projectSlug string, fn func(ws *core.Workspace) error) (*core.Workspace, error) {
	unlock := lockPath(r.workspaceFilePath(brandSlug, streamSlug, projectSlug))
	defer unlock()
	ws, err := r.GetWorkspace(brandSlug, streamSlug, projectSlug)
	if err != nil {
		return nil, err
	}
	if err := fn(ws); err != nil {
		if errors.Is(err, ErrNoChange) {
			return ws, nil
		}
		return nil, err
	}
	if err := r.saveWorkspaceLocked(brandSlug, streamSlug, projectSlug, ws); err != nil {
		return nil, err
	}
	return ws, nil
}

// saveWorkspaceLocked is SaveWorkspace's body; the caller holds the
// workspace file's lock.
func (r *Repository) saveWorkspaceLocked(brandSlug, streamSlug, projectSlug string, ws *core.Workspace) error {
	if _, err := r.GetProject(brandSlug, streamSlug, projectSlug); err != nil {
		return err
	}
	if err := os.MkdirAll(r.workspacePath(brandSlug, streamSlug, projectSlug), 0755); err != nil {
		return fmt.Errorf("create workspace directory: %w", err)
	}
	ws.UpdatedAt = time.Now().UTC()
	if ws.CreatedAt.IsZero() {
		ws.CreatedAt = ws.UpdatedAt
	}
	if err := writeJSON(r.workspaceFilePath(brandSlug, streamSlug, projectSlug), ws); err != nil {
		return fmt.Errorf("write workspace: %w", err)
	}
	return nil
}

// GetWorkspaceIndex reads the cached adapter index, if one has been generated.
func (r *Repository) GetWorkspaceIndex(brandSlug, streamSlug, projectSlug string) (*core.WorkspaceIndex, error) {
	path := r.workspaceIndexFilePath(brandSlug, streamSlug, projectSlug)
	if !fileExists(path) {
		return nil, core.Errorf(core.ErrNotFound, "project %q has no workspace index", projectSlug)
	}
	var idx core.WorkspaceIndex
	if err := readJSON(path, &idx); err != nil {
		return nil, err
	}
	return &idx, nil
}

// SaveWorkspaceIndex writes the adapter's index output.
func (r *Repository) SaveWorkspaceIndex(brandSlug, streamSlug, projectSlug string, idx *core.WorkspaceIndex) error {
	if !r.HasWorkspace(brandSlug, streamSlug, projectSlug) {
		return core.Errorf(core.ErrNotFound, "project %q has no workspace", projectSlug)
	}
	if err := writeJSON(r.workspaceIndexFilePath(brandSlug, streamSlug, projectSlug), idx); err != nil {
		return fmt.Errorf("write workspace index: %w", err)
	}
	return nil
}

// DeleteWorkspace detaches the workspace: removes workspace.json, index.json
// and the workspace/ directory. It never touches the origin or any checkout —
// detaching is a repo-side operation only.
func (r *Repository) DeleteWorkspace(brandSlug, streamSlug, projectSlug string) error {
	dir := r.workspacePath(brandSlug, streamSlug, projectSlug)
	if !fileExists(dir) {
		return core.Errorf(core.ErrNotFound, "project %q has no workspace", projectSlug)
	}
	cleanup := r.withDirOp(dir)
	defer cleanup()
	return os.RemoveAll(dir)
}

// WorkspaceRef locates a workspace within the repo hierarchy.
type WorkspaceRef struct {
	BrandSlug   string         `json:"brand_slug"`
	StreamSlug  string         `json:"stream_slug"`
	ProjectSlug string         `json:"project_slug"`
	Workspace   core.Workspace `json:"workspace"`
}

// ListWorkspaces walks every project and returns the attached workspaces.
// N is small (0–1 per project), so a walk is enough.
func (r *Repository) ListWorkspaces() ([]WorkspaceRef, error) {
	brands, err := r.ListBrands()
	if err != nil {
		return nil, err
	}
	var refs []WorkspaceRef
	for _, b := range brands {
		streams, err := r.ListStreams(b.Slug)
		if err != nil {
			continue
		}
		for _, s := range streams {
			projects, err := r.ListProjects(b.Slug, s.Slug)
			if err != nil {
				continue
			}
			for _, p := range projects {
				ws, err := r.GetWorkspace(b.Slug, s.Slug, p.Slug)
				if err != nil {
					continue
				}
				refs = append(refs, WorkspaceRef{
					BrandSlug:   b.Slug,
					StreamSlug:  s.Slug,
					ProjectSlug: p.Slug,
					Workspace:   *ws,
				})
			}
		}
	}
	return refs, nil
}
