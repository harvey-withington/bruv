package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func typeIDs(t *testing.T, f *fixture) []string {
	t.Helper()
	var ids []string
	for _, typ := range must(f.api.ListCardTypes())(t) {
		ids = append(ids, typ.ID)
	}
	return ids
}

func TestListCardTypesIsTheBuiltinsThenTheVaultsOwn(t *testing.T) {
	f := newFixture(t)
	types := must(f.api.ListCardTypes())(t)
	same(t, typeIDs(t, f), "brainstorm", "task", "reference", "agent", "feature", "episode")
	for _, typ := range types {
		if typ.Builtin != (typ.ID != "feature" && typ.ID != "episode") || typ.Color == "" || typ.TemplateID == "" {
			t.Errorf("type = %+v", typ)
		}
	}
	if templates := must(f.api.ListCardTemplates())(t); len(templates) != 6 {
		t.Fatalf("starter templates = %d, want one per type", len(templates))
	}
	same(t, f.topics()) // seeding the defaults is not a change to tell anyone about
}

func TestCreateUpdateAndDeleteACardType(t *testing.T) {
	f := newFixture(t)
	created := must(f.api.CreateCardType(CardTypeDraft{Label: " Field Note ", Color: "#123456", Icon: "leaf", Description: "Seen outdoors", AIHint: "sightings"}))(t)
	if created.ID != "field-note" || created.Label != "Field Note" || created.Icon != "leaf" || created.Builtin || created.AIHint != "sightings" {
		t.Fatalf("created = %+v", created)
	}
	// A label a seed type already has gets its own id.
	if again := must(f.api.CreateCardType(CardTypeDraft{Label: "Feature"}))(t); again.ID != "feature-2" {
		t.Fatalf("id = %q, want feature-2", again.ID)
	}
	same(t, f.topics(), TopicCardTypesChanged, TopicCardTypesChanged)

	updated := must(f.api.UpdateCardType(created.ID, CardTypeEdit{Label: ptr("Sighting"), Icon: ptr("")}))(t)
	if updated.ID != "field-note" || updated.Label != "Sighting" || updated.Icon != "" || updated.Color != "#123456" || updated.Description != "Seen outdoors" {
		t.Fatalf("updated = %+v", updated)
	}
	same(t, f.topics(), TopicCardTypesChanged)

	_, err := f.api.CreateCardType(CardTypeDraft{Label: " "})
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.UpdateCardType(created.ID, CardTypeEdit{Label: ptr(" ")})
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.UpdateCardType("nope", CardTypeEdit{Color: ptr("#000000")})
	wantCode(t, err, core.ErrNotFound)

	ok(t, f.api.DeleteCardType(created.ID))
	same(t, f.topics(), TopicCardTypesChanged)
	if slices.Contains(typeIDs(t, f), created.ID) {
		t.Fatal("the deleted type is still listed")
	}
	wantCode(t, f.api.DeleteCardType(created.ID), core.ErrNotFound)
	wantCode(t, f.api.DeleteCardType("task"), core.ErrInvalid)
	same(t, f.topics())
}

func TestABuiltinTypeTakesOnlyColourIconAndTemplate(t *testing.T) {
	f := newFixture(t)
	tmpl := must(f.api.CreateCardTemplate(CardTemplateDraft{Name: "Mine"}))(t)
	before := must(f.api.UpdateCardType("task", CardTypeEdit{Color: ptr("#123456"), Icon: ptr("rocket")}))(t)
	if !before.Builtin || before.Label != "Task" || before.Color != "#123456" || before.Icon != "rocket" || before.TemplateID == tmpl.ID {
		t.Fatalf("task = %+v", before)
	}
	// One field at a time: the others stay.
	after := must(f.api.UpdateCardType("task", CardTypeEdit{TemplateID: ptr(tmpl.ID)}))(t)
	if after.Color != "#123456" || after.Icon != "rocket" || after.TemplateID != tmpl.ID {
		t.Fatalf("task = %+v", after)
	}
	// An emptied colour goes back to the built-in one.
	if reset := must(f.api.UpdateCardType("task", CardTypeEdit{Color: ptr("")}))(t); reset.Color != "#38bdf8" {
		t.Fatalf("colour = %q, want the default back", reset.Color)
	}
	f.topics()

	for name, edit := range map[string]CardTypeEdit{
		"label":       {Label: ptr("Chore")},
		"description": {Description: ptr("x")},
		"ai hint":     {AIHint: ptr("x"), Color: ptr("#000000")},
	} {
		_, err := f.api.UpdateCardType("task", edit)
		if core.CodeOf(err) != core.ErrInvalid {
			t.Errorf("changing a built-in's %s: err = %v, want invalid", name, err)
		}
	}
	if task := must(f.api.UpdateCardType("task", CardTypeEdit{}))(t); task.Color != "#38bdf8" || task.Label != "Task" {
		t.Fatalf("a refused edit changed the type: %+v", task)
	}
}

func TestCardTemplates(t *testing.T) {
	f := newFixture(t)
	created := must(f.api.CreateCardTemplate(CardTemplateDraft{Name: " Recipe ", Blocks: []core.Block{
		{ID: "b1", Type: core.BlockList, Label: "Ingredients", Key: "ingredients", Value: []any{}},
	}}))(t)
	if created.ID == "" || created.Name != "Recipe" || len(created.Blocks) != 1 {
		t.Fatalf("created = %+v", created)
	}
	if bare := must(f.api.CreateCardTemplate(CardTemplateDraft{Name: "Bare"}))(t); bare.Blocks == nil {
		t.Fatal("a template with no blocks should have an empty list, not null")
	}
	same(t, f.topics(), TopicCardTypesChanged, TopicCardTypesChanged)

	renamed := must(f.api.UpdateCardTemplate(created.ID, CardTemplateEdit{Name: ptr("Dish")}))(t)
	if renamed.Name != "Dish" || len(renamed.Blocks) != 1 {
		t.Fatalf("renamed = %+v", renamed)
	}
	emptied := must(f.api.UpdateCardTemplate(created.ID, CardTemplateEdit{Blocks: ptr([]core.Block{})}))(t)
	if emptied.Name != "Dish" || len(emptied.Blocks) != 0 {
		t.Fatalf("emptied = %+v", emptied)
	}
	same(t, f.topics(), TopicCardTypesChanged, TopicCardTypesChanged)

	_, err := f.api.CreateCardTemplate(CardTemplateDraft{Name: ""})
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.UpdateCardTemplate(created.ID, CardTemplateEdit{Name: ptr(" ")})
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.UpdateCardTemplate("nope", CardTemplateEdit{})
	wantCode(t, err, core.ErrNotFound)

	ok(t, f.api.DeleteCardTemplate(created.ID))
	same(t, f.topics(), TopicCardTypesChanged)
	wantCode(t, f.api.DeleteCardTemplate(created.ID), core.ErrNotFound)
	if templates := must(f.api.ListCardTemplates())(t); len(templates) != 7 { // six starters and Bare
		t.Fatalf("templates = %d, want 7", len(templates))
	}
}

func TestCreateCardStartsWithItsTypesFields(t *testing.T) {
	f := newFixture(t)
	card := must(f.api.CreateCard(CardDraft{Title: "Ship it", Type: "task", CategoryID: f.todo}))(t)
	if card.Type != "task" || len(card.Blocks) == 0 {
		t.Fatalf("card = %+v, want a task with its fields", card)
	}
	keys := []string{}
	for _, block := range card.Blocks {
		keys = append(keys, block.Key)
	}
	if !slices.Contains(keys, "priority") || slices.Contains(keys, "description") {
		t.Fatalf("keys = %v, want the task's fields without the description every card has", keys)
	}
	if stored := must(f.api.GetCard(card.ID))(t); len(stored.Card.Blocks) != len(card.Blocks) {
		t.Fatalf("stored blocks = %d, returned %d", len(stored.Card.Blocks), len(card.Blocks))
	}
	same(t, f.topics(), TopicProjectChanged, TopicCardUpdated)

	if plain := must(f.api.CreateCard(CardDraft{Title: "Plain"}))(t); plain.Type != "" || len(plain.Blocks) != 0 {
		t.Fatalf("an untyped card should have no fields: %+v", plain)
	}
	_, err := f.api.CreateCard(CardDraft{Title: "x", Type: "made-up"})
	wantCode(t, err, core.ErrNotFound)
	if unfiled := must(f.api.ListUnfiledCards())(t); len(unfiled) != 1 {
		t.Fatalf("a refused create left a card behind: %+v", unfiled)
	}
}

func TestApplyCardType(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "A", f.todo)
	must(f.api.UpdateCard(id, core.CardEdit{Blocks: ptr([]core.Block{
		{ID: "mine", Type: core.BlockSelect, Label: "priority", Value: "high"},
	})}))(t)
	f.topics()

	card := must(f.api.ApplyCardType(id, "task"))(t)
	if card.Type != "task" || len(card.Blocks) < 2 {
		t.Fatalf("card = %+v", card)
	}
	// The card's own block of the same name became the type's field and
	// kept what it held.
	if first := card.Blocks[0]; first.ID != "mine" || first.Key != "priority" || first.Value != "high" {
		t.Fatalf("first block = %+v", first)
	}
	same(t, f.topics(), TopicCardUpdated)
	if summary := must(f.api.GetProjectView(f.project))(t).Categories[0].Cards[0]; summary.Type != "task" {
		t.Fatalf("summary = %+v", summary)
	}

	// The same type again is a refresh: nothing to add, nothing written.
	again := must(f.api.ApplyCardType(id, "task"))(t)
	if again.Rev != card.Rev {
		t.Fatalf("rev = %d, want %d: nothing changed", again.Rev, card.Rev)
	}
	same(t, f.topics())

	// A field the type gains later arrives on the next refresh.
	task := must(f.api.UpdateCardType("task", CardTypeEdit{}))(t)
	blocks := append(templateBlocks(t, f, task.TemplateID), core.Block{ID: "new", Type: core.BlockURL, Label: "Link", Key: "link", Value: ""})
	must(f.api.UpdateCardTemplate(task.TemplateID, CardTemplateEdit{Blocks: &blocks}))(t)
	refreshed := must(f.api.ApplyCardType(id, "task"))(t)
	if len(refreshed.Blocks) != len(card.Blocks)+1 || refreshed.Blocks[len(refreshed.Blocks)-1].Key != "link" {
		t.Fatalf("blocks = %+v, want the new field at the end", refreshed.Blocks)
	}

	untyped := must(f.api.ApplyCardType(id, ""))(t)
	if untyped.Type != "" || len(untyped.Blocks) != len(refreshed.Blocks) {
		t.Fatalf("untyped = %+v, want no type and its blocks kept", untyped)
	}

	_, err := f.api.ApplyCardType(id, "made-up")
	wantCode(t, err, core.ErrNotFound)
	_, err = f.api.ApplyCardType("00000000-0000-4000-8000-000000000000", "task")
	wantCode(t, err, core.ErrNotFound)
}

func templateBlocks(t *testing.T, f *fixture, templateID string) []core.Block {
	t.Helper()
	for _, tmpl := range must(f.api.ListCardTemplates())(t) {
		if tmpl.ID == templateID {
			return tmpl.Blocks
		}
	}
	t.Fatalf("no template %s", templateID)
	return nil
}

func TestCreateCardTypeFromCard(t *testing.T) {
	f := newFixture(t)
	id := f.card(t, "Episode 12", f.todo)
	must(f.api.UpdateCard(id, core.CardEdit{Blocks: ptr([]core.Block{
		{ID: "b1", Type: core.BlockText, Label: "Notes", Value: "draft notes"},
		{ID: "b2", Type: core.BlockChecklist, Label: "Shots", Value: []any{map[string]any{"id": "i1", "text": "intro", "done": true}}},
		{ID: "b3", Type: core.BlockText, Label: "Scratch", Value: "not part of it"},
	})}))(t)
	f.topics()

	info := must(f.api.CreateCardTypeFromCard(id, CardTypeFromCardDraft{
		Label: "Episode", Icon: "calendar", Color: "#ec4899",
		BlockIDs: []string{"b1", "b2"}, KeepValueBlockIDs: []string{"b2"},
	}))(t)
	// "episode" is a seed type, so this one gets the next id.
	if info.ID != "episode-2" || info.Label != "Episode" || info.Icon != "calendar" || info.TemplateID == "" || info.Builtin {
		t.Fatalf("info = %+v", info)
	}
	same(t, f.topics(), TopicCardTypesChanged, TopicCardUpdated)

	fields := templateBlocks(t, f, info.TemplateID)
	if len(fields) != 2 || fields[0].Key != "notes" || fields[0].Value != "" || fields[1].Key != "shots" {
		t.Fatalf("template = %+v", fields)
	}
	items, _ := fields[1].Value.([]any)
	if item, _ := items[0].(map[string]any); len(items) != 1 || item["text"] != "intro" || item["done"] != false {
		t.Fatalf("kept checklist = %+v, want its item, unticked", fields[1].Value)
	}

	card := must(f.api.GetCard(id))(t).Card
	if card.Type != info.ID || len(card.Blocks) != 3 || card.Blocks[0].Key != "notes" || card.Blocks[0].Value != "draft notes" || card.Blocks[2].Key != "" {
		t.Fatalf("card = %+v, want the new type, keys on the chosen blocks and no duplicates", card)
	}

	// A new card of the type starts with the fields, and the kept items.
	fresh := must(f.api.CreateCard(CardDraft{Title: "Episode 13", Type: info.ID}))(t)
	if len(fresh.Blocks) != 2 || fresh.Blocks[0].Value != "" {
		t.Fatalf("fresh = %+v", fresh.Blocks)
	}

	_, err := f.api.CreateCardTypeFromCard(id, CardTypeFromCardDraft{Label: "  "})
	wantCode(t, err, core.ErrInvalid)
	_, err = f.api.CreateCardTypeFromCard("00000000-0000-4000-8000-000000000000", CardTypeFromCardDraft{Label: "X"})
	wantCode(t, err, core.ErrNotFound)
}

func TestExportAndImportCardTypes(t *testing.T) {
	f := newFixture(t)
	tmpl := must(f.api.CreateCardTemplate(CardTemplateDraft{Name: "Recipe", Blocks: []core.Block{{ID: "b", Type: core.BlockList, Label: "Ingredients", Key: "ingredients"}}}))(t)
	must(f.api.CreateCardType(CardTypeDraft{Label: "Recipe", TemplateID: tmpl.ID}))(t)
	doc := must(f.api.ExportCardTypes())(t)
	if doc.Format != core.CardTypesFormat || doc.Version != 1 || len(doc.Types) != 3 || len(doc.Templates) != 7 || len(doc.BuiltinOverrides) != 4 {
		t.Fatalf("export = %+v", doc)
	}

	other := newFixture(t)
	result := must(other.api.ImportCardTypes(*doc, core.ImportMerge))(t)
	// The seed types are already there; every template is new to this
	// vault, the starters included (each vault mints its own).
	if result.TypesAdded != 1 || result.TypesSkipped != 2 || result.TemplatesAdded != 7 {
		t.Fatalf("result = %+v", result)
	}
	same(t, other.topics(), TopicCardTypesChanged)
	card := must(other.api.CreateCard(CardDraft{Title: "Soup", Type: "recipe"}))(t)
	if len(card.Blocks) != 1 || card.Blocks[0].Key != "ingredients" {
		t.Fatalf("a card of the imported type = %+v", card.Blocks)
	}

	again := must(other.api.ImportCardTypes(*doc, core.ImportMergeOverwrite))(t)
	if again.TypesOverwritten != 3 || again.TemplatesOverwritten != 7 || again.TypesAdded != 0 {
		t.Fatalf("again = %+v", again)
	}
	replaced := must(other.api.ImportCardTypes(core.CardTypesExport{Format: core.CardTypesFormat, Version: 1}, core.ImportReplace))(t)
	if replaced.TypesAdded != 0 {
		t.Fatalf("replaced = %+v", replaced)
	}
	same(t, typeIDs(t, other), "brainstorm", "task", "reference", "agent")

	_, err := other.api.ImportCardTypes(*doc, "sideways")
	wantCode(t, err, core.ErrInvalid)
	_, err = other.api.ImportCardTypes(core.CardTypesExport{Format: "nope"}, core.ImportMerge)
	wantCode(t, err, core.ErrInvalid)
}

func TestImportCardTypesFromAnotherVault(t *testing.T) {
	svc, _ := newService(t)
	open := func(name string) (string, *RepoAPI) {
		info := must(svc.Server().CreateRepo(RepoDraft{Path: filepath.Join(t.TempDir(), name), Name: name}))(t)
		return info.ID, must(svc.Repo(info.ID))(t)
	}
	sourceID, source := open("Source")
	_, target := open("Target")
	must(source.CreateCardType(CardTypeDraft{Label: "Recipe", Color: "#222222"}))(t)

	result := must(target.ImportCardTypesFromRepo(sourceID, core.ImportMerge))(t)
	if result.TypesAdded != 1 || result.TypesSkipped != 2 {
		t.Fatalf("result = %+v", result)
	}
	recipe := must(target.UpdateCardType("recipe", CardTypeEdit{}))(t)
	if recipe.Label != "Recipe" || recipe.Color != "#222222" {
		t.Fatalf("recipe = %+v", recipe)
	}

	_, err := target.ImportCardTypesFromRepo("nope", core.ImportMerge)
	wantCode(t, err, core.ErrNotFound)
	_, err = target.ImportCardTypesFromRepo(sourceID, "sideways")
	wantCode(t, err, core.ErrInvalid)
}

// A card types file that can't be read is reported, never papered over
// with the defaults: writing those would wipe the vault's own types.
func TestAnUnreadableCardTypesFileIsReportedAndLeftAlone(t *testing.T) {
	f := newFixture(t)
	must(f.api.CreateCardType(CardTypeDraft{Label: "Recipe"}))(t)
	path := filepath.Join(f.api.v.repo.Root, "card_types.json")
	torn := []byte(`{"types": [ {"id": "recipe"`)
	ok(t, os.WriteFile(path, torn, 0o644))

	_, err := f.api.ListCardTypes()
	wantCode(t, err, core.ErrInternal)
	_, err = f.api.ListCardTemplates()
	wantCode(t, err, core.ErrInternal)
	_, err = f.api.CreateCardType(CardTypeDraft{Label: "Another"})
	wantCode(t, err, core.ErrInternal)
	_, err = f.api.CreateCard(CardDraft{Title: "Soup", Type: "recipe"})
	wantCode(t, err, core.ErrInternal)
	// The built-in types still work.
	must(f.api.CreateCard(CardDraft{Title: "Ship it", Type: "task"}))(t)

	if got := must(os.ReadFile(path))(t); string(got) != string(torn) {
		t.Fatalf("card_types.json was rewritten after a failed read:\n%s", got)
	}
}
