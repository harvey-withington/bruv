package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/harvey-withington/bruv-2.0/app/internal/cardtype"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/duedate"
	"github.com/harvey-withington/bruv-2.0/app/internal/events"
	"github.com/harvey-withington/bruv-2.0/app/internal/fsutil"
	"github.com/harvey-withington/bruv-2.0/app/internal/importer"
	"github.com/harvey-withington/bruv-2.0/app/internal/index"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
	"github.com/harvey-withington/bruv-2.0/app/internal/reposync"
	"github.com/harvey-withington/bruv-2.0/app/internal/slides"
)

// vault is one open repo: its files, its search index, its event feed and
// the map from ids to where things are on disk.
type vault struct {
	repo    *repo.Repository
	index   *index.Index
	hub     *events.Hub
	types   *cardtype.Catalog
	watcher *reposync.Watcher // nil when the folder could not be watched
	release func()            // drops this process's claim on the folder
	// due raises notifications for cards coming due; nil until the
	// service starts it (see Service.watchDueDates).
	due *duedate.Scanner
	// who names the person using this BRUV, for the activity log and for
	// comments; nil when the vault is opened without a service.
	who func() person
	// firstCategory names the category a new project starts with; nil
	// when the vault is opened without a service.
	firstCategory func() string
	// trello is how Trello is reached by an import: the saved key and
	// token; nil when the vault is opened without a service.
	trello func() importer.Access
	// chat is the vault's chats and the turns running in them; nil when
	// the vault is opened without a service (chat_host.go).
	chat *chatHost
	// agents is the vault's agents and their runs; nil when the vault is
	// opened without a service (agent_host.go).
	agents *agentHost
	// mcp is the vault's MCP servers on this machine; nil when the vault
	// is opened without a service (mcp_host.go).
	mcp *mcpHost
	// capture is what captures need beyond the vault's files (capture_host.go).
	capture captureHost
	// stage is what the vault is presenting; in memory only.
	stage slides.Stage

	// write serialises changes to the hierarchy and to card placement:
	// both read several files, decide, and write several.
	write sync.Mutex

	mu   sync.Mutex
	tree *hierarchy // nil until first asked for, and after a change
}

// openVault opens the repo at root for this process alone, repairs what a
// sync may have left inconsistent, and brings the index up to date.
func openVault(root string) (*vault, error) {
	r, err := repo.Open(root)
	if err != nil {
		return nil, err
	}
	host, _ := os.Hostname()
	release, err := fsutil.TryLock(filepath.Join(r.Root, ".bruv", "instance.lock"), fmt.Sprintf("%s pid %d", host, os.Getpid()))
	if err != nil {
		var held *fsutil.LockHeldError
		if errors.As(err, &held) {
			return nil, core.Errorf(core.ErrUnavailable, "the vault %q is open in another BRUV on this machine", r.Manifest.Name)
		}
		return nil, fmt.Errorf("lock vault: %w", err)
	}
	if err := repo.EnsureSyncHygiene(r.Root); err != nil {
		release()
		return nil, err
	}
	if _, err := r.Revalidate(); err != nil {
		release()
		return nil, err
	}
	seedFolderTemplates(r.Root)
	idx, err := index.Open(filepath.Join(r.Root, ".bruv", "index.db"))
	if err != nil {
		release()
		return nil, err
	}
	schemas, err := cardtype.NewRegistry()
	if err != nil {
		idx.Close()
		release()
		return nil, err
	}
	hub := events.NewHub(0)
	types := cardtype.New(r, schemas, func() { hub.Publish(TopicCardTypesChanged, CardTypesChanged{}) })
	v := &vault{repo: r, index: idx, hub: hub, types: types, release: release}
	// Watched before the index is brought up to date, so nothing changes
	// unseen between the two.
	v.watch()
	if _, err := idx.IncrementalRefresh(r.Root); err != nil {
		v.close()
		return nil, err
	}
	return v, nil
}

func (v *vault) close() {
	// Chats and agents first: a turn or a run may be part-way through
	// changing a card.
	v.chat.close()
	v.agents.close()
	// Once no agent is running, the programs they were calling.
	v.mcp.close()
	// The scanner writes to cards (an alarm that fired): it goes first.
	v.due.Stop()
	// Then the watcher, so no change from outside is taken in by a vault
	// half shut.
	if v.watcher != nil {
		v.watcher.Stop()
	}
	v.hub.Close()
	_ = v.index.Close()
	v.release()
}

// person is who is using this BRUV: the id their activity is filed
// under, and the name in their profile (which may be empty).
type person struct {
	id, name string
}

// fallbackActor names the actor of an activity entry when the profile has
// no name.
const fallbackActor = "User"

// actor is the id and name activity entries are written under.
func (v *vault) actor() (id, name string) {
	var p person
	if v.who != nil {
		p = v.who()
	}
	if p.name == "" {
		p.name = fallbackActor
	}
	return p.id, p.name
}

// fallbackFirstCategory is the category a new project starts with when
// the preferences name none.
const fallbackFirstCategory = "Ideas"

// firstCategoryName is the name of the category a new project starts
// with.
func (v *vault) firstCategoryName() string {
	if v.firstCategory != nil {
		if name := strings.TrimSpace(v.firstCategory()); name != "" {
			return name
		}
	}
	return fallbackFirstCategory
}

// profileName is the name in the user's profile, or "".
func (v *vault) profileName() string {
	if v.who == nil {
		return ""
	}
	return v.who().name
}

// hierarchy is the vault's tree, and where each id in it lives.
type hierarchy struct {
	tree       Tree
	brands     map[string]core.Brand
	streams    map[string]streamAt
	projects   map[string]projectAt
	categories map[string]categoryAt
}

type streamAt struct {
	core.Stream
	brand string // slug
}

type projectAt struct {
	core.Project
	brand, stream string // slugs
}

type categoryAt struct {
	core.Category
	brand, stream, project string // slugs
	projectName            string
}

// loaded returns the hierarchy, reading it from disk if a change has
// happened since it was last read.
func (v *vault) loaded() (*hierarchy, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.tree != nil {
		return v.tree, nil
	}
	h, err := readHierarchy(v.repo)
	if err != nil {
		return nil, err
	}
	v.tree = h
	return h, nil
}

// forget drops the cached hierarchy: something in it changed.
func (v *vault) forget() {
	v.mu.Lock()
	v.tree = nil
	v.mu.Unlock()
}

func readHierarchy(r *repo.Repository) (*hierarchy, error) {
	h := &hierarchy{
		tree:       Tree{Brands: []BrandNode{}},
		brands:     map[string]core.Brand{},
		streams:    map[string]streamAt{},
		projects:   map[string]projectAt{},
		categories: map[string]categoryAt{},
	}
	brands, err := r.ListBrands()
	if err != nil {
		return nil, err
	}
	for _, b := range brands {
		node := BrandNode{Brand: b, Streams: []StreamNode{}}
		h.brands[b.ID] = b
		streams, err := r.ListStreams(b.Slug)
		if err != nil {
			return nil, err
		}
		for _, s := range streams {
			streamNode := StreamNode{Stream: s, Projects: []ProjectNode{}}
			h.streams[s.ID] = streamAt{Stream: s, brand: b.Slug}
			projects, err := r.ListProjects(b.Slug, s.Slug)
			if err != nil {
				return nil, err
			}
			for _, p := range projects {
				categories, err := r.ListCategories(b.Slug, s.Slug, p.Slug)
				if err != nil {
					return nil, err
				}
				if categories == nil {
					categories = []core.Category{}
				}
				h.projects[p.ID] = projectAt{Project: p, brand: b.Slug, stream: s.Slug}
				for _, c := range categories {
					h.categories[c.ID] = categoryAt{Category: c, brand: b.Slug, stream: s.Slug, project: p.Slug, projectName: p.Name}
				}
				streamNode.Projects = append(streamNode.Projects, ProjectNode{Project: p, Categories: categories})
			}
			node.Streams = append(node.Streams, streamNode)
		}
		h.tree.Brands = append(h.tree.Brands, node)
	}
	return h, nil
}

// find looks an id up, rereading the hierarchy once on a miss in case it
// changed on disk (a sync, another tool) since it was cached.
func find[T any](v *vault, kind, id string, in func(*hierarchy) map[string]T) (T, error) {
	var zero T
	for attempt := range 2 {
		h, err := v.loaded()
		if err != nil {
			return zero, err
		}
		if found, ok := in(h)[id]; ok {
			return found, nil
		}
		if attempt == 0 {
			v.forget()
		}
	}
	return zero, core.Errorf(core.ErrNotFound, "no %s with id %q", kind, id)
}

func (v *vault) brand(id string) (core.Brand, error) {
	return find(v, "brand", id, func(h *hierarchy) map[string]core.Brand { return h.brands })
}

func (v *vault) stream(id string) (streamAt, error) {
	return find(v, "stream", id, func(h *hierarchy) map[string]streamAt { return h.streams })
}

func (v *vault) project(id string) (projectAt, error) {
	return find(v, "project", id, func(h *hierarchy) map[string]projectAt { return h.projects })
}

func (v *vault) category(id string) (categoryAt, error) {
	return find(v, "category", id, func(h *hierarchy) map[string]categoryAt { return h.categories })
}

// slugsOf turns an order given as ids into the slugs the repo files use.
func slugsOf[T any](ids []string, lookup func(string) (T, error), slug func(T) string) ([]string, error) {
	out := make([]string, len(ids))
	for i, id := range ids {
		item, err := lookup(id)
		if err != nil {
			return nil, err
		}
		out[i] = slug(item)
	}
	return out, nil
}

// refreshIndex brings the index back in line after a change that touched
// many cards' placement at once (a category or anything above it deleted
// or moved): pins to categories that no longer exist are dropped first.
func (v *vault) refreshIndex() error {
	if _, err := v.repo.Revalidate(); err != nil {
		return err
	}
	_, err := v.index.IncrementalRefresh(v.repo.Root)
	return err
}

// projectContext is the names a card is filed under, which the index
// makes searchable alongside the card's own text.
func (v *vault) projectContext(cardID string) string {
	h, err := v.loaded()
	if err != nil {
		return ""
	}
	pins, err := v.repo.ListCardPins(cardID)
	if err != nil {
		return ""
	}
	var contexts []string
	for _, pin := range pins {
		category, ok := h.categories[pin.CategoryID]
		if !ok {
			continue
		}
		project := h.projects[category.ProjectID]
		// The same text index.buildCardContextMap writes, so a refresh
		// sees the card as already up to date.
		context := h.brands[project.BrandID].Name + " › " + h.streams[project.StreamID].Name + " › " + project.Name
		if !slices.Contains(contexts, context) {
			contexts = append(contexts, context)
		}
	}
	return strings.Join(contexts, " ")
}
