package importer

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

func TestExportProjectIsTheWholeProject(t *testing.T) {
	r := newVault(t)
	imported, err := ImportBoard(r, testBrand, testStream, mustParseBoard(t, fixtureBoard), BoardOptions{Archive: ArchiveSkip})
	if err != nil {
		t.Fatal(err)
	}
	project := imported.Project
	// One card filed in both categories, and a colour for a tag no card
	// of the project has.
	first := cardTitled(t, r, "First card")
	if err := r.PinCardAt(first.ID, imported.CategoryIDs[1], 1); err != nil {
		t.Fatal(err)
	}
	if _, err := r.SetTagColor("elsewhere", "#000000"); err != nil {
		t.Fatal(err)
	}

	export, err := ExportProject(r, testBrand, testStream, project.Slug)
	if err != nil {
		t.Fatal(err)
	}
	if export.FormatVersion != 1 || export.Source != "bruv" || time.Since(export.ExportedAt) > time.Minute {
		t.Errorf("header = version %d, source %q, at %v", export.FormatVersion, export.Source, export.ExportedAt)
	}
	if export.BrandSlug != testBrand || export.StreamSlug != testStream || export.Project.ID != project.ID {
		t.Errorf("project = %s/%s %s", export.BrandSlug, export.StreamSlug, export.Project.ID)
	}
	names := []string{}
	for _, category := range export.Categories {
		names = append(names, category.Name)
	}
	same(t, "categories", names, "To Do", "進行中")
	if len(export.Labels) != 4 || len(export.Members) != 1 {
		t.Errorf("labels = %d, members = %d", len(export.Labels), len(export.Members))
	}

	// Each card once, by category and then position.
	titles := []string{}
	for _, card := range export.Cards {
		titles = append(titles, card.Card.Title)
	}
	same(t, "cards", titles, "Zeroth card", "First card", "Second card")
	exported := export.Cards[1]
	if exported.CategoryID != imported.CategoryIDs[0] || exported.Position != 1 {
		t.Errorf("first card at %s #%d", exported.CategoryID, exported.Position)
	}
	if !slices.Equal(exported.OtherPins, []ExportedPin{{CategoryID: imported.CategoryIDs[1], Position: 1}}) {
		t.Errorf("other pins = %+v", exported.OtherPins)
	}
	if len(exported.Comments) != 2 || exported.Comments[0].Text != "The earlier comment." {
		t.Errorf("comments = %+v", exported.Comments)
	}
	if len(export.Cards[0].Comments) != 0 || len(export.Cards[0].OtherPins) != 0 {
		t.Errorf("a card with neither has %+v", export.Cards[0])
	}
	if len(export.TagColors) != 2 || export.TagColors["Bug"] == "" || export.TagColors["blue"] == "" {
		t.Errorf("tag colours = %v, want those of Bug and blue alone", export.TagColors)
	}
}

// What BRUV 1.0 wrote, and a reader of it expects: these names, at these
// places.
func TestExportProjectKeepsTheFormatOfVersionOne(t *testing.T) {
	r := newVault(t)
	imported, err := ImportBoard(r, testBrand, testStream, mustParseBoard(t, fixtureBoard), BoardOptions{Archive: ArchiveSkip})
	if err != nil {
		t.Fatal(err)
	}
	export, err := ExportProject(r, testBrand, testStream, imported.Project.Slug)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.MarshalIndent(export, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	var v1 struct {
		FormatVersion int               `json:"format_version"`
		ExportedAt    time.Time         `json:"exported_at"`
		Source        string            `json:"source"`
		Brand         string            `json:"brand_slug"`
		Stream        string            `json:"stream_slug"`
		Project       core.Project      `json:"project"`
		Categories    []core.Category   `json:"categories"`
		Labels        []core.ProjectTag `json:"labels"`
		Cards         []struct {
			Card       core.Card      `json:"card"`
			CategoryID string         `json:"category_id"`
			Position   int            `json:"position"`
			Comments   []core.Comment `json:"comments"`
		} `json:"cards"`
		TagColors map[string]string `json:"tag_colors"`
	}
	if err := json.Unmarshal(data, &v1); err != nil {
		t.Fatal(err)
	}
	if v1.FormatVersion != 1 || v1.Source != "bruv" || v1.Brand != testBrand || v1.Stream != testStream ||
		v1.Project.Name != "Demo Board" || len(v1.Categories) != 2 || len(v1.Labels) != 4 || len(v1.Cards) != 3 || len(v1.TagColors) != 2 {
		t.Errorf("read back as %+v", v1)
	}
	first := v1.Cards[1]
	if first.Card.Title != "First card" || first.CategoryID != imported.CategoryIDs[0] || first.Position != 1 || len(first.Comments) != 2 || len(first.Card.ProjectTagIDs) != 1 {
		t.Errorf("first card read back as %+v", first)
	}

	var keys map[string]json.RawMessage
	if err := json.Unmarshal(data, &keys); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"format_version", "exported_at", "source", "brand_slug", "stream_slug", "project", "categories", "labels", "cards"} {
		if _, ok := keys[key]; !ok {
			t.Errorf("the export has no %q", key)
		}
	}
}

func TestExportOfAnEmptyProjectHasListsNotNulls(t *testing.T) {
	r := newVault(t)
	project, _ := newCategory(t, r)
	export, err := ExportProject(r, testBrand, testStream, project)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(export)
	if err != nil {
		t.Fatal(err)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(data, &keys); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"categories", "labels", "cards"} {
		if string(keys[key]) == "null" || keys[key] == nil {
			t.Errorf("%q is %s, want a list", key, keys[key])
		}
	}
	if string(keys["labels"]) != "[]" || string(keys["cards"]) != "[]" {
		t.Errorf("labels = %s, cards = %s", keys["labels"], keys["cards"])
	}
	if _, err := ExportProject(r, testBrand, testStream, "nowhere"); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("a missing project gave %v, want not found", err)
	}
}
