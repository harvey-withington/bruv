package repo

import (
	"fmt"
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

// Entries written in the same instant (a coarse clock, one edit of
// several fields) are listed newest-written first, not shuffled.
func TestListActivityKeepsWriteOrderWithinAnInstant(t *testing.T) {
	r := setupTestRepo(t)
	at := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	for i := range 40 {
		r.AppendActivity(core.ActivityEntry{ID: fmt.Sprint(i), ActorID: "user-1", Timestamp: at, Action: core.ActivityUpdatedField})
	}
	r.AppendActivity(core.ActivityEntry{ID: "earlier", ActorID: "user-2", Timestamp: at.Add(-time.Second)})
	r.AppendActivity(core.ActivityEntry{ID: "later", ActorID: "user-2", Timestamp: at.Add(time.Second)})

	entries, err := r.ListActivity(100)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 42 || entries[0].ID != "later" || entries[41].ID != "earlier" {
		t.Fatalf("%d entries, first %q, last %q", len(entries), entries[0].ID, entries[len(entries)-1].ID)
	}
	for i, e := range entries[1:41] {
		if want := fmt.Sprint(39 - i); e.ID != want {
			t.Fatalf("entry %d is %q, want %q: the instant's entries were reordered", i+1, e.ID, want)
		}
	}
}

// The ids 2.0 adds to an entry are written beside 1.0's fields and read
// back; a 1.0 line without them reads as before.
func TestActivityEntriesCarryIDs(t *testing.T) {
	r := setupTestRepo(t)
	r.AppendActivity(core.ActivityEntry{
		ID: "a1", ActorID: "dev", Actor: "Ada", ActorType: core.ActorUser, Timestamp: time.Now().UTC(), Action: core.ActivityCommented,
		CardID: "c1", CardTitle: "Card", ProjectSlug: "p", ProjectName: "P", CategoryName: "Todo",
		BrandID: "b-id", StreamID: "s-id", ProjectID: "p-id", CategoryID: "c-id",
	})
	entries, err := r.ListActivity(1)
	if err != nil || len(entries) != 1 {
		t.Fatalf("ListActivity = %v, %v", entries, err)
	}
	e := entries[0]
	if e.Action != "commented" || e.BrandID != "b-id" || e.StreamID != "s-id" || e.ProjectID != "p-id" || e.CategoryID != "c-id" || e.ProjectSlug != "p" {
		t.Errorf("entry = %+v", e)
	}
}
