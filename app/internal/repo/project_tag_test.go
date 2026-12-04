package repo

import (
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// helper to set up a repo with a brand/stream/project for tag tests
func setupProjectTagTestRepo(t *testing.T) (*Repository, string, string, string) {
	t.Helper()
	r := setupTestRepo(t)
	r.CreateBrand("Brand")
	r.CreateStream("brand", "Stream")
	r.CreateProject("brand", "stream", "Project")
	return r, "brand", "stream", "project"
}

func TestGetProjectTagsEmpty(t *testing.T) {
	r, b, s, p := setupProjectTagTestRepo(t)
	tags, err := r.ListProjectTags(b, s, p)
	if err != nil {
		t.Fatalf("ListProjectTags: %v", err)
	}
	if len(tags) != 0 {
		t.Errorf("expected empty tags, got %d", len(tags))
	}
}

func TestAddProjectTagAutoColor(t *testing.T) {
	r, b, s, p := setupProjectTagTestRepo(t)
	tags, err := r.CreateProjectTag(b, s, p, "Bug", "")
	if err != nil {
		t.Fatalf("CreateProjectTag: %v", err)
	}
	if len(tags) != 1 {
		t.Fatalf("expected 1 tag, got %d", len(tags))
	}
	if tags[0].Name != "Bug" {
		t.Errorf("name = %q, want %q", tags[0].Name, "Bug")
	}
	if tags[0].Color == "" {
		t.Error("expected auto-assigned color, got empty")
	}
	// First auto-assigned should be first palette color
	if tags[0].Color != TagPalette[0] {
		t.Errorf("color = %q, want %q (first palette)", tags[0].Color, TagPalette[0])
	}
	if tags[0].ID == "" {
		t.Error("expected non-empty ID")
	}
}

func TestAddProjectTagExplicitColor(t *testing.T) {
	r, b, s, p := setupProjectTagTestRepo(t)
	tags, err := r.CreateProjectTag(b, s, p, "Feature", "#ff0000")
	if err != nil {
		t.Fatalf("CreateProjectTag: %v", err)
	}
	if tags[0].Color != "#ff0000" {
		t.Errorf("color = %q, want %q", tags[0].Color, "#ff0000")
	}
}

func TestAddMultipleProjectTagsAutoColorsAreDistinct(t *testing.T) {
	r, b, s, p := setupProjectTagTestRepo(t)
	r.CreateProjectTag(b, s, p, "First", "")
	tags, _ := r.CreateProjectTag(b, s, p, "Second", "")

	if len(tags) != 2 {
		t.Fatalf("expected 2 tags, got %d", len(tags))
	}
	if tags[0].Color == tags[1].Color {
		t.Errorf("expected different colors, both got %q", tags[0].Color)
	}
}

func TestRemoveProjectTag(t *testing.T) {
	r, b, s, p := setupProjectTagTestRepo(t)
	tags, _ := r.CreateProjectTag(b, s, p, "Bug", "")
	tagID := tags[0].ID

	remaining, err := r.DeleteProjectTag(b, s, p, tagID)
	if err != nil {
		t.Fatalf("DeleteProjectTag: %v", err)
	}
	if len(remaining) != 0 {
		t.Errorf("expected 0 tags after remove, got %d", len(remaining))
	}
}

func TestRemoveProjectTagNotFound(t *testing.T) {
	r, b, s, p := setupProjectTagTestRepo(t)
	_, err := r.DeleteProjectTag(b, s, p, "nonexistent-id")
	if err == nil {
		t.Fatal("expected error removing nonexistent tag")
	}
}

func TestUpdateProjectTag(t *testing.T) {
	r, b, s, p := setupProjectTagTestRepo(t)
	tags, _ := r.CreateProjectTag(b, s, p, "Bug", "#ff0000")
	tagID := tags[0].ID

	updated, err := r.UpdateProjectTag(b, s, p, tagID, "Critical Bug", "#00ff00")
	if err != nil {
		t.Fatalf("UpdateProjectTag: %v", err)
	}
	if len(updated) != 1 {
		t.Fatalf("expected 1 tag, got %d", len(updated))
	}
	if updated[0].Name != "Critical Bug" {
		t.Errorf("name = %q, want %q", updated[0].Name, "Critical Bug")
	}
	if updated[0].Color != "#00ff00" {
		t.Errorf("color = %q, want %q", updated[0].Color, "#00ff00")
	}
}

func TestUpdateProjectTagPartialUpdate(t *testing.T) {
	r, b, s, p := setupProjectTagTestRepo(t)
	tags, _ := r.CreateProjectTag(b, s, p, "Bug", "#ff0000")
	tagID := tags[0].ID

	// Update only name (empty color = keep existing)
	updated, err := r.UpdateProjectTag(b, s, p, tagID, "Important Bug", "")
	if err != nil {
		t.Fatalf("UpdateProjectTag: %v", err)
	}
	if updated[0].Name != "Important Bug" {
		t.Errorf("name = %q, want %q", updated[0].Name, "Important Bug")
	}
	if updated[0].Color != "#ff0000" {
		t.Errorf("color should be unchanged: %q, want %q", updated[0].Color, "#ff0000")
	}
}

func TestUpdateProjectTagNotFound(t *testing.T) {
	r, b, s, p := setupProjectTagTestRepo(t)
	_, err := r.UpdateProjectTag(b, s, p, "nonexistent-id", "New Name", "#000")
	if err == nil {
		t.Fatal("expected error updating nonexistent tag")
	}
}

func TestAssignProjectTagColorPalette(t *testing.T) {
	// No existing tags — should return first palette color
	result := assignProjectTagColor(nil)
	if result != TagPalette[0] {
		t.Errorf("expected %q, got %q", TagPalette[0], result)
	}
}

func TestAssignProjectTagColorSkipsUsed(t *testing.T) {
	tags := []core.ProjectTag{
		{ID: "1", Name: "A", Color: TagPalette[0]},
	}
	result := assignProjectTagColor(tags)
	if result != TagPalette[1] {
		t.Errorf("expected %q, got %q", TagPalette[1], result)
	}
}

func TestAssignProjectTagColorAllUsedReturnsLeastUsed(t *testing.T) {
	// Use all palette colors, but use first one twice
	tags := make([]core.ProjectTag, 0, len(TagPalette)+1)
	for i, c := range TagPalette {
		tags = append(tags, core.ProjectTag{ID: string(rune('a' + i)), Name: "L", Color: c})
	}
	tags = append(tags, core.ProjectTag{ID: "extra", Name: "Extra", Color: TagPalette[0]})

	result := assignProjectTagColor(tags)
	// All used once except TagPalette[0] used twice, so any except [0] should be returned
	if result == TagPalette[0] {
		t.Error("should return a least-used color, not the most-used one")
	}
}

func TestProjectTagsPersistAcrossLoads(t *testing.T) {
	r, b, s, p := setupProjectTagTestRepo(t)
	r.CreateProjectTag(b, s, p, "Alpha", "#aaa")
	r.CreateProjectTag(b, s, p, "Beta", "#bbb")

	// Re-load from disk
	tags, err := r.ListProjectTags(b, s, p)
	if err != nil {
		t.Fatalf("ListProjectTags: %v", err)
	}
	if len(tags) != 2 {
		t.Fatalf("expected 2 tags, got %d", len(tags))
	}
	if tags[0].Name != "Alpha" || tags[1].Name != "Beta" {
		t.Errorf("unexpected tag names: %q, %q", tags[0].Name, tags[1].Name)
	}
}
