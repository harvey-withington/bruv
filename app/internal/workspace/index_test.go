package workspace

import (
	"context"
	"slices"
	"strings"
	"testing"
)

func index(t *testing.T, root string) (adapter string, summary string, details map[string]string, tree []string, warnings []string) {
	t.Helper()
	f := open(t, root)
	adapter, err := Detect(context.Background(), f)
	if err != nil {
		t.Fatal(err)
	}
	idx, err := Index(context.Background(), f, adapter)
	if err != nil {
		t.Fatal(err)
	}
	if idx.Adapter != adapter || idx.Tree == nil {
		t.Fatalf("index = %+v", idx)
	}
	return adapter, idx.Summary, idx.Details, paths(idx.Tree), idx.Warnings
}

func TestAPlainFolderIsCountedAndItsReadmeQuoted(t *testing.T) {
	root := tree(t, map[string]string{
		"readme.MD":    "# Title\n\nThe first line of prose.\nMore.",
		"notes/a.md":   strings.Repeat("x", 2048),
		"notes/b.txt":  "tiny",
		"image.png":    strings.Repeat("p", 4096),
		"no-extension": "?",
	})
	adapter, summary, details, files, _ := index(t, root)
	if adapter != AdapterPlain {
		t.Fatalf("adapter = %q", adapter)
	}
	if want := "Folder with 5 files in 1 folders (6.0 KB). README: The first line of prose."; summary != want {
		t.Errorf("summary = %q, want %q", summary, want)
	}
	if want := "png (4.0 KB), md (2.0 KB), txt (4 B), (none) (1 B)"; details["types"] != want {
		t.Errorf("types = %q, want %q", details["types"], want)
	}
	if len(files) != 6 {
		t.Errorf("tree = %v", files)
	}
}

func TestAnObsidianVaultIsRecognisedEvenInsideAGitRepository(t *testing.T) {
	root := tree(t, map[string]string{
		".obsidian/app.json": "{}",
		".git/HEAD":          "ref: refs/heads/main",
		"Daily/today.md":     "# Heading\nwork on #project/alpha and #ideas\n",
		"Inbox.md":           "#ideas again, not a#tag",
		"attachment.png":     "",
	})
	adapter, summary, details, files, _ := index(t, root)
	if adapter != AdapterObsidian {
		t.Fatalf("adapter = %q", adapter)
	}
	if want := "Obsidian vault with 2 notes in 1 folders. 2 distinct tags."; summary != want {
		t.Errorf("summary = %q, want %q", summary, want)
	}
	if details["notes"] != "2" || details["tags"] != "ideas, project/alpha" {
		t.Errorf("details = %v", details)
	}
	if want := []string{"Daily/", "Daily/today.md", "Inbox.md", "attachment.png"}; !slices.Equal(files, want) {
		t.Errorf("tree = %v, want %v (state folders dropped)", files, want)
	}
}

func TestAGitRepositoryReportsItsBranchAndState(t *testing.T) {
	needGit(t)
	root := tree(t, map[string]string{"main.go": "package main\n", "docs/a.md": "a"})
	git(t, root, "init", "-b", "trunk")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-m", "First")

	adapter, summary, details, files, _ := index(t, root)
	if adapter != AdapterGit {
		t.Fatalf("adapter = %q", adapter)
	}
	if !strings.HasPrefix(summary, "Git repository with 2 files (") || !strings.HasSuffix(summary, " Branch: trunk. Working tree clean.") {
		t.Errorf("summary = %q", summary)
	}
	if details["branch"] != "trunk" || details["status"] != "clean" || !strings.HasSuffix(details["recent_commits"], " First") {
		t.Errorf("details = %v", details)
	}
	if want := []string{"docs/", "docs/a.md", "main.go"}; !slices.Equal(files, want) {
		t.Errorf("tree = %v, want %v", files, want)
	}

	write(t, root, map[string]string{"new.txt": "", "main.go": "package main // edited\n"})
	_, summary, details, _, _ = index(t, root)
	if details["status"] != "dirty (2 paths)" || !strings.HasSuffix(summary, " 2 uncommitted paths.") {
		t.Errorf("after edits: %q, %v", summary, details)
	}
}

func TestAnUnknownAdapterIndexesAsAPlainFolder(t *testing.T) {
	idx, err := Index(context.Background(), open(t, tree(t, map[string]string{"a": ""})), "from-the-future")
	if err != nil || idx.Adapter != AdapterPlain {
		t.Errorf("index = %+v, %v", idx, err)
	}
}

func TestHumanBytes(t *testing.T) {
	for n, want := range map[int64]string{0: "0 B", 1023: "1023 B", 1024: "1.0 KB", 1536: "1.5 KB", 5 << 20: "5.0 MB", 3 << 30: "3.0 GB"} {
		if got := HumanBytes(n); got != want {
			t.Errorf("HumanBytes(%d) = %q, want %q", n, got, want)
		}
	}
}
