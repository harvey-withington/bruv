package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
)

// A chat works inside one project: the one it is about, or the one its
// card is filed in. The same tools the MCP server offers the whole vault
// are held to that project here: a card must be in it, a location
// defaults to it and may name no other, results are narrowed to it, and
// the tools that only make sense vault-wide are not offered at all.

// scopeRule says how a tool's arguments relate to the chat's project.
type scopeRule int

const (
	scopeUnclassified    scopeRule = iota // not classified: refused in a chat
	scopeNone                             // no card or location (list_card_types)
	scopeCard                             // card_id must be within reach
	scopeLocation                         // brand/stream/project default to, and must be, the chat's project
	scopeCardAndLocation                  // both (pin_card, unpin_card, move_card)
	scopeResults                          // results narrowed to cards within reach
	scopeVaultOnly                        // vault-wide; never offered to a chat
)

// scopes classifies every tool in the registry; a test holds the two in
// step.
var scopes = map[string]scopeRule{
	"list_brands":          scopeVaultOnly,
	"list_streams":         scopeVaultOnly,
	"list_projects":        scopeVaultOnly,
	"list_categories":      scopeLocation,
	"list_card_types":      scopeNone,
	"list_cards":           scopeLocation,
	"search_cards":         scopeResults,
	"recent_cards":         scopeResults,
	"get_card":             scopeCard,
	"create_brand":         scopeVaultOnly,
	"create_stream":        scopeVaultOnly,
	"create_project":       scopeVaultOnly,
	"create_category":      scopeLocation,
	"create_card":          scopeLocation,
	"create_card_type":     scopeNone,
	"set_card_title":       scopeCard,
	"set_card_description": scopeCard,
	"set_card_type":        scopeCard,
	"set_card_due_date":    scopeCard,
	"add_card_tags":        scopeCard,
	"remove_card_tags":     scopeCard,
	"add_card_blocks":      scopeCard,
	"add_checklist_items":  scopeCard,
	"set_card_fields":      scopeCard,
	"update_card":          scopeCard,
	"pin_card":             scopeCardAndLocation,
	"unpin_card":           scopeCardAndLocation,
	"move_card":            scopeCardAndLocation,
	"update_project":       scopeLocation,
	"create_project_tag":   scopeLocation,
	"update_project_tag":   scopeLocation,
	"delete_project_tag":   scopeLocation,
	"update_category":      scopeLocation,
	"delete_category":      scopeLocation,
	"workspace_index":      scopeLocation,
	"workspace_status":     scopeLocation,
	"workspace_read_file":  scopeLocation,
	"read_card_file":       scopeCard,
	"template_list":        scopeNone,
	"template_params":      scopeNone,
	"add_card_attachment":  scopeCard,
	"get_card_attachment":  scopeCard,
	"add_card_comment":     scopeCard,
	"list_card_comments":   scopeCard,
	"get_card_agent":       scopeCard,
	"configure_card_agent": scopeCard,
	"run_card_agent":       scopeCard,
}

// reach is what a chat's tools may touch: its project (nil for a card
// filed nowhere) and the cards in it, the chat's own card among them.
type reach struct {
	project *spot
	cards   map[string]bool
}

// reachOf reads a project's reach from the vault as it is now.
func reachOf(v *app.Tools, projectID, cardID string) reach {
	r := reach{cards: map[string]bool{}}
	if cardID != "" {
		r.cards[cardID] = true
	}
	if projectID == "" {
		return r
	}
	if s, ok := projectSpot(v, projectID); ok {
		r.project = &s
	}
	if view, err := v.GetProjectView(projectID); err == nil {
		for _, category := range view.Categories {
			for _, card := range category.Cards {
				r.cards[card.ID] = true
			}
		}
	}
	return r
}

// projectSpot is a project by id, with the brand and stream it is in.
func projectSpot(v *app.Tools, id string) (spot, bool) {
	tree, err := v.GetTree()
	if err != nil {
		return spot{}, false
	}
	for _, brand := range tree.Brands {
		for _, stream := range brand.Streams {
			for _, project := range stream.Projects {
				if project.ID == id {
					return spot{brand: brand, stream: stream, project: project}, true
				}
			}
		}
	}
	return spot{}, false
}

// check holds a call to the reach, filling a location left out with the
// chat's project. It changes a, so the call that follows runs on what
// was checked.
func (r reach) check(name string, a args) error {
	switch scopes[name] {
	case scopeNone, scopeResults:
		return nil
	case scopeCard:
		return r.checkCard(a)
	case scopeLocation:
		return r.checkLocation(name, a)
	case scopeCardAndLocation:
		if err := r.checkCard(a); err != nil {
			return err
		}
		return r.checkLocation(name, a)
	case scopeVaultOnly:
		return fmt.Errorf("%s isn't available here; this chat can only work inside its project", name)
	}
	return fmt.Errorf("unknown tool %q", name)
}

func (r reach) checkCard(a args) error {
	if id := a.str("card_id"); id != "" && !r.cards[id] {
		return fmt.Errorf("card %s is not in this project", id)
	}
	return nil
}

func (r reach) checkLocation(name string, a args) error {
	if r.project == nil {
		return errors.New("this card isn't filed in a project yet, so there is no project to work in")
	}
	loc := a.location()
	if loc.brand == "" && loc.stream == "" && loc.project == "" {
		a["brand"], a["stream"], a["project"] = r.project.brand.Slug, r.project.stream.Slug, r.project.project.Slug
		// A card made with no category would land in the Inbox, outside
		// the project.
		if name == "create_card" && loc.category == "" {
			return errors.New("create_card needs a category of this project (see list_categories)")
		}
		return nil
	}
	same := func(given, name, slug string) bool {
		return given == "" || strings.EqualFold(given, name) || strings.EqualFold(given, slug)
	}
	p := r.project
	if !same(loc.brand, p.brand.Name, p.brand.Slug) || !same(loc.stream, p.stream.Name, p.stream.Slug) || !same(loc.project, p.project.Name, p.project.Slug) {
		return fmt.Errorf("%s can only use this chat's own project", name)
	}
	a["brand"], a["stream"], a["project"] = p.brand.Slug, p.stream.Slug, p.project.Slug
	return nil
}

// narrow keeps only the results within reach, and takes a card the call
// made into the reach, so later calls of the turn can use it.
func (r reach) narrow(name, text string) string {
	switch {
	case scopes[name] == scopeResults:
		var results []map[string]any
		if json.Unmarshal([]byte(text), &results) != nil {
			return text
		}
		kept := make([]map[string]any, 0, len(results))
		for _, result := range results {
			if id, _ := result["card_id"].(string); r.cards[id] {
				kept = append(kept, result)
			}
		}
		if out, err := prettyJSON(kept); err == nil {
			return out
		}
	case name == "create_card":
		var created struct {
			CardID string `json:"card_id"`
		}
		if json.Unmarshal([]byte(text), &created) == nil && created.CardID != "" {
			r.cards[created.CardID] = true
		}
	}
	return text
}
