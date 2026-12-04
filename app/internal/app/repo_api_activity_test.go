package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/settings"
)

// activity is the vault's log, oldest first, as "action[:field] title".
func (f *fixture) activity(t *testing.T) []string {
	t.Helper()
	entries := must(f.api.ListActivity(0))(t)
	out := make([]string, len(entries))
	for i, e := range entries {
		text := e.Action
		if e.Field != "" {
			text += ":" + e.Field
		}
		out[len(entries)-1-i] = text + " " + e.CardTitle
	}
	return out
}

// latest is the newest entry of the log.
func (f *fixture) latest(t *testing.T) Activity {
	t.Helper()
	entries := must(f.api.ListActivity(1))(t)
	if len(entries) != 1 {
		t.Fatalf("the log has %d entries, want at least one", len(entries))
	}
	return entries[0]
}

func (f *fixture) wantPlace(t *testing.T, got *Place, categoryID, categoryName string) {
	t.Helper()
	want := Place{
		BrandID: f.brand, BrandName: "Good Egg", StreamID: f.stream, StreamName: "Apps",
		ProjectID: f.project, ProjectName: "BRUV", CategoryID: categoryID, CategoryName: categoryName,
	}
	if got == nil || *got != want {
		t.Fatalf("place = %+v, want %+v", got, want)
	}
}

func TestAnEmptyLogIsAnEmptyList(t *testing.T) {
	f := newFixture(t)
	if entries := must(f.api.ListActivity(10))(t); entries == nil || len(entries) != 0 {
		t.Fatalf("entries = %#v, want an empty list, not null", entries)
	}
}

func TestCreatingACardIsLoggedWithWhoAndWhere(t *testing.T) {
	f := newFixture(t)
	must(f.svc.Server().UpdateProfile(settings.ProfileEdit{DisplayName: ptr("Ada")}))(t)
	before := time.Now().UTC().Add(-time.Second)
	id := f.card(t, "Ship it", f.todo)

	e := f.latest(t)
	if e.Action != core.ActivityCreated || e.Field != "" || e.CardID != id || e.CardTitle != "Ship it" || !e.CardExists {
		t.Fatalf("entry = %+v", e)
	}
	if e.Actor != "Ada" || e.ActorType != "user" || e.ActorID != f.svc.settings.DeviceID() || e.ID == "" {
		t.Errorf("actor = %q (%s, %s)", e.Actor, e.ActorType, e.ActorID)
	}
	if e.Timestamp.Before(before) || e.Timestamp.After(time.Now().Add(time.Second)) {
		t.Errorf("timestamp = %v", e.Timestamp)
	}
	f.wantPlace(t, e.Place, f.todo, "To do")
}

// The log is in the vault, in the file and shape BRUV 1.0 wrote, so
// both read each other's: one JSON line per entry, in a file per writer.
func TestTheLogIsWrittenWhereBRUV1WroteIt(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "Ship it", f.todo)

	shard := filepath.Join(f.root(), "activity", f.svc.settings.DeviceID()+".jsonl")
	raw, err := os.ReadFile(shard)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 1 {
		t.Fatalf("%d lines, want one per entry:\n%s", len(lines), raw)
	}
	var line map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &line); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"actor": "User", "actor_type": "user", "actor_id": f.svc.settings.DeviceID(),
		"action": "created", "card_id": id, "card_title": "Ship it",
		"brand_slug": "good-egg", "stream_slug": "apps", "project_slug": "bruv",
		"brand_name": "Good Egg", "stream_name": "Apps", "project_name": "BRUV", "category_name": "To do",
		"brand_id": f.brand, "stream_id": f.stream, "project_id": f.project, "category_id": f.todo,
	}
	for key, value := range want {
		if line[key] != value {
			t.Errorf("%s = %v, want %v", key, line[key], value)
		}
	}
	for _, key := range []string{"id", "timestamp"} {
		if text, _ := line[key].(string); text == "" {
			t.Errorf("the line has no %s: %s", key, lines[0])
		}
	}
	if _, there := line["field"]; there {
		t.Errorf("an empty field was written: %s", lines[0])
	}
}

func TestEachPartOfAnEditIsLogged(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)
	due := "2027-01-02T15:04:05Z"

	must(f.api.UpdateCard(id, core.CardEdit{Title: ptr("B")}))(t)
	must(f.api.UpdateCard(id, core.CardEdit{Description: ptr("words")}))(t)
	must(f.api.UpdateCard(id, core.CardEdit{DueDate: &due}))(t)
	must(f.api.UpdateCard(id, core.CardEdit{Tags: ptr([]string{"x"})}))(t)
	must(f.api.UpdateCard(id, core.CardEdit{Blocks: ptr([]core.Block{{ID: "b1", Type: core.BlockText, Label: "Notes", Value: "hi"}})}))(t)
	same(t, f.activity(t),
		"created A", "updated_title:title B", "updated_field:description B",
		"updated_due_date:due date B", "updated_tags:tags B", "updated_field:content B")

	// One edit of several parts is an entry for each.
	must(f.api.UpdateCard(id, core.CardEdit{Title: ptr("C"), Description: ptr("more"), DueDate: ptr("")}))(t)
	same(t, f.activity(t)[6:], "updated_title:title C", "updated_field:description C", "updated_due_date:due date C")
	f.wantPlace(t, f.latest(t).Place, f.todo, "To do")
}

// Saving what is already there is not activity.
func TestAnEditThatChangesNothingIsNotLogged(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)
	blocks := []core.Block{{ID: "b1", Type: core.BlockChecklist, Label: "Steps", Value: []any{map[string]any{"id": "i1", "text": "one", "done": false}}}}
	must(f.api.UpdateCard(id, core.CardEdit{Blocks: &blocks, Tags: ptr([]string{"x"})}))(t)
	logged := len(f.activity(t))

	must(f.api.UpdateCard(id, core.CardEdit{Title: ptr("A"), Tags: ptr([]string{"x"})}))(t)
	// The editor sends every block back on each save, changed or not.
	stored := must(f.api.GetCard(id))(t).Card.Blocks
	must(f.api.UpdateCard(id, core.CardEdit{Blocks: &stored}))(t)
	must(f.api.UpdateCard(id, core.CardEdit{Blocks: &stored, Description: ptr("now with words")}))(t)

	got := f.activity(t)
	same(t, got[logged:], "updated_field:description A")
}

func TestPinningAndUnpinningAreLoggedWhereTheyHappen(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)

	ok(t, f.api.PinCard(id, f.done, ""))
	e := f.latest(t)
	if e.Action != core.ActivityPinned {
		t.Fatalf("entry = %+v", e)
	}
	// The category it was put in, not the first one it is filed in.
	f.wantPlace(t, e.Place, f.done, "Done")

	// Pinning it where it already is only moves it: nothing to log.
	ok(t, f.api.PinCard(id, f.done, ""))
	ok(t, f.api.MoveCard(id, f.done, f.done, ""))
	same(t, f.activity(t), "created A", "pinned A")

	ok(t, f.api.UnpinCard(id, f.todo))
	e = f.latest(t)
	if e.Action != core.ActivityUnpinned {
		t.Fatalf("entry = %+v", e)
	}
	f.wantPlace(t, e.Place, f.todo, "To do")

	// What fails is not logged.
	wantCode(t, f.api.PinCard(id, "no-such-category", ""), core.ErrNotFound)
	wantCode(t, f.api.PinCard(noSuchCard, f.todo, ""), core.ErrNotFound)
	if err := f.api.UnpinCard(id, f.todo); err == nil {
		t.Fatal("unpinning a card from where it isn't succeeded")
	}
	same(t, f.activity(t), "created A", "pinned A", "unpinned A")
}

func TestDeletingACardIsLoggedWithTheTitleAndPlaceItHad(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "Doomed", f.done)
	ok(t, f.api.DeleteCard(id))

	e := f.latest(t)
	if e.Action != core.ActivityDeleted || e.CardTitle != "Doomed" || e.CardID != id || e.CardExists {
		t.Fatalf("entry = %+v", e)
	}
	f.wantPlace(t, e.Place, f.done, "Done")
	// The entry of its creation now says the card is gone too.
	if created := must(f.api.ListActivity(0))(t)[1]; created.Action != core.ActivityCreated || created.CardExists {
		t.Errorf("created entry = %+v", created)
	}

	wantCode(t, f.api.DeleteCard(noSuchCard), core.ErrNotFound)
	same(t, f.activity(t), "created Doomed", "deleted Doomed")
}

func TestDeletingACategoryWithItsCardsLogsEachDeletion(t *testing.T) {
	f := newFixture(t)
	f.card(t, "A", f.todo)
	f.card(t, "B", f.todo)
	f.card(t, "Kept", f.done)
	ok(t, f.api.DeleteCategory(f.todo, CategoryCardsFate{DeleteCards: true}))
	same(t, f.activity(t)[3:], "deleted A", "deleted B")
}

func TestAnUnfiledCardHasNoPlace(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "Loose", "")
	if e := f.latest(t); e.Action != core.ActivityCreated || e.Place != nil {
		t.Fatalf("entry = %+v, want no place", e)
	}
	must(f.api.UpdateCard(id, core.CardEdit{Title: ptr("Looser")}))(t)
	if e := f.latest(t); e.Place != nil {
		t.Fatalf("place = %+v", e.Place)
	}
}

func TestCopyingTypingAndCommentingAreLogged(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)

	copied := must(f.api.CopyCard(id, f.done, ""))(t)
	e := f.latest(t)
	if e.Action != core.ActivityCreated || e.CardID != copied.ID {
		t.Fatalf("entry = %+v", e)
	}
	f.wantPlace(t, e.Place, f.done, "Done")

	must(f.api.ApplyCardType(id, "task"))(t)
	if e := f.latest(t); e.Action != core.ActivityUpdatedType || e.Field != "task" || e.CardID != id {
		t.Fatalf("entry = %+v", e)
	}
	// Applying the type it already has (to take its new fields) is no change of type.
	must(f.api.ApplyCardType(id, "task"))(t)
	if _, err := f.api.ApplyCardType(id, "no-such-type"); err == nil {
		t.Fatal("an unknown type was applied")
	}

	must(f.api.CreateCardComment(id, CommentDraft{Text: "Looks good"}))(t)
	if e := f.latest(t); e.Action != core.ActivityCommented || e.CardID != id || e.CardTitle != "A" {
		t.Fatalf("entry = %+v", e)
	}
	if _, err := f.api.CreateCardComment(id, CommentDraft{Text: "  "}); err == nil {
		t.Fatal("an empty comment was added")
	}

	got := f.activity(t)
	same(t, got[1:], "created "+copied.Title, "updated_type:task A", "commented A")
}

func TestACardThatCouldNotBeCreatedIsNotLogged(t *testing.T) {
	f := newFixture(t)
	if _, err := f.api.CreateCard(CardDraft{Title: "A", Type: "no-such-type"}); err == nil {
		t.Fatal("a card of an unknown type was created")
	}
	if _, err := f.api.CreateCard(CardDraft{Title: "A", CategoryID: "no-such-category"}); err == nil {
		t.Fatal("a card was created in a category that isn't there")
	}
	same(t, f.activity(t))
}

func TestListActivityIsNewestFirstAndLimited(t *testing.T) {
	f := newFixture(t)
	for i := range 5 {
		f.card(t, fmt.Sprint("Card ", i), f.todo)
	}
	entries := must(f.api.ListActivity(3))(t)
	if len(entries) != 3 || entries[0].CardTitle != "Card 4" || entries[2].CardTitle != "Card 2" {
		t.Fatalf("entries = %+v", entries)
	}
	// Zero or less means the default, which is more than five.
	if all := must(f.api.ListActivity(-1))(t); len(all) != 5 {
		t.Errorf("ListActivity(-1) = %d entries, want all 5", len(all))
	}
	// A limit no log could fill is cut down, not allocated for.
	if all := must(f.api.ListActivity(1 << 40))(t); len(all) != 5 {
		t.Errorf("ListActivity(huge) = %d entries, want all 5", len(all))
	}
}

// A vault from BRUV 1.0 brings its history: entries without ids, from
// other machines and from AI models. They are listed, and linked to the
// project by the slugs they carry.
func TestABRUV1HistoryIsListedAndLinked(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "Still here", f.todo)
	dir := filepath.Join(f.root(), "activity")
	lines := []string{
		`{"id":"e1","timestamp":"2025-03-01T09:00:00Z","actor_id":"dev-1","actor":"Harvey","actor_type":"user","action":"created","card_id":"` + id + `","card_title":"Was called this","brand_slug":"good-egg","stream_slug":"apps","project_slug":"bruv","brand_name":"Good Egg","stream_name":"Apps","project_name":"BRUV","category_name":"Done"}`,
		`{"id":"e2","timestamp":"2025-03-01T10:00:00Z","actor_id":"dev-1","actor":"Harvey","actor_type":"user","action":"updated_field","field":"description","card_id":"gone-card","card_title":"Gone","brand_slug":"good-egg","stream_slug":"apps","project_slug":"old-project","brand_name":"Good Egg","stream_name":"Apps","project_name":"Old project","category_name":"Ideas"}`,
		`this line is not JSON`,
		`{"id":"e3","timestamp":"2025-03-01T11:00:00Z","actor_id":"dev-1","actor":"Harvey","actor_type":"user","action":"deleted","card_id":"inbox-card","card_title":"From the inbox"}`,
	}
	if err := os.WriteFile(filepath.Join(dir, "dev-1.jsonl"), []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	llm := `{"id":"e4","timestamp":"2025-03-01T12:00:00Z","actor_id":"claude-sonnet","actor":"claude-sonnet","actor_type":"llm","action":"updated_tags","field":"tags","card_id":"` + id + `","card_title":"Still here","brand_slug":"good-egg","stream_slug":"apps","project_slug":"bruv","brand_name":"Good Egg","stream_name":"Apps","project_name":"BRUV","category_name":"A category since renamed"}` + "\n"
	if err := os.WriteFile(filepath.Join(dir, "claude-sonnet.jsonl"), []byte(llm), 0o644); err != nil {
		t.Fatal(err)
	}

	entries := must(f.api.ListActivity(0))(t)
	if len(entries) != 5 {
		t.Fatalf("%d entries, want this build's one and the four older ones", len(entries))
	}
	byID := map[string]Activity{}
	for _, e := range entries[1:] { // entries[0] is today's creation
		byID[e.ID] = e
	}
	if got := []string{entries[1].ID, entries[2].ID, entries[3].ID, entries[4].ID}; fmt.Sprint(got) != "[e4 e3 e2 e1]" {
		t.Errorf("order = %v, want newest first across both files", got)
	}

	e1 := byID["e1"]
	if e1.Actor != "Harvey" || e1.ActorID != "dev-1" || e1.CardTitle != "Was called this" || !e1.CardExists {
		t.Errorf("e1 = %+v", e1)
	}
	f.wantPlace(t, e1.Place, f.done, "Done")

	// A project that is no longer there: the names it had, nothing to link to.
	e2 := byID["e2"]
	if e2.CardExists || e2.Place == nil || *e2.Place != (Place{BrandName: "Good Egg", StreamName: "Apps", ProjectName: "Old project", CategoryName: "Ideas"}) {
		t.Errorf("e2 = %+v, place %+v", e2, e2.Place)
	}
	if e3 := byID["e3"]; e3.Place != nil || e3.Action != core.ActivityDeleted {
		t.Errorf("e3 = %+v", e3)
	}
	// The project is found; the category, renamed since, is not.
	e4 := byID["e4"]
	if e4.ActorType != "llm" || e4.Place == nil || e4.Place.ProjectID != f.project || e4.Place.CategoryID != "" || e4.Place.CategoryName != "A category since renamed" {
		t.Errorf("e4 = %+v, place %+v", e4, e4.Place)
	}
}

// Entries written by this build carry ids, so they still link after a
// rename changes every slug.
func TestEntriesStayLinkedThroughARename(t *testing.T) {
	f := newFixture(t)
	f.card(t, "A", f.todo)
	must(f.api.UpdateProject(f.project, NodeEdit{Name: ptr("BRUV Two")}))(t)
	must(f.api.UpdateCategory(f.todo, CategoryEdit{NodeEdit: NodeEdit{Name: ptr("Next")}}))(t)

	place := f.latest(t).Place
	if place == nil || place.ProjectID != f.project || place.CategoryID != f.todo {
		t.Fatalf("place = %+v, want it still linked", place)
	}
	// The names are the ones it had when it happened.
	if place.ProjectName != "BRUV" || place.CategoryName != "To do" {
		t.Errorf("names = %q, %q: history was rewritten", place.ProjectName, place.CategoryName)
	}

	// A category deleted since: the project still links, the category doesn't.
	ok(t, f.api.DeleteCategory(f.todo, CategoryCardsFate{}))
	place = f.latest(t).Place
	if place == nil || place.ProjectID != f.project || place.CategoryID != "" {
		t.Fatalf("place = %+v", place)
	}
}

func TestCommentsAreSignedWithTheProfileName(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)
	must(f.svc.Server().UpdateProfile(settings.ProfileEdit{DisplayName: ptr("  Ada  ")}))(t)
	if c := must(f.api.CreateCardComment(id, CommentDraft{Text: "Mine"}))(t); c.Author != "Ada" {
		t.Errorf("author = %q, want the profile's name", c.Author)
	}
	if c := must(f.api.CreateCardComment(id, CommentDraft{Author: "Bot", Text: "Not mine"}))(t); c.Author != "Bot" {
		t.Errorf("author = %q, want the one the draft names", c.Author)
	}
}
