package workspace

import (
	"context"
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// An adapter knows one kind of folder: how to recognise it, and what to
// say about it in an index. It only ever reads.
type adapter struct {
	name string
	// score is how sure the adapter is that a tree (a List result, state
	// folders named) is its kind: 0 to 1.
	score func(tree []core.WorkspaceEntry) float64
	// describe fills in the index's summary, details and warnings. The
	// tree is already in it, state folders dropped.
	describe func(ctx context.Context, f *Folder, idx *core.WorkspaceIndex)
}

// The adapters' names, as workspace.json stores them.
const (
	AdapterPlain    = "plain-folder"
	AdapterGit      = "git-repo"
	AdapterObsidian = "obsidian-vault"
)

// adapters in the order ties go: an Obsidian vault kept in a git
// repository is a vault first.
var adapters = []adapter{
	{AdapterObsidian, rootDirScore(".obsidian", 0.95), describeObsidian},
	{AdapterGit, rootDirScore(".git", 0.9), describeGit},
	{AdapterPlain, func([]core.WorkspaceEntry) float64 { return 0.1 }, describePlain},
}

func rootDirScore(name string, score float64) func([]core.WorkspaceEntry) float64 {
	return func(tree []core.WorkspaceEntry) float64 {
		for _, e := range tree {
			if e.Path == name && e.IsDir {
				return score
			}
		}
		return 0
	}
}

// adapterNamed is the adapter stored under name, or the plain one: an
// index must not fail over a name this version doesn't know.
func adapterNamed(name string) adapter {
	for _, a := range adapters {
		if a.name == name {
			return a
		}
	}
	return adapters[len(adapters)-1]
}

// Detect names the kind of folder f is.
func Detect(ctx context.Context, f *Folder) (string, error) {
	tree, _, err := f.List(ctx)
	if err != nil {
		return "", err
	}
	best, bestScore := AdapterPlain, -1.0
	for _, a := range adapters {
		if score := a.score(tree); score > bestScore {
			best, bestScore = a.name, score
		}
	}
	return best, nil
}

// Index describes the folder as the named kind: its tree, and a summary
// a person or a model can read. The caller stamps whose it is and when.
func Index(ctx context.Context, f *Folder, adapterName string) (*core.WorkspaceIndex, error) {
	a := adapterNamed(adapterName)
	tree, truncated, err := f.List(ctx)
	if err != nil {
		return nil, err
	}
	idx := &core.WorkspaceIndex{Adapter: a.name, Details: map[string]string{}, Tree: withoutStateDirs(tree)}
	a.describe(ctx, f, idx)
	if truncated {
		idx.Warnings = append(idx.Warnings, fmt.Sprintf("tree truncated at %d entries", MaxIndexEntries))
	}
	return idx, nil
}

// withoutStateDirs drops the state folders from a tree. Never nil.
func withoutStateDirs(tree []core.WorkspaceEntry) []core.WorkspaceEntry {
	out := make([]core.WorkspaceEntry, 0, len(tree))
	for _, e := range tree {
		if top, _, _ := strings.Cut(e.Path, "/"); !isStateDir(top) {
			out = append(out, e)
		}
	}
	return out
}

// treeStats counts a tree's files and folders, and the files' bytes.
func treeStats(tree []core.WorkspaceEntry) (files, dirs int, bytes int64) {
	for _, e := range tree {
		if e.IsDir {
			dirs++
		} else {
			files++
			bytes += e.Size
		}
	}
	return
}

// HumanBytes is a size as a person reads it: "1.5 MB".
func HumanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

// extHistogram is the extensions holding the most bytes, largest first:
// "md (1.2 MB), png (300.0 KB)". A cheap answer to "what is in here".
func extHistogram(tree []core.WorkspaceEntry, top int) string {
	sizes := map[string]int64{}
	for _, e := range tree {
		if e.IsDir {
			continue
		}
		ext := strings.ToLower(strings.TrimPrefix(path.Ext(e.Path), "."))
		if ext == "" {
			ext = "(none)"
		}
		sizes[ext] += e.Size
	}
	exts := make([]string, 0, len(sizes))
	for ext := range sizes {
		exts = append(exts, ext)
	}
	sort.Slice(exts, func(i, j int) bool {
		if sizes[exts[i]] != sizes[exts[j]] {
			return sizes[exts[i]] > sizes[exts[j]]
		}
		return exts[i] < exts[j]
	})
	if len(exts) > top {
		exts = exts[:top]
	}
	for i, ext := range exts {
		exts[i] = fmt.Sprintf("%s (%s)", ext, HumanBytes(sizes[ext]))
	}
	return strings.Join(exts, ", ")
}
