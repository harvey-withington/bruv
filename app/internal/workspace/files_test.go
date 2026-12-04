package workspace

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadTextGivesTheContentAndItsStamp(t *testing.T) {
	root := tree(t, map[string]string{"notes/a.md": "héllo"})
	content, stamp, err := ReadText(root, "notes/a.md")
	if err != nil {
		t.Fatal(err)
	}
	if content != "héllo" || stamp.Size != 6 || !strings.HasPrefix(stamp.Hash, "sha256:") || stamp.MTime.IsZero() {
		t.Errorf("ReadText = %q, %+v", content, stamp)
	}
}

func TestReadTextRefusals(t *testing.T) {
	root := tree(t, map[string]string{"dir/": "", "image.bin": "\xff\xfe\x00binary"})
	big := filepath.Join(root, "big.txt")
	if err := os.WriteFile(big, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(big, MaxReadBytes+1); err != nil {
		t.Fatal(err)
	}
	for rel, want := range map[string]error{
		"dir":         ErrNotText,
		"image.bin":   ErrNotText,
		"big.txt":     ErrNotText,
		"missing.txt": fs.ErrNotExist,
		"../x.txt":    ErrPathEscapes,
	} {
		if _, _, err := ReadText(root, rel); !errors.Is(err, want) {
			t.Errorf("ReadText(%q) err = %v, want %v", rel, err, want)
		}
	}
}

func TestSaveTextGuardsAgainstAnEditMadeMeanwhile(t *testing.T) {
	root := tree(t, map[string]string{"a.md": "one"})
	_, loaded, err := ReadText(root, "a.md")
	if err != nil {
		t.Fatal(err)
	}

	saved, err := SaveText(root, "a.md", "two", loaded.Hash)
	if err != nil || saved.Diverged || saved.Stamp.Hash == loaded.Hash {
		t.Fatalf("save = %+v, %v", saved, err)
	}

	// Another program writes; the editor still holds the first stamp.
	write(t, root, map[string]string{"a.md": "theirs"})
	refused, err := SaveText(root, "a.md", "mine", saved.Stamp.Hash)
	if err != nil || !refused.Diverged {
		t.Fatalf("save over an outside edit = %+v, %v", refused, err)
	}
	if got := readFile(t, root, "a.md"); got != "theirs" {
		t.Errorf("the outside edit was overwritten: %q", got)
	}
	if _, now, _ := ReadText(root, "a.md"); refused.Stamp.Hash != now.Hash {
		t.Error("a diverged save must carry the file's stamp as it is now")
	}

	// No hash is the overwrite the user chose.
	forced, err := SaveText(root, "a.md", "mine", "")
	if err != nil || forced.Diverged || readFile(t, root, "a.md") != "mine" {
		t.Errorf("forced save = %+v, %v", forced, err)
	}
}

func TestSaveTextWritesANewFileOnlyWhereItsFolderIs(t *testing.T) {
	root := tree(t, map[string]string{"docs/": ""})
	if _, err := SaveText(root, "docs/new.md", "hi", ""); err != nil || readFile(t, root, "docs", "new.md") != "hi" {
		t.Errorf("new file: %v", err)
	}
	if _, err := SaveText(root, "nowhere/new.md", "hi", ""); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want not-exist", err)
	}
	if _, err := SaveText(root, "docs", "hi", ""); !errors.Is(err, ErrNotText) {
		t.Errorf("save over a folder: %v", err)
	}
	if _, err := SaveText(root, "../out.md", "hi", ""); !errors.Is(err, ErrPathEscapes) {
		t.Errorf("err = %v", err)
	}
	if items, _ := os.ReadDir(filepath.Join(root, "docs")); len(items) != 1 {
		t.Errorf("a temp file was left behind: %v", items)
	}
}

func TestSaveTextNeverWritesThroughALinkOutOfTheRoot(t *testing.T) {
	root := tree(t, nil)
	outside := tree(t, map[string]string{"victim.txt": "safe"})
	link(t, outside, filepath.Join(root, "out"))
	for _, rel := range []string{"out/victim.txt", "out/new.txt"} {
		if _, err := SaveText(root, rel, "pwned", ""); !errors.Is(err, ErrPathEscapes) {
			t.Errorf("SaveText(%q) err = %v", rel, err)
		}
	}
	if _, err := CreateFile(root, "out/made.txt"); !errors.Is(err, ErrPathEscapes) {
		t.Errorf("CreateFile err = %v", err)
	}
	if _, err := CreateDir(root, "out/made"); !errors.Is(err, ErrPathEscapes) {
		t.Errorf("CreateDir err = %v", err)
	}
	if items, _ := os.ReadDir(outside); len(items) != 1 || readFile(t, outside, "victim.txt") != "safe" {
		t.Errorf("the folder outside was changed: %v", items)
	}
}

func TestCreateFileAndDir(t *testing.T) {
	root := tree(t, map[string]string{"a.txt": "keep"})
	if got, err := CreateFile(root, `notes\deep/new.md`); err != nil || got != "notes/deep/new.md" {
		t.Errorf("CreateFile = %q, %v", got, err)
	}
	if got := readFile(t, root, "notes", "deep", "new.md"); got != "" {
		t.Errorf("a new file has content: %q", got)
	}
	if got, err := CreateDir(root, "x/y/"); err != nil || got != "x/y" {
		t.Errorf("CreateDir = %q, %v", got, err)
	}
	for _, rel := range []string{"a.txt", "notes", "x/y"} {
		if _, err := CreateFile(root, rel); !errors.Is(err, ErrExists) {
			t.Errorf("CreateFile(%q) err = %v, want ErrExists", rel, err)
		}
		if _, err := CreateDir(root, rel); !errors.Is(err, ErrExists) {
			t.Errorf("CreateDir(%q) err = %v, want ErrExists", rel, err)
		}
	}
	if readFile(t, root, "a.txt") != "keep" {
		t.Error("an existing file was truncated")
	}
	for _, rel := range []string{"", ".", "../x"} {
		if _, err := CreateFile(root, rel); err == nil {
			t.Errorf("CreateFile(%q) worked", rel)
		}
		if _, err := CreateDir(root, rel); err == nil {
			t.Errorf("CreateDir(%q) worked", rel)
		}
	}
}
