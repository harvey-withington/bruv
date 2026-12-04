// Package repo reads and writes a BRUV repo: the folder of JSON files
// that is the source of truth for brands, streams, projects, categories,
// cards and everything attached to them.
package repo

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// Repository represents an open BRUV repository on disk.
type Repository struct {
	Root     string
	Manifest *core.Manifest

	// RunsDir is the server-side directory holding agent run history
	// (one <cardID>.json per card). Kept OUTSIDE the repo tree so
	// runs don't travel with the repo when users share via git /
	// Syncthing. Empty means merged storage: runs embedded in the
	// in-repo .agent.json. Set via SetRunsDir after Open/Init.
	RunsDir string

	// BeforeDirOp, when set, is invoked before any rename / delete of
	// a watched directory subtree (brand, stream, project). The hook
	// returns a cleanup closure run after the operation completes
	// (success or failure). The wiring layer uses this to detach the
	// fsnotify watcher from the target subtree and reattach the parent
	// afterwards — required on Windows, where ReadDirectoryChangesW
	// keeps a pending IRP on each watched dir handle and the OS
	// refuses to rename / remove a directory while IRPs are pending,
	// even with FILE_SHARE_DELETE.
	//
	// Optional. nil = no-op (used by tests / headless flows that
	// don't run a watcher). The hook MUST always return a non-nil
	// cleanup func when set, even on detach failure, so callers can
	// `defer cleanup()` unconditionally.
	BeforeDirOp DirOpHook
}

// DirOpHook is the signature for the BeforeDirOp callback.
type DirOpHook func(targetPath string) (cleanup func())

// withDirOp invokes BeforeDirOp if set and returns the cleanup
// closure (or a no-op when no hook is wired). Caller defers the
// returned func.
func (r *Repository) withDirOp(targetPath string) func() {
	if r.BeforeDirOp == nil {
		return func() {}
	}
	cleanup := r.BeforeDirOp(targetPath)
	if cleanup == nil {
		return func() {}
	}
	return cleanup
}

// Directory layout constants
const (
	// bruvDir holds derived state only (SQLite index, advisory lock,
	// caches). Authoritative data lives at the repo root so it travels
	// when the repo is shared via git/Dropbox/Syncthing — the .bruv/
	// folder is fully gitignored by EnsureSyncHygiene.
	bruvDir       = ".bruv"
	manifestFile  = "manifest.json"
	brandsDir     = "brands"
	cardsDir      = "cards"
	pinsDir       = "pins"
	typesDir      = "types"
	streamsDir    = "streams"
	projectsDir   = "projects"
	categoriesDir = "categories"
	activityDir   = "activity"
)

// Init creates a new BRUV repository inside a subfolder of basePath,
// named after the slugified repo name: the caller picked a parent
// directory.
func Init(basePath string, name string) (*Repository, error) {
	basePath, err := filepath.Abs(basePath)
	if err != nil {
		return nil, fmt.Errorf("resolve path: %w", err)
	}

	slug := Slugify(name)
	if slug == "" {
		return nil, core.Errorf(core.ErrInvalid, "%q is not a usable repo name", name)
	}
	return InitAt(filepath.Join(basePath, slug), name)
}

// InitAt creates a new BRUV repository at exactly the given root
// path (no slug rewriting): the caller picked the literal location.
func InitAt(root string, name string) (*Repository, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve path: %w", err)
	}

	if fileExists(filepath.Join(root, manifestFile)) || fileExists(filepath.Join(root, bruvDir, manifestFile)) {
		return nil, core.Errorf(core.ErrConflict, "a repo already exists at %s", root)
	}

	dirs := []string{
		filepath.Join(root, brandsDir),
		filepath.Join(root, cardsDir),
		filepath.Join(root, pinsDir),
		filepath.Join(root, typesDir),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			return nil, fmt.Errorf("create directory %s: %w", d, err)
		}
	}

	now := time.Now().UTC()
	manifest := &core.Manifest{
		ID:        uuid.New().String(),
		Version:   "0.1.0",
		Name:      name,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := writeJSON(filepath.Join(root, manifestFile), manifest); err != nil {
		return nil, fmt.Errorf("write manifest: %w", err)
	}

	return &Repository{Root: root, Manifest: manifest}, nil
}

// InspectAt reads the manifest at the given path WITHOUT opening the
// repository (no ID backfill, no side effects). Returns (nil, nil) when
// the path is not a BRUV repo, so callers can choose between Init and
// Open; an error means a genuine I/O or parse failure.
func InspectAt(root string) (*core.Manifest, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve path: %w", err)
	}
	mpath := filepath.Join(root, manifestFile)
	if !fileExists(mpath) {
		return nil, nil
	}
	var manifest core.Manifest
	if err := readJSON(mpath, &manifest); err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}
	return &manifest, nil
}

// Open opens an existing BRUV repository at the given root path.
func Open(root string) (*Repository, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve path: %w", err)
	}

	mpath := filepath.Join(root, manifestFile)
	if !fileExists(mpath) {
		return nil, core.Errorf(core.ErrNotFound, "no BRUV repo at %s", root)
	}

	var manifest core.Manifest
	if err := readJSON(mpath, &manifest); err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}

	// A manifest without an ID gets one, persisted immediately so every
	// later open (on any machine the repo is shared to) sees the same
	// ID: personal state such as chats is keyed by it locally.
	if manifest.ID == "" {
		manifest.ID = uuid.New().String()
		manifest.UpdatedAt = time.Now().UTC()
		if err := writeJSON(mpath, &manifest); err != nil {
			return nil, fmt.Errorf("backfill manifest id: %w", err)
		}
	}

	return &Repository{Root: root, Manifest: &manifest}, nil
}

// UpdateManifestDescription sets or clears the repository description.
func (r *Repository) UpdateManifestDescription(description string) error {
	return r.mutateManifest(func(m *core.Manifest) { m.Description = description })
}

// UpdateManifestName renames the repository. The new name is the
// portable identity stored in the manifest at the repo root, so it
// travels with the repo when shared via git/Syncthing/Dropbox. A
// per-machine registry that keeps its own copy of the name for display
// must be updated by the caller.
func (r *Repository) UpdateManifestName(name string) error {
	if name == "" {
		return core.Errorf(core.ErrInvalid, "a repo needs a name")
	}
	return r.mutateManifest(func(m *core.Manifest) { m.Name = name })
}

// mutateManifest applies fn to the on-disk manifest and refreshes
// r.Manifest from the result.
func (r *Repository) mutateManifest(fn func(*core.Manifest)) error {
	m, err := mutateManifestFile(filepath.Join(r.Root, manifestFile), fn)
	if err != nil {
		return err
	}
	if r.Manifest == nil {
		r.Manifest = m
	} else {
		*r.Manifest = *m
	}
	return nil
}

// mutateManifestFile re-reads the manifest under its file lock, applies
// fn, stamps UpdatedAt and writes it back — so a field set by another
// open Repository (or another write path) is never reverted by a stale
// in-memory copy.
func mutateManifestFile(mpath string, fn func(*core.Manifest)) (*core.Manifest, error) {
	unlock := lockPath(mpath)
	defer unlock()

	var manifest core.Manifest
	if err := readJSON(mpath, &manifest); err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}
	fn(&manifest)
	manifest.UpdatedAt = time.Now().UTC()
	if err := writeJSON(mpath, &manifest); err != nil {
		return nil, fmt.Errorf("write manifest: %w", err)
	}
	return &manifest, nil
}

// RewriteManifestName updates the manifest at the given path WITHOUT
// requiring an open Repository, so a repo that isn't the active one can
// still be renamed.
func RewriteManifestName(path, name string) error {
	_, err := RewriteManifest(path, &name, nil)
	return err
}

// RewriteManifest changes the name, the description or both in the
// manifest at the given path WITHOUT requiring an open Repository, and
// returns the manifest as written. Nil fields are left alone; the
// description may be emptied, the name may not.
func RewriteManifest(path string, name, description *string) (*core.Manifest, error) {
	if name != nil && *name == "" {
		return nil, core.Errorf(core.ErrInvalid, "a repo needs a name")
	}
	root, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve path: %w", err)
	}
	return mutateManifestFile(filepath.Join(root, manifestFile), func(m *core.Manifest) {
		if name != nil {
			m.Name = *name
		}
		if description != nil {
			m.Description = *description
		}
	})
}

// Path helpers

func (r *Repository) brandsPath() string {
	return filepath.Join(r.Root, brandsDir)
}

// The builders below wrap every externally-influenced segment in
// safeSeg — slugs and IDs arrive from RPC and must never traverse
// out of the repo root (see validate.go).

func (r *Repository) brandPath(slug string) string {
	return filepath.Join(r.Root, brandsDir, safeSeg(slug))
}

func (r *Repository) brandFilePath(slug string) string {
	return filepath.Join(r.brandPath(slug), "brand.json")
}

func (r *Repository) streamsPath(brandSlug string) string {
	return filepath.Join(r.brandPath(brandSlug), streamsDir)
}

func (r *Repository) streamPath(brandSlug, streamSlug string) string {
	return filepath.Join(r.streamsPath(brandSlug), safeSeg(streamSlug))
}

func (r *Repository) streamFilePath(brandSlug, streamSlug string) string {
	return filepath.Join(r.streamPath(brandSlug, streamSlug), "stream.json")
}

func (r *Repository) projectsPath(brandSlug, streamSlug string) string {
	return filepath.Join(r.streamPath(brandSlug, streamSlug), projectsDir)
}

func (r *Repository) projectPath(brandSlug, streamSlug, projectSlug string) string {
	return filepath.Join(r.projectsPath(brandSlug, streamSlug), safeSeg(projectSlug))
}

func (r *Repository) projectFilePath(brandSlug, streamSlug, projectSlug string) string {
	return filepath.Join(r.projectPath(brandSlug, streamSlug, projectSlug), "project.json")
}

func (r *Repository) projectMembersFilePath(brandSlug, streamSlug, projectSlug string) string {
	return filepath.Join(r.projectPath(brandSlug, streamSlug, projectSlug), "members.json")
}

func (r *Repository) categoriesPath(brandSlug, streamSlug, projectSlug string) string {
	return filepath.Join(r.projectPath(brandSlug, streamSlug, projectSlug), categoriesDir)
}

func (r *Repository) categoryFilePath(brandSlug, streamSlug, projectSlug, categorySlug string) string {
	return filepath.Join(r.categoriesPath(brandSlug, streamSlug, projectSlug), safeSeg(categorySlug)+".json")
}

func (r *Repository) cardsPath() string {
	return filepath.Join(r.Root, cardsDir)
}

func (r *Repository) cardFilePath(id string) string {
	return filepath.Join(r.Root, cardsDir, safeSeg(id)+".json")
}

// cardTypesPath returns the location of the repo-scoped card types store.
// Lives at the repo root so it travels when the repo is shared.
func (r *Repository) cardTypesPath() string {
	return filepath.Join(r.Root, "card_types.json")
}

func (r *Repository) pinsDirPath(cardID string) string {
	return filepath.Join(r.Root, pinsDir, safeSeg(cardID))
}

func (r *Repository) pinsFilePath(cardID string) string {
	return filepath.Join(r.pinsDirPath(cardID), "pins.json")
}
