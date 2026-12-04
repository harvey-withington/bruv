package app

import (
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func TestTagColors(t *testing.T) {
	f := newFixture(t)
	if colors := must(f.api.GetTagColors())(t); colors == nil || len(colors) != 0 {
		t.Fatalf("colors = %v, want an empty map", colors)
	}

	colors := must(f.api.UpdateTagColor(" urgent ", "#ff0000"))(t)
	if colors["urgent"] != "#ff0000" {
		t.Fatalf("colors = %v", colors)
	}
	// No colour given: one is picked, and a second tag gets a different one.
	colors = must(f.api.UpdateTagColor("later", ""))(t)
	colors = must(f.api.UpdateTagColor("someday", ""))(t)
	if colors["later"] == "" || colors["someday"] == "" || colors["later"] == colors["someday"] {
		t.Fatalf("colors = %v, want two different picked colours", colors)
	}
	// Picking again leaves a tag that has a colour alone.
	if again := must(f.api.UpdateTagColor("urgent", ""))(t); again["urgent"] != "#ff0000" {
		t.Fatalf("colors = %v, want urgent left as it was", again)
	}
	same(t, f.topics(), TopicTagsChanged, TopicTagsChanged, TopicTagsChanged, TopicTagsChanged)

	colors = must(f.api.DeleteTagColor("urgent"))(t)
	if _, has := colors["urgent"]; has || len(colors) != 2 {
		t.Fatalf("colors = %v", colors)
	}
	if stored := must(f.api.GetTagColors())(t); len(stored) != 2 {
		t.Fatalf("stored = %v", stored)
	}
	same(t, f.topics(), TopicTagsChanged)

	_, err := f.api.UpdateTagColor("  ", "#000000")
	wantCode(t, err, core.ErrInvalid)
}

// tagProjects drains the feed, keeping the project each tags.changed names.
func (f *fixture) tagProjects() []string {
	var out []string
	for {
		select {
		case ev := <-f.feed.Events:
			if changed, ok := ev.Payload.(TagsChanged); ok {
				out = append(out, changed.ProjectID)
			}
		default:
			return out
		}
	}
}

func TestProjectTags(t *testing.T) {
	f := newFixture(t)
	tags := must(f.api.CreateProjectTag(f.project, ProjectTagDraft{Name: " Bug ", Color: "#ff0000"}))(t)
	if len(tags) != 1 || tags[0].Name != "Bug" || tags[0].Color != "#ff0000" || tags[0].ID == "" {
		t.Fatalf("tags = %+v", tags)
	}
	same(t, f.topics(), TopicTagsChanged, TopicProjectChanged)
	bug := tags[0].ID

	// Without a colour the tag takes one, and the vault remembers it for
	// the name.
	tags = must(f.api.CreateProjectTag(f.project, ProjectTagDraft{Name: "Idea"}))(t)
	if len(tags) != 2 || tags[1].Color == "" {
		t.Fatalf("tags = %+v", tags)
	}
	same(t, f.tagProjects(), "", f.project)
	if colors := must(f.api.GetTagColors())(t); colors["Idea"] != tags[1].Color {
		t.Fatalf("vault-wide colours = %v, want Idea's", colors)
	}

	tags = must(f.api.UpdateProjectTag(f.project, bug, ProjectTagEdit{Name: ptr("Defect"), Icon: ptr("bug")}))(t)
	if tags[0].Name != "Defect" || tags[0].Icon != "bug" || tags[0].Color != "#ff0000" {
		t.Fatalf("tags = %+v", tags)
	}
	tags = must(f.api.UpdateProjectTag(f.project, bug, ProjectTagEdit{Color: ptr("#00ff00"), Icon: ptr("")}))(t)
	if tags[0].Name != "Defect" || tags[0].Icon != "" || tags[0].Color != "#00ff00" {
		t.Fatalf("tags = %+v", tags)
	}
	same(t, f.topics(), TopicTagsChanged, TopicProjectChanged, TopicTagsChanged, TopicProjectChanged)

	// The project's view carries them, and a card can wear them.
	if view := must(f.api.GetProjectView(f.project))(t); len(view.Tags) != 2 || view.Tags[0].Name != "Defect" {
		t.Fatalf("view tags = %+v", view.Tags)
	}
	id := f.card(t, "A", f.todo)
	f.topics()
	card := must(f.api.UpdateCard(id, core.CardEdit{ProjectTagIDs: ptr([]string{bug})}))(t)
	same(t, card.ProjectTagIDs, bug)
	same(t, f.topics(), TopicCardUpdated)
	if summary := must(f.api.GetProjectView(f.project))(t).Categories[0].Cards[0]; len(summary.ProjectTagIDs) != 1 {
		t.Fatalf("summary = %+v", summary)
	}
	if again := must(f.api.UpdateCard(id, core.CardEdit{ProjectTagIDs: ptr([]string{bug})}))(t); again.Rev != card.Rev {
		t.Fatal("the same tags again should write nothing")
	}
	if cleared := must(f.api.UpdateCard(id, core.CardEdit{ProjectTagIDs: ptr([]string(nil))}))(t); cleared.ProjectTagIDs == nil || len(cleared.ProjectTagIDs) != 0 {
		t.Fatalf("project tag ids = %v, want an empty list", cleared.ProjectTagIDs)
	}
	f.topics()

	tags = must(f.api.DeleteProjectTag(f.project, bug))(t)
	if len(tags) != 1 || tags[0].Name != "Idea" {
		t.Fatalf("tags = %+v", tags)
	}
	same(t, f.topics(), TopicTagsChanged, TopicProjectChanged)
	if last := must(f.api.DeleteProjectTag(f.project, tags[0].ID))(t); last == nil || len(last) != 0 {
		t.Fatalf("tags = %v, want an empty list, not null", last)
	}
	f.topics()

	_, err := f.api.CreateProjectTag(f.project, ProjectTagDraft{Name: " "})
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.CreateProjectTag("nope", ProjectTagDraft{Name: "x"})
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.UpdateProjectTag(f.project, bug, ProjectTagEdit{})
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.UpdateProjectTag(f.project, "nope", ProjectTagEdit{Icon: ptr("x")})
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.UpdateProjectTag("nope", bug, ProjectTagEdit{})
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.DeleteProjectTag(f.project, bug)
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.DeleteProjectTag("nope", bug)
	wantCode(t, err, core.ErrNotFound)
	same(t, f.topics())
}

func TestAProjectTagKeepsANameAndAColour(t *testing.T) {
	f := newFixture(t)
	tag := must(f.api.CreateProjectTag(f.project, ProjectTagDraft{Name: "Bug", Color: "#ff0000"}))(t)[0]
	_, err := f.api.UpdateProjectTag(f.project, tag.ID, ProjectTagEdit{Name: ptr(" ")})
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.UpdateProjectTag(f.project, tag.ID, ProjectTagEdit{Color: ptr("")})
	wantCode(t, err, core.ErrInvalid)
	if view := must(f.api.GetProjectView(f.project))(t); view.Tags[0] != tag {
		t.Fatalf("tag = %+v, want it untouched", view.Tags[0])
	}
}

func TestACardsTagsBecomeItsProjectsTags(t *testing.T) {
	f := newFixture(t)
	must(f.api.CreateProjectTag(f.project, ProjectTagDraft{Name: "Bug", Color: "#ff0000"}))(t)
	card := must(f.api.CreateCard(CardDraft{Title: "Crash on save", CategoryID: f.todo}))(t)

	// "bug" is the project's "Bug" already; "Urgent" is new to it.
	must(f.api.UpdateCard(card.ID, core.CardEdit{Tags: &[]string{"bug", "Urgent"}}))(t)
	view := must(f.api.GetProjectView(f.project))(t)
	if len(view.Tags) != 2 || view.Tags[0].Name != "Bug" || view.Tags[1].Name != "Urgent" || view.Tags[1].Color == "" {
		t.Fatalf("project tags = %+v, want Bug and a coloured Urgent", view.Tags)
	}

	// A card filed nowhere has no project to tell.
	loose := must(f.api.CreateCard(CardDraft{Title: "Loose"}))(t)
	must(f.api.UpdateCard(loose.ID, core.CardEdit{Tags: &[]string{"Someday"}}))(t)
	if view := must(f.api.GetProjectView(f.project))(t); len(view.Tags) != 2 {
		t.Fatalf("project tags = %+v, want them unchanged", view.Tags)
	}
}
