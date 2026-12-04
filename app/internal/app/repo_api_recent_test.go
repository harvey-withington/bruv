package app

import (
	"fmt"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func recentTitles(cards []RecentCard) []string {
	out := make([]string, len(cards))
	for i, card := range cards {
		out[i] = card.Title
	}
	return out
}

func TestListRecentCardsIsNewestFirstWithWhereEachIsFiled(t *testing.T) {
	f := newFixture(t)
	if cards := must(f.api.ListRecentCards(5))(t); cards == nil || len(cards) != 0 {
		t.Fatalf("cards = %#v, want an empty list, not null", cards)
	}
	a := f.card(t, "A", f.todo)
	f.card(t, "B", "")
	c := f.card(t, "C", f.done)
	ok(t, f.api.PinCard(c, f.todo, ""))

	cards := must(f.api.ListRecentCards(5))(t)
	same(t, recentTitles(cards), "C", "B", "A")
	if len(cards[0].Places) != 2 {
		t.Fatalf("C's places = %+v, want both categories", cards[0].Places)
	}
	f.wantPlace(t, &cards[0].Places[0], f.done, "Done")
	f.wantPlace(t, &cards[0].Places[1], f.todo, "To do")
	if cards[1].Places == nil || len(cards[1].Places) != 0 {
		t.Errorf("the unfiled card's places = %#v, want an empty list", cards[1].Places)
	}
	// The tile's own data comes with it.
	if cards[2].ID != a || cards[2].Tags == nil || cards[2].UpdatedAt.IsZero() {
		t.Errorf("A = %+v", cards[2])
	}

	// An edit brings a card to the front; filing it elsewhere does not.
	must(f.api.UpdateCard(a, core.CardEdit{Description: ptr("words")}))(t)
	ok(t, f.api.MoveCard(c, f.done, f.todo, ""))
	cards = must(f.api.ListRecentCards(5))(t)
	same(t, recentTitles(cards), "A", "C", "B")
	if !cards[0].HasDescription {
		t.Errorf("A = %+v", cards[0])
	}

	// A deleted card leaves the list.
	ok(t, f.api.DeleteCard(a))
	same(t, recentTitles(must(f.api.ListRecentCards(5))(t)), "C", "B")
}

func TestListRecentCardsLimit(t *testing.T) {
	f := newFixture(t)
	// Made within the same second, which is all the index tells apart:
	// the order must still be exact.
	for i := range 12 {
		f.card(t, fmt.Sprint("Card ", i), f.todo)
	}
	same(t, recentTitles(must(f.api.ListRecentCards(3))(t)), "Card 11", "Card 10", "Card 9")
	if got := must(f.api.ListRecentCards(0))(t); len(got) != 8 || got[0].Title != "Card 11" || got[7].Title != "Card 4" {
		t.Errorf("the default = %v, want the newest eight", recentTitles(got))
	}
	if got := must(f.api.ListRecentCards(-4))(t); len(got) != 8 {
		t.Errorf("a negative limit = %d cards, want the default eight", len(got))
	}
	if got := must(f.api.ListRecentCards(1 << 40))(t); len(got) != 12 {
		t.Errorf("a limit past the end = %d cards, want all 12", len(got))
	}
}

// A category deleted without its cards leaves pins behind for a moment;
// they are nowhere a client could show.
func TestListRecentCardsPassesOverPlacesThatAreGone(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)
	ok(t, f.api.PinCard(id, f.done, ""))
	ok(t, f.api.DeleteCategory(f.todo, CategoryCardsFate{}))
	cards := must(f.api.ListRecentCards(1))(t)
	if len(cards) != 1 || len(cards[0].Places) != 1 {
		t.Fatalf("cards = %+v", cards)
	}
	f.wantPlace(t, &cards[0].Places[0], f.done, "Done")
}
