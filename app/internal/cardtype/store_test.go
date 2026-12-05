package cardtype

import (
	"fmt"
	"sync"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// Concurrent card-type writes each land: the store is read-modified-
// written under its lock (pre-release sweep 2026-09-29, §3.1).
func TestCardTypeWritesConcurrent(t *testing.T) {
	s, _ := newMergeCatalog(t)
	const n = 20
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if i%2 == 0 {
				_, err := s.CreateType(core.UserCardType{Label: fmt.Sprintf("Type %d", i), Color: "#000000"})
				if err != nil {
					t.Error(err)
				}
				return
			}
			if _, err := s.CreateTemplate(fmt.Sprintf("Tpl %d", i), nil); err != nil {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	tmpls, _ := s.ListTemplates()
	types := s.ListTypes()
	if len(tmpls) != n/2 || len(types) != len(BuiltinTypes)+len(seedTypes)+n/2 {
		t.Errorf("templates %d types %d; a concurrent write was lost", len(tmpls), len(types))
	}
}

func TestFindOrCreateTypeMatchesLoosely(t *testing.T) {
	s, _ := newMergeCatalog(t)
	first, err := s.FindOrCreateType(core.UserCardType{Label: "Social Post"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	again, err := s.FindOrCreateType(core.UserCardType{Label: "  social POST "}, nil)
	if err != nil || again != first {
		t.Errorf("second lookup = %q (%v), want %q", again, err, first)
	}
	if id, _ := s.FindOrCreateType(core.UserCardType{Label: "task"}, nil); id != "task" {
		t.Errorf("built-in lookup = %q, want task", id)
	}
}

// An older vault may hold a type of its own with a built-in's id (1.0
// seeded a "task"): it is listed once, as the built-in.
func TestATypeWithABuiltinsIDIsListedOnce(t *testing.T) {
	s, r := newMergeCatalog(t)
	s.ListTypes() // seeded
	if _, err := r.UpdateUserTypeStore(func(store *core.UserTypeStore) error {
		store.Types = append(store.Types,
			core.UserCardType{ID: "task", Label: "Task", Color: "#6366f1"},
			core.UserCardType{ID: "thought", Label: "Thought", Color: "#8b5cf6"},
			core.UserCardType{ID: "thought", Label: "Thought again", Color: "#000000"},
		)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	types, err := s.LoadTypes()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]core.CardTypeInfo{}
	for _, info := range types {
		if _, twice := seen[info.ID]; twice {
			t.Errorf("%s is listed twice", info.ID)
		}
		seen[info.ID] = info
	}
	if !seen["task"].Builtin || seen["thought"].Label != "Thought" {
		t.Errorf("task = %+v, thought = %+v", seen["task"], seen["thought"])
	}
}
