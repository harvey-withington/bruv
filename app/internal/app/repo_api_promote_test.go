package app

import (
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/settings"
)

func TestANewProjectStartsWithACategory(t *testing.T) {
	f := newFixture(t)
	project := must(f.api.CreateProject(f.stream, "Fresh"))(t)
	view := must(f.api.GetProjectView(project.ID))(t)
	if len(view.Categories) != 1 || view.Categories[0].Name != "Ideas" {
		t.Fatalf("categories = %+v, want the one a project starts with", view.Categories)
	}

	// The preferences name it.
	must(f.svc.Server().UpdatePreferences(settings.PreferencesEdit{DefaultCategoryName: ptr("Backlog")}))(t)
	project = must(f.api.CreateProject(f.stream, "Fresher"))(t)
	view = must(f.api.GetProjectView(project.ID))(t)
	if len(view.Categories) != 1 || view.Categories[0].Name != "Backlog" {
		t.Fatalf("categories = %+v, want Backlog", view.Categories)
	}
}

func TestAProjectKeepsItsLastCategory(t *testing.T) {
	f := newFixture(t)
	ok(t, f.api.DeleteCategory(f.done, CategoryCardsFate{}))
	id := f.card(t, "Stays", f.todo)
	wantCode(t, f.api.DeleteCategory(f.todo, CategoryCardsFate{DeleteCards: true}), core.ErrInvalid)
	// Refused before anything was done with its cards.
	same(t, f.titles(t, f.todo), "Stays")
	if _, err := f.api.GetCard(id); err != nil {
		t.Fatalf("the card of a category that stayed: %v", err)
	}
}

func TestCreateProjectFromCard(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "Write a book", f.todo)
	must(f.api.UpdateCard(id, core.CardEdit{Description: ptr("Chapters, mostly."), Tags: ptr([]string{"writing"})}))(t)
	f.drain()

	promoted := must(f.api.CreateProjectFromCard(id, ProjectFromCard{StreamID: f.stream, Name: " The Book ", CopyDescription: true}))(t)
	if promoted.Project.Name != "The Book" || promoted.Project.Description != "Chapters, mostly." {
		t.Fatalf("project = %+v", promoted.Project)
	}
	if promoted.Category.Name != "Ideas" || promoted.Category.ProjectID != promoted.Project.ID {
		t.Fatalf("category = %+v", promoted.Category)
	}

	// The card is in the new project's category, and still where it was.
	detail := must(f.api.GetCard(id))(t)
	same(t, detail.CategoryIDs, f.todo, promoted.Category.ID)
	view := must(f.api.GetProjectView(promoted.Project.ID))(t)
	if len(view.Categories) != 1 || len(view.Categories[0].Cards) != 1 || view.Categories[0].Cards[0].ID != id {
		t.Fatalf("view = %+v", view.Categories)
	}
	// Its tags are ones the new project offers.
	if len(view.Tags) != 1 || view.Tags[0].Name != "writing" {
		t.Fatalf("project tags = %+v, want the card's", view.Tags)
	}
	if got := f.latest(t); got.Action != core.ActivityPinned || got.Place == nil || got.Place.CategoryID != promoted.Category.ID {
		t.Fatalf("activity = %+v, want the card pinned in the new category", got)
	}
}

func TestCreateProjectFromCardLeavesTheDescriptionUnlessAsked(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "Write a book", f.todo)
	must(f.api.UpdateCard(id, core.CardEdit{Description: ptr("Chapters, mostly.")}))(t)
	promoted := must(f.api.CreateProjectFromCard(id, ProjectFromCard{StreamID: f.stream, Name: "The Book"}))(t)
	if promoted.Project.Description != "" {
		t.Fatalf("description = %q, want none", promoted.Project.Description)
	}
}

func TestCreateProjectFromCardRefusals(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "Write a book", f.todo)
	projects := func() int {
		count := 0
		for _, brand := range must(f.api.GetTree())(t).Brands {
			for _, stream := range brand.Streams {
				count += len(stream.Projects)
			}
		}
		return count
	}
	before := projects()

	_, err := f.api.CreateProjectFromCard(id, ProjectFromCard{StreamID: f.stream, Name: "  "})
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.CreateProjectFromCard("nope", ProjectFromCard{StreamID: f.stream, Name: "X"})
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.CreateProjectFromCard(id, ProjectFromCard{StreamID: "nope", Name: "X"})
	wantCode(t, err, core.ErrNotFound)
	if after := projects(); after != before {
		t.Fatalf("projects = %d, want %d: a refusal makes nothing", after, before)
	}
}

func TestDeletingAProjectTagTakesItOffTheProjectsCards(t *testing.T) {
	f := newFixture(t)
	tags := must(f.api.CreateProjectTag(f.project, ProjectTagDraft{Name: "Bug", Color: "#ff0000"}))(t)
	bug := tags[0].ID
	tagged := f.card(t, "Tagged", f.todo)
	must(f.api.UpdateCard(tagged, core.CardEdit{Tags: ptr([]string{"bug", "keep"}), ProjectTagIDs: ptr([]string{bug})}))(t)
	// Filed twice in the project: still rewritten once.
	ok(t, f.api.PinCard(tagged, f.done, ""))
	plain := f.card(t, "Plain", f.todo)
	must(f.api.UpdateCard(plain, core.CardEdit{Tags: ptr([]string{"keep"})}))(t)
	// A card of another project keeps the name: the tag was this project's.
	other := must(f.api.CreateProject(f.stream, "Other"))(t)
	elsewhere := must(f.api.CreateCategory(other.ID, "Elsewhere"))(t).ID
	outside := must(f.api.CreateCard(CardDraft{Title: "Outside", CategoryID: elsewhere}))(t).ID
	must(f.api.UpdateCard(outside, core.CardEdit{Tags: ptr([]string{"Bug"})}))(t)
	plainRev := must(f.api.GetCard(plain))(t).Card.Rev
	f.drain()

	must(f.api.DeleteProjectTag(f.project, bug))(t)

	card := must(f.api.GetCard(tagged))(t).Card
	same(t, card.Tags, "keep")
	if len(card.ProjectTagIDs) != 0 {
		t.Fatalf("project tag ids = %v, want none", card.ProjectTagIDs)
	}
	if rev := must(f.api.GetCard(plain))(t).Card.Rev; rev != plainRev {
		t.Fatal("a card without the tag was rewritten")
	}
	same(t, must(f.api.GetCard(outside))(t).Card.Tags, "Bug")
	same(t, f.topics(), TopicCardUpdated, TopicTagsChanged, TopicProjectChanged)
}
