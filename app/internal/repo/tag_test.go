package repo

import (
	"testing"
)

// --- Tag Colors ---

func TestTagColorCRUD(t *testing.T) {
	r := setupTestRepo(t)

	// Set colors
	if _, err := r.SetTagColor("urgent", "#ff0000"); err != nil {
		t.Fatalf("SetTagColor: %v", err)
	}
	if _, err := r.SetTagColor("feature", "#00ff00"); err != nil {
		t.Fatalf("SetTagColor: %v", err)
	}

	// Get colors
	colors, err := r.GetTagColors()
	if err != nil {
		t.Fatalf("GetTagColors: %v", err)
	}
	if colors["urgent"] != "#ff0000" {
		t.Errorf("urgent = %q, want %q", colors["urgent"], "#ff0000")
	}
	if colors["feature"] != "#00ff00" {
		t.Errorf("feature = %q, want %q", colors["feature"], "#00ff00")
	}

	// Overwrite
	if _, err := r.SetTagColor("urgent", "#cc0000"); err != nil {
		t.Fatalf("SetTagColor overwrite: %v", err)
	}
	colors, _ = r.GetTagColors()
	if colors["urgent"] != "#cc0000" {
		t.Errorf("after overwrite: urgent = %q, want %q", colors["urgent"], "#cc0000")
	}
}
