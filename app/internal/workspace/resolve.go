// Package workspace is what BRUV does with a project's workspace: a real
// folder of files beside the project. It lists and indexes the folder,
// reads and writes text files in it, publishes it as a git repository
// other devices can clone, and keeps the vault's folder templates.
//
// The package works on folders and never on a vault's records: which
// project has which folder, and telling clients what changed, is the
// service's business (internal/app).
package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ErrPathEscapes is in every refusal Resolve makes.
var ErrPathEscapes = errors.New("path escapes the workspace root")

// Resolve turns a path from outside (a client, a card, a model) into the
// path to open, or refuses it. Everything that touches a file in a
// workspace comes through here.
//
// rel is relative to root, with either kind of slash; "" and "." are the
// root itself. Refused: an absolute or rooted path, a drive or UNC path,
// anything with a colon on Windows (a drive, or a file's alternate
// stream), a device name (NUL, COM1), a path that climbs out with "..",
// and a path that leaves the root through a symlink or a junction. A
// link that stays inside the root is followed.
//
// The check and the opening are two steps: someone who can already write
// to the folder could swap a link in between them. That is not who this
// guards against.
func Resolve(root, rel string) (string, error) {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	abs := rootAbs
	// A backslash separates everywhere, so a path means the same thing
	// whichever machine serves it.
	if clean := strings.ReplaceAll(rel, `\`, "/"); clean != "" && clean != "." {
		local := filepath.FromSlash(clean)
		if strings.ContainsRune(rel, 0) || !filepath.IsLocal(local) {
			return "", fmt.Errorf("%q: %w", rel, ErrPathEscapes)
		}
		abs = filepath.Join(rootAbs, local)
	}

	rootReal, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		return "", fmt.Errorf("resolve workspace root: %w", err)
	}
	real, err := evalExisting(abs)
	if err != nil {
		return "", err
	}
	if !contains(rootReal, real) {
		return "", fmt.Errorf("%q resolves outside the workspace: %w", rel, ErrPathEscapes)
	}
	return abs, nil
}

// Rel is abs as a slash path relative to root. abs came from Resolve.
func Rel(root, abs string) string {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return filepath.ToSlash(abs)
	}
	rel, err := filepath.Rel(rootAbs, abs)
	if err != nil {
		return filepath.ToSlash(abs)
	}
	return filepath.ToSlash(rel)
}

// evalExisting follows the links in the part of path that exists and
// joins the rest back on, so a path about to be created is judged by
// where it would really land.
func evalExisting(path string) (string, error) {
	rest := ""
	for cur := path; ; {
		resolved, err := filepath.EvalSymlinks(cur)
		if err == nil {
			return filepath.Join(resolved, rest), nil
		}
		if !os.IsNotExist(err) {
			return "", err
		}
		// A link to nowhere exists and doesn't resolve: it is not a name
		// free to be created through.
		if _, lerr := os.Lstat(cur); lerr == nil {
			return "", fmt.Errorf("%q is a broken link: %w", filepath.Base(cur), ErrPathEscapes)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return path, nil
		}
		rest = filepath.Join(filepath.Base(cur), rest)
		cur = parent
	}
}

// contains reports whether path is root or inside it. Case is ignored
// where the usual filesystem ignores it.
func contains(root, path string) bool {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		root, path = strings.ToLower(root), strings.ToLower(path)
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}
