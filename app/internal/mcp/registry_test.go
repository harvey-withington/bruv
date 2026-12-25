package mcp

import (
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/chat"
	"github.com/harvey-withington/bruv/app/internal/llm"
)

// v1Tools is every tool BRUV 1.0's MCP server offers. Each is either in
// the registry or accounted for in unported.
var v1Tools = strings.Fields(`
	list_brands list_streams list_projects list_categories list_cards search_cards recent_cards get_card list_card_types
	create_card create_brand create_stream create_project create_category create_card_type
	set_card_title set_card_description set_card_type set_card_due_date add_card_tags remove_card_tags
	add_card_blocks add_checklist_items set_card_fields update_card
	pin_card unpin_card move_card
	update_project create_project_tag update_project_tag delete_project_tag update_category delete_category
	add_card_attachment get_card_attachment add_card_comment list_card_comments
	get_card_agent configure_card_agent run_card_agent
	workspace_index workspace_status workspace_read_file read_card_file template_list template_params`)

func sorted(names []string) []string {
	out := slices.Clone(names)
	sort.Strings(out)
	return out
}

func TestEveryToolOfVersionOneIsOfferedOrAccountedFor(t *testing.T) {
	var have []string
	for name := range registry {
		have = append(have, name)
		if _, both := unported[name]; both {
			t.Errorf("%s is both registered and unported", name)
		}
	}
	for name, waitsOn := range unported {
		have = append(have, name)
		if waitsOn == "" {
			t.Errorf("%s doesn't say what it waits on", name)
		}
	}
	if got, want := sorted(have), sorted(v1Tools); !slices.Equal(got, want) {
		t.Errorf("registered + unported =\n%v\nwant 1.0's tools:\n%v", got, want)
	}
}

func TestDefinitionsMatchTheRegistry(t *testing.T) {
	f := newFixture(t)
	defs := Definitions(f.vault)
	var defined []string
	for _, def := range defs {
		defined = append(defined, def.Name)
		if !strings.Contains(def.Description, `the "Home" BRUV board`) {
			t.Errorf("%s doesn't name the vault: %q", def.Name, def.Description)
		}
		if def.InputSchema["type"] != "object" || def.InputSchema["properties"] == nil || def.InputSchema["required"] == nil {
			t.Errorf("%s: schema = %v", def.Name, def.InputSchema)
		}
		props := def.InputSchema["properties"].(map[string]any)
		for _, required := range def.InputSchema["required"].([]string) {
			if _, ok := props[required]; !ok {
				t.Errorf("%s requires %q, which it doesn't describe", def.Name, required)
			}
		}
	}
	var registered []string
	for name := range registry {
		registered = append(registered, name)
	}
	if got, want := sorted(defined), sorted(registered); !slices.Equal(got, want) {
		t.Errorf("defined =\n%v\nregistered =\n%v", got, want)
	}
}

// The card types a vault has now are in the descriptions, a new one too.
func TestDefinitionsNameTheVaultsCardTypes(t *testing.T) {
	f := newFixture(t)
	f.object("create_card_type", map[string]any{"label": "Recipe"})
	for _, def := range Definitions(f.vault) {
		if def.Name != "create_card" && def.Name != "set_card_type" {
			continue
		}
		description := def.InputSchema["properties"].(map[string]any)["card_type"].(map[string]any)["description"].(string)
		for _, want := range []string{"Brainstorm", "Task", "Recipe"} {
			if !strings.Contains(description, want) {
				t.Errorf("%s: card_type = %q, want it to name %s", def.Name, description, want)
			}
		}
	}
}

func TestAnnotations(t *testing.T) {
	f := newFixture(t)
	// readOnly, destructive, idempotent. Only starting an agent's run is
	// open-world: the run can reach the web through the agent's tools.
	want := map[string][3]bool{
		"get_card":            {true, false, true},
		"search_cards":        {true, false, true},
		"get_card_attachment": {true, false, true},
		"create_card":         {false, false, false},
		"add_card_comment":    {false, false, false},
		"add_checklist_items": {false, false, false},
		"create_project_tag":  {false, false, false},
		"add_card_tags":       {false, false, true},
		"pin_card":            {false, false, true},
		"update_card":         {false, true, true},
		"set_card_title":      {false, true, true},
		"unpin_card":          {false, true, true},
		"delete_category":     {false, true, true},
		"get_card_agent":      {true, false, true},
		"run_card_agent":      {false, true, false},
	}
	for _, def := range Definitions(f.vault) {
		a := def.Annotations
		if a == nil || a.ReadOnlyHint == nil || a.DestructiveHint == nil || a.IdempotentHint == nil || a.OpenWorldHint == nil {
			t.Errorf("%s: every hint must be spelled out, got %+v", def.Name, a)
			continue
		}
		if *a.OpenWorldHint != (def.Name == "run_card_agent") {
			t.Errorf("%s: open-world = %v", def.Name, *a.OpenWorldHint)
		}
		if *a.ReadOnlyHint == IsWrite(def.Name) {
			t.Errorf("%s: readOnly = %v but IsWrite = %v", def.Name, *a.ReadOnlyHint, IsWrite(def.Name))
		}
		if w, ok := want[def.Name]; ok && [3]bool{*a.ReadOnlyHint, *a.DestructiveHint, *a.IdempotentHint} != w {
			t.Errorf("%s: hints = %v %v %v, want %v", def.Name, *a.ReadOnlyHint, *a.DestructiveHint, *a.IdempotentHint, w)
		}
	}
	if !IsWrite("no_such_tool") {
		t.Error("a tool nobody classified must count as a write")
	}
}

func TestInstructionsNameEveryToolOfferedAndNoOther(t *testing.T) {
	text := Instructions("Home")
	if !strings.HasPrefix(text, `You're connected to the "Home" BRUV board.`) {
		t.Errorf("instructions start %q", text[:60])
	}
	for name := range registry {
		if !strings.Contains(text, name) {
			t.Errorf("the instructions don't name %s", name)
		}
	}
	for name := range unported {
		if strings.Contains(text, name) {
			t.Errorf("the instructions name %s, which isn't offered", name)
		}
	}
}

// untypedLists are the places in a JSON Schema where a list doesn't say
// what it holds.
func untypedLists(schema any, at string) []string {
	var out []string
	switch s := schema.(type) {
	case map[string]any:
		if items, _ := s["items"].(map[string]any); s["type"] == "array" && len(items) == 0 {
			out = append(out, at)
		}
		for key, value := range s {
			out = append(out, untypedLists(value, at+"."+key)...)
		}
	case []any:
		for _, value := range s {
			out = append(out, untypedLists(value, at)...)
		}
	}
	return out
}

// One list with no items has Google's models refuse every message sent
// with it, whichever tool the message needs.
func TestEveryListAToolTakesSaysWhatItHolds(t *testing.T) {
	f := newFixture(t)
	for _, def := range Definitions(f.vault) {
		for _, at := range untypedLists(def.InputSchema, def.Name) {
			t.Errorf("%s is a list with no items", at)
		}
	}
	for _, tools := range []chat.Toolset{f.cardChat(f.loose("Loose"), llm.AIModeEdit), f.projectChat(llm.AIModeEdit, "")} {
		for _, def := range tools.Definitions() {
			for _, at := range untypedLists(def.Parameters, "chat: "+def.Name) {
				t.Errorf("%s is a list with no items", at)
			}
		}
	}
}
