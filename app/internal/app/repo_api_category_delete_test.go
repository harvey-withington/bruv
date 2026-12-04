package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/events"
)

// drain returns what the feed has delivered so far.
func (f *fixture) drain() []events.Event {
	var out []events.Event
	for {
		select {
		case ev := <-f.feed.Events:
			out = append(out, ev)
		default:
			return out
		}
	}
}

// changedProjects is the projects the events say have stale views.
func changedProjects(evs []events.Event) []string {
	var out []string
	for _, ev := range evs {
		if changed, ok := ev.Payload.(ProjectChanged); ok {
			out = append(out, changed.ProjectID)
		}
	}
	return out
}

// deletedCards is the cards the events say are gone.
func deletedCards(evs []events.Event) []string {
	var out []string
	for _, ev := range evs {
		if deleted, ok := ev.Payload.(CardDeleted); ok {
			out = append(out, deleted.CardID)
		}
	}
	return out
}

func topicsOf(evs []events.Event) []string {
	out := make([]string, len(evs))
	for i, ev := range evs {
		out[i] = ev.Topic
	}
	return out
}

// categoryIDsInTree is the project's categories as the tree lists them.
func (f *fixture) categoryIDsInTree(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, category := range must(f.api.GetProjectView(f.project))(t).Categories {
		out = append(out, category.ID)
	}
	return out
}

func TestDeletingACategoryWithTheZeroFateSaysOnlyThatTheTreeChanged(t *testing.T) {
	f := newFixture(t)
	f.card(t, "A", f.todo)
	f.drain()

	ok(t, f.api.DeleteCategory(f.todo, CategoryCardsFate{}))
	same(t, topicsOf(f.drain()), TopicTreeChanged)
}

func TestDeletingACategoryMovesItsCardsToTheEndOfAnother(t *testing.T) {
	f := newFixture(t)
	f.card(t, "Kept 1", f.done)
	f.card(t, "Kept 2", f.done)
	a := f.card(t, "A", f.todo)
	f.card(t, "B", f.todo)
	f.card(t, "C", f.todo)
	f.drain()

	ok(t, f.api.DeleteCategory(f.todo, CategoryCardsFate{MoveToCategoryID: f.done}))

	same(t, f.categoryIDsInTree(t), f.done)
	same(t, f.titles(t, f.done), "Kept 1", "Kept 2", "A", "B", "C")
	same(t, must(f.api.GetCard(a))(t).CategoryIDs, f.done)

	evs := f.drain()
	if got := topicsOf(evs); !slices.Contains(got, TopicTreeChanged) || slices.Contains(got, TopicCardDeleted) {
		t.Fatalf("topics = %v", got)
	}
	same(t, changedProjects(evs), f.project)
	// The project is told after the tree, so a reload sees the category gone.
	if last := evs[len(evs)-1]; last.Topic != TopicProjectChanged {
		t.Fatalf("the last event is %s, want %s", last.Topic, TopicProjectChanged)
	}
}

func TestMovedCardsLandOnceWhereTheyAlreadyWere(t *testing.T) {
	f := newFixture(t)
	both := f.card(t, "Both", f.todo)
	ok(t, f.api.PinCard(both, f.done, ""))
	f.card(t, "Only", f.todo)

	ok(t, f.api.DeleteCategory(f.todo, CategoryCardsFate{MoveToCategoryID: f.done}))

	same(t, f.titles(t, f.done), "Both", "Only")
	same(t, must(f.api.GetCard(both))(t).CategoryIDs, f.done)
}

func TestMovingACategorysCardsIsAllOrNothing(t *testing.T) {
	f := newFixture(t)
	f.card(t, "Plain", f.todo)
	must(f.api.CreateCard(CardDraft{Title: "Typed", Type: "task", CategoryID: f.todo}))(t)
	must(f.api.UpdateCategory(f.done, CategoryEdit{AcceptedTypes: &[]string{"reference"}}))(t)
	f.drain()

	err := f.api.DeleteCategory(f.todo, CategoryCardsFate{MoveToCategoryID: f.done})
	wantCode(t, err, core.ErrInvalid)

	same(t, f.categoryIDsInTree(t), f.todo, f.done)
	same(t, f.titles(t, f.todo), "Plain", "Typed")
	same(t, f.titles(t, f.done))
	if evs := f.drain(); len(evs) != 0 {
		t.Fatalf("a refusal changed nothing, yet published %v", topicsOf(evs))
	}
}

func TestACategorysCardsMoveOnlyWithinItsProject(t *testing.T) {
	f := newFixture(t)
	f.card(t, "A", f.todo)
	other := must(f.api.CreateProject(f.stream, "Other"))(t)
	elsewhere := must(f.api.CreateCategory(other.ID, "Elsewhere"))(t).ID
	f.drain()

	for name, fate := range map[string]CategoryCardsFate{
		"itself":          {MoveToCategoryID: f.todo},
		"another project": {MoveToCategoryID: elsewhere},
		"move and delete": {MoveToCategoryID: f.done, DeleteCards: true},
	} {
		wantCode(t, f.api.DeleteCategory(f.todo, fate), core.ErrInvalid)
		same(t, f.titles(t, f.todo), "A")
		if evs := f.drain(); len(evs) != 0 {
			t.Fatalf("%s: a refusal published %v", name, topicsOf(evs))
		}
	}
	wantCode(t, f.api.DeleteCategory(f.todo, CategoryCardsFate{MoveToCategoryID: "nope"}), core.ErrNotFound)
	same(t, f.titles(t, f.todo), "A")
}

func TestDeletingACategoryCanDeleteItsCards(t *testing.T) {
	f := newFixture(t)
	a := f.card(t, "Alpha", f.todo)
	b := f.card(t, "Bravo", f.todo)
	kept := f.card(t, "Kept", f.done)
	f.drain()

	ok(t, f.api.DeleteCategory(f.todo, CategoryCardsFate{DeleteCards: true}))

	for _, id := range []string{a, b} {
		_, err := f.api.GetCard(id)
		wantCode(t, err, core.ErrNotFound)
	}
	if detail := must(f.api.GetCard(kept))(t); detail.Card.Title != "Kept" {
		t.Fatalf("a card of another category was touched: %+v", detail)
	}
	same(t, f.categoryIDsInTree(t), f.done)
	if found := must(f.api.SearchCards("Alpha", 10))(t); len(found) != 0 {
		t.Fatalf("a deleted card is still found: %+v", found)
	}
	if unfiled := must(f.api.ListUnfiledCards())(t); len(unfiled) != 0 {
		t.Fatalf("deleted cards were left unfiled: %+v", unfiled)
	}

	evs := f.drain()
	same(t, deletedCards(evs), a, b)
	same(t, changedProjects(evs), f.project)
}

// v1 deleted such a card outright (its "delete the cards" was a loop of
// DeleteCard), and v2 keeps that: the method's comment says so.
func TestDeletedCardsGoFromEveryCategoryTheyWereFiledIn(t *testing.T) {
	f := newFixture(t)
	other := must(f.api.CreateProject(f.stream, "Other"))(t)
	elsewhere := must(f.api.CreateCategory(other.ID, "Elsewhere"))(t).ID
	shared := f.card(t, "Shared", f.todo)
	ok(t, f.api.PinCard(shared, elsewhere, ""))
	f.drain()

	ok(t, f.api.DeleteCategory(f.todo, CategoryCardsFate{DeleteCards: true}))

	_, err := f.api.GetCard(shared)
	wantCode(t, err, core.ErrNotFound)
	for _, category := range must(f.api.GetProjectView(other.ID))(t).Categories {
		if len(category.Cards) != 0 {
			t.Fatalf("the other project still shows the card in %s: %+v", category.Name, category.Cards)
		}
	}
	changed := changedProjects(f.drain())
	slices.Sort(changed)
	want := []string{f.project, other.ID}
	slices.Sort(want)
	same(t, changed, want...)
}

func TestAPinWithoutItsCardDoesNotBlockDeletingACategory(t *testing.T) {
	for name, fate := range map[string]func(f *fixture) CategoryCardsFate{
		"move":   func(f *fixture) CategoryCardsFate { return CategoryCardsFate{MoveToCategoryID: f.done} },
		"delete": func(*fixture) CategoryCardsFate { return CategoryCardsFate{DeleteCards: true} },
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			lost := f.card(t, "Lost", f.todo)
			f.card(t, "Here", f.todo)
			// The card's file went (a sync that has not finished); its pin stayed.
			ok(t, os.Remove(filepath.Join(f.api.v.repo.Root, "cards", lost+".json")))

			ok(t, f.api.DeleteCategory(f.todo, fate(f)))
			same(t, f.categoryIDsInTree(t), f.done)
		})
	}
}
