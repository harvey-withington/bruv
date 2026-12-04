package workspace

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func paths(entries []core.WorkspaceEntry) []string {
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.Path
		if e.IsDir {
			out[i] += "/"
		}
		if e.Symlink {
			out[i] += "@"
		}
	}
	return out
}

func TestListWalksTheTreeAndLeavesOutWhatIsIgnored(t *testing.T) {
	root := tree(t, map[string]string{
		"README.md":           "hello",
		"src/main.go":         "package main",
		"node_modules/x/y.js": "junk",
		"dist/keep.txt":       "kept",
		"dist/out.bin":        "junk",
		"debug.log":           "junk",
		".DS_Store":           "junk",
		"sub/Thumbs.db":       "junk",
		".git/config":         "state",
		".git/objects/ab/cd":  "state",
		".gitignore":          "node_modules/\ndist/\n*.log\n",
		".bruvignore":         "!dist/\ndist/out.bin\n",
	})
	entries, truncated, err := open(t, root).List(context.Background())
	if err != nil || truncated {
		t.Fatal(err, truncated)
	}
	want := []string{".bruvignore", ".git/", ".gitignore", "README.md", "dist/", "dist/keep.txt", "src/", "src/main.go", "sub/"}
	if got := paths(entries); !slices.Equal(got, want) {
		t.Errorf("List =\n%v\nwant\n%v", got, want)
	}
	for _, e := range entries {
		if e.Path == "README.md" && e.Size != 5 {
			t.Errorf("README.md size = %d", e.Size)
		}
	}
}

func TestListDirReadsOneLevel(t *testing.T) {
	root := tree(t, map[string]string{
		"a.txt":        "1",
		"docs/b.txt":   "22",
		"docs/deep/c":  "",
		"docs/skip.me": "",
		".git/HEAD":    "",
		".obsidian/x":  "",
		"desktop.ini":  "",
		".gitignore":   "skip.me\n",
		"empty/":       "",
	})
	f := open(t, root)
	for rel, want := range map[string][]string{
		"":          {".gitignore", "a.txt", "docs/", "empty/"},
		".":         {".gitignore", "a.txt", "docs/", "empty/"},
		"docs":      {"docs/b.txt", "docs/deep/"},
		"docs/":     {"docs/b.txt", "docs/deep/"},
		`docs\deep`: {"docs/deep/c"},
		"empty":     {},
	} {
		got, err := f.ListDir(context.Background(), rel)
		if err != nil || got == nil || !slices.Equal(paths(got), want) {
			t.Errorf("ListDir(%q) = %v, %v; want %v", rel, paths(got), err, want)
		}
	}
	if _, err := f.ListDir(context.Background(), "../"); !errors.Is(err, ErrPathEscapes) {
		t.Errorf("ListDir(../) err = %v", err)
	}
	if _, err := f.ListDir(context.Background(), "nope"); err == nil {
		t.Error("ListDir of a missing folder worked")
	}
}

// A link is named and never followed: not by the walk, and not by a
// listing or a read that names a path through it.
func TestLinksAreNamedAndNeverFollowedOut(t *testing.T) {
	root := tree(t, map[string]string{"in.txt": "in"})
	outside := tree(t, map[string]string{"secret.txt": "out"})
	link(t, outside, filepath.Join(root, "out"))
	f := open(t, root)

	entries, _, err := f.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got, want := paths(entries), []string{"in.txt", "out@"}; !slices.Equal(got, want) {
		t.Errorf("List = %v, want %v", got, want)
	}
	level, err := f.ListDir(context.Background(), "")
	if err != nil || !slices.Equal(paths(level), []string{"in.txt", "out@"}) {
		t.Errorf("ListDir = %v, %v", paths(level), err)
	}
	if got, err := f.ListDir(context.Background(), "out"); !errors.Is(err, ErrPathEscapes) {
		t.Errorf("ListDir through the link = %v, %v", paths(got), err)
	}
	if got, err := f.Read("out/secret.txt", 0); !errors.Is(err, ErrPathEscapes) {
		t.Errorf("Read through the link = %q, %v", got, err)
	}
}

func TestReadRefusesFoldersAndLargeFiles(t *testing.T) {
	root := tree(t, map[string]string{"a.txt": "0123456789", "dir/": ""})
	f := open(t, root)
	if got, err := f.Read("a.txt", 10); err != nil || string(got) != "0123456789" {
		t.Errorf("Read = %q, %v", got, err)
	}
	if _, err := f.Read("a.txt", 9); err == nil || !strings.Contains(err.Error(), "limit 9") {
		t.Errorf("over the limit: %v", err)
	}
	if _, err := f.Read("dir", 0); err == nil {
		t.Error("read a folder")
	}
	if _, err := f.Read("../a.txt", 0); !errors.Is(err, ErrPathEscapes) {
		t.Errorf("err = %v", err)
	}
}

func TestListIsCutAtTheLimit(t *testing.T) {
	if testing.Short() {
		t.Skip("writes 20,001 files")
	}
	files := map[string]string{}
	for i := range MaxIndexEntries + 1 {
		files[fmt.Sprintf("f%05d", i)] = ""
	}
	entries, truncated, err := open(t, tree(t, files)).List(context.Background())
	if err != nil || !truncated || len(entries) != MaxIndexEntries {
		t.Errorf("List = %d entries, truncated %v, %v", len(entries), truncated, err)
	}
}

func TestOpenFolderRefusesWhatIsNotAFolder(t *testing.T) {
	root := tree(t, map[string]string{"a.txt": ""})
	if _, err := OpenFolder(filepath.Join(root, "a.txt")); err == nil {
		t.Error("opened a file as a folder")
	}
	if _, err := OpenFolder(filepath.Join(root, "missing")); err == nil {
		t.Error("opened a folder that isn't there")
	}
}
