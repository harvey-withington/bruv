package workspace

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"unicode/utf8"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/fsutil"
)

// MaxReadBytes is the largest file opened as text. The editor is for
// Markdown and plain text; anything larger opens in its own program.
const MaxReadBytes = 10 << 20

// The refusals a caller may want to tell apart from a failure.
var (
	// ErrNotText: the file is a folder, too large, or not UTF-8 text.
	ErrNotText = errors.New("not a text file BRUV can open")
	// ErrExists: something is already at the path to be created.
	ErrExists = errors.New("already exists")
)

// ReadText is one text file of the workspace at root, and its stamp. A
// folder, a file over MaxReadBytes and a binary are refused.
func ReadText(root, rel string) (string, core.WorkspaceFileStamp, error) {
	var none core.WorkspaceFileStamp
	abs, err := Resolve(root, rel)
	if err != nil {
		return "", none, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", none, err
	}
	if info.IsDir() {
		return "", none, fmt.Errorf("%s is a folder: %w", rel, ErrNotText)
	}
	if info.Size() > MaxReadBytes {
		return "", none, fmt.Errorf("%s is too large to open in BRUV (%s): %w", rel, HumanBytes(info.Size()), ErrNotText)
	}
	raw, err := os.ReadFile(abs)
	if err != nil {
		return "", none, err
	}
	if !utf8.Valid(raw) {
		return "", none, fmt.Errorf("%s is not a text file: %w", rel, ErrNotText)
	}
	return string(raw), core.NewFileStamp(raw, info.ModTime()), nil
}

// SaveText writes a text file for the editor, in one step (a crash
// leaves the old file or the new, never half) and keeping the file's
// mode. Its folder must exist.
//
// expectedHash is the hash of the stamp the editor loaded. When it is
// set and the file no longer has it, nothing is written: the result
// says Diverged and carries the file's stamp as it is now, and the
// editor asks whether to reload or overwrite. Empty overwrites.
func SaveText(root, rel, content, expectedHash string) (core.WorkspaceSaveResult, error) {
	var none core.WorkspaceSaveResult
	abs, err := Resolve(root, rel)
	if err != nil {
		return none, err
	}
	if expectedHash != "" {
		_, current, err := ReadText(root, rel)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return none, err
		}
		if err == nil && current.Hash != expectedHash {
			return core.WorkspaceSaveResult{Diverged: true, Stamp: current}, nil
		}
	}
	perm := os.FileMode(0o644)
	if info, err := os.Stat(abs); err == nil {
		if info.IsDir() {
			return none, fmt.Errorf("%s is a folder: %w", rel, ErrNotText)
		}
		perm = info.Mode().Perm()
	}
	if info, err := os.Stat(filepath.Dir(abs)); err != nil || !info.IsDir() {
		return none, fmt.Errorf("the folder of %s does not exist: %w", rel, fs.ErrNotExist)
	}
	if err := fsutil.WriteFileAtomic(abs, []byte(content), perm); err != nil {
		return none, err
	}
	_, stamp, err := ReadText(root, rel)
	if err != nil {
		return none, err
	}
	return core.WorkspaceSaveResult{Stamp: stamp}, nil
}

// CreateDir makes a folder, and any folders missing above it, and
// returns its cleaned path.
func CreateDir(root, rel string) (string, error) {
	abs, err := newPath(root, rel)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return "", err
	}
	return Rel(root, abs), nil
}

// CreateFile makes an empty file, and any folders missing above it, and
// returns its cleaned path. It never overwrites.
func CreateFile(root, rel string) (string, error) {
	abs, err := newPath(root, rel)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return "", err
	}
	f, err := os.OpenFile(abs, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return "", fmt.Errorf("%s: %w", rel, ErrExists)
	}
	if err != nil {
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	return Rel(root, abs), nil
}

// newPath resolves a path that is about to be created: inside the root,
// not the root itself, and not there yet.
func newPath(root, rel string) (string, error) {
	abs, err := Resolve(root, rel)
	if err != nil {
		return "", err
	}
	if Rel(root, abs) == "." {
		return "", fmt.Errorf("a name is needed: %w", fs.ErrInvalid)
	}
	if _, err := os.Lstat(abs); err == nil {
		return "", fmt.Errorf("%s: %w", rel, ErrExists)
	}
	return abs, nil
}
