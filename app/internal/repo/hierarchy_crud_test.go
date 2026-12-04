package repo

import (
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// --- Brand CRUD ---

func TestBrandCRUD(t *testing.T) {
	r := setupTestRepo(t)

	// Create
	brand, err := r.CreateBrand("Good Egg Software")
	if err != nil {
		t.Fatalf("CreateBrand: %v", err)
	}
	if brand.Name != "Good Egg Software" {
		t.Errorf("name = %q, want %q", brand.Name, "Good Egg Software")
	}
	if brand.Slug != "good-egg-software" {
		t.Errorf("slug = %q, want %q", brand.Slug, "good-egg-software")
	}
	if brand.ID == "" {
		t.Error("expected non-empty ID")
	}

	// Get
	got, err := r.GetBrand("good-egg-software")
	if err != nil {
		t.Fatalf("GetBrand: %v", err)
	}
	if got.ID != brand.ID {
		t.Errorf("GetBrand ID = %q, want %q", got.ID, brand.ID)
	}

	// List
	brands, err := r.ListBrands()
	if err != nil {
		t.Fatalf("ListBrands: %v", err)
	}
	if len(brands) != 1 {
		t.Fatalf("ListBrands count = %d, want 1", len(brands))
	}

	// Update
	updated, err := r.UpdateBrand("good-egg-software", func(b *core.Brand) {
		b.Website = "https://goodegg.software"
	})
	if err != nil {
		t.Fatalf("UpdateBrand: %v", err)
	}
	if updated.Website != "https://goodegg.software" {
		t.Errorf("website = %q, want %q", updated.Website, "https://goodegg.software")
	}

	// Delete
	if err := r.DeleteBrand("good-egg-software"); err != nil {
		t.Fatalf("DeleteBrand: %v", err)
	}
	brands, _ = r.ListBrands()
	if len(brands) != 0 {
		t.Errorf("after delete, ListBrands count = %d, want 0", len(brands))
	}
}

func TestCreateDuplicateBrandFails(t *testing.T) {
	r := setupTestRepo(t)
	if _, err := r.CreateBrand("Test"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.CreateBrand("Test"); err == nil {
		t.Fatal("expected error creating duplicate brand")
	}
}

// --- Stream CRUD ---

func TestStreamCRUD(t *testing.T) {
	r := setupTestRepo(t)
	r.CreateBrand("My Brand")

	// Create
	stream, err := r.CreateStream("my-brand", "Season 1")
	if err != nil {
		t.Fatalf("CreateStream: %v", err)
	}
	if stream.Slug != "season-1" {
		t.Errorf("slug = %q, want %q", stream.Slug, "season-1")
	}

	// Get
	got, err := r.GetStream("my-brand", "season-1")
	if err != nil {
		t.Fatalf("GetStream: %v", err)
	}
	if got.ID != stream.ID {
		t.Errorf("ID mismatch")
	}

	// List
	streams, err := r.ListStreams("my-brand")
	if err != nil {
		t.Fatalf("ListStreams: %v", err)
	}
	if len(streams) != 1 {
		t.Fatalf("count = %d, want 1", len(streams))
	}

	// Update
	updated, err := r.UpdateStream("my-brand", "season-1", func(s *core.Stream) {
		s.Name = "Season 1 (Updated)"
	})
	if err != nil {
		t.Fatalf("UpdateStream: %v", err)
	}
	if updated.Name != "Season 1 (Updated)" {
		t.Errorf("name = %q", updated.Name)
	}

	// Delete
	if err := r.DeleteStream("my-brand", "season-1"); err != nil {
		t.Fatalf("DeleteStream: %v", err)
	}
}

// --- Project CRUD ---

func TestProjectCRUD(t *testing.T) {
	r := setupTestRepo(t)
	r.CreateBrand("My Brand")
	r.CreateStream("my-brand", "v1")

	// Create
	project, err := r.CreateProject("my-brand", "v1", "Feature Backlog")
	if err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	if project.Slug != "feature-backlog" {
		t.Errorf("slug = %q, want %q", project.Slug, "feature-backlog")
	}

	// List
	projects, err := r.ListProjects("my-brand", "v1")
	if err != nil {
		t.Fatalf("ListProjects: %v", err)
	}
	if len(projects) != 1 {
		t.Fatalf("count = %d, want 1", len(projects))
	}

	// Delete
	if err := r.DeleteProject("my-brand", "v1", "feature-backlog"); err != nil {
		t.Fatalf("DeleteProject: %v", err)
	}
}

// --- Category CRUD ---

func TestCategoryCRUD(t *testing.T) {
	r := setupTestRepo(t)
	r.CreateBrand("My Brand")
	r.CreateStream("my-brand", "v1")
	r.CreateProject("my-brand", "v1", "Backlog")

	// Create multiple categories
	cat1, err := r.CreateCategory("my-brand", "v1", "backlog", "Ideas", 0)
	if err != nil {
		t.Fatalf("CreateCategory Ideas: %v", err)
	}
	cat2, err := r.CreateCategory("my-brand", "v1", "backlog", "In Progress", 1)
	if err != nil {
		t.Fatalf("CreateCategory In Progress: %v", err)
	}
	_, err = r.CreateCategory("my-brand", "v1", "backlog", "Done", 2)
	if err != nil {
		t.Fatalf("CreateCategory Done: %v", err)
	}

	// List — should be sorted by position
	cats, err := r.ListCategories("my-brand", "v1", "backlog")
	if err != nil {
		t.Fatalf("ListCategories: %v", err)
	}
	if len(cats) != 3 {
		t.Fatalf("count = %d, want 3", len(cats))
	}
	if cats[0].Name != "Ideas" || cats[1].Name != "In Progress" || cats[2].Name != "Done" {
		t.Errorf("wrong order: %v, %v, %v", cats[0].Name, cats[1].Name, cats[2].Name)
	}

	_ = cat1
	_ = cat2

	// Delete
	if err := r.DeleteCategory("my-brand", "v1", "backlog", "done"); err != nil {
		t.Fatalf("DeleteCategory: %v", err)
	}
	cats, _ = r.ListCategories("my-brand", "v1", "backlog")
	if len(cats) != 2 {
		t.Errorf("after delete, count = %d, want 2", len(cats))
	}
}

// --- Category Reorder ---

func TestReorderCategories(t *testing.T) {
	r := setupTestRepo(t)
	r.CreateBrand("B")
	r.CreateStream("b", "v1")
	r.CreateProject("b", "v1", "P")
	r.CreateCategory("b", "v1", "p", "Alpha", 0)
	r.CreateCategory("b", "v1", "p", "Beta", 1)
	r.CreateCategory("b", "v1", "p", "Gamma", 2)

	// Reverse the order
	if err := r.ReorderCategories("b", "v1", "p", []string{"gamma", "beta", "alpha"}); err != nil {
		t.Fatalf("ReorderCategories: %v", err)
	}

	cats, _ := r.ListCategories("b", "v1", "p")
	if len(cats) != 3 {
		t.Fatalf("count = %d, want 3", len(cats))
	}
	if cats[0].Name != "Gamma" || cats[1].Name != "Beta" || cats[2].Name != "Alpha" {
		t.Errorf("wrong order after reorder: %v, %v, %v", cats[0].Name, cats[1].Name, cats[2].Name)
	}
}

func TestDeleteCategoryNonExistentFails(t *testing.T) {
	r := setupTestRepo(t)
	r.CreateBrand("B")
	r.CreateStream("b", "v1")
	r.CreateProject("b", "v1", "P")

	if err := r.DeleteCategory("b", "v1", "p", "nonexistent"); err == nil {
		t.Fatal("expected error deleting non-existent category")
	}
}
