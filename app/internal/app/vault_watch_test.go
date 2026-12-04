package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
	"github.com/harvey-withington/bruv-2.0/app/internal/events"
	"github.com/harvey-withington/bruv-2.0/app/internal/reposync"
)

// root is the vault's folder, for a test to change it as another program
// would.
func (f *fixture) root() string { return f.api.v.repo.Root }

// await returns the first event the feed delivers that match accepts,
// failing the test if none comes in good time.
func (f *fixture) await(t *testing.T, what string, match func(events.Event) bool) events.Event {
	t.Helper()
	var seen []string
	timeout := time.After(10 * time.Second)
	for {
		select {
		case ev, open := <-f.feed.Events:
			if !open {
				t.Fatalf("the feed closed while waiting for %s", what)
			}
			if match(ev) {
				return ev
			}
			seen = append(seen, ev.Topic)
		case <-timeout:
			t.Fatalf("never told of %s; told of %v", what, seen)
		}
	}
}

func (f *fixture) awaitTopic(t *testing.T, topic string) events.Event {
	t.Helper()
	return f.await(t, topic, func(ev events.Event) bool { return ev.Topic == topic })
}

func (f *fixture) awaitProjectChanged(t *testing.T, projectID string) {
	t.Helper()
	f.await(t, "project.changed for "+projectID, func(ev events.Event) bool {
		changed, ok := ev.Payload.(ProjectChanged)
		return ok && changed.ProjectID == projectID
	})
}

// quiet waits long enough for the watcher to have handed over anything it
// was going to, and returns what the feed delivered meanwhile.
func (f *fixture) quiet() []string {
	time.Sleep(4 * reposync.Debounce)
	return topicsOf(f.drain())
}

// readJSONFile reads a vault file as loose JSON, to rewrite as another
// program would.
func readJSONFile(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	ok(t, err)
	var fields map[string]any
	ok(t, json.Unmarshal(raw, &fields))
	return fields
}

// writeOutside writes a vault file the way another program would: not
// through the repo, so the app has no note of it.
func writeOutside(t *testing.T, path string, content any) {
	t.Helper()
	raw, err := json.MarshalIndent(content, "", "  ")
	ok(t, err)
	ok(t, os.MkdirAll(filepath.Dir(path), 0o755))
	ok(t, os.WriteFile(path, raw, 0o644))
}

func TestTheAppsOwnWritesAreNotTakenForOutsideChanges(t *testing.T) {
	f := newFixture(t)

	// A bit of everything that writes to the vault.
	a := f.card(t, "A", f.todo)
	b := f.card(t, "B", f.todo)
	must(f.api.UpdateCard(a, core.CardEdit{Title: ptr("A2"), Tags: &[]string{"urgent"}}))(t)
	ok(t, f.api.MoveCard(a, f.todo, f.done, ""))
	ok(t, f.api.PinCard(b, f.done, a))
	ok(t, f.api.UnpinCard(b, f.todo))
	copied := must(f.api.CopyCard(a, f.todo, ""))(t)
	ok(t, f.api.DeleteCard(copied.ID))
	must(f.api.CreateCardComment(a, CommentDraft{Text: "Hello"}))(t)
	must(f.api.UpdateTagColor("urgent", "#ff0000"))(t)
	must(f.api.CreateProjectTag(f.project, ProjectTagDraft{Name: "Later"}))(t)
	must(f.api.CreateCardType(CardTypeDraft{Label: "Recipe"}))(t)

	extra := must(f.api.CreateCategory(f.project, "Extra"))(t)
	must(f.api.UpdateCategory(extra.ID, CategoryEdit{NodeEdit: NodeEdit{Name: ptr("Spare")}}))(t)
	ok(t, f.api.ReorderCategories(f.project, []string{extra.ID, f.todo, f.done}))
	f.card(t, "C", extra.ID)
	ok(t, f.api.DeleteCategory(extra.ID, CategoryCardsFate{MoveToCategoryID: f.todo}))

	// Folders renamed, copied and moved.
	must(f.api.UpdateProject(f.project, NodeEdit{Name: ptr("Renamed")}))(t)
	must(f.api.UpdateBrand(f.brand, BrandEdit{NodeEdit: NodeEdit{Name: ptr("Better Egg")}}))(t)
	elsewhere := must(f.api.CreateStream(f.brand, "Elsewhere"))(t)
	duplicate := must(f.api.CopyProject(f.project, elsewhere.ID))(t)
	must(f.api.MoveProject(f.project, elsewhere.ID))(t)
	ok(t, f.api.DeleteProject(duplicate.ID))

	f.drain()
	if echoes := f.quiet(); len(echoes) != 0 {
		t.Fatalf("the app's own writes came back as changes from outside: %v", echoes)
	}
}

func TestACardEditedOutsideIsIndexedAndAnnounced(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "Before", f.todo)
	f.drain()

	path := filepath.Join(f.root(), "cards", id+".json")
	card := readJSONFile(t, path)
	card["title"] = "Zebra crossing"
	writeOutside(t, path, card)

	ev := f.awaitTopic(t, TopicCardUpdated)
	updated := ev.Payload.(CardUpdated)
	if updated.Card.ID != id || updated.Card.Title != "Zebra crossing" || updated.Summary.Title != "Zebra crossing" {
		t.Fatalf("announced %+v", updated)
	}
	if found := must(f.api.SearchCards("zebra", 10))(t); len(found) != 1 {
		t.Fatalf("the search index was not brought up to date: %+v", found)
	}
	same(t, f.titles(t, f.todo), "Zebra crossing")

	// Told once: the same content is not news a second time.
	if again := f.quiet(); len(again) != 0 {
		t.Fatalf("announced again: %v", again)
	}
}

func TestACardThatArrivesFromOutsideShowsWhereItIsFiled(t *testing.T) {
	f := newFixture(t)
	f.drain()

	// As a sync brings them: the pins may land before the card.
	now := time.Now().UTC().Format(time.RFC3339)
	writeOutside(t, filepath.Join(f.root(), "pins", "from-afar", "pins.json"), map[string]any{
		"card_id": "from-afar",
		"pins": []map[string]any{{
			"card_id": "from-afar", "project_id": f.done, "category_id": f.done, "position": 0, "pinned_at": now,
		}},
	})
	writeOutside(t, filepath.Join(f.root(), "cards", "from-afar.json"), map[string]any{
		"id": "from-afar", "title": "Sent from afar", "type": "", "blocks": []any{}, "created_at": now, "updated_at": now,
	})

	sawCard, sawProject := false, false
	f.await(t, "the card and its project", func(ev events.Event) bool {
		switch payload := ev.Payload.(type) {
		case CardUpdated:
			sawCard = sawCard || payload.Card.ID == "from-afar"
		case ProjectChanged:
			sawProject = sawProject || payload.ProjectID == f.project
		}
		return sawCard && sawProject
	})
	same(t, f.titles(t, f.done), "Sent from afar")
	same(t, must(f.api.GetCard("from-afar"))(t).CategoryIDs, f.done)
	// Found by its project's name, which only its pins tie it to.
	if found := must(f.api.SearchCards("BRUV", 10))(t); len(found) != 1 {
		t.Fatalf("not found by the project it is filed in: %+v", found)
	}
}

func TestACardDeletedOutsideLeavesTheIndexAndIsAnnounced(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "Doomed", f.todo)
	f.card(t, "Stays", f.todo)
	f.drain()

	ok(t, os.Remove(filepath.Join(f.root(), "cards", id+".json")))
	ok(t, os.RemoveAll(filepath.Join(f.root(), "pins", id)))

	sawDeleted, sawProject := false, false
	f.await(t, "the deletion and its project", func(ev events.Event) bool {
		switch payload := ev.Payload.(type) {
		case CardDeleted:
			sawDeleted = sawDeleted || payload.CardID == id
		case ProjectChanged:
			sawProject = sawProject || payload.ProjectID == f.project
		}
		return sawDeleted && sawProject
	})
	if found := must(f.api.SearchCards("Doomed", 10))(t); len(found) != 0 {
		t.Fatalf("a card deleted outside is still found: %+v", found)
	}
	same(t, f.titles(t, f.todo), "Stays")
	if again := f.quiet(); slices.Contains(again, TopicCardDeleted) {
		t.Fatalf("the deletion was announced twice: %v", again)
	}
}

func TestACardRefiledOutsideMovesInItsProject(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "Mover", f.todo)
	f.drain()

	path := filepath.Join(f.root(), "pins", id, "pins.json")
	file := readJSONFile(t, path)
	pin := file["pins"].([]any)[0].(map[string]any)
	pin["category_id"], pin["project_id"] = f.done, f.done
	writeOutside(t, path, file)

	f.awaitProjectChanged(t, f.project)
	same(t, f.titles(t, f.todo))
	same(t, f.titles(t, f.done), "Mover")
	same(t, must(f.api.GetCard(id))(t).CategoryIDs, f.done)
}

func TestTheTreeChangedOutsideIsReloadedAndAnnounced(t *testing.T) {
	f := newFixture(t)
	tree := must(f.api.GetTree())(t)
	project := tree.Brands[0].Streams[0].Projects[0]
	brand, stream := tree.Brands[0].Slug, tree.Brands[0].Streams[0].Slug
	f.drain()

	// A category renamed in place, and one that is new.
	categories := filepath.Join(f.root(), "brands", brand, "streams", stream, "projects", project.Slug, "categories")
	todo := readJSONFile(t, filepath.Join(categories, "to-do.json"))
	todo["name"] = "Up next"
	writeOutside(t, filepath.Join(categories, "to-do.json"), todo)
	now := time.Now().UTC().Format(time.RFC3339)
	writeOutside(t, filepath.Join(categories, "someday.json"), map[string]any{
		"id": "cat-someday", "project_id": f.project, "name": "Someday", "slug": "someday", "position": 9,
		"created_at": now, "updated_at": now,
	})

	f.awaitTopic(t, TopicTreeChanged)
	var names []string
	for _, category := range must(f.api.GetTree())(t).Brands[0].Streams[0].Projects[0].Categories {
		names = append(names, category.Name)
	}
	same(t, names, "Up next", "Done", "Someday")
	// The new category is usable by its id at once.
	f.card(t, "One day", "cat-someday")

	f.drain()
	if again := f.quiet(); slices.Contains(again, TopicTreeChanged) {
		t.Fatalf("the tree was announced again though nothing more changed: %v", again)
	}
}

func TestSidecarsChangedOutsideAreAnnounced(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "Talked about", f.todo)
	tree := must(f.api.GetTree())(t)
	projectDir := filepath.Join(f.root(), "brands", tree.Brands[0].Slug, "streams", tree.Brands[0].Streams[0].Slug,
		"projects", tree.Brands[0].Streams[0].Projects[0].Slug)
	f.drain()

	now := time.Now().UTC().Format(time.RFC3339)
	writeOutside(t, filepath.Join(f.root(), "cards", id+".comments.json"), map[string]any{
		"card_id":  id,
		"comments": []map[string]any{{"id": "k1", "author": "Someone", "text": "From another machine", "created_at": now}},
	})
	ev := f.awaitTopic(t, TopicCommentsChanged)
	if got := ev.Payload.(CommentsChanged).CardID; got != id {
		t.Fatalf("comments changed for %q, want %q", got, id)
	}
	if comments := must(f.api.ListCardComments(id))(t); len(comments) != 1 || comments[0].Text != "From another machine" {
		t.Fatalf("comments = %+v", comments)
	}

	writeOutside(t, filepath.Join(f.root(), "tags.json"), map[string]any{"colors": map[string]string{"urgent": "#ff0000"}})
	ev = f.awaitTopic(t, TopicTagsChanged)
	if got := ev.Payload.(TagsChanged).ProjectID; got != "" {
		t.Fatalf("the vault's tag colours changed, yet project %q was named", got)
	}

	writeOutside(t, filepath.Join(projectDir, "tags.json"), map[string]any{"tags": []any{}})
	f.await(t, "the project's tags", func(ev events.Event) bool {
		changed, ok := ev.Payload.(TagsChanged)
		return ok && changed.ProjectID == f.project
	})
	f.awaitProjectChanged(t, f.project)

	must(f.api.ListCardTypes())(t) // the first listing writes the file, with the starter types
	f.drain()
	types := readJSONFile(t, filepath.Join(f.root(), "card_types.json"))
	types["note"] = "touched by hand"
	writeOutside(t, filepath.Join(f.root(), "card_types.json"), types)
	f.awaitTopic(t, TopicCardTypesChanged)
}

func TestACardCaughtHalfWrittenIsTakenInOnceItIsWhole(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "Before", f.todo)
	f.drain()

	path := filepath.Join(f.root(), "cards", id+".json")
	card := readJSONFile(t, path)
	card["title"] = "Whole again"
	whole, err := json.Marshal(card)
	ok(t, err)

	ok(t, os.WriteFile(path, whole[:len(whole)/2], 0o644))
	if got := f.quiet(); len(got) != 0 {
		t.Fatalf("half a card was announced: %v", got)
	}
	ok(t, os.WriteFile(path, whole, 0o644))
	if updated := f.awaitTopic(t, TopicCardUpdated).Payload.(CardUpdated); updated.Card.Title != "Whole again" {
		t.Fatalf("announced %+v", updated.Card)
	}
}

func TestWhatNoClientShowsIsNotAnnounced(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)
	f.drain()

	ok(t, os.MkdirAll(filepath.Join(f.root(), "attachments", id), 0o755))
	ok(t, os.WriteFile(filepath.Join(f.root(), "attachments", id, "f1"), []byte("bytes"), 0o644))
	ok(t, os.WriteFile(filepath.Join(f.root(), ".bruv", "scratch"), []byte("x"), 0o644))
	ok(t, os.WriteFile(filepath.Join(f.root(), "cards", id+".json.99.tmp"), []byte("{}"), 0o644))
	ok(t, os.WriteFile(filepath.Join(f.root(), "cards", id+".agent.json"), []byte("{}"), 0o644))

	if got := f.quiet(); len(got) != 0 {
		t.Fatalf("announced %v", got)
	}
}

func TestClosingAVaultStopsWatchingIt(t *testing.T) {
	data := datadir.At(t.TempDir())
	root := filepath.Join(t.TempDir(), "vault")
	first, err := New(Options{Data: data})
	ok(t, err)
	info := must(first.Server().CreateRepo(RepoDraft{Path: root, Name: "Vault"}))(t)
	first.Close()

	before := runtime.NumGoroutine()
	for i := range 3 {
		svc, err := New(Options{Data: data})
		ok(t, err)
		api := must(svc.Repo(info.ID))(t)
		if api.v.watcher == nil {
			t.Fatal("an open vault should be watched")
		}
		must(api.CreateBrand(fmt.Sprintf("Brand %d", i)))(t)
		svc.Close()
	}
	deadline := time.Now().Add(5 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			buf := make([]byte, 1<<16)
			t.Fatalf("%d goroutines before, %d after opening and closing the vault:\n%s",
				before, runtime.NumGoroutine(), buf[:runtime.Stack(buf, true)])
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Turning a vault off stops its watcher too, and on again restarts it.
	svc, err := New(Options{Data: data})
	ok(t, err)
	defer svc.Close()
	watcher := must(svc.Repo(info.ID))(t).v.watcher
	must(svc.Server().UpdateRepo(info.ID, RepoEdit{Disabled: ptr(true)}))(t)
	watcher.Stop() // already stopped: returns at once
	must(svc.Server().UpdateRepo(info.ID, RepoEdit{Disabled: ptr(false)}))(t)
	if again := must(svc.Repo(info.ID))(t).v.watcher; again == nil || again == watcher {
		t.Fatal("a vault turned back on should be watched afresh")
	}
}
