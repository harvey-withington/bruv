package workspace

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Publishing: the machine that holds a workspace's files makes the
// folder a git repository and serves it over the BRUV connection, so
// another device clones a real working copy with the token it already
// has. No file travels through an API call; git's own protocol moves it.

// WorkspacePublishReport says what publishing a folder would involve, before
// anything is written.
type WorkspacePublishReport struct {
	// Path is the folder on the machine holding it, so the user can see
	// that machine is looking where they think.
	Path string `json:"path"`
	// GitAvailable is false when that machine has no git: publishing is
	// then impossible, and nothing below is filled in.
	GitAvailable bool   `json:"git_available"`
	GitVersion   string `json:"git_version,omitempty"`
	// State and Error are the workspace's publishing state as recorded.
	State string `json:"state"`
	Error string `json:"error,omitempty"`

	// IsRepo is true when the folder is already a git repository:
	// publishing then only configures it, and never rewrites history.
	IsRepo     bool   `json:"is_repo"`
	HasCommits bool   `json:"has_commits"`
	Branch     string `json:"branch,omitempty"`
	// UncommittedPaths counts work in an existing repository that is not
	// committed. A clone gets committed work only.
	UncommittedPaths int `json:"uncommitted_paths"`
	// EnclosingRepo is set when the folder is only part of a larger
	// repository, which is its root. Such a folder can't be published.
	EnclosingRepo string `json:"enclosing_repo,omitempty"`

	// HasGitignore says whether the folder states what to leave out.
	// Without one a first commit takes everything.
	HasGitignore bool `json:"has_gitignore"`
	// Files and Bytes estimate a first commit, by the ignore files.
	// Truncated means the folder is larger than was counted.
	Files     int   `json:"files"`
	Bytes     int64 `json:"bytes"`
	Truncated bool  `json:"truncated"`
}

// repoAt says whether dir is the root of a git repository (own), or
// lies inside one rooted elsewhere (enclosing is that root).
func repoAt(ctx context.Context, dir string) (own bool, enclosing string) {
	top, ok := gitQuery(ctx, dir, "rev-parse", "--show-toplevel")
	if !ok || top == "" {
		return false, ""
	}
	topInfo, err := os.Stat(filepath.FromSlash(top))
	if err != nil {
		return false, ""
	}
	if dirInfo, err := os.Stat(dir); err == nil && os.SameFile(topInfo, dirInfo) {
		return true, ""
	}
	return false, filepath.FromSlash(top)
}

// Inspect reports on publishing f. It writes nothing.
func Inspect(ctx context.Context, f *Folder) (*WorkspacePublishReport, error) {
	rep := &WorkspacePublishReport{Path: f.dir}
	version, ok := gitQuery(ctx, f.dir, "version")
	if !ok {
		return rep, nil
	}
	rep.GitAvailable = true
	rep.GitVersion = strings.TrimPrefix(version, "git version ")

	rep.IsRepo, rep.EnclosingRepo = repoAt(ctx, f.dir)
	if rep.IsRepo {
		_, rep.HasCommits = gitQuery(ctx, f.dir, "rev-parse", "--verify", "HEAD")
		rep.Branch, _ = gitQuery(ctx, f.dir, "branch", "--show-current")
		if status, ok := gitQuery(ctx, f.dir, "status", "--porcelain"); ok {
			rep.UncommittedPaths = countLines(status)
		}
	}
	if _, err := os.Stat(filepath.Join(f.dir, gitIgnoreFile)); err == nil {
		rep.HasGitignore = true
	}
	// The listing honours .gitignore, so this is what git would stage;
	// .bruvignore can only make the estimate smaller than the truth.
	tree, truncated, err := f.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("scan workspace folder: %w", err)
	}
	rep.Truncated = truncated
	for _, e := range withoutStateDirs(tree) {
		if !e.IsDir {
			rep.Files++
			rep.Bytes += e.Size
		}
	}
	return rep, nil
}

// Prepare makes dir something that can be cloned and pushed to, and
// returns the branch to track and whether it created the repository.
//
// A repository that exists keeps its history: all that is added is a
// first commit if it has none, and the setting that accepts pushes. A
// folder that is not a repository becomes one, everything committed.
func Prepare(ctx context.Context, dir string) (branch string, created bool, err error) {
	own, enclosing := repoAt(ctx, dir)
	if enclosing != "" {
		return "", false, fmt.Errorf("this folder is part of the git repository at %s; publish a workspace on that folder instead", enclosing)
	}
	if !own {
		created = true
		// -b needs git 2.28; an older git names the branch itself.
		if gitRun(ctx, dir, gitCmdTimeout, nil, "init", "-b", "main") != nil {
			if err := gitRun(ctx, dir, gitCmdTimeout, nil, "init"); err != nil {
				return "", false, err
			}
		}
	}
	if _, hasCommits := gitQuery(ctx, dir, "rev-parse", "--verify", "HEAD"); !hasCommits {
		// A repository with no commit can't usefully be cloned. This is
		// the one time BRUV commits unasked.
		if err := gitRun(ctx, dir, gitInitTimeout, asBRUV, "add", "-A"); err != nil {
			return "", created, err
		}
		if err := gitRun(ctx, dir, gitInitTimeout, asBRUV, "commit", "-m", "Initial commit (published by BRUV)", "--allow-empty"); err != nil {
			return "", created, err
		}
	}
	// A repository refuses a push to the branch it has checked out.
	// updateInstead takes it and moves the files along, but only when
	// they are clean: work done on this machine is never overwritten.
	if err := gitRun(ctx, dir, gitCmdTimeout, nil, "config", "receive.denyCurrentBranch", "updateInstead"); err != nil {
		return "", created, err
	}
	if branch, _ = gitQuery(ctx, dir, "branch", "--show-current"); branch == "" {
		branch = "main"
	}
	return branch, created, nil
}

// Commit commits the given paths (slash, relative to dir) as BRUV, and
// nothing else: work of the user's own elsewhere in the tree stays as it
// was. A path git ignores is skipped. Nothing to commit is not an error.
//
// A published workspace takes pushes only while its files are clean, so
// what BRUV itself writes there is committed at once; otherwise BRUV's
// own edit would lock out BRUV's own clone.
func Commit(ctx context.Context, dir string, rels []string, message string) error {
	var paths []string
	for _, rel := range rels {
		if rel == "" || rel == "." {
			continue
		}
		if _, ignored := gitQuery(ctx, dir, "check-ignore", "-q", "--", rel); !ignored {
			paths = append(paths, rel)
		}
	}
	if len(paths) == 0 {
		return nil
	}
	if err := gitRun(ctx, dir, gitCmdTimeout, asBRUV, append([]string{"add", "-A", "--"}, paths...)...); err != nil {
		return err
	}
	if _, unchanged := gitQuery(ctx, dir, append([]string{"diff", "--cached", "--quiet", "--"}, paths...)...); unchanged {
		return nil // exit 0: nothing staged for these paths
	}
	return gitRun(ctx, dir, gitCmdTimeout, asBRUV, append([]string{"commit", "-q", "-m", message, "--"}, paths...)...)
}

// PackServices are the two halves of git's smart protocol that are
// served: fetching and pushing. Nothing else is reachable.
var PackServices = map[string]bool{"git-upload-pack": true, "git-receive-pack": true}

// gitProtocol is what a client may put in the Git-Protocol header
// ("version=2"): it becomes an environment variable of the child.
var gitProtocol = regexp.MustCompile(`^[a-z0-9=:.-]{1,64}$`)

// PackCommand is the git process that serves one request of the smart
// protocol for the repository in dir. advertise asks for the list of
// refs that opens every clone, fetch and push. protocol is the client's
// Git-Protocol header, passed on so a client that asks for version 2
// gets it.
func PackCommand(ctx context.Context, dir, service, protocol string, advertise bool) (*exec.Cmd, error) {
	if !PackServices[service] {
		return nil, fmt.Errorf("%q is not a git service", service)
	}
	args := []string{"-c", "safe.directory=*", strings.TrimPrefix(service, "git-"), "--stateless-rpc"}
	if advertise {
		args = append(args, "--advertise-refs")
	}
	cmd := exec.CommandContext(ctx, "git", append(args, dir)...)
	cmd.Dir = dir
	hideWindow(cmd)
	if gitProtocol.MatchString(protocol) {
		cmd.Env = append(cmd.Environ(), "GIT_PROTOCOL="+protocol)
	}
	return cmd, nil
}
