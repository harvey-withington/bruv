package workspace

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// BRUV uses the machine's own git binary, as 1.0 did: it is what serves
// a published workspace (upload-pack and receive-pack are the server
// half of the protocol), so a library would not spare the need for it.

const (
	// gitQueryTimeout bounds a question whose answer is optional.
	gitQueryTimeout = 5 * time.Second
	// gitCmdTimeout bounds an ordinary command.
	gitCmdTimeout = 15 * time.Second
	// gitInitTimeout bounds the first commit of a folder, which for a
	// large one is rightly slow.
	gitInitTimeout = 30 * time.Minute
)

// asBRUV is the identity BRUV's own commits carry. It is passed with
// each command, so the machine's git config is neither needed nor
// touched; signing is off because a service has no key to sign with.
var asBRUV = []string{"-c", "user.name=BRUV", "-c", "user.email=bruv@localhost", "-c", "commit.gpgsign=false"}

// GitCommand is git run in dir. It is exported for the package that runs
// git on this device's copies of a workspace.
//
// safe.directory: BRUV as a service often runs as another user than the
// folder's owner, and git refuses a repository someone else owns. The
// exception lasts for this one process and is written nowhere. It is
// `*` rather than the path because git compares the path's spelling
// (slashes, case) on Windows; the command only ever runs in the folder
// the workspace's record names.
func GitCommand(ctx context.Context, dir string, config []string, args ...string) *exec.Cmd {
	full := append([]string{"-C", dir, "-c", "safe.directory=*"}, config...)
	cmd := exec.CommandContext(ctx, "git", append(full, args...)...)
	hideWindow(cmd)
	return cmd
}

// gitQuery asks git something whose answer is optional: ok is false on
// any failure, and the caller goes without.
func gitQuery(ctx context.Context, dir string, args ...string) (string, bool) {
	ctx, cancel := context.WithTimeout(ctx, gitQueryTimeout)
	defer cancel()
	out, err := GitCommand(ctx, dir, nil, args...).Output()
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(out)), true
}

// gitRun runs a git command that has to work, and says why when it did
// not: the error reaches the user as the reason their workspace was not
// published.
func gitRun(ctx context.Context, dir string, timeout time.Duration, config []string, args ...string) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := GitCommand(ctx, dir, config, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if _, err := cmd.Output(); err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = err.Error()
		}
		if ctx.Err() == context.DeadlineExceeded {
			detail = fmt.Sprintf("timed out after %s (%s)", timeout, detail)
		}
		return fmt.Errorf("git %s: %s", args[0], firstLine(detail))
	}
	return nil
}

// firstLine keeps a many-line git error short enough to show.
func firstLine(s string) string {
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}

// GitAvailable reports whether this machine has a git binary.
func GitAvailable() bool {
	_, err := exec.LookPath("git")
	return err == nil
}
