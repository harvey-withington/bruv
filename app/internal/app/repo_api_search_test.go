package app

import (
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func summaryTitles(cards []CardSummary) []string {
	out := []string{}
	for _, card := range cards {
		out = append(out, card.Title)
	}
	return out
}

func resultTitles(results []CardSearchResult) []string {
	out := []string{}
	for _, result := range results {
		out = append(out, result.Title)
	}
	return out
}

func TestListUnfiledCardsIsNewestFirst(t *testing.T) {
	f := newFixture(t)
	if cards := must(f.api.ListUnfiledCards())(t); cards == nil || len(cards) != 0 {
		t.Fatalf("cards = %v, want an empty list, not null", cards)
	}
	f.card(t, "Filed", f.todo)
	old := must(f.api.CreateCard(CardDraft{Title: "Old"}))(t).ID
	time.Sleep(5 * time.Millisecond) // the order is by time changed
	must(f.api.CreateCard(CardDraft{Title: "New", Type: "task"}))(t)

	cards := must(f.api.ListUnfiledCards())(t)
	same(t, summaryTitles(cards), "New", "Old")
	if cards[0].Type != "task" || cards[0].Tags == nil {
		t.Fatalf("summary = %+v", cards[0])
	}

	// Changing a card brings it to the top; filing it takes it off the
	// list; unfiling it puts it back.
	time.Sleep(5 * time.Millisecond)
	must(f.api.UpdateCard(old, core.CardEdit{Description: ptr("now with a body")}))(t)
	same(t, summaryTitles(must(f.api.ListUnfiledCards())(t)), "Old", "New")
	ok(t, f.api.PinCard(old, f.done, ""))
	same(t, summaryTitles(must(f.api.ListUnfiledCards())(t)), "New")
	ok(t, f.api.UnpinCard(old, f.done))
	same(t, summaryTitles(must(f.api.ListUnfiledCards())(t)), "Old", "New")
}

func TestSearchCards(t *testing.T) {
	f := newFixture(t)
	filed := must(f.api.CreateCard(CardDraft{Title: "Premiere checklist", Type: "task", CategoryID: f.todo}))(t)
	must(f.api.UpdateCard(filed.ID, core.CardEdit{Description: ptr("Book the venue"), Tags: ptr([]string{"launch"})}))(t)
	must(f.api.CreateCard(CardDraft{Title: "Premiere poster"}))(t)
	must(f.api.CreateCard(CardDraft{Title: "Groceries"}))(t)

	results := must(f.api.SearchCards("prem", 0))(t)
	if len(results) != 2 {
		t.Fatalf("results = %+v, want both premiere cards", results)
	}
	for _, result := range results {
		switch result.Title {
		case "Premiere checklist":
			if result.CardID != filed.ID || result.Type != "task" || result.ProjectContext != "Good Egg › Apps › BRUV" {
				t.Errorf("result = %+v", result)
			}
		case "Premiere poster":
			if result.Type != "" || result.ProjectContext != "" {
				t.Errorf("result = %+v", result)
			}
		default:
			t.Errorf("unexpected result %+v", result)
		}
	}

	same(t, resultTitles(must(f.api.SearchCards("venue", 10))(t)), "Premiere checklist")  // the body
	same(t, resultTitles(must(f.api.SearchCards("launch", 10))(t)), "Premiere checklist") // a tag
	if limited := must(f.api.SearchCards("premiere", 1))(t); len(limited) != 1 {
		t.Fatalf("limited = %+v, want one", limited)
	}
	for _, query := range []string{"", "   ", "nothing-like-it"} {
		if none := must(f.api.SearchCards(query, 10))(t); none == nil || len(none) != 0 {
			t.Fatalf("SearchCards(%q) = %v, want an empty list, not null", query, none)
		}
	}
	// What a person types is text, not query syntax.
	must(f.api.SearchCards(`non-fiction: "quoted`, 10))(t)
}

func TestSearchUnfiledCards(t *testing.T) {
	f := newFixture(t)
	f.card(t, "Premiere checklist", f.todo)
	loose := must(f.api.CreateCard(CardDraft{Title: "Premiere poster"}))(t).ID

	same(t, resultTitles(must(f.api.SearchUnfiledCards("premiere", 0))(t)), "Premiere poster")
	ok(t, f.api.PinCard(loose, f.todo, ""))
	if none := must(f.api.SearchUnfiledCards("premiere", 0))(t); none == nil || len(none) != 0 {
		t.Fatalf("results = %v, want none once the card is filed", none)
	}
	if all := must(f.api.SearchCards("premiere", 0))(t); len(all) != 2 {
		t.Fatalf("results = %+v, want both", all)
	}
}
