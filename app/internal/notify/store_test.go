package notify

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func newStore(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "notifications.json")
	return OpenStore(path), path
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

func ids(list []Notification) []string {
	out := make([]string, len(list))
	for i, n := range list {
		out[i] = n.ID
	}
	return out
}

func TestAnEmptyHistoryIsAnEmptyList(t *testing.T) {
	store, _ := newStore(t)
	list := must(store.List())(t)
	if list == nil || len(list) != 0 {
		t.Errorf("list = %#v, want an empty list (never null)", list)
	}
	if n := must(store.Unread())(t); n != 0 {
		t.Errorf("unread = %d", n)
	}
}

func TestAddPutsTheNewestFirst(t *testing.T) {
	store, _ := newStore(t)
	for _, id := range []string{"a", "b", "c"} {
		must(store.Add(Notification{ID: id, Title: id}))(t)
	}
	if got := fmt.Sprint(ids(must(store.List())(t))); got != "[c b a]" {
		t.Errorf("order = %s, want newest first", got)
	}
	if n := must(store.Unread())(t); n != 3 {
		t.Errorf("unread = %d, want 3", n)
	}
}

func TestTheHistoryKeepsTheLastTwoHundred(t *testing.T) {
	store, _ := newStore(t)
	for i := range MaxNotifications + 5 {
		must(store.Add(Notification{ID: fmt.Sprint(i)}))(t)
	}
	list := must(store.List())(t)
	if len(list) != MaxNotifications {
		t.Fatalf("kept %d, want %d", len(list), MaxNotifications)
	}
	if list[0].ID != fmt.Sprint(MaxNotifications+4) || list[len(list)-1].ID != "5" {
		t.Errorf("kept %s … %s: the oldest should have dropped off", list[0].ID, list[len(list)-1].ID)
	}
}

func TestReadingAndDeleting(t *testing.T) {
	store, _ := newStore(t)
	for _, id := range []string{"a", "b", "c"} {
		must(store.Add(Notification{ID: id}))(t)
	}
	if n := must(store.SetRead("b", true))(t); n != 2 {
		t.Errorf("unread after reading one = %d, want 2", n)
	}
	if list := must(store.List())(t); !list[1].Read || list[0].Read || list[2].Read {
		t.Errorf("read flags = %v %v %v", list[0].Read, list[1].Read, list[2].Read)
	}
	if n := must(store.SetRead("b", false))(t); n != 3 {
		t.Errorf("unread after unreading = %d, want 3", n)
	}
	if n := must(store.SetAllRead(true))(t); n != 0 {
		t.Errorf("unread after reading all = %d", n)
	}
	if n := must(store.Delete("a"))(t); n != 0 {
		t.Errorf("unread after a delete = %d", n)
	}
	if got := fmt.Sprint(ids(must(store.List())(t))); got != "[c b]" {
		t.Errorf("after deleting a = %s", got)
	}
	if err := store.Clear(); err != nil {
		t.Fatal(err)
	}
	if list := must(store.List())(t); len(list) != 0 {
		t.Errorf("after clearing = %v", ids(list))
	}
}

// An id that is no longer there (cleared from another device a moment
// ago) is not an error, and writes nothing.
func TestAnIDThatIsGoneChangesNothing(t *testing.T) {
	store, path := newStore(t)
	must(store.Add(Notification{ID: "a"}))(t)
	before, _ := os.Stat(path)
	time.Sleep(20 * time.Millisecond)
	if n := must(store.SetRead("zzz", true))(t); n != 1 {
		t.Errorf("unread = %d, want 1", n)
	}
	if n := must(store.Delete("zzz"))(t); n != 1 {
		t.Errorf("unread = %d, want 1", n)
	}
	if after, _ := os.Stat(path); !after.ModTime().Equal(before.ModTime()) {
		t.Error("the history was rewritten for nothing")
	}
}

// BRUV 1.0's file loads as it is: no vault id on its entries.
func TestABRUV1HistoryLoads(t *testing.T) {
	store, path := newStore(t)
	old := `[
  {"id": "1a2b3c4d", "title": "Due now: Ship", "body": "This card is due now.", "source": "due_date",
   "card_id": "c1", "card_title": "Ship", "created_at": "2026-03-01T09:00:00Z", "read": true},
  {"id": "5e6f7a8b", "title": "Agent done", "body": "ok", "source": "agent", "created_at": "2026-02-28T09:00:00Z", "read": false}
]`
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	list := must(store.List())(t)
	if len(list) != 2 || list[0].CardID != "c1" || !list[0].Read || list[0].RepoID != "" || list[1].Source != "agent" {
		t.Fatalf("list = %+v", list)
	}
	if want := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC); !list[0].CreatedAt.Equal(want) {
		t.Errorf("created_at = %v", list[0].CreatedAt)
	}
	if n := must(store.Add(Notification{ID: "new"}))(t); n != 2 {
		t.Errorf("unread = %d, want 2", n)
	}
}

// A history that can't be parsed is never written over, except by Clear.
func TestADamagedHistoryIsKeptUntilCleared(t *testing.T) {
	store, path := newStore(t)
	if err := os.WriteFile(path, []byte(`[{"id": "a"`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := store.List(); err == nil {
		t.Error("List read a damaged history without an error")
	}
	if _, err := store.Add(Notification{ID: "b"}); err == nil {
		t.Error("Add wrote over a damaged history")
	}
	if _, err := store.SetAllRead(true); err == nil {
		t.Error("SetAllRead wrote over a damaged history")
	}
	if raw, _ := os.ReadFile(path); string(raw) != `[{"id": "a"` {
		t.Errorf("the damaged file was changed: %s", raw)
	}
	if err := store.Clear(); err != nil {
		t.Fatal(err)
	}
	if n := must(store.Add(Notification{ID: "b"}))(t); n != 1 {
		t.Errorf("unread after recovering = %d", n)
	}
}

// Two notifications arriving at once must both be kept.
func TestConcurrentAddsLoseNothing(t *testing.T) {
	store, _ := newStore(t)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := store.Add(Notification{ID: fmt.Sprint(i)}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if list := must(store.List())(t); len(list) != 20 {
		t.Errorf("kept %d of 20", len(list))
	}
}
