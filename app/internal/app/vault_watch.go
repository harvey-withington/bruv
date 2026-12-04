package app

import (
	"log/slog"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
	"github.com/harvey-withington/bruv-2.0/app/internal/reposync"
)

// watch starts taking in what changes in the vault's folder from outside
// the app: a git pull, Syncthing, an editor. Each change brings the index
// up to date and reaches clients as the event the API would have
// published for it. A folder that cannot be watched (the system's limit
// on watches, say) is logged and the vault opens all the same: it then
// catches up when next opened.
func (v *vault) watch() {
	w, err := reposync.Start(v.repo.Root, v.changedOnDisk)
	if err != nil {
		slog.Warn("couldn't watch the vault for changes made outside the app", "vault", v.repo.Root, "err", err)
		return
	}
	v.watcher = w
	// Windows refuses to rename or delete a folder that is being watched,
	// so the watch steps aside for the repo's own folder operations. They
	// are all under brands/, and what moved may now be anywhere in it.
	brands := filepath.Join(v.repo.Root, "brands")
	v.repo.BeforeDirOp = func(target string) func() {
		resume := w.Suspend(target)
		return func() { resume(brands) }
	}
}

// changedOnDisk takes in one settled change. The watcher reports the
// app's own writes too, so each kind first asks whether what is on disk
// is news: only then is anything indexed or published.
func (v *vault) changedOnDisk(change reposync.Change) {
	if err := (&diskChanges{RepoAPI{v: v}}).takeIn(change); err != nil {
		// Most often a file caught half-written, or half of a sync: the
		// write that completes it is reported in its turn.
		slog.Warn("couldn't take in a change made outside the app", "kind", string(change.Kind), "card", change.CardID, "err", err)
	}
}

// diskChanges takes changes in through the API's own endings (index,
// then publish), so a change from outside looks to clients like one made
// through the API.
type diskChanges struct{ RepoAPI }

func (d *diskChanges) takeIn(change reposync.Change) error {
	switch change.Kind {
	case reposync.Tree:
		return d.tree()
	case reposync.Pins:
		return d.pins(change.CardID)
	case reposync.Lost:
		return d.everything()
	}
	// The rest are each about one file, which the app either wrote itself
	// (or has taken in already) or did not.
	if repo.Seen(filepath.Join(d.v.repo.Root, filepath.FromSlash(change.File()))) {
		return nil
	}
	switch change.Kind {
	case reposync.Card:
		return d.card(change.CardID)
	case reposync.Comments:
		// A deleted card's comments go with it; card.deleted says so.
		if d.v.repo.CardExists(change.CardID) {
			d.v.hub.Publish(TopicCommentsChanged, CommentsChanged{CardID: change.CardID})
		}
	case reposync.ProjectTags:
		d.projectTags(change.Brand, change.Stream, change.Project)
	case reposync.TagColors:
		d.v.hub.Publish(TopicTagsChanged, TagsChanged{})
	case reposync.CardTypes:
		d.v.hub.Publish(TopicCardTypesChanged, CardTypesChanged{})
	}
	return nil
}

// card takes in a card file written or removed outside the app.
func (d *diskChanges) card(id string) error {
	card, err := d.v.repo.GetCard(id)
	if core.CodeOf(err) == core.ErrNotFound {
		return d.cardGone(id)
	}
	if err != nil {
		return err
	}
	known, err := d.v.index.HasCard(id)
	if err != nil {
		return err
	}
	if err := d.cardWritten(card); err != nil {
		return err
	}
	if !known {
		// A card that arrives after its pins: the projects it is filed in
		// could not show it until now.
		if pins, err := d.v.repo.ListCardPins(id); err == nil {
			d.placementChanged(categoryIDs(pins)...)
		}
	}
	return nil
}

// cardGone takes in a card file that is no longer there. A card the app
// deleted itself left the index when it did, and is not news.
func (d *diskChanges) cardGone(id string) error {
	d.v.write.Lock()
	defer d.v.write.Unlock()
	known, err := d.v.index.HasCard(id)
	if err != nil || !known {
		return err
	}
	filedIn, err := d.v.index.CardPlacement(id)
	if err != nil {
		return err
	}
	if err := d.v.index.DeleteCard(id); err != nil {
		return err
	}
	d.v.hub.Publish(TopicCardDeleted, CardDeleted{CardID: id})
	d.placementChanged(slices.Collect(maps.Keys(filedIn))...)
	return nil
}

// pins takes in a change to where a card is filed. The index holds what
// the app last knew, so pins that match it are the app's own.
func (d *diskChanges) pins(cardID string) error {
	d.v.write.Lock()
	defer d.v.write.Unlock()
	pins, err := d.v.repo.ListCardPins(cardID)
	if err != nil {
		return err
	}
	known, err := d.v.index.CardPlacement(cardID)
	if err != nil {
		return err
	}
	onDisk := make(map[string]int, len(pins))
	for _, pin := range pins {
		if _, twice := onDisk[pin.CategoryID]; !twice { // the first counts, as in the index
			onDisk[pin.CategoryID] = pin.Position
		}
	}
	if maps.Equal(onDisk, known) {
		return nil
	}
	if err := d.v.index.IndexPins(cardID, pins); err != nil {
		return err
	}
	// The names a card is filed under are searchable along with it.
	if card, err := d.v.repo.GetCard(cardID); err == nil {
		if err := d.v.index.IndexCard(card, time.Now().UTC(), d.v.projectContext(cardID)); err != nil {
			return err
		}
	}
	maps.Copy(known, onDisk)
	d.placementChanged(slices.Collect(maps.Keys(known))...)
	return nil
}

// tree takes in a change to the hierarchy. The cached tree is what the
// app last knew (treeChanged reads it back after every change of its
// own), so a tree on disk that equals it is not news.
func (d *diskChanges) tree() error {
	d.v.write.Lock()
	defer d.v.write.Unlock()
	fresh, err := readHierarchy(d.v.repo)
	if err != nil {
		return err
	}
	d.v.mu.Lock()
	known := d.v.tree
	d.v.tree = fresh
	d.v.mu.Unlock()
	if known != nil && reflect.DeepEqual(known.tree, fresh.tree) {
		return nil
	}
	d.v.hub.Publish(TopicTreeChanged, TreeChanged{})
	// Project names are searchable, and cards are found by them.
	_, err = d.v.index.IncrementalRefresh(d.v.repo.Root)
	return err
}

// projectTags takes in a change to a project's tags, which its view
// shows too.
func (d *diskChanges) projectTags(brand, stream, slug string) {
	h, err := d.v.loaded()
	if err != nil {
		return
	}
	for id, project := range h.projects {
		if project.brand == brand && project.stream == stream && project.Slug == slug {
			d.v.hub.Publish(TopicTagsChanged, TagsChanged{ProjectID: id})
			d.v.hub.Publish(TopicProjectChanged, ProjectChanged{ProjectID: id})
			return
		}
	}
}

// everything is for when the system lost track of what changed: reread
// it all, and have every client do the same.
func (d *diskChanges) everything() error {
	d.v.write.Lock()
	defer d.v.write.Unlock()
	d.v.forget()
	_, err := d.v.index.IncrementalRefresh(d.v.repo.Root)
	d.v.hub.Publish(TopicTreeChanged, TreeChanged{})
	d.v.hub.Publish(TopicTagsChanged, TagsChanged{})
	d.v.hub.Publish(TopicCardTypesChanged, CardTypesChanged{})
	if h, loadErr := d.v.loaded(); loadErr == nil {
		d.projectsChanged(slices.Collect(maps.Keys(h.projects)))
	}
	return err
}
