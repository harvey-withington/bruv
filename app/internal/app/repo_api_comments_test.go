package app

import (
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

const noSuchCard = "00000000-0000-4000-8000-000000000000"

func TestCardComments(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)
	f.topics()
	if comments := must(f.api.ListCardComments(id))(t); comments == nil || len(comments) != 0 {
		t.Fatalf("comments = %v, want an empty list, not null", comments)
	}

	first := must(f.api.CreateCardComment(id, CommentDraft{Author: " Harvey ", Text: "  Looks good  "}))(t)
	if first.ID == "" || first.Author != "Harvey" || first.Text != "Looks good" || first.CreatedAt.IsZero() {
		t.Fatalf("first = %+v", first)
	}
	second := must(f.api.CreateCardComment(id, CommentDraft{Text: "Me again"}))(t)
	if second.Author != "You" {
		t.Fatalf("author = %q, want the default", second.Author)
	}
	same(t, f.topics(), TopicCommentsChanged, TopicCommentsChanged)

	edited := must(f.api.UpdateCardComment(id, first.ID, " Looks great "))(t)
	if edited.Text != "Looks great" || edited.Author != "Harvey" || edited.UpdatedAt.Before(first.UpdatedAt) {
		t.Fatalf("edited = %+v", edited)
	}
	same(t, f.topics(), TopicCommentsChanged)

	comments := must(f.api.ListCardComments(id))(t)
	if len(comments) != 2 || comments[0].Text != "Looks great" || comments[1].ID != second.ID {
		t.Fatalf("comments = %+v, want both, oldest first", comments)
	}

	ok(t, f.api.DeleteCardComment(id, first.ID))
	same(t, f.topics(), TopicCommentsChanged)
	if comments := must(f.api.ListCardComments(id))(t); len(comments) != 1 || comments[0].ID != second.ID {
		t.Fatalf("comments = %+v", comments)
	}
}

func TestCommentsRefuseWhatTheyCannotDo(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)
	comment := must(f.api.CreateCardComment(id, CommentDraft{Text: "Hi"}))(t)
	f.topics()

	_, err := f.api.CreateCardComment(id, CommentDraft{Text: "   "})
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.UpdateCardComment(id, comment.ID, "")
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.ListCardComments(noSuchCard)
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.CreateCardComment(noSuchCard, CommentDraft{Text: "Hi"})
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.UpdateCardComment(id, "nope", "Hi")
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.UpdateCardComment(noSuchCard, comment.ID, "Hi")
	wantCode(t, err, core.ErrNotFound)
	wantCode(t, f.api.DeleteCardComment(id, "nope"), core.ErrNotFound)
	wantCode(t, f.api.DeleteCardComment(noSuchCard, comment.ID), core.ErrNotFound)
	same(t, f.topics())
	if comments := must(f.api.ListCardComments(id))(t); len(comments) != 1 || comments[0].Text != "Hi" {
		t.Fatalf("comments = %+v, want the one untouched", comments)
	}
}
