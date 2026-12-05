package checkout

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
	"github.com/harvey-withington/bruv-2.0/app/internal/workspace"
)

// What a copy is doing.
const (
	StatusIdle    = "idle"
	StatusCloning = "cloning"
	StatusError   = "error"
)

// How a get, a send or a merge ended. These are outcomes, not failures:
// two machines can stand in several ordinary relations, and the window
// names each in the user's words rather than git's.
const (
	SyncOK          = "ok"           // work moved
	SyncUpToDate    = "up_to_date"   // there was nothing to move
	SyncDiverged    = "diverged"     // each side has commits the other lacks
	SyncServerDirty = "server_dirty" // the server's folder has edits not committed
	SyncConflict    = "conflict"     // a merge needs a person
)

// WorkspaceCheckout is whether this device has a copy of a workspace,
// and how the copy stands.
type WorkspaceCheckout struct {
	WorkspaceID string `json:"workspace_id"`
	// HasCopy is false when this device holds none: it never made one,
	// or its folder has since been moved or deleted.
	HasCopy   bool   `json:"has_copy"`
	LocalPath string `json:"local_path"`
	Branch    string `json:"branch"`
	// Status is idle, cloning or error. Progress is git's own counter
	// while cloning; Error is why the last clone failed.
	Status   string `json:"status"`
	Progress string `json:"progress"`
	Error    string `json:"error"`
	// Dirty is work not committed; Ahead, commits not sent; Behind,
	// commits not yet got. The counts are as of the last get or send.
	Dirty  bool `json:"dirty"`
	Ahead  int  `json:"ahead"`
	Behind int  `json:"behind"`
	// Diverged is ahead and behind at once: neither a get nor a send
	// can go through until the two are merged.
	Diverged bool `json:"diverged"`
	// GitAvailable is false when this device has no git.
	GitAvailable bool `json:"git_available"`
}

// WorkspaceSync is how a get, a send or a merge ended.
type WorkspaceSync struct {
	Status string `json:"status"`
	// Detail is the files a merge could not reconcile, one to a line.
	Detail string `json:"detail"`
}

// job is a clone under way, or how the last one ended.
type job struct {
	status, progress, err string
}

// Copies are this device's copies of workspaces.
type Copies struct {
	store *store
	mu    sync.Mutex
	// jobs are in memory by design: a clone cut short by quitting leaves
	// nothing behind to resume, and the next one starts clean.
	jobs map[string]job
	// remote is the address git clones a workspace from; a seam for
	// tests, which clone from a folder.
	remote func(Source) string
	// device names this computer in the commits it sends.
	device func() (string, error)
}

// Open is the copies recorded in the data folder's client zone.
func Open(data datadir.Dir) (*Copies, error) {
	s, err := openStore(data)
	if err != nil {
		return nil, err
	}
	return &Copies{store: s, jobs: map[string]job{}, remote: remoteURL, device: os.Hostname}, nil
}

// remoteURL is where a server serves a published workspace to git.
func remoteURL(src Source) string {
	return fmt.Sprintf("%s/repos/%s/workspaces/%s/git", strings.TrimSuffix(src.URL, "/"), src.RepoID, src.WorkspaceID)
}

func (c *Copies) job(src Source) (job, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	j, ok := c.jobs[src.key()]
	return j, ok
}

func (c *Copies) setJob(src Source, j job) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.jobs[src.key()] = j
}

// Get reports this device's copy of a workspace. It asks nothing of the
// server, so the window may ask as often as it likes while a clone runs.
func (c *Copies) Get(ctx context.Context, src Source) WorkspaceCheckout {
	info := WorkspaceCheckout{WorkspaceID: src.WorkspaceID, Status: StatusIdle, GitAvailable: workspace.GitAvailable()}
	if j, ok := c.job(src); ok {
		info.Status, info.Progress, info.Error = j.status, j.progress, j.err
	}
	rec, ok := c.store.get(src)
	if !ok {
		return info
	}
	info.HasCopy, info.LocalPath, info.Branch = true, rec.LocalPath, rec.Branch
	if !info.GitAvailable {
		return info
	}
	if branch, ok := query(ctx, rec.LocalPath, "branch", "--show-current"); ok && branch != "" {
		info.Branch = branch
	}
	if status, ok := query(ctx, rec.LocalPath, "status", "--porcelain"); ok {
		info.Dirty = status != ""
	}
	if ahead, behind, ok := divergence(ctx, rec.LocalPath); ok {
		info.Ahead, info.Behind = ahead, behind
		info.Diverged = ahead > 0 && behind > 0
	}
	return info
}

// Clone starts cloning a published workspace onto this device and
// returns at once; Get follows how far it is.
//
// The copy is a new folder named after name, made inside parent. An
// empty parent is the folder last chosen, or the default under the
// user's home. It is a parent because the system's dialog can only
// choose a folder that exists.
func (c *Copies) Clone(src Source, name, parent string) error {
	if !workspace.GitAvailable() {
		return core.Errorf(core.ErrUnavailable, "git isn't installed on this computer: install git to keep a copy of a workspace here")
	}
	if _, ok := c.store.get(src); ok {
		return core.Errorf(core.ErrConflict, "this computer already has a copy of that workspace")
	}
	c.mu.Lock()
	if c.jobs[src.key()].status == StatusCloning {
		c.mu.Unlock()
		return nil // under way already; Get shows it
	}
	c.jobs[src.key()] = job{status: StatusCloning}
	c.mu.Unlock()

	root, dest, err := c.destination(parent, name)
	if err != nil {
		c.setJob(src, job{status: StatusIdle})
		return err
	}
	go func() {
		branch, err := clone(context.Background(), c.remote(src), src.Token, root, dest, func(line string) {
			c.setJob(src, job{status: StatusCloning, progress: line})
		})
		if err != nil {
			// What a failed clone leaves would be in the way of the next
			// one. dest did not exist before this call, so nothing that
			// was already there can be removed here.
			_ = os.RemoveAll(dest)
			c.setJob(src, job{status: StatusError, err: err.Error()})
			return
		}
		if err := c.store.save(src, dest, branch); err != nil {
			// The files are cloned; only the record failed. Name the
			// folder, so the work is not lost.
			c.setJob(src, job{status: StatusError, err: fmt.Sprintf("cloned to %s, but that couldn't be recorded: %v", dest, err)})
			return
		}
		c.setJob(src, job{status: StatusIdle})
	}()
	return nil
}

// destination is the folder a new copy goes in and the copy's own
// folder inside it, which is certain not to exist: a clone that fails
// can then be cleared away with no risk to anything that was there.
//
// A parent that was chosen is remembered: choosing a folder once says
// where this user keeps their work.
func (c *Copies) destination(parent, name string) (root, dest string, err error) {
	if root = strings.TrimSpace(parent); root != "" {
		if root, err = filepath.Abs(root); err != nil {
			return "", "", core.Errorf(core.ErrInvalid, "%q is no folder on this computer", parent)
		}
		if err := c.store.setRoot(root); err != nil {
			return "", "", err
		}
	} else if root, err = c.store.root(); err != nil {
		return "", "", err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", "", core.Errorf(core.ErrUnavailable, "the folder %s couldn't be made: %v", root, err)
	}
	base := folderName(name)
	dest = filepath.Join(root, base)
	for i := 2; ; i++ {
		if _, err := os.Lstat(dest); errors.Is(err, fs.ErrNotExist) {
			return root, dest, nil
		}
		if i > 100 {
			return "", "", core.Errorf(core.ErrConflict, "%s has no free folder name left for %s", root, base)
		}
		dest = filepath.Join(root, fmt.Sprintf("%s-%d", base, i))
	}
}

// folderName turns a project's name into a folder's: lower case, with a
// dash for whatever is not a letter or a digit.
func folderName(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
			continue
		}
		dash = true
	}
	if b.Len() == 0 {
		return "workspace"
	}
	return b.String()
}

// Path is the folder of this device's copy of a workspace.
func (c *Copies) Path(src Source) (string, error) {
	rec, ok := c.store.get(src)
	if !ok {
		return "", core.Errorf(core.ErrNotFound, "this computer has no copy of that workspace")
	}
	return rec.LocalPath, nil
}

// Pull brings this device's copy up to date.
//
// It fetches first and then decides: after a fetch, how the two stand
// is a fact (two counts), so "both have changed" is reported as the
// ordinary thing it is, not as a fast-forward that failed.
func (c *Copies) Pull(ctx context.Context, src Source) (WorkspaceSync, error) {
	dir, err := c.Path(src)
	if err != nil {
		return WorkspaceSync{}, err
	}
	if _, err := run(ctx, dir, src.Token, 0, nil, "fetch", "--prune", "origin"); err != nil {
		return WorkspaceSync{}, syncError(err)
	}
	ahead, behind, ok := divergence(ctx, dir)
	switch {
	case !ok:
		// The branch follows nothing (someone rebuilt the remote by
		// hand). Let git judge; its error here is worth showing.
		if _, err := run(ctx, dir, src.Token, 0, nil, "pull", "--ff-only"); err != nil {
			return WorkspaceSync{}, syncError(err)
		}
		return WorkspaceSync{Status: SyncOK}, nil
	case ahead > 0 && behind > 0:
		return WorkspaceSync{Status: SyncDiverged}, nil
	case behind == 0:
		return WorkspaceSync{Status: SyncUpToDate}, nil
	}
	if _, err := run(ctx, dir, src.Token, 0, nil, "merge", "--ff-only", "@{upstream}"); err != nil {
		return WorkspaceSync{}, syncError(err)
	}
	return WorkspaceSync{Status: SyncOK}, nil
}

// Push sends this copy's work to the machine that holds the workspace.
// Edits not yet committed are committed first: "Send changes" means the
// files, not whatever happened to be committed already. The copy is
// BRUV's own vehicle; the server's folder is not rewritten by this.
//
// Two refusals are ordinary, and are outcomes: the server has commits
// of its own (diverged), or edits in its folder that are not committed
// (server_dirty), which is what stops a push from overwriting work
// typed straight onto the server.
func (c *Copies) Push(ctx context.Context, src Source) (WorkspaceSync, error) {
	dir, err := c.Path(src)
	if err != nil {
		return WorkspaceSync{}, err
	}
	if status, ok := query(ctx, dir, "status", "--porcelain"); ok && status != "" {
		if _, err := run(ctx, dir, src.Token, 0, asBRUV, "add", "-A"); err != nil {
			return WorkspaceSync{}, syncError(err)
		}
		if _, err := run(ctx, dir, src.Token, 0, asBRUV, "commit", "-m", c.commitMessage()); err != nil {
			return WorkspaceSync{}, syncError(err)
		}
	}
	if ahead, _, ok := divergence(ctx, dir); ok && ahead == 0 {
		return WorkspaceSync{Status: SyncUpToDate}, nil
	}
	_, err = run(ctx, dir, src.Token, 0, nil, "push")
	if err == nil {
		// The count of what is still to send is as of the last fetch.
		_, _ = run(ctx, dir, src.Token, 0, nil, "fetch", "origin")
		return WorkspaceSync{Status: SyncOK}, nil
	}
	switch why := err.Error(); {
	case containsAny(why, "fetch first", "non-fast-forward", "behind its remote"):
		return WorkspaceSync{Status: SyncDiverged}, nil
	case containsAny(why, "unstaged changes", "uncommitted changes", "denyCurrentBranch", "not up to date"):
		return WorkspaceSync{Status: SyncServerDirty}, nil
	}
	return WorkspaceSync{}, syncError(err)
}

// Merge combines the two sides once both have changed.
//
// A merge, not a rebase: a rebase rewrites commits the user has made.
// On a conflict the merge is undone and the files are named: BRUV has
// nowhere to resolve one, and a copy left full of conflict markers with
// no way to finish is worse than saying this one needs a person.
func (c *Copies) Merge(ctx context.Context, src Source) (WorkspaceSync, error) {
	dir, err := c.Path(src)
	if err != nil {
		return WorkspaceSync{}, err
	}
	if _, err := run(ctx, dir, src.Token, 0, nil, "fetch", "--prune", "origin"); err != nil {
		return WorkspaceSync{}, syncError(err)
	}
	_, mergeErr := run(ctx, dir, src.Token, 0, asBRUV, "merge", "--no-edit", "@{upstream}")
	if mergeErr == nil {
		return WorkspaceSync{Status: SyncOK}, nil
	}
	conflicts, _ := query(ctx, dir, "diff", "--name-only", "--diff-filter=U")
	if conflicts == "" {
		return WorkspaceSync{}, syncError(mergeErr) // a failure, not a conflict
	}
	if _, err := run(ctx, dir, src.Token, quickTimeout, nil, "merge", "--abort"); err != nil {
		return WorkspaceSync{}, core.Errorf(core.ErrInternal, "the merge failed and couldn't be undone: %v", err)
	}
	return WorkspaceSync{Status: SyncConflict, Detail: strings.Join(lines(conflicts), "\n")}, nil
}

// Forget drops BRUV's record of the copy. The folder and everything in
// it stay exactly where they are.
func (c *Copies) Forget(src Source) error {
	c.mu.Lock()
	delete(c.jobs, src.key())
	c.mu.Unlock()
	return c.store.forget(src)
}

// commitMessage names the commit a send makes of the copy's edits. The
// computer's name makes a history from several devices readable.
func (c *Copies) commitMessage() string {
	if host, err := c.device(); err == nil && host != "" {
		return "Changes from " + host
	}
	return "Changes sent from BRUV"
}

// syncError is git's refusal as something the window can show.
func syncError(err error) error {
	return core.Errorf(core.ErrUnavailable, "%v", err)
}

func containsAny(s string, parts ...string) bool {
	for _, part := range parts {
		if strings.Contains(s, part) {
			return true
		}
	}
	return false
}
