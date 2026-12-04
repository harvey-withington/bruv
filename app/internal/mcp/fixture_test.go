package mcp

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
)

// fixture is a real service with one vault ("Home") in a temporary
// folder: a brand, a stream and a project with two categories.
type fixture struct {
	t      *testing.T
	svc    *app.Service
	repoID string
	vault  *app.Tools
	// project, todo and done are ids.
	project, todo, done string
}

// place is where the fixture's project is, as a tool call names it.
var place = map[string]any{"brand": "Good Egg", "stream": "Apps", "project": "BRUV"}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	svc, err := app.New(app.Options{Data: datadir.At(t.TempDir())})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(svc.Close)
	info, err := svc.Server().CreateRepo(app.RepoDraft{Path: filepath.Join(t.TempDir(), "vault"), Name: "Home"})
	if err != nil {
		t.Fatal(err)
	}
	vault, err := svc.Tools(info.ID)
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{t: t, svc: svc, repoID: info.ID, vault: vault}
	brand := must(vault.CreateBrand("Good Egg"))(t)
	stream := must(vault.CreateStream(brand.ID, "Apps"))(t)
	project := must(vault.CreateProject(stream.ID, "BRUV"))(t)
	f.project = project.ID
	started := must(vault.GetProjectView(project.ID))(t).Categories
	f.todo = must(vault.CreateCategory(project.ID, "To do"))(t).ID
	f.done = must(vault.CreateCategory(project.ID, "Done"))(t).ID
	// The tests name their own categories; the one a project starts with
	// would only be in their way.
	for _, category := range started {
		if err := vault.DeleteCategory(category.ID, app.CategoryCardsFate{}); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func must[T any](v T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

// with is the fixture's project plus more arguments.
func with(more map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range place {
		out[k] = v
	}
	for k, v := range more {
		out[k] = v
	}
	return out
}

// jsonArgs is arguments as they arrive over the wire: numbers as
// float64, lists as []any.
func jsonArgs(t *testing.T, arguments map[string]any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(arguments)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// call runs a tool that should work and returns its answer's text.
func (f *fixture) call(name string, arguments map[string]any) string {
	f.t.Helper()
	result := Call(f.vault, name, jsonArgs(f.t, arguments))
	if result.IsError || len(result.Content) != 1 || result.Content[0].Type != "text" {
		f.t.Fatalf("%s failed: %+v", name, result)
	}
	return result.Content[0].Text
}

// object runs a tool that should work and answer with a JSON object.
func (f *fixture) object(name string, arguments map[string]any) map[string]any {
	f.t.Helper()
	var out map[string]any
	f.decode(f.call(name, arguments), &out)
	return out
}

// list runs a tool that should work and answer with a JSON array of
// objects.
func (f *fixture) list(name string, arguments map[string]any) []map[string]any {
	f.t.Helper()
	var out []map[string]any
	f.decode(f.call(name, arguments), &out)
	return out
}

func (f *fixture) decode(text string, into any) {
	f.t.Helper()
	if err := json.Unmarshal([]byte(text), into); err != nil {
		f.t.Fatalf("the answer isn't the JSON expected: %v: %s", err, text)
	}
}

// refused runs a tool that should fail, and checks it says why.
func (f *fixture) refused(name string, arguments map[string]any, want string) {
	f.t.Helper()
	result := Call(f.vault, name, jsonArgs(f.t, arguments))
	if !result.IsError || len(result.Content) != 1 {
		f.t.Fatalf("%s %v: want a failure, got %+v", name, arguments, result)
	}
	if text := result.Content[0].Text; !strings.HasPrefix(text, "error: ") || !strings.Contains(text, want) {
		f.t.Errorf("%s %v: failed with %q, want it to say %q", name, arguments, text, want)
	}
}

// card makes a card in "To do" and returns its id.
func (f *fixture) card(title string) string {
	f.t.Helper()
	return must(f.vault.CreateCard(app.CardDraft{Title: title, CategoryID: f.todo}))(f.t).ID
}

// read is a card as the vault has it now.
func (f *fixture) read(cardID string) core.Card {
	f.t.Helper()
	return must(f.vault.GetCard(cardID))(f.t).Card
}

// filedIn is the ids of the categories a card is filed in.
func (f *fixture) filedIn(cardID string) []string {
	f.t.Helper()
	return must(f.vault.GetCard(cardID))(f.t).CategoryIDs
}

// block is the card's block with this key or label.
func block(t *testing.T, card core.Card, name string) core.Block {
	t.Helper()
	for _, b := range card.Blocks {
		if b.Key == name || b.Label == name {
			return b
		}
	}
	t.Fatalf("the card has no block %q: %+v", name, card.Blocks)
	return core.Block{}
}

// texts is the text of each item of a list or checklist value, as it
// reads back from the vault.
func texts(t *testing.T, value any) []string {
	t.Helper()
	items, ok := value.([]any)
	if !ok {
		t.Fatalf("value is %T, want a list of items", value)
	}
	out := make([]string, len(items))
	for i, item := range items {
		out[i], _ = item.(map[string]any)["text"].(string)
	}
	return out
}

// typeBlockCount is how many blocks a card of the type starts with: the
// type's fields, less the description, which is the card's own.
func typeBlockCount(f *fixture, typeID string) int {
	n := 0
	for _, field := range f.vault.CardTypeFields(typeID) {
		if field.Key != "description" {
			n++
		}
	}
	return n
}
