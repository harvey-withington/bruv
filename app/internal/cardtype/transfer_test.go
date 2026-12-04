package cardtype

import (
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func exportDoc() core.CardTypesExport {
	return core.CardTypesExport{
		Format:  core.CardTypesFormat,
		Version: 1,
		Types: []core.UserCardType{
			{ID: "feature", Label: "Feature (theirs)", Color: "#111111", TemplateID: "tpl-shared"},
			{ID: "recipe", Label: "Recipe", Color: "#222222"},
		},
		Templates: []core.CardTemplate{
			{ID: "tpl-shared", Name: "Shared (theirs)", Blocks: []core.Block{{ID: "b", Type: core.BlockText, Label: "Notes", Key: "notes"}}},
			{ID: "tpl-new", Name: "New", Blocks: []core.Block{}},
		},
		BuiltinOverrides: map[string]core.BuiltinOverride{"task": {Color: "#333333"}},
	}
}

// seededWithShared is a catalog whose store already holds the seed types
// and a template with the id the import also carries.
func seededWithShared(t *testing.T) *Catalog {
	t.Helper()
	s, r := newMergeCatalog(t)
	s.ListTypes() // seed
	if _, err := r.UpdateUserTypeStore(func(store *core.UserTypeStore) error {
		store.Templates = append(store.Templates, core.CardTemplate{ID: "tpl-shared", Name: "Shared (ours)", Blocks: []core.Block{}})
		store.BuiltinOverrides = map[string]core.BuiltinOverride{"task": {Color: "#444444"}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestImportMergeAddsWhatIsMissingAndSkipsTheRest(t *testing.T) {
	s := seededWithShared(t)
	got, err := s.Import(exportDoc(), core.ImportMerge)
	if err != nil {
		t.Fatal(err)
	}
	want := core.CardTypesImportResult{TypesAdded: 1, TypesSkipped: 1, TemplatesAdded: 1, TemplatesSkipped: 1}
	if got != want {
		t.Fatalf("result = %+v, want %+v", got, want)
	}
	if feature := findType(t, s, "feature"); feature.Label != "Feature" {
		t.Errorf("an existing type was overwritten by a plain merge: %+v", feature)
	}
	if task := findType(t, s, "task"); task.Color != "#444444" {
		t.Errorf("an existing override was overwritten by a plain merge: %+v", task)
	}
	findType(t, s, "recipe")
}

func TestImportMergeOverwriteReplacesWhatIsShared(t *testing.T) {
	s := seededWithShared(t)
	got, err := s.Import(exportDoc(), core.ImportMergeOverwrite)
	if err != nil {
		t.Fatal(err)
	}
	want := core.CardTypesImportResult{TypesAdded: 1, TypesOverwritten: 1, TemplatesAdded: 1, TemplatesOverwritten: 1}
	if got != want {
		t.Fatalf("result = %+v, want %+v", got, want)
	}
	if feature := findType(t, s, "feature"); feature.Label != "Feature (theirs)" {
		t.Errorf("feature = %+v, want the imported one", feature)
	}
	if task := findType(t, s, "task"); task.Color != "#333333" {
		t.Errorf("task = %+v, want the imported override", task)
	}
	findType(t, s, "episode") // not in the import, so kept
	if blocks := s.TemplateBlocks("feature"); len(blocks) != 1 || blocks[0].Key != "notes" || blocks[0].ID == "b" {
		t.Errorf("feature's template blocks = %+v, want the imported template under a fresh id", blocks)
	}
}

func TestImportReplaceSwapsTheLot(t *testing.T) {
	s := seededWithShared(t)
	got, err := s.Import(exportDoc(), core.ImportReplace)
	if err != nil {
		t.Fatal(err)
	}
	if want := (core.CardTypesImportResult{TypesAdded: 2, TemplatesAdded: 2}); got != want {
		t.Fatalf("result = %+v, want %+v", got, want)
	}
	types := s.ListTypes()
	if len(types) != len(BuiltinTypes)+2 {
		t.Fatalf("types = %+v, want the built-ins and the two imported", types)
	}
	templates, _ := s.ListTemplates()
	if len(templates) != 2 || templates[0].Name != "Shared (theirs)" {
		t.Fatalf("templates = %+v", templates)
	}
}

func TestImportRefusesWhatItCannotRead(t *testing.T) {
	s := seededWithShared(t)
	_, err := s.Import(exportDoc(), "sideways")
	if core.CodeOf(err) != core.ErrInvalid {
		t.Errorf("unknown mode: err = %v, want invalid", err)
	}
	doc := exportDoc()
	doc.Format = "something-else"
	_, err = s.Import(doc, core.ImportMerge)
	if core.CodeOf(err) != core.ErrInvalid {
		t.Errorf("foreign format: err = %v, want invalid", err)
	}
	if _, err := s.Type("recipe"); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("a refused import must change nothing (err = %v)", err)
	}
}

func TestExportRoundTripsThroughAnotherRepo(t *testing.T) {
	source, sourceRepo := newMergeCatalog(t)
	tmpl, err := source.CreateTemplate("Recipe", []core.Block{{ID: "b", Type: core.BlockList, Label: "Ingredients", Key: "ingredients"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := source.CreateType(core.UserCardType{Label: "Recipe", Color: "#222222", TemplateID: tmpl.ID}); err != nil {
		t.Fatal(err)
	}
	doc, err := source.Export()
	if err != nil {
		t.Fatal(err)
	}
	if doc.Format != core.CardTypesFormat || doc.Version != 1 || len(doc.Templates) != 1 {
		t.Fatalf("export = %+v", doc)
	}

	viaDoc, _ := newMergeCatalog(t)
	if _, err := viaDoc.Import(doc, core.ImportMerge); err != nil {
		t.Fatal(err)
	}
	viaRepo, _ := newMergeCatalog(t)
	if _, err := viaRepo.ImportFromRepo(sourceRepo.Root, core.ImportMerge); err != nil {
		t.Fatal(err)
	}
	for name, s := range map[string]*Catalog{"document": viaDoc, "repo": viaRepo} {
		if blocks := s.TemplateBlocks("recipe"); len(blocks) != 1 || blocks[0].Key != "ingredients" {
			t.Errorf("import from a %s: recipe's blocks = %+v", name, blocks)
		}
	}

	_, err = viaRepo.ImportFromRepo(t.TempDir(), core.ImportMerge)
	if core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("a folder with no card types: err = %v, want not_found", err)
	}
}

func TestAnExportOfAnEmptyStoreHasEmptyLists(t *testing.T) {
	s, _ := newMergeCatalog(t)
	doc, err := s.Export()
	if err != nil {
		t.Fatal(err)
	}
	if doc.Types == nil || doc.Templates == nil {
		t.Fatalf("export = %+v, want empty lists, not null", doc)
	}
}
