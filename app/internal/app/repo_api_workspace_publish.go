package app

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/workspace"
)

// Publishing a workspace: the machine holding its folder makes it a git
// repository and serves it (internal/remote), so another device can
// clone a working copy over the connection it already has.

// publishTimeout bounds making a folder a repository. Committing a
// large folder for the first time is rightly slow.
const publishTimeout = 30 * time.Minute

// publishing holds the ids of the workspaces being published by this
// process, so two requests don't both start.
var publishing sync.Map

// GetWorkspacePublishReport says what publishing a workspace would
// involve (is it a repository already, how much a first commit would
// take) without writing anything, so the user sees the cost first.
func (a *RepoAPI) GetWorkspacePublishReport(ctx context.Context, projectID string) (*workspace.WorkspacePublishReport, error) {
	w, err := a.workspaceOf(projectID)
	if err != nil {
		return nil, err
	}
	folder, err := w.folder()
	if err != nil {
		return nil, err
	}
	report, err := workspace.Inspect(ctx, folder)
	if err != nil {
		return nil, err
	}
	report.State, report.Error = w.record.GitServe, w.record.GitServeError
	return report, nil
}

// publish starts making the workspace's folder a served repository and
// returns at once with the record saying so. The work goes on in the
// background; each step is saved on the record and announced.
//
// The saved "initializing" is not what stops a second start: after a
// restart in the middle of one it would be stale, and the workspace
// would be stuck preparing for ever. What this process is doing is the
// truth, and preparing a folder twice does nothing the second time.
func (a *RepoAPI) publish(project projectAt, record *core.Workspace, root string) (*core.Workspace, error) {
	id := record.ID
	if _, busy := publishing.LoadOrStore(id, struct{}{}); busy {
		return record, nil
	}
	record, err := a.editWorkspace(project, func(ws *core.Workspace) {
		ws.GitServe, ws.GitServeError = core.GitServeInitializing, ""
	})
	if err != nil {
		publishing.Delete(id)
		return nil, err
	}
	a.workspaceChanged(project.ID)

	go func() {
		defer publishing.Delete(id)
		// Not the caller's context: the call has returned, and stopping
		// half way would leave half a repository.
		ctx, cancel := context.WithTimeout(context.Background(), publishTimeout)
		defer cancel()
		branch, created, prepErr := workspace.Prepare(ctx, root)
		// The project is found again by id: it may have been renamed
		// while this ran. A workspace disconnected meanwhile has no
		// record to write to.
		at, err := a.v.project(project.ID)
		if err == nil {
			_, err = a.editWorkspace(at, func(ws *core.Workspace) {
				if ws.ID != id {
					return
				}
				if prepErr != nil {
					ws.GitServe, ws.GitServeError = core.GitServeError, prepErr.Error()
					return
				}
				ws.GitServe, ws.GitServeError, ws.DefaultBranch = core.GitServeReady, "", branch
				// A repository BRUV made is BRUV's to keep clean; one
				// the user brought keeps its own habits until they say.
				if created {
					ws.CommitOnSave = true
				}
			})
		}
		if err != nil {
			slog.Warn("couldn't record how publishing a workspace ended", "project", project.ID, "err", err)
			return
		}
		a.workspaceChanged(project.ID)
	}()
	return record, nil
}

// commitIfEnabled commits what BRUV just wrote at path, when the
// workspace is published and set to. The write is the user's result and
// has already worked; a commit that fails is logged, not reported as a
// failed save.
func (a *RepoAPI) commitIfEnabled(ctx context.Context, w workspaceAt, root, path, message string) {
	if !w.record.CommitOnSave || w.record.GitServe != core.GitServeReady {
		return
	}
	if err := workspace.Commit(ctx, root, []string{path}, message); err != nil {
		slog.Warn("couldn't commit a change to a published workspace", "project", w.project.ID, "err", err)
	}
}

// WorkspaceGitDir is the folder of a published workspace, for the git
// transport. Only a workspace that is published and ready has one: any
// other is, to the network, not there.
func (s *Service) WorkspaceGitDir(repoID, workspaceID string) (string, error) {
	api, err := s.Repo(repoID)
	if err != nil {
		return "", err
	}
	w, err := api.workspaceByID(workspaceID)
	if err != nil {
		return "", err
	}
	if w.record.GitServe != core.GitServeReady || w.record.Origin.Kind != core.OriginLocal {
		return "", core.Errorf(core.ErrNotFound, "no published workspace with id %q", workspaceID)
	}
	return w.record.Origin.URL, nil
}
