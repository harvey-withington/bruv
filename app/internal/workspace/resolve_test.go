package workspace

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestResolveAllowsWhatIsInside(t *testing.T) {
	root := tree(t, map[string]string{"a/b.txt": "x"})
	for rel, want := range map[string]string{
		"":              root,
		".":             root,
		"a/b.txt":       filepath.Join(root, "a", "b.txt"),
		`a\b.txt`:       filepath.Join(root, "a", "b.txt"),
		"a/../a/b.txt":  filepath.Join(root, "a", "b.txt"),
		"a/./b.txt":     filepath.Join(root, "a", "b.txt"),
		"new/deep/file": filepath.Join(root, "new", "deep", "file"),
		"a/":            filepath.Join(root, "a"),
		"..a/b":         filepath.Join(root, "..a", "b"),
	} {
		got, err := Resolve(root, rel)
		if err != nil || got != want {
			t.Errorf("Resolve(%q) = %q, %v; want %q", rel, got, err, want)
		}
	}
}

func TestResolveRefusesEveryWayOut(t *testing.T) {
	root := tree(t, map[string]string{"a/b.txt": "x"})
	outside := filepath.Dir(root)
	escapes := []string{
		"..", "../", "../x", "a/../..", "a/../../x", `..\x`, `a\..\..\x`,
		"/etc/passwd", `\Windows\system.ini`, "//server/share/x", `\\server\share\x`,
		outside, filepath.Join(root, "a", "b.txt"), // absolute, even when inside
		"a/b.txt\x00.png",
	}
	if runtime.GOOS == "windows" {
		escapes = append(escapes,
			`C:\Windows\system.ini`, "C:/Windows/system.ini", "C:x", "c:", `a\..\C:\x`,
			`\\?\C:\Windows`, `//?/C:/Windows`, `\\.\C:\x`,
			"a/b.txt:stream", "a:b", // an alternate data stream
			"NUL", "a/CON", "com1", // device names
		)
	}
	for _, rel := range escapes {
		got, err := Resolve(root, rel)
		if !errors.Is(err, ErrPathEscapes) {
			t.Errorf("Resolve(%q) = %q, %v; want ErrPathEscapes", rel, got, err)
		}
	}
}

func TestResolveRefusesALinkThatLeavesTheRoot(t *testing.T) {
	root := tree(t, map[string]string{"inside/file.txt": "in"})
	outside := tree(t, map[string]string{"secret.txt": "out", "dir/deep.txt": "out"})
	link(t, outside, filepath.Join(root, "out"))
	link(t, filepath.Join(root, "inside"), filepath.Join(root, "alias"))

	for _, rel := range []string{"out", "out/secret.txt", "out/dir/deep.txt", "out/not-there-yet.txt", "out/new/folder", "alias/../out/secret.txt"} {
		if got, err := Resolve(root, rel); !errors.Is(err, ErrPathEscapes) {
			t.Errorf("Resolve(%q) = %q, %v; want ErrPathEscapes", rel, got, err)
		}
	}
	// A link that stays inside is followed.
	if got, err := Resolve(root, "alias/file.txt"); err != nil || got != filepath.Join(root, "alias", "file.txt") {
		t.Errorf("Resolve through an inside link = %q, %v", got, err)
	}
}

func TestResolveRefusesAFileLinkThatLeavesTheRoot(t *testing.T) {
	root := tree(t, nil)
	outside := tree(t, map[string]string{"secret.txt": "out"})
	if err := os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(root, "leak.txt")); err != nil {
		t.Skipf("this machine can't make symlinks: %v", err)
	}
	if err := os.Symlink(filepath.Join(outside, "nowhere.txt"), filepath.Join(root, "dangling.txt")); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"leak.txt", "dangling.txt"} {
		if got, err := Resolve(root, rel); !errors.Is(err, ErrPathEscapes) {
			t.Errorf("Resolve(%q) = %q, %v; want ErrPathEscapes", rel, got, err)
		}
	}
}

func TestResolveWhenTheRootIsItselfBehindALink(t *testing.T) {
	real := tree(t, map[string]string{"a.txt": "x"})
	holder := tree(t, nil)
	linked := filepath.Join(holder, "ws")
	link(t, real, linked)
	if got, err := Resolve(linked, "a.txt"); err != nil || got != filepath.Join(linked, "a.txt") {
		t.Errorf("Resolve = %q, %v", got, err)
	}
	if _, err := Resolve(linked, "../x"); !errors.Is(err, ErrPathEscapes) {
		t.Errorf("err = %v", err)
	}
}

func TestRel(t *testing.T) {
	root := tree(t, nil)
	if got := Rel(root, filepath.Join(root, "a", "b.txt")); got != "a/b.txt" {
		t.Errorf("Rel = %q", got)
	}
	if got := Rel(root, root); got != "." {
		t.Errorf("Rel of the root = %q", got)
	}
}
