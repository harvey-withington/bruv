package repo

import (
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// A negative limit lists nothing; it must not panic.
func TestListActivityNegativeLimit(t *testing.T) {
	r := setupTestRepo(t)
	r.AppendActivity(core.ActivityEntry{ID: "a1", ActorID: "user-1", Timestamp: time.Now().UTC(), Action: core.ActivityCreated})

	entries, err := r.ListActivity(-1)
	if err != nil {
		t.Fatalf("ListActivity(-1): %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("got %d entries, want 0", len(entries))
	}

	entries, err = r.ListActivity(10)
	if err != nil || len(entries) != 1 {
		t.Fatalf("ListActivity(10) = %d entries, %v; want 1, nil", len(entries), err)
	}
}
