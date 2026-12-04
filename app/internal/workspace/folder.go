package workspace

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	gitignore "github.com/sabhiram/go-gitignore"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// MaxIndexEntries bounds an indexed tree. Past it the tree is cut short
// and the index says so: a huge media folder is not meant to become a
// hundred-thousand-line index.json.
const MaxIndexEntries = 20000

const (
	// bruvIgnoreFile and gitIgnoreFile, at the workspace root, say what
	// to leave out (gitignore syntax). A project's own .gitignore is the
	// best statement there is of "this is generated, not my work".
	bruvIgnoreFile = ".bruvignore"
	gitIgnoreFile  = ".gitignore"
)

// osJunk is left out whatever the ignore files say.
var osJunk = map[string]bool{".DS_Store": true, "Thumbs.db": true, "desktop.ini": true}

// stateDirs hold a tool's own state, not the work: a whole-tree listing
// names them (that is how the kind of folder is recognised) and never
// looks inside; an index and a browsed level leave them out.
var stateDirs = []string{".git", ".obsidian"}

func isStateDir(name string) bool {
	for _, dir := range stateDirs {
		if name == dir {
			return true
		}
	}
	return false
}

// Folder is a workspace's folder on this machine.
type Folder struct {
	dir    string
	ignore *gitignore.GitIgnore // nil when the folder has no ignore file
}

// OpenFolder opens the folder at dir.
func OpenFolder(dir string) (*Folder, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a folder", dir)
	}
	return &Folder{dir: abs, ignore: compileIgnores(abs)}, nil
}

// Dir is the folder's absolute path.
func (f *Folder) Dir() string { return f.dir }

// compileIgnores reads the root's ignore files into one matcher,
// .gitignore first: a later rule wins, so `!dist/` in .bruvignore brings
// back what .gitignore hid.
func compileIgnores(root string) *gitignore.GitIgnore {
	var lines []string
	for _, name := range []string{gitIgnoreFile, bruvIgnoreFile} {
		raw, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			continue // absent or unreadable: it adds nothing
		}
		lines = append(lines, strings.Split(string(raw), "\n")...)
	}
	if len(lines) == 0 {
		return nil
	}
	return gitignore.CompileIgnoreLines(lines...)
}

// ignored reports whether the ignore files leave a path out. A folder is
// tried with a trailing slash too: `node_modules/`, the usual way to
// write it, does not match the bare name.
func (f *Folder) ignored(rel string, isDir bool) bool {
	if f.ignore == nil {
		return false
	}
	return f.ignore.MatchesPath(rel) || (isDir && f.ignore.MatchesPath(rel+"/"))
}

// entry describes one item of a listing. A symlink (or a junction, which
// Go calls irregular) is named and never followed.
func entry(rel string, d fs.DirEntry) core.WorkspaceEntry {
	e := core.WorkspaceEntry{Path: rel, IsDir: d.IsDir()}
	if d.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
		e.Symlink = true
		return e
	}
	if !e.IsDir {
		if info, err := d.Info(); err == nil {
			e.Size = info.Size()
		}
	}
	return e
}

// List is the whole tree, sorted by path: slash paths relative to the
// root, ignored files and OS junk left out, state folders named but not
// entered, symlinks named but not followed. truncated is true when the
// tree was cut at MaxIndexEntries.
//
// It walks everything, so it is for the index. Browsing uses ListDir.
func (f *Folder) List(ctx context.Context) (entries []core.WorkspaceEntry, truncated bool, err error) {
	err = filepath.WalkDir(f.dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		rel, err := filepath.Rel(f.dir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if osJunk[d.Name()] {
			return nil
		}
		if f.ignored(rel, d.IsDir()) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if len(entries) >= MaxIndexEntries {
			truncated = true
			return filepath.SkipAll
		}
		e := entry(rel, d)
		entries = append(entries, e)
		if e.IsDir && isStateDir(d.Name()) {
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	return entries, truncated, nil
}

// ListDir is what one folder holds (rel "" is the root), sorted like
// List and never nil. It costs what that one folder costs, whatever lies
// beneath it, and reads the disk, so it is never stale.
func (f *Folder) ListDir(ctx context.Context, rel string) ([]core.WorkspaceEntry, error) {
	abs, err := Resolve(f.dir, rel)
	if err != nil {
		return nil, err
	}
	items, err := os.ReadDir(abs)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	parent := Rel(f.dir, abs)
	entries := make([]core.WorkspaceEntry, 0, len(items))
	for _, d := range items {
		name := d.Name()
		if osJunk[name] || isStateDir(name) {
			continue
		}
		child := name
		if parent != "." {
			child = parent + "/" + name
		}
		if f.ignored(child, d.IsDir()) {
			continue
		}
		entries = append(entries, entry(child, d))
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	return entries, nil
}

// Read is one file's bytes, refused when it is larger than maxBytes.
func (f *Folder) Read(rel string, maxBytes int64) ([]byte, error) {
	abs, err := Resolve(f.dir, rel)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("%s is a folder", rel)
	}
	if maxBytes > 0 && info.Size() > maxBytes {
		return nil, fmt.Errorf("%s is %d bytes (limit %d)", rel, info.Size(), maxBytes)
	}
	return os.ReadFile(abs)
}
