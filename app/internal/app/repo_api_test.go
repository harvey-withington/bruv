package app

import (
	"path/filepath"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/events"
	"github.com/harvey-withington/bruv/app/internal/settings"
)

// fixture is a vault with one brand, stream and project, and two
// categories.
type fixture struct {
	svc                    *Service
	repoID                 string
	api                    *RepoAPI
	feed                   *events.Subscription // the vault's
	serverFeed             *events.Subscription
	brand, stream, project string
	todo, done             string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	svc, _ := newService(t)
	// No name in the profile, whatever account the tests run as: activity
	// and comments are then signed with the fallbacks.
	if _, err := svc.Server().UpdateProfile(settings.ProfileEdit{DisplayName: ptr("")}); err != nil {
		t.Fatal(err)
	}
	info, err := svc.Server().CreateRepo(RepoDraft{Path: filepath.Join(t.TempDir(), "vault"), Name: "Vault"})
	if err != nil {
		t.Fatal(err)
	}
	api, err := svc.Repo(info.ID)
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{svc: svc, repoID: info.ID, api: api}
	brand := must(api.CreateBrand("Good Egg"))(t)
	stream := must(api.CreateStream(brand.ID, "Apps"))(t)
	project := must(api.CreateProject(stream.ID, "BRUV"))(t)
	f.brand, f.stream, f.project = brand.ID, stream.ID, project.ID
	started := must(api.GetProjectView(project.ID))(t).Categories
	f.todo = must(api.CreateCategory(project.ID, "To do"))(t).ID
	f.done = must(api.CreateCategory(project.ID, "Done"))(t).ID
	// The tests name their own categories: the one a project starts with
	// would only be in their way.
	for _, category := range started {
		ok(t, api.DeleteCategory(category.ID, CategoryCardsFate{}))
	}

	hub, err := svc.Events(info.ID)
	if err != nil {
		t.Fatal(err)
	}
	f.feed = hub.Subscribe(events.Cursor{})
	t.Cleanup(f.feed.Close)
	f.serverFeed = svc.ServerEvents().Subscribe(events.Cursor{})
	t.Cleanup(f.serverFeed.Close)
	return f
}

// must unwraps a (value, error) pair, failing the test on an error.
func must[T any](v T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// topics drains what the feed has delivered so far.
func (f *fixture) topics() []string {
	var out []string
	for {
		select {
		case ev := <-f.feed.Events:
			out = append(out, ev.Topic)
		default:
			return out
		}
	}
}

// titles is the cards of a category in the project view, in order.
func (f *fixture) titles(t *testing.T, categoryID string) []string {
	t.Helper()
	view := must(f.api.GetProjectView(f.project))(t)
	for _, category := range view.Categories {
		if category.ID == categoryID {
			out := []string{}
			for _, card := range category.Cards {
				out = append(out, card.Title)
			}
			return out
		}
	}
	t.Fatalf("no category %s in the view", categoryID)
	return nil
}

func (f *fixture) card(t *testing.T, title, categoryID string) string {
	t.Helper()
	return must(f.api.CreateCard(CardDraft{Title: title, CategoryID: categoryID}))(t).ID
}

func same(t *testing.T, got []string, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestGetTreeIsTheWholeHierarchyInOrder(t *testing.T) {
	f := newFixture(t)
	must(f.api.CreateBrand("Second"))(t)

	tree := must(f.api.GetTree())(t)
	if len(tree.Brands) != 2 || tree.Brands[0].Name != "Good Egg" || tree.Brands[1].Name != "Second" {
		t.Fatalf("brands = %+v", tree.Brands)
	}
	project := tree.Brands[0].Streams[0].Projects[0]
	if project.Name != "BRUV" || len(project.Categories) != 2 || project.Categories[0].Name != "To do" {
		t.Fatalf("project = %+v", project)
	}
	if tree.Brands[1].Streams == nil {
		t.Fatal("an empty brand's streams should be an empty list, not null")
	}
}

func TestRenamingKeepsIdsAndChildrenReachable(t *testing.T) {
	f := newFixture(t)
	f.card(t, "A", f.todo)

	brand := must(f.api.UpdateBrand(f.brand, BrandEdit{NodeEdit: NodeEdit{Name: ptr("Better Egg"), Icon: ptr("egg")}, Website: ptr("https://example.test")}))(t)
	if brand.ID != f.brand || brand.Name != "Better Egg" || brand.Slug != "better-egg" || brand.Icon != "egg" || brand.Website != "https://example.test" {
		t.Fatalf("brand = %+v", brand)
	}
	stream := must(f.api.UpdateStream(f.stream, NodeEdit{Name: ptr("Software"), Description: ptr("All of it")}))(t)
	if stream.Name != "Software" || stream.Description != "All of it" {
		t.Fatalf("stream = %+v", stream)
	}
	project := must(f.api.UpdateProject(f.project, NodeEdit{Name: ptr("BRUV 2")}))(t)
	if project.ID != f.project || project.Name != "BRUV 2" {
		t.Fatalf("project = %+v", project)
	}
	category := must(f.api.UpdateCategory(f.todo, CategoryEdit{NodeEdit: NodeEdit{Name: ptr("Next")}, AcceptedTypes: ptr([]string{"note"})}))(t)
	if category.ID != f.todo || category.Name != "Next" || len(category.AcceptedTypes) != 1 {
		t.Fatalf("category = %+v", category)
	}

	// Everything is still where its id says, cards included.
	same(t, f.titles(t, f.todo), "A")
	for _, topic := range f.topics() {
		if topic != TopicTreeChanged && topic != TopicCardUpdated && topic != TopicProjectChanged {
			t.Fatalf("unexpected topic %s", topic)
		}
	}
}

func TestAnEditWithNothingInItChangesNothing(t *testing.T) {
	f := newFixture(t)
	brand := must(f.api.UpdateBrand(f.brand, BrandEdit{}))(t)
	if brand.Name != "Good Egg" {
		t.Fatalf("brand = %+v", brand)
	}
}

func TestUnknownIdsAreNotFound(t *testing.T) {
	f := newFixture(t)
	_, err := f.api.UpdateBrand("nope", BrandEdit{})
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.CreateStream("nope", "x")
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.CreateProject("nope", "x")
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.CreateCategory("nope", "x")
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.GetProjectView("nope")
	wantCode(t, err, core.ErrNotFound)
	wantCode(t, f.api.DeleteCategory("nope", CategoryCardsFate{}), core.ErrNotFound)
	_, err = f.api.CreateCard(CardDraft{Title: "x", CategoryID: "nope"})
	wantCode(t, err, core.ErrNotFound)
}

func TestReorderingEachLevel(t *testing.T) {
	f := newFixture(t)
	second := must(f.api.CreateBrand("Second"))(t)
	ok(t, f.api.ReorderBrands([]string{second.ID, f.brand}))
	ok(t, f.api.ReorderCategories(f.project, []string{f.done, f.todo}))
	stream2 := must(f.api.CreateStream(f.brand, "Games"))(t)
	ok(t, f.api.ReorderStreams(f.brand, []string{stream2.ID, f.stream}))
	project2 := must(f.api.CreateProject(f.stream, "UNCLI"))(t)
	ok(t, f.api.ReorderProjects(f.stream, []string{project2.ID, f.project}))

	tree := must(f.api.GetTree())(t)
	if tree.Brands[0].ID != second.ID {
		t.Fatalf("brands not reordered: %+v", tree.Brands)
	}
	egg := tree.Brands[1]
	if egg.Streams[0].ID != stream2.ID || egg.Streams[1].Projects[0].ID != project2.ID {
		t.Fatalf("streams or projects not reordered: %+v", egg.Streams)
	}
	if got := egg.Streams[1].Projects[1].Categories; got[0].ID != f.done || got[1].ID != f.todo {
		t.Fatalf("categories not reordered: %+v", got)
	}
	wantCode(t, f.api.ReorderBrands([]string{"nope", f.brand}), core.ErrNotFound)
}

func TestMovingAndCopyingAcrossTheHierarchy(t *testing.T) {
	f := newFixture(t)
	f.card(t, "A", f.todo)
	other := must(f.api.CreateBrand("Other"))(t)
	otherStream := must(f.api.CreateStream(other.ID, "Elsewhere"))(t)

	moved := must(f.api.MoveProject(f.project, otherStream.ID))(t)
	if moved.ID != f.project || moved.StreamID != otherStream.ID || moved.BrandID != other.ID {
		t.Fatalf("moved = %+v", moved)
	}
	same(t, f.titles(t, f.todo), "A") // the cards came along

	copied := must(f.api.CopyProject(f.project, f.stream))(t)
	if copied.ID == f.project || copied.StreamID != f.stream {
		t.Fatalf("copied = %+v", copied)
	}
	view := must(f.api.GetProjectView(copied.ID))(t)
	if len(view.Categories) != 2 || view.Categories[0].ID == f.todo {
		t.Fatalf("the copy should have its own two categories: %+v", view.Categories)
	}

	movedStream := must(f.api.MoveStream(otherStream.ID, f.brand))(t)
	if movedStream.BrandID != f.brand {
		t.Fatalf("stream = %+v", movedStream)
	}
	same(t, f.titles(t, f.todo), "A")
	must(f.api.CopyStream(f.stream, other.ID))(t)
	must(f.api.CopyBrand(f.brand))(t)
	if tree := must(f.api.GetTree())(t); len(tree.Brands) != 3 {
		t.Fatalf("brands = %d, want 3", len(tree.Brands))
	}
}

func TestDeletingACategoryUnfilesItsCards(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)
	ok(t, f.api.DeleteCategory(f.todo, CategoryCardsFate{}))

	detail := must(f.api.GetCard(id))(t)
	if len(detail.CategoryIDs) != 0 {
		t.Fatalf("the card should be unfiled, is in %v", detail.CategoryIDs)
	}
	view := must(f.api.GetProjectView(f.project))(t)
	if len(view.Categories) != 1 || view.Categories[0].ID != f.done {
		t.Fatalf("categories = %+v", view.Categories)
	}
}

func TestDeletingUpwardsRemovesTheBranch(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)
	ok(t, f.api.DeleteProject(f.project))
	_, err := f.api.GetProjectView(f.project)
	wantCode(t, err, core.ErrNotFound)
	ok(t, f.api.DeleteStream(f.stream))
	ok(t, f.api.DeleteBrand(f.brand))
	if tree := must(f.api.GetTree())(t); len(tree.Brands) != 0 {
		t.Fatalf("tree = %+v", tree)
	}
	if detail := must(f.api.GetCard(id))(t); detail.Card.Title != "A" || len(detail.CategoryIDs) != 0 {
		t.Fatalf("the card should survive, unfiled: %+v", detail)
	}
}

func TestCreateCardFilesItAtTheEnd(t *testing.T) {
	f := newFixture(t)
	f.card(t, "A", f.todo)
	f.card(t, "B", f.todo)
	unfiled := must(f.api.CreateCard(CardDraft{Title: "  Loose  "}))(t)

	same(t, f.titles(t, f.todo), "A", "B")
	if unfiled.Title != "Loose" || unfiled.Type != "" {
		t.Fatalf("unfiled = %+v", unfiled)
	}
	_, err := f.api.CreateCard(CardDraft{Title: " "})
	wantCode(t, err, core.ErrInvalid)
}

func TestACategoryRefusesTypesItDoesNotAccept(t *testing.T) {
	f := newFixture(t)
	must(f.api.UpdateCategory(f.done, CategoryEdit{AcceptedTypes: ptr([]string{"task"})}))(t)
	_, err := f.api.CreateCard(CardDraft{Title: "A", Type: "reference", CategoryID: f.done})
	wantCode(t, err, core.ErrInvalid)
	id := must(f.api.CreateCard(CardDraft{Title: "A", Type: "reference", CategoryID: f.todo}))(t).ID
	wantCode(t, f.api.MoveCard(id, f.todo, f.done, ""), core.ErrInvalid)
	same(t, f.titles(t, f.todo), "A")
}

func TestMoveCardWithinAndAcrossCategories(t *testing.T) {
	f := newFixture(t)
	a, b, c := f.card(t, "A", f.todo), f.card(t, "B", f.todo), f.card(t, "C", f.todo)
	d := f.card(t, "D", f.done)
	f.topics()

	ok(t, f.api.MoveCard(c, f.todo, f.todo, a)) // to the top
	same(t, f.titles(t, f.todo), "C", "A", "B")
	ok(t, f.api.MoveCard(c, f.todo, f.todo, "")) // to the end
	same(t, f.titles(t, f.todo), "A", "B", "C")
	ok(t, f.api.MoveCard(a, f.todo, f.todo, c)) // down one past B
	same(t, f.titles(t, f.todo), "B", "A", "C")
	ok(t, f.api.MoveCard(a, f.todo, f.todo, a)) // onto itself: stays
	same(t, f.titles(t, f.todo), "B", "A", "C")

	ok(t, f.api.MoveCard(b, f.todo, f.done, d))
	same(t, f.titles(t, f.todo), "A", "C")
	same(t, f.titles(t, f.done), "B", "D")

	for _, topic := range f.topics() {
		if topic != TopicProjectChanged {
			t.Fatalf("a move should only say the project changed, got %s", topic)
		}
	}
	wantCode(t, f.api.MoveCard(a, f.done, f.todo, ""), core.ErrNotFound)
}

func TestPositionsStayDenseAfterMoves(t *testing.T) {
	f := newFixture(t)
	a, b, c := f.card(t, "A", f.todo), f.card(t, "B", f.todo), f.card(t, "C", f.todo)
	ok(t, f.api.MoveCard(c, f.todo, f.todo, a))
	ok(t, f.api.MoveCard(b, f.todo, f.done, ""))

	for want, id := range []string{c, a} {
		pins := must(f.api.v.repo.ListCardPins(id))(t)
		if len(pins) != 1 || pins[0].Position != want {
			t.Fatalf("card %d: pins = %+v, want position %d", want, pins, want)
		}
	}
}

func TestPinUnpinAndCopy(t *testing.T) {
	f := newFixture(t)
	a := f.card(t, "A", f.todo)
	d := f.card(t, "D", f.done)

	ok(t, f.api.PinCard(a, f.done, d))
	same(t, f.titles(t, f.done), "A", "D")
	same(t, f.titles(t, f.todo), "A")
	if detail := must(f.api.GetCard(a))(t); len(detail.CategoryIDs) != 2 {
		t.Fatalf("category ids = %v", detail.CategoryIDs)
	}
	ok(t, f.api.PinCard(a, f.done, "")) // pinning where it already is just moves it
	same(t, f.titles(t, f.done), "D", "A")

	ok(t, f.api.UnpinCard(a, f.todo))
	same(t, f.titles(t, f.todo))
	wantCode(t, f.api.UnpinCard(a, f.todo), core.ErrNotFound)

	copied := must(f.api.CopyCard(a, f.todo, ""))(t)
	if copied.ID == a || copied.Title == "" {
		t.Fatalf("copied = %+v", copied)
	}
	if got := f.titles(t, f.todo); len(got) != 1 {
		t.Fatalf("the copy should be filed in To do: %v", got)
	}
}

func TestUpdateCard(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)
	f.topics()

	card := must(f.api.UpdateCard(id, core.CardEdit{
		Title:       ptr("  Renamed "),
		Description: ptr("Body"),
		DueDate:     ptr("2027-01-02T00:00:00Z"),
		Tags:        ptr([]string{"x", "y"}),
		Blocks: ptr([]core.Block{{ID: "b1", Type: core.BlockChecklist, Label: "Steps", Value: []any{
			map[string]any{"id": "1", "text": "one", "done": true},
			map[string]any{"id": "2", "text": "two", "done": false},
		}}}),
	}))(t)
	if card.Title != "Renamed" || card.Description != "Body" || card.DueDate == nil || card.Rev != 2 {
		t.Fatalf("card = %+v", card)
	}
	// The tags are new to the card's project, which takes them on.
	same(t, f.topics(), TopicTagsChanged, TopicProjectChanged, TopicCardUpdated)

	summary := must(f.api.GetProjectView(f.project))(t).Categories[0].Cards[0]
	if summary.Title != "Renamed" || !summary.HasDescription || summary.ChecklistDone != 1 || summary.ChecklistTotal != 2 || len(summary.Tags) != 2 {
		t.Fatalf("summary = %+v", summary)
	}

	// Saying the same again writes nothing and tells no one.
	again := must(f.api.UpdateCard(id, core.CardEdit{Title: ptr("Renamed"), Description: ptr("Body")}))(t)
	if again.Rev != 2 {
		t.Fatalf("rev = %d, want 2: nothing changed", again.Rev)
	}
	cleared := must(f.api.UpdateCard(id, core.CardEdit{DueDate: ptr("")}))(t)
	if cleared.DueDate != nil {
		t.Fatal("an empty due date should clear it")
	}

	_, err := f.api.UpdateCard(id, core.CardEdit{Title: ptr(" ")})
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.UpdateCard(id, core.CardEdit{DueDate: ptr("next week")})
	wantCode(t, err, core.ErrInvalid)
}

func TestDeleteCard(t *testing.T) {
	f := newFixture(t)
	a := f.card(t, "A", f.todo)
	f.card(t, "B", f.todo)
	f.topics()

	ok(t, f.api.DeleteCard(a))
	same(t, f.titles(t, f.todo), "B")
	same(t, f.topics(), TopicCardDeleted, TopicChatsDeleted, TopicProjectChanged)
	_, err := f.api.GetCard(a)
	wantCode(t, err, core.ErrNotFound)
}
