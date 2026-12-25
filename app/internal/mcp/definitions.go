package mcp

import (
	"slices"
	"strings"

	"github.com/harvey-withington/bruv/app/internal/app"
	"github.com/harvey-withington/bruv/app/internal/cardtype"
)

// What tools/list tells a client about each tool. The wording is 1.0's:
// it is what models were shown to use well, so it changes only where the
// tool does.

// Shorthands that keep the definitions readable.
func object(props map[string]any, required ...string) map[string]any {
	if required == nil {
		required = []string{}
	}
	return map[string]any{"type": "object", "properties": props, "required": required}
}

func str(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func integer(description string) map[string]any {
	return map[string]any{"type": "integer", "description": description}
}

func strs(description string) map[string]any {
	return map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": description}
}

// blocks is the schema of a list of card blocks.
func blocks(description string) map[string]any {
	return map[string]any{
		"type":        "array",
		"description": description,
		"items": object(map[string]any{
			"type": str("Block type. Common: 'text' (freeform), 'checklist' (items: strings or {text, done}), " +
				"'list' (array of strings), 'url', 'number', 'date' (YYYY-MM-DD; set format 'date-time' to keep a time), 'checkbox' (boolean)."),
			"label": str("Human-readable label for the block, e.g. 'Notes', 'To-Do'."),
			"format": map[string]any{"type": "string", "enum": []any{"date", "date-time"}, "description": "Date blocks only: 'date' (YYYY-MM-DD, the default) or 'date-time', which keeps the time " +
				"and the UTC offset of an ISO 8601 value such as '2026-10-04T14:35:00+10:00'."},
			"value": map[string]any{"description": "The block's content. String for text/url/date; for checklist an array of strings or of {text, done} objects (the shape get_card returns); array of strings for list; boolean for checkbox; number for number."},
			"key":   str("Optional machine key (lowercase_with_underscores). Omit for freeform blocks."),
		}, "type", "value"),
	}
}

// mentionNote teaches the one markup for a link to another card, so
// models stop pasting bare ids into text.
const mentionNote = " To link another card inside any text (description, block text, list or checklist items, captions, comments), write a mention as Markdown: [Card title](bruv:card:<card id>) - ids come from search_cards / list_cards / get_card. It renders as a clickable link on every surface."

const iconDesc = "icon: a Lucide icon name, or a data:image/…;base64 URL, optionally prefixed c:#rrggbb: to colour it; empty clears it."

// typeRoster is the vault's card types by label, for the descriptions,
// so a model picks a real type instead of guessing at one.
func typeRoster(v *app.Tools) string {
	types, _ := v.ListCardTypes()
	labels := make([]string, 0, len(types))
	for _, t := range types {
		labels = append(labels, firstNonEmpty(t.Label, t.ID))
	}
	return strings.Join(labels, ", ")
}

// Definitions is the tool list for a vault, in the order a client shows
// it. The vault's name and its card types as they are now go into the
// descriptions, so someone with several connectors sees which vault a
// tool writes to, and which types that vault has.
func Definitions(v *app.Tools) []Tool {
	board := `the "` + v.VaultName() + `" BRUV board`
	// The types ride in the description, not an enum, so one made by
	// create_card_type earlier in a session is still taken; the handlers
	// refuse a name no type has.
	typeDesc := "Card type — an existing type, matched case-insensitively by id or label (see list_card_types). Unknown types are refused."
	if roster := typeRoster(v); roster != "" {
		typeDesc = "Card type — one of: " + roster + " (matched case-insensitively by id or label; unknown types are refused)."
	}
	tools := slices.Concat(cardDefinitions(board, typeDesc), projectDefinitions(board), workspaceDefinitions(board), fileDefinitions(board), agentDefinitions(board))
	for i := range tools {
		tools[i].Annotations = annotations(registry[tools[i].Name].effect)
	}
	return tools
}

func cardDefinitions(board, typeDesc string) []Tool {
	cardID := str("The card's id.")
	return []Tool{
		// Finding and reading
		{
			Name:        "list_brands",
			Description: "List the Brands in " + board + ". A Brand is the top-level container in the Brand → Stream → Project → Category → Card hierarchy.",
			InputSchema: object(map[string]any{}),
		},
		{
			Name:        "list_streams",
			Description: "List the Streams under a Brand in " + board + ".",
			InputSchema: object(map[string]any{
				"brand": str("Brand name or slug."),
			}, "brand"),
		},
		{
			Name:        "list_projects",
			Description: "List the Projects under a Stream in " + board + ".",
			InputSchema: object(map[string]any{
				"brand":  str("Brand name or slug."),
				"stream": str("Stream name or slug."),
			}, "brand", "stream"),
		},
		{
			Name:        "list_categories",
			Description: "List the Categories (columns) in a Project in " + board + ". Cards are filed into Categories.",
			InputSchema: object(map[string]any{
				"brand":   str("Brand name or slug."),
				"stream":  str("Stream name or slug."),
				"project": str("Project name or slug."),
			}, "brand", "stream", "project"),
		},
		{
			Name:        "list_card_types",
			Description: "List the available card types in " + board + " with their descriptions and colours. Use one of these as `card_type` when creating a card.",
			InputSchema: object(map[string]any{}),
		},
		{
			Name:        "get_card",
			Description: "Fetch a single card from " + board + " by id, including its blocks, tags and type.",
			InputSchema: object(map[string]any{"card_id": cardID}, "card_id"),
		},
		{
			Name:        "search_cards",
			Description: "Full-text search cards in " + board + ". Use this to check whether an idea already exists before creating a duplicate.",
			InputSchema: object(map[string]any{
				"query": str("Search query."),
				"limit": integer("Max results (default 20)."),
			}, "query"),
		},

		// Creating
		{
			Name:        "create_brand",
			Description: "Create a new Brand in " + board + ". Returns the created brand.",
			InputSchema: object(map[string]any{
				"name":        str("Brand name."),
				"description": str("Optional description."),
			}, "name"),
		},
		{
			Name:        "create_stream",
			Description: "Create a Stream under a Brand in " + board + ". The Brand is created automatically if it doesn't exist.",
			InputSchema: object(map[string]any{
				"brand":       str("Brand name or slug (created if missing)."),
				"name":        str("Stream name."),
				"description": str("Optional description."),
			}, "brand", "name"),
		},
		{
			Name:        "create_project",
			Description: "Create a Project under a Stream in " + board + ". Missing Brand/Stream are created automatically.",
			InputSchema: object(map[string]any{
				"brand":       str("Brand name or slug (created if missing)."),
				"stream":      str("Stream name or slug (created if missing)."),
				"name":        str("Project name."),
				"description": str("Optional description."),
			}, "brand", "stream", "name"),
		},
		{
			Name:        "create_category",
			Description: "Create a Category (column) in a Project in " + board + ". Missing Brand/Stream/Project are created automatically.",
			InputSchema: object(map[string]any{
				"brand":    str("Brand name or slug (created if missing)."),
				"stream":   str("Stream name or slug (created if missing)."),
				"project":  str("Project name or slug (created if missing)."),
				"name":     str("Category name."),
				"position": integer("Optional zero-based position (defaults to the end)."),
			}, "brand", "stream", "project", "name"),
		},
		{
			Name: "create_card",
			Description: "Create and populate a card in " + board + " — the main idea-capture tool. " +
				"To file the card, provide ALL of brand, stream, project and category (they're created if they don't " +
				"exist); omit all four to leave it unfiled in the inbox. Pass `description` and/or `blocks` to fill it in.",
			InputSchema: object(map[string]any{
				"title":       str("Card title."),
				"card_type":   str(typeDesc + " Omit for the built-in default '" + cardtype.DefaultType + "'."),
				"brand":       str("Brand to file under (created if missing). Provide all four hierarchy fields or none."),
				"stream":      str("Stream to file under (created if missing)."),
				"project":     str("Project to file under (created if missing)."),
				"category":    str("Category to file the card into (created if missing)."),
				"tags":        strs("Tags to add to the card."),
				"description": str("Freeform description text for the card (Markdown)." + mentionNote),
				"due_date":    str("Optional due date, YYYY-MM-DD."),
				"blocks":      blocks("Structured content blocks to add to the card."),
			}, "title"),
		},
		{
			Name: "create_card_type",
			Description: "Add a new card type to " + board + ". Card types are the user's own vocabulary, so use this SPARINGLY: " +
				"only when the user explicitly asks for a new type, or when no existing type fits at all — never just to label one card. " +
				"Check list_card_types first; a label that already exists is refused. Returns the new type's id.",
			InputSchema: object(map[string]any{
				"label":       str("Display name of the new type, e.g. 'Recipe'."),
				"color":       str("Optional hex colour, e.g. '#6366f1' (one is picked when omitted)."),
				"description": str("Optional one-line description of what cards of this type are for."),
				"ai_hint":     str("Optional guidance for AI assistants on when to use this type."),
			}, "label"),
		},

		// Changing a card
		{
			Name: "add_card_blocks",
			Description: "Append structured content blocks to an existing card in " + board + " — text, a new checklist, a list, a url, a date and so on. " +
				"To add items to a checklist the card already has, use add_checklist_items; to change a block's value, update_card." + mentionNote,
			InputSchema: object(map[string]any{
				"card_id": cardID,
				"blocks":  blocks("Blocks to append."),
			}, "card_id", "blocks"),
		},
		{
			Name: "add_checklist_items",
			Description: "Add items to the end of an existing checklist on a card in " + board + ", keeping its items and their ticks. " +
				"Name the checklist by its key, label or block id (see get_card). " +
				"The card has no such checklist? Make one with add_card_blocks (type 'checklist')." + mentionNote,
			InputSchema: object(map[string]any{
				"card_id":   cardID,
				"checklist": str("The checklist block's key, label or id."),
				"items": map[string]any{
					"type":        "array",
					"description": "Items to add: strings, or {text, done} objects.",
					// Google refuses a whole request over one list with no items.
					"items": map[string]any{"anyOf": []any{
						map[string]any{"type": "string"},
						object(map[string]any{"text": str("The item."), "done": map[string]any{"type": "boolean", "description": "Whether it is ticked."}}, "text"),
					}},
				},
			}, "card_id", "checklist", "items"),
		},
		{
			Name: "set_card_fields",
			Description: "Set values on a card's existing typed fields in " + board + ", matched by field key. " +
				"Use get_card first to see the available field keys." + mentionNote,
			InputSchema: object(map[string]any{
				"card_id": cardID,
				"fields": map[string]any{
					"type":        "object",
					"description": "Map of field key → new value.",
				},
			}, "card_id", "fields"),
		},
		{
			Name:        "add_card_tags",
			Description: "Add tags to an existing card in " + board + " (existing tags are kept).",
			InputSchema: object(map[string]any{
				"card_id": cardID,
				"tags":    strs("Tags to add."),
			}, "card_id", "tags"),
		},
		{
			Name:        "remove_card_tags",
			Description: "Remove tags from a card in " + board + " (matched case-insensitively). Pass all=true to clear every tag — only when the user asks for that.",
			InputSchema: object(map[string]any{
				"card_id": cardID,
				"tags":    strs("Tags to remove."),
				"all":     map[string]any{"type": "boolean", "description": "Remove every tag on the card instead of listing them."},
			}, "card_id"),
		},
		{
			Name:        "set_card_title",
			Description: "Rename a card in " + board + ".",
			InputSchema: object(map[string]any{
				"card_id": cardID,
				"title":   str("New title."),
			}, "card_id", "title"),
		},
		{
			Name: "set_card_description",
			Description: "Replace the description of a card in " + board + " — the free-text summary under the title, " +
				"distinct from its blocks. Call this when the user asks to describe, summarise or explain a card. Markdown is rendered.",
			InputSchema: object(map[string]any{
				"card_id":     cardID,
				"description": str("New description (Markdown). Empty string clears it." + mentionNote),
			}, "card_id", "description"),
		},
		{
			Name:        "set_card_type",
			Description: "Change a card's type in " + board + ". See list_card_types for the available ids.",
			InputSchema: object(map[string]any{
				"card_id":   cardID,
				"card_type": str(typeDesc),
			}, "card_id", "card_type"),
		},
		{
			Name:        "set_card_due_date",
			Description: "Set or clear a card's due date in " + board + ".",
			InputSchema: object(map[string]any{
				"card_id":  cardID,
				"due_date": str("YYYY-MM-DD (or an ISO 8601 date-time; one without an offset is local time), or an empty string to clear the due date."),
			}, "card_id", "due_date"),
		},
		{
			Name: "update_card",
			Description: "Update a card in " + board + " in one call: title, due date, tags, and block values matched by key or label " +
				"(a new key adds a text block). Values are shaped to each block's type — arrays for list/checklist, ISO 8601 for dates " +
				"(a date-time block keeps the time and offset). A checklist value replaces the whole list: pass the existing items back " +
				"as {id, text, done} to keep them and their ticks, or use add_checklist_items to add to it. " +
				"Read the card first with get_card to see its blocks.",
			InputSchema: object(map[string]any{
				"card_id":  str("The id of the card to update."),
				"title":    str("New card title. Omit to leave unchanged."),
				"due_date": str("Due date in YYYY-MM-DD or ISO-8601 format. Omit to leave unchanged."),
				"tags":     strs("Set the card's tags. Omit to leave unchanged."),
				"updates": map[string]any{
					"type":        "array",
					"description": "List of block updates",
					"items": object(map[string]any{
						"key": str("The block key or label to update (e.g. 'description', 'Flight Options')"),
						// Not typed, on purpose: each block type takes its own
						// shape (string, array, number, object), read by the
						// type of the block it lands on.
						"value": map[string]any{"description": "The new value. See the tool description for format requirements per block type."},
					}, "key", "value"),
				},
			}, "card_id"),
		},

		// Filing and browsing
		{
			Name: "pin_card",
			Description: "File an existing card into a category in " + board + " (a card can be pinned in several places). " +
				"Missing Brand/Stream/Project/Category are created automatically. Use this to move an inbox card onto a board.",
			InputSchema: object(map[string]any{
				"card_id":  cardID,
				"brand":    str("Brand name or slug (created if missing)."),
				"stream":   str("Stream name or slug (created if missing)."),
				"project":  str("Project name or slug (created if missing)."),
				"category": str("Category name or slug (created if missing)."),
			}, "card_id", "brand", "stream", "project", "category"),
		},
		{
			Name:        "unpin_card",
			Description: "Remove a card from one category in " + board + ". Nothing is created; the location must exist. The card itself is kept.",
			InputSchema: object(map[string]any{
				"card_id":  cardID,
				"brand":    str("Brand name or slug."),
				"stream":   str("Stream name or slug."),
				"project":  str("Project name or slug."),
				"category": str("Category name or slug."),
			}, "card_id", "brand", "stream", "project", "category"),
		},
		{
			Name: "list_cards",
			Description: "List the cards on a project board in " + board + ", grouped by category in board order. " +
				"Returns compact summaries (id, title, type, position, due date, tags); use get_card for a card's content.",
			InputSchema: object(map[string]any{
				"brand":    str("Brand name or slug."),
				"stream":   str("Stream name or slug."),
				"project":  str("Project name or slug."),
				"category": str("Optional: only this category."),
			}, "brand", "stream", "project"),
		},
		{
			Name:        "recent_cards",
			Description: "The most recently updated cards in " + board + " — useful to find something the user just created or edited.",
			InputSchema: object(map[string]any{
				"limit": integer("Max results (default 20)."),
			}),
		},
	}
}

func fileDefinitions(board string) []Tool {
	cardID := str("The card's id.")
	return []Tool{
		{
			Name: "add_card_attachment",
			Description: "Attach a file to a card in " + board + ". Pass `text` for a UTF-8 file (Markdown, notes, CSV) " +
				"or `content_base64` for binary content — exactly one of the two. Files up to 3 MB.",
			InputSchema: object(map[string]any{
				"card_id":        cardID,
				"name":           str("File name including extension, e.g. 'design.md'. No directories."),
				"text":           str("UTF-8 file content. Use for text files instead of encoding them yourself."),
				"content_base64": str("Base64-encoded file content. Use for binary files."),
			}, "card_id", "name"),
		},
		{
			Name: "get_card_attachment",
			Description: "Download a file attached to a card in " + board + ". Identify it by attachment_id or by name " +
				"(get_card lists both). Text files come back as text; binary files as an embedded base64 resource. " +
				"Files over 4 MB return metadata plus a short-lived download URL instead of the bytes.",
			InputSchema: object(map[string]any{
				"card_id":       cardID,
				"attachment_id": str("The attachment's id, from get_card."),
				"name":          str("Alternatively, the attachment's file name (case-insensitive; the newest match wins)."),
			}, "card_id"),
		},
		{
			Name: "add_card_comment",
			Description: "Post a comment on a card in " + board + ". Use this to record an outcome, a note or a status " +
				"update without altering the card's content.",
			InputSchema: object(map[string]any{
				"card_id": cardID,
				"text":    str("Comment text (Markdown)."),
				"author":  str("Optional author name shown on the comment (default '" + defaultCommentAuthor + "')."),
			}, "card_id", "text"),
		},
		{
			Name:        "list_card_comments",
			Description: "List the comments on a card in " + board + ", oldest first.",
			InputSchema: object(map[string]any{"card_id": cardID}, "card_id"),
		},
	}
}

func projectDefinitions(board string) []Tool {
	project := func(props map[string]any, required ...string) map[string]any {
		props["brand"] = str("The project's brand (name or slug).")
		props["stream"] = str("The project's stream (name or slug).")
		props["project"] = str("The project (name or slug).")
		return object(props, append([]string{"brand", "stream", "project"}, required...)...)
	}
	return []Tool{
		{
			Name: "move_card",
			Description: "Move a card from its category to another category of the same project in " + board + ". " +
				"Name the destination by to_category_id, or by to_category_name (for one created earlier in this conversation). " +
				"The source is the card's current category there unless from_category_id says otherwise. To file a card somewhere new, use pin_card.",
			InputSchema: project(map[string]any{
				"card_id":          str("The card's id."),
				"to_category_id":   str("The destination category's id (preferred)."),
				"to_category_name": str("The destination category's name, when its id isn't known."),
				"from_category_id": str("Optional: the category to move it out of."),
			}, "card_id"),
		},
		{
			Name:        "update_project",
			Description: "Change a project's name, description or icon in " + board + ". Only what you pass changes. It stays under its brand and stream.",
			InputSchema: project(map[string]any{
				"name":        str("New project name."),
				"description": str("New project description."),
				"icon":        str(iconDesc),
			}),
		},
		{
			Name: "create_project_tag",
			Description: "Add a tag to a project's tag vocabulary in " + board + " (the name is the string used on cards). " +
				"The colour comes from the palette unless given. To tag cards, use add_card_tags.",
			InputSchema: project(map[string]any{
				"name":  str("Tag name."),
				"color": str("Optional hex colour, e.g. #61bd4f."),
				"icon":  str("Optional " + iconDesc),
			}, "name"),
		},
		{
			Name: "update_project_tag",
			Description: "Rename a project tag, or change its colour or icon, in " + board + ". Name it by tag_id or tag_name. " +
				"Renaming here doesn't change the tag string on cards already using it.",
			InputSchema: project(map[string]any{
				"tag_id":   str("The tag's id (preferred)."),
				"tag_name": str("The tag's name, when its id isn't known."),
				"name":     str("New name."),
				"color":    str("New hex colour."),
				"icon":     str("New " + iconDesc),
			}),
		},
		{
			Name: "delete_project_tag",
			Description: "Remove a tag from a project's tag vocabulary in " + board + ". Name it by tag_id or tag_name. " +
				"Cards keep the tag string; remove it from them with remove_card_tags first if needed.",
			InputSchema: project(map[string]any{
				"tag_id":   str("The tag's id (preferred)."),
				"tag_name": str("The tag's name, when its id isn't known."),
			}),
		},
		{
			Name: "update_category",
			Description: "Change a category's name, description, icon or accepted card types in " + board + ". " +
				"Name it by category_id, or category_name (for one created earlier in this conversation). Only what you pass changes.",
			InputSchema: project(map[string]any{
				"category_id":    str("The category's id (preferred)."),
				"category_name":  str("The category's name, when its id isn't known."),
				"name":           str("New name."),
				"description":    str("New description."),
				"icon":           str("New " + iconDesc),
				"accepted_types": strs("Card types (ids or labels, from list_card_types) the category accepts; an empty list accepts all."),
			}),
		},
		{
			Name: "delete_category",
			Description: "Delete a category from a project in " + board + "; its cards are unpinned from it (and go to the inbox if " +
				"it was their only place). A project keeps at least one category. Only when the user asks for it.",
			InputSchema: project(map[string]any{
				"category_id":   str("The category's id (preferred)."),
				"category_name": str("The category's name, when its id isn't known."),
			}),
		},
	}
}
