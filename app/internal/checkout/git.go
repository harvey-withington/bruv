package checkout

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/workspace"
)

// quickTimeout bounds a command that touches only this device. A clone,
// a fetch and a push get none: they are as slow as the work is large.
const quickTimeout = 15 * time.Second

// asBRUV is who a commit made here is by, so a device with no git
// identity of its own can still commit and merge.
var asBRUV = []string{"-c", "user.name=BRUV", "-c", "user.email=bruv@localhost", "-c", "commit.gpgsign=false"}

// auth carries the device's token in a header, not in the address: the
// token is then never in .git/config, and a device paired again keeps
// working because each command is given the token of the day.
//
// Credential helpers are turned off. The server answers a token it does
// not know with a Basic challenge, and a helper seeing one would open a
// system dialog behind the app, leaving a clone that never ends and
// never says why.
func auth(token string) []string {
	config := []string{"-c", "credential.helper="}
	if token != "" {
		config = append(config, "-c", "http.extraHeader=Authorization: Bearer "+token)
	}
	return config
}

// command is git run in dir against the server, never stopping to ask
// for a password in a terminal nobody is looking at.
func command(ctx context.Context, dir, token string, config []string, args ...string) *exec.Cmd {
	cmd := workspace.GitCommand(ctx, dir, append(auth(token), config...), args...)
	cmd.Env = append(cmd.Environ(), "GIT_TERMINAL_PROMPT=0")
	return cmd
}

// run runs a git command that has to work and returns what it printed.
// Its error is the one sentence of git's that says why.
func run(ctx context.Context, dir, token string, timeout time.Duration, config []string, args ...string) (string, error) {
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	cmd := command(ctx, dir, token, config, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = strings.TrimSpace(string(out))
		}
		if detail == "" {
			detail = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", args[0], reason(detail))
	}
	return strings.TrimSpace(string(out)), nil
}

// query asks git something whose answer is optional: ok is false on any
// failure. A copy the user has been working in with their own git (mid
// rebase, no upstream) is still theirs, and is shown, not refused.
func query(ctx context.Context, dir string, args ...string) (string, bool) {
	ctx, cancel := context.WithTimeout(ctx, quickTimeout)
	defer cancel()
	out, err := workspace.GitCommand(ctx, dir, nil, args...).Output()
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(out)), true
}

// divergence counts the commits each side has that the other has not,
// as of the last fetch. ok is false when the branch follows nothing.
func divergence(ctx context.Context, dir string) (ahead, behind int, ok bool) {
	counts, ok := query(ctx, dir, "rev-list", "--left-right", "--count", "@{upstream}...HEAD")
	if !ok {
		return 0, 0, false
	}
	fields := strings.Fields(counts)
	if len(fields) != 2 {
		return 0, 0, false
	}
	behind, _ = strconv.Atoi(fields[0])
	ahead, _ = strconv.Atoi(fields[1])
	return ahead, behind, true
}

// progressLine is a counter git writes while it transfers.
var progressLine = regexp.MustCompile(`^(Receiving objects|Resolving deltas|Counting objects|Compressing objects|Updating files):`)

// clone clones remote into dest (which must not exist, inside parent,
// which must), passing on git's progress, and returns the branch it
// checked out.
func clone(ctx context.Context, remote, token, parent, dest string, progress func(string)) (string, error) {
	cmd := command(ctx, parent, token, nil, "clone", "--progress", remote, dest)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	// Progress goes to stderr, and so does whatever git ends on when it fails.
	last := scanProgress(stderr, progress)
	if err := cmd.Wait(); err != nil {
		if last != "" {
			return "", fmt.Errorf("%s", reason(last))
		}
		return "", err
	}
	branch, _ := query(ctx, dest, "branch", "--show-current")
	return branch, nil
}

// scanProgress reads git's stderr, passing on its counters, and returns
// everything else it said: the reason, if it failed.
func scanProgress(r io.Reader, progress func(string)) string {
	scanner := bufio.NewScanner(r)
	scanner.Split(scanLines)
	var rest []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if progressLine.MatchString(line) {
			progress(line)
			continue
		}
		rest = append(rest, line)
	}
	return strings.Join(rest, "\n")
}

// scanLines splits at a carriage return as well as a newline: git
// rewrites its counters in place, and split at newlines alone they
// would arrive as one enormous line when the transfer is over.
func scanLines(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if i := bytes.IndexAny(data, "\r\n"); i >= 0 {
		return i + 1, data[:i], nil
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}

func lines(out string) []string {
	return strings.FieldsFunc(out, func(r rune) bool { return r == '\n' || r == '\r' })
}

// reason is the one useful sentence of a git failure.
//
// The last line is the wrong one where it matters most: a refused push
// gives its reason in the line starting "!", then five lines of hints
// about a manual page. In order: that line's reason in brackets, then
// "fatal:", then "error:" (but not "failed to push some refs", which
// only restates the exit code), then the first line that isn't noise.
func reason(out string) string {
	var rejected, fatal, failure, first string
	for _, raw := range lines(out) {
		line := strings.TrimSpace(raw)
		switch {
		case line == "",
			strings.HasPrefix(line, "hint:"),
			strings.HasPrefix(strings.ToLower(line), "warning:"),
			strings.HasPrefix(line, "Cloning into"),
			strings.HasPrefix(line, "To "): // the address, said back
			continue
		case rejected == "" && strings.Contains(line, "! [") && strings.Contains(line, "rejected]"):
			rejected = bracketed(line)
		case fatal == "" && strings.HasPrefix(line, "fatal:"):
			fatal = strings.TrimSpace(strings.TrimPrefix(line, "fatal:"))
		case strings.HasPrefix(line, "error:"):
			detail := strings.TrimSpace(strings.TrimPrefix(line, "error:"))
			if failure == "" && !strings.HasPrefix(detail, "failed to push some refs") {
				failure = detail
			}
		case first == "":
			first = line
		}
	}
	for _, candidate := range []string{rejected, fatal, failure, first} {
		if candidate != "" {
			return candidate
		}
	}
	return strings.TrimSpace(out)
}

// bracketed is the text in the last (…) of a line git refused a push
// with: "! [remote rejected] main -> main (Working directory has
// unstaged changes)". Without brackets it is the whole line.
func bracketed(line string) string {
	open, closed := strings.LastIndex(line, "("), strings.LastIndex(line, ")")
	if open >= 0 && closed > open {
		return strings.TrimSpace(line[open+1 : closed])
	}
	return line
}
