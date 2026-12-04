package app

import (
	"encoding/base64"
	"errors"
	"slices"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func (f *fixture) tools(t *testing.T) *Tools {
	t.Helper()
	return must(f.svc.Tools(f.repoID))(t)
}

func TestToolsOfAVaultThatIsNotThere(t *testing.T) {
	svc, _ := newService(t)
	_, err := svc.Tools("nope")
	wantCode(t, err, core.ErrNotFound)
}

func TestEditCard(t *testing.T) {
	f := newFixture(t)
	tools := f.tools(t)
	id := f.card(t, "Before", f.todo)
	f.topics()

	card, changed, err := tools.EditCard(id, func(card *core.Card) error {
		card.Title = "  After  "
		card.Description = "Why"
		card.Tags = append(card.Tags, "travel")
		card.Blocks = append(card.Blocks, core.Block{ID: "blk-1", Type: core.BlockText, Label: "Notes", Value: "x"})
		return nil
	})
	ok(t, err)
	same(t, changed, "title", "description", "tags", "blocks")
	if card.Title != "After" {
		t.Errorf("title = %q, want it trimmed", card.Title)
	}
	stored := must(f.api.GetCard(id))(t).Card
	if stored.Title != "After" || stored.Description != "Why" || len(stored.Blocks) != 1 || !slices.Equal(stored.Tags, []string{"travel"}) {
		t.Errorf("stored = %+v", stored)
	}
	// Everyone is told, and the card's tag becomes the project's.
	if topics := f.topics(); !slices.Contains(topics, TopicCardUpdated) || !slices.Contains(topics, TopicTagsChanged) {
		t.Errorf("topics = %v", topics)
	}
	if tags := must(tools.ProjectTags(f.project))(t); len(tags) != 1 || tags[0].Name != "travel" {
		t.Errorf("the project's tags = %+v", tags)
	}
	// Each part that changed is in the activity log.
	fields := []string{}
	for _, entry := range must(f.api.ListActivity(10))(t) {
		if entry.CardID == id && entry.Action != core.ActivityCreated {
			fields = append(fields, entry.Field)
		}
	}
	slices.Sort(fields)
	same(t, fields, "content", "description", "tags", "title")
}

func TestEditCardThatChangesNothingTellsNobody(t *testing.T) {
	f := newFixture(t)
	tools := f.tools(t)
	id := f.card(t, "Same", f.todo)
	rev := must(f.api.GetCard(id))(t).Card.Rev
	f.topics()

	for name, fn := range map[string]func(*core.Card) error{
		"nothing touched":  func(*core.Card) error { return nil },
		"the same again":   func(card *core.Card) error { card.Title = "Same"; return nil },
		"said in so many":  func(*core.Card) error { return ErrUnchanged },
		"an empty tag set": func(card *core.Card) error { card.Tags = []string{}; return nil },
	} {
		card, changed, err := tools.EditCard(id, fn)
		if err != nil || len(changed) != 0 || card == nil || card.Rev != rev {
			t.Errorf("%s: card %+v, changed %v, err %v", name, card, changed, err)
		}
	}
	if topics := f.topics(); len(topics) != 0 {
		t.Errorf("topics = %v, want none", topics)
	}
}

func TestEditCardRefusals(t *testing.T) {
	f := newFixture(t)
	tools := f.tools(t)
	id := f.card(t, "Steady", f.todo)
	f.topics()
	broke := errors.New("a block said no")

	cases := []struct {
		name string
		fn   func(*core.Card) error
		code core.ErrorCode
	}{
		{"fn fails part way", func(card *core.Card) error { card.Title = "Half"; return broke }, core.ErrInternal},
		{"the type", func(card *core.Card) error { card.Type = "task"; return nil }, core.ErrInvalid},
		{"no title", func(card *core.Card) error { card.Title = "  "; return nil }, core.ErrInvalid},
	}
	for _, c := range cases {
		_, _, err := tools.EditCard(id, c.fn)
		wantCode(t, err, c.code)
	}
	if _, _, err := tools.EditCard(id, cases[0].fn); !errors.Is(err, broke) {
		t.Errorf("err = %v, want fn's own", err)
	}
	if card := must(f.api.GetCard(id))(t).Card; card.Title != "Steady" || card.Type != "" {
		t.Errorf("card = %+v, want it untouched", card)
	}
	if topics := f.topics(); len(topics) != 0 {
		t.Errorf("topics = %v, want none", topics)
	}
	_, _, err := tools.EditCard("00000000-0000-4000-8000-000000000000", func(*core.Card) error { return nil })
	wantCode(t, err, core.ErrNotFound)
}

func TestResolveAndCreateNamedCardType(t *testing.T) {
	f := newFixture(t)
	tools := f.tools(t)
	created, err := tools.CreateNamedCardType(CardTypeDraft{Label: "Recipe", Description: "Food"})
	ok(t, err)
	if created.ID != "recipe" || created.Color == "" || created.Builtin {
		t.Errorf("created = %+v", created)
	}
	cases := []struct{ name, want string }{
		{"task", "task"}, {"TASK", "task"}, {" Recipe ", "recipe"}, {"recipe", "recipe"}, {"", ""},
	}
	for _, c := range cases {
		if got, err := tools.ResolveCardType(c.name); err != nil || got != c.want {
			t.Errorf("ResolveCardType(%q) = %q, %v; want %q", c.name, got, err, c.want)
		}
	}
	_, err = tools.ResolveCardType("nope")
	wantCode(t, err, core.ErrNotFound)

	// A label that names a type, built in or not, is not made twice.
	for _, label := range []string{"recipe", "Task"} {
		_, err := tools.CreateNamedCardType(CardTypeDraft{Label: label})
		wantCode(t, err, core.ErrConflict)
	}
	if fields := tools.CardTypeFields(""); fields != nil {
		t.Errorf("an untyped card has fields: %+v", fields)
	}
	if fields := tools.CardTypeFields("task"); len(fields) == 0 {
		t.Error("the task type has no fields")
	}
}

func TestReadAttachment(t *testing.T) {
	f := newFixture(t)
	tools := f.tools(t)
	id := f.card(t, "Spec", f.todo)
	card := must(f.api.CreateCardAttachment(id, AttachmentDraft{Name: "notes.md", Data: base64.StdEncoding.EncodeToString([]byte("# Hi"))}))(t)
	att := card.FileAttachments[0]

	got, err := tools.ReadAttachment(id, att.ID)
	ok(t, err)
	if string(got.Data) != "# Hi" || got.Name != "notes.md" || got.ServedMime != "text/markdown" || got.ID != att.ID {
		t.Errorf("ReadAttachment = %+v", got)
	}
	_, err = tools.ReadAttachment(id, "nope")
	wantCode(t, err, core.ErrNotFound)
}

func TestVaultNameAndCardTagNames(t *testing.T) {
	f := newFixture(t)
	tools := f.tools(t)
	if got := tools.VaultName(); got != "Vault" {
		t.Errorf("VaultName = %q", got)
	}
	tags := must(f.api.CreateProjectTag(f.project, ProjectTagDraft{Name: "Urgent"}))(t)
	id := f.card(t, "Tagged", f.todo)
	card := must(f.api.UpdateCard(id, core.CardEdit{ProjectTagIDs: &[]string{tags[0].ID, "gone"}}))(t)

	named, members := tools.CardTagNames(card)
	same(t, named, "Urgent", "gone")
	if len(members) != 0 {
		t.Errorf("members = %v", members)
	}
	// Filed nowhere, there is no project to ask: the ids are all there is.
	ok(t, f.api.UnpinCard(id, f.todo))
	named, _ = tools.CardTagNames(card)
	same(t, named, tags[0].ID, "gone")
}
