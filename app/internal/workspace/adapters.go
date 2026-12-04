package workspace

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// ---- plain folder ----------------------------------------------------------

// describePlain is the fallback: counts, sizes, file types and the first
// line of a README.
func describePlain(_ context.Context, f *Folder, idx *core.WorkspaceIndex) {
	files, dirs, size := treeStats(idx.Tree)
	idx.Details["types"] = extHistogram(idx.Tree, 5)
	idx.Summary = fmt.Sprintf("Folder with %d files in %d folders (%s).", files, dirs, HumanBytes(size))
	for _, e := range idx.Tree {
		if e.IsDir || !isReadme(e.Path) {
			continue
		}
		if raw, err := f.Read(e.Path, 64<<10); err == nil {
			if first := firstProseLine(string(raw)); first != "" {
				idx.Summary += " README: " + first
			}
		}
		return
	}
}

func isReadme(path string) bool {
	for _, name := range []string{"README.md", "README.txt", "README"} {
		if strings.EqualFold(path, name) {
			return true
		}
	}
	return false
}

// firstProseLine is the first line that isn't blank or a heading (which
// mostly repeats the folder's name), cut to fit a summary.
func firstProseLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if runes := []rune(line); len(runes) > 200 {
			line = string(runes[:200]) + "…"
		}
		return line
	}
	return ""
}

// ---- git repository --------------------------------------------------------

// describeGit adds the branch, the remote, whether the tree is clean and
// the latest commits. Without a git binary it says so and gives the
// counts alone.
func describeGit(ctx context.Context, f *Folder, idx *core.WorkspaceIndex) {
	files, _, size := treeStats(idx.Tree)
	idx.Details["languages"] = extHistogram(idx.Tree, 5)
	idx.Summary = fmt.Sprintf("Git repository with %d files (%s).", files, HumanBytes(size))
	if !GitAvailable() {
		idx.Warnings = append(idx.Warnings, "git binary not found — branch/commit details unavailable")
		return
	}
	if branch, ok := gitQuery(ctx, f.dir, "branch", "--show-current"); ok && branch != "" {
		idx.Details["branch"] = branch
		idx.Summary += " Branch: " + branch + "."
	}
	if remote, ok := gitQuery(ctx, f.dir, "remote", "get-url", "origin"); ok && remote != "" {
		idx.Details["remote"] = remote
	}
	if status, ok := gitQuery(ctx, f.dir, "status", "--porcelain"); ok {
		if n := countLines(status); n == 0 {
			idx.Details["status"] = "clean"
			idx.Summary += " Working tree clean."
		} else {
			idx.Details["status"] = fmt.Sprintf("dirty (%d paths)", n)
			idx.Summary += fmt.Sprintf(" %d uncommitted paths.", n)
		}
	}
	if log, ok := gitQuery(ctx, f.dir, "log", "--pretty=format:%h %s", "-n", "5"); ok && log != "" {
		idx.Details["recent_commits"] = log
	}
}

func countLines(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}

// ---- Obsidian vault --------------------------------------------------------

// inlineTag matches an Obsidian tag: "#tag" and "#a/b", not "# heading".
var inlineTag = regexp.MustCompile(`(?:^|\s)#([A-Za-z0-9_][A-Za-z0-9_/-]*)`)

// The tag scan is bounded: enough for a summary, cheap on a big vault.
const (
	tagScanMaxFiles = 200
	tagScanMaxBytes = 256 << 10
	tagsListed      = 15
)

// describeObsidian counts the notes and gathers their tags.
func describeObsidian(_ context.Context, f *Folder, idx *core.WorkspaceIndex) {
	notes, scanned := 0, 0
	tags := map[string]bool{}
	for _, e := range idx.Tree {
		if e.IsDir || e.Symlink || !strings.HasSuffix(strings.ToLower(e.Path), ".md") {
			continue
		}
		notes++
		if scanned >= tagScanMaxFiles || e.Size > tagScanMaxBytes {
			continue
		}
		scanned++
		raw, err := f.Read(e.Path, tagScanMaxBytes)
		if err != nil {
			continue
		}
		for _, m := range inlineTag.FindAllStringSubmatch(string(raw), -1) {
			tags[m[1]] = true
		}
	}
	_, dirs, _ := treeStats(idx.Tree)
	idx.Details["notes"] = fmt.Sprintf("%d", notes)
	idx.Summary = fmt.Sprintf("Obsidian vault with %d notes in %d folders.", notes, dirs)
	if len(tags) > 0 {
		sorted := make([]string, 0, len(tags))
		for tag := range tags {
			sorted = append(sorted, tag)
		}
		sort.Strings(sorted)
		if len(sorted) > tagsListed {
			sorted = sorted[:tagsListed]
		}
		idx.Details["tags"] = strings.Join(sorted, ", ")
		idx.Summary += fmt.Sprintf(" %d distinct tags.", len(tags))
	}
	if scanned == tagScanMaxFiles {
		idx.Warnings = append(idx.Warnings, fmt.Sprintf("tag scan sampled the first %d notes", tagScanMaxFiles))
	}
}
