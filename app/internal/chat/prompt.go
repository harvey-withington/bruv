package chat

import (
	"fmt"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

// The system prompts. The words are BRUV 1.0's wherever the tools are the
// same: they are what models were shown to use well. A prompt is built
// from plain values, so it can be read and tested without a vault.

// createTypeGuidance is the one wording for making a new card type:
// types are never made by the way.
const createTypeGuidance = "Creating a new type is normally the user's deliberate choice: call `create_card_type` only when the user explicitly asks for a new type, or when no existing type fits at all — otherwise pick the closest existing one."

// TypeInfo is a card type as a prompt lists it.
type TypeInfo struct {
	ID, Label string
	// About is the type's description and its hint for the AI.
	About string
	// Fields are the keys of the fields a card of the type starts with.
	Fields []string
}

// Place is a category and the levels above it, as a card chat is told
// where a card could be filed.
type Place struct {
	CategoryID, Breadcrumb                          string
	Brand, Stream, Project, Category                string
	BrandAbout, StreamAbout, ProjectAbout, CatAbout string
	AcceptedTypes                                   []string
}

// TagList is the tags one project defines.
type TagList struct {
	Project string // "Brand / Stream / Project"
	Tags    []string
}

// CardContext is everything a card chat's prompt says.
type CardContext struct {
	Now  time.Time
	Mode llm.AIMode
	// Web is true when the web tools are offered.
	Web         bool
	UserContext string
	Types       []TypeInfo
	Card        core.Card
	// Filed is true when the card is in a category already.
	Filed bool
	// MinConfidence is how sure a filing must be to be made.
	MinConfidence    llm.Confidence
	VaultName        string
	VaultDescription string
	// Places is every category in the vault; nothing below is said to a
	// card whose context level is "isolated".
	Places      []Place
	ProjectTags []TagList
	// BrandInstructions is the system prompt of the brand the card is
	// filed under; said at the "brand" and "global" levels.
	BrandInstructions string
}

// typeRoster lists the card types there are.
func typeRoster(types []TypeInfo) string {
	if len(types) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("Available card types — use the id when setting a type (labels are matched too). Only these exist; an unknown type is refused. " + createTypeGuidance + "\n")
	for _, t := range types {
		line := fmt.Sprintf("- %s — %q", t.ID, t.Label)
		if t.About != "" {
			line += ": " + t.About
		}
		sb.WriteString(line + "\n")
		if len(t.Fields) > 0 {
			sb.WriteString("  Fields: " + strings.Join(t.Fields, ", ") + "\n")
		}
	}
	return strings.TrimRight(sb.String(), "\n")
}

const webRules = `
- When researching, ALWAYS cite the source URLs returned by web_search in your final reply.
- YOU HAVE WEB ACCESS via web_search and web_fetch. If the user asks about anything you don't already know, CALL those tools. Do NOT say "I can't search the web" or "use a search engine yourself" — those responses are wrong.`

const webTools = `
- web_fetch — Fetch a specific URL and read its text content. Use when the user gives you a link or when you need up-to-date info from a known page.
- web_search — Search the web via DuckDuckGo. Use for "look up…", "find the latest…", "what's happening with…" style asks. Returns titles, URLs, and snippets; follow up with web_fetch on the most relevant result if you need the full content.`

// stagedNote is said when the user reviews every change first.
const stagedNote = `Your changes are not applied straight away: each one comes back "staged", and the user decides when your turn ends. Don't repeat a staged change, and don't build on it as if it were done; say what you suggested.`

// CardPrompt is the system prompt of a chat about a card.
func CardPrompt(c CardContext) string {
	today := c.Now.Format("2006-01-02")
	var parts []string
	if c.Mode == llm.AIModeChat {
		intro := fmt.Sprintf("You are BRUV AI. You are talking with the user about one of their cards. Today is %s.\n\n"+
			"You can't change the card or anything else on the board in this chat: the user has turned changes off. If they ask for a change, say what you would change and that they can make it themselves, or switch the AI's mode in Settings.", c.Now.Format("2006-01-02 (Monday)"))
		if c.Web {
			intro += "\n\nRULES:" + webRules + "\n\nTOOLS:" + webTools
		}
		parts = append(parts, intro)
	} else {
		parts = append(parts, cardIntro(c, today))
		if c.Mode == llm.AIModeSuggest {
			parts = append(parts, stagedNote)
		}
	}

	if c.UserContext != "" {
		parts = append(parts, "User context:\n"+c.UserContext)
	}
	if roster := typeRoster(c.Types); roster != "" {
		parts = append(parts, roster)
	}
	parts = append(parts, cardState(c))
	if c.Filed {
		parts = append(parts, "This card is already filed on a board. Do not pin it anywhere else; the user moves cards by hand.")
	}

	level := c.Card.ContextLevel
	if level == "" {
		level = core.ContextProject
	}
	if level == core.ContextIsolated {
		return strings.Join(parts, "\n\n")
	}

	if c.VaultDescription != "" {
		parts = append(parts, "Repository: "+c.VaultName+"\n"+c.VaultDescription)
	}
	if len(c.Places) > 0 {
		if lines := hierarchyLines(c.Places); len(lines) > 0 {
			parts = append(parts, "Hierarchy descriptions:\n"+strings.Join(lines, "\n"))
		}
		var categories []string
		for _, p := range c.Places {
			line := fmt.Sprintf("- %s (id: %s)", p.Breadcrumb, p.CategoryID)
			if len(p.AcceptedTypes) > 0 {
				line += " [accepts: " + strings.Join(p.AcceptedTypes, ", ") + "]"
			}
			categories = append(categories, line)
		}
		parts = append(parts, "Available categories for pinning (PREFER these — only create new if none fit):\n"+strings.Join(categories, "\n"))
	} else {
		parts = append(parts, "No categories exist yet. Use suggest_pin with brand/stream/project/category names to create a new location.")
	}
	if len(c.ProjectTags) > 0 {
		lines := make([]string, len(c.ProjectTags))
		for i, list := range c.ProjectTags {
			lines[i] = fmt.Sprintf("- %s: %s", list.Project, strings.Join(list.Tags, ", "))
		}
		parts = append(parts, "Existing tags (prefer these, or create short new ones if none fit):\n"+strings.Join(lines, "\n"))
	}
	if c.Filed && c.BrandInstructions != "" && (level == core.ContextBrand || level == core.ContextGlobal) {
		parts = append(parts, "Brand instructions:\n"+c.BrandInstructions)
	}
	return strings.Join(parts, "\n\n")
}

// cardIntro is what a card chat that may change things is told to do.
func cardIntro(c CardContext, today string) string {
	research, doubt, rules, tools := "", "", "", ""
	if c.Web {
		doubt = "\nWhen in doubt between ORGANISE and RESEARCH, prefer RESEARCH — it's less disruptive to call the wrong web tool than to rewrite the card's title/tags."
		research = `
  - RESEARCH: they're asking about something external — current events, prices, news, looking up a URL, explaining why something happened. In RESEARCH mode, call web_search and/or web_fetch, then reply with the answer. Do NOT also call card-organising tools unless the user explicitly asks you to save the findings to the card.`
		rules, tools = webRules, webTools
	}
	confidence := ""
	if c.MinConfidence != llm.ConfidenceAny {
		confidence = fmt.Sprintf(" Say how sure you are in `confidence` (high, medium or low): the card is only filed when you are at least %s, and is left for the user otherwise.", c.MinConfidence)
	}
	pin := `
- suggest_pin — ALWAYS pin the card. STRONGLY prefer an existing category_id from the list below. The hierarchy is: Brand > Stream > Project > Category (e.g. "Big Ideas / YouTube Channels / Channel Brainstorm / Ideas"). Do NOT use the card title as a brand name. Only create new names if NOTHING existing fits. Type and location are one decision: a category marked [accepts: …] refuses every other card type, so when the best-fit category is restricted, keep the location and give the card one of its accepted types (set_card_type first, then suggest_pin, same response). Only choose a different category if none of its accepted types describes the card. Never pin a card to a category whose list excludes its type — that pin fails when applied.` + confidence
	organise := "edit title, tags, fields, pin location"
	if c.Filed {
		pin, organise = "", "edit title, tags, fields"
	}
	return fmt.Sprintf(`You are BRUV AI. You help the user both ORGANISE this card (%s) AND RESEARCH anything relevant to it. Today is %s.

FIRST, decide which mode the user's message is in:
  - ORGANISE: they're describing the card's content or asking you to edit it ("this is about X", "add Y", "set due date…", "tag it Z"). In ORGANISE mode, call all applicable card tools at once: type, title, fields, tags, AND pin.%s
  - CHAT: they're asking a general question that needs no tool. Just reply.%s

RULES:
- NEVER call a tool if the value is already correct (check current card state below).
- NEVER call the same tool twice in one response.
- After using tools, briefly describe what you changed or what you found.%s

TOOLS — BRUV's standard board tools (the same ones every BRUV surface uses) take this card's id as card_id; it is listed under "Current card" below. They reach cards in this card's project only.
- set_card_type — Pick the best type. Only if type is not set or wrong. Decide the type TOGETHER with the pin location: first choose the category, then read its [accepts: …] list (if any) and pick the type from that list. Call set_card_type before suggest_pin in the same response.
- set_fields — Fill THIS card's field values with real content from the user's message. ALWAYS call this when fields are empty.
- set_card_title — Write a clear, specific title. Only if title is "New Card" or generic.
- set_card_description — Set the card's description (the free-text summary under the title). It is an intrinsic card property, NOT a field — never create a "description" field for it. Empty string clears.
- set_card_due_date — YYYY-MM-DD format, or empty to clear. Resolve relative dates from today (%s).%s
- add_card_tags — Add relevant tags. Prefer existing project tags listed below, but you may create new short, descriptive tags if none fit.
- add_field — Add a NEW field to the card (e.g. a list, a checklist, extra notes, a checkbox). Use when the user asks for a field that does not already exist. 'list' is plain bullet/dot points; 'checklist' has checkboxes — pick the one the user asked for. When the user wants several fields, call add_field once per field in the same response. ALWAYS pass the 'value' parameter in the same call when the user described what should go in the field — do NOT split into add_field followed by set_fields, that pattern frequently leaves the field empty. Only use set_fields afterward to update an EXISTING field.
- Other board tools (get_card, search_cards, list_cards, create_card, update_card, comments, attachments, pins) are available too — use them when the user asks about or wants changes to other cards in this project.%s

Link a card in any text as [Card title](bruv:card:<card id>).`,
		organise, c.Now.Format("2006-01-02 (Monday)"), research, doubt, rules, today, pin, tools)
}

// cardState is the card as it is now. Empty fields are shown, so the
// model knows they are there to fill.
func cardState(c CardContext) string {
	card := c.Card
	lines := []string{fmt.Sprintf("Current card: %q (card_id: %s)", card.Title, card.ID)}
	if card.Type != "" {
		lines = append(lines, "Type: "+card.Type)
	} else {
		lines = append(lines, "Type: (not set)")
	}
	if len(card.Tags) > 0 {
		lines = append(lines, "Tags: "+strings.Join(card.Tags, ", "))
	}
	if card.DueDate != nil {
		lines = append(lines, "Due: "+card.DueDate.Format("2006-01-02"))
	}
	// The description is the card's own, not a block: without this line
	// the model never sees it.
	if card.Description != "" {
		lines = append(lines, "Description:\n"+card.Description)
	} else {
		lines = append(lines, "Description: (not set)")
	}
	var empty []string
	for _, block := range card.Blocks {
		name := block.Key
		if name == "" {
			name = block.Label
		}
		if name == "" {
			continue
		}
		switch value := BlockText(block); {
		case value == "" && isEmptyText(block):
			lines = append(lines, fmt.Sprintf("Field [%s]: (EMPTY — needs content)", name))
			if block.Key != "" {
				empty = append(empty, block.Key)
			}
		case value != "":
			lines = append(lines, fmt.Sprintf("Field [%s]: %s", name, value))
		}
	}
	if len(empty) > 0 && c.Mode != llm.AIModeChat {
		lines = append(lines, fmt.Sprintf(">>> EMPTY FIELDS that need content: %s — use set_fields to fill them!", strings.Join(empty, ", ")))
	}
	return strings.Join(lines, "\n")
}

// isEmptyText reports whether a block holds an empty string: a field
// waiting to be written.
func isEmptyText(block core.Block) bool {
	text, ok := block.Value.(string)
	return ok && text == ""
}

// EmptyFieldKeys is the keys of a card's fields that hold nothing yet.
func EmptyFieldKeys(card *core.Card) []string {
	var keys []string
	for _, block := range card.Blocks {
		if block.Key != "" && isEmptyText(block) {
			keys = append(keys, block.Key)
		}
	}
	return keys
}

// BlockText is a block's value as a prompt shows it: a list by its
// items, a checklist with its ticks, long text by its start.
func BlockText(block core.Block) string {
	if block.Value == nil {
		return ""
	}
	switch block.Type {
	case core.BlockList, core.BlockChecklist:
		items, ok := block.Value.([]any)
		if !ok {
			return fmt.Sprintf("%v", block.Value)
		}
		if len(items) == 0 {
			return "(empty " + block.Type + ")"
		}
		texts := make([]string, 0, len(items))
		for _, item := range items {
			fields, ok := item.(map[string]any)
			if !ok {
				continue
			}
			text, _ := fields["text"].(string)
			if block.Type == core.BlockChecklist {
				mark := "[ ] "
				if done, _ := fields["done"].(bool); done {
					mark = "[x] "
				}
				text = mark + text
			}
			texts = append(texts, text)
		}
		return strings.Join(texts, " | ")
	case core.BlockWorkspaceFiles:
		items, _ := block.Value.([]any)
		paths := make([]string, 0, len(items))
		for _, item := range items {
			fields, _ := item.(map[string]any)
			path, _ := fields["path"].(string)
			if path == "" {
				continue
			}
			if dir, _ := fields["is_dir"].(bool); dir && !strings.HasSuffix(path, "/") {
				path += "/"
			}
			paths = append(paths, path)
		}
		if len(paths) == 0 {
			return "(no files)"
		}
		return "[" + strings.Join(paths, " | ") + "]"
	}
	if text, ok := block.Value.(string); ok {
		return text
	}
	return fmt.Sprintf("%v", block.Value)
}

// hierarchyLines describes each brand, stream, project and category that
// has a description, once each, indented by level.
func hierarchyLines(places []Place) []string {
	seen := map[string]bool{}
	var lines []string
	once := func(key, about, format string, name string) {
		if seen[key] {
			return
		}
		seen[key] = true
		if about != "" {
			lines = append(lines, fmt.Sprintf(format, name, about))
		}
	}
	for _, p := range places {
		once("b/"+p.Brand, p.BrandAbout, "Brand %q — %s", p.Brand)
		once("s/"+p.Brand+"/"+p.Stream, p.StreamAbout, "  Stream %q — %s", p.Stream)
		once("p/"+p.Brand+"/"+p.Stream+"/"+p.Project, p.ProjectAbout, "    Project %q — %s", p.Project)
		if p.CatAbout != "" {
			lines = append(lines, fmt.Sprintf("      Category %q — %s", p.Category, p.CatAbout))
		}
	}
	return lines
}
