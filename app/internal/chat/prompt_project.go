package chat

import (
	"fmt"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

// TagUse is a project tag and how many cards carry it.
type TagUse struct {
	core.ProjectTag
	Used int
}

// WorkspaceInfo is a project's workspace as a prompt mentions it.
type WorkspaceInfo struct {
	Origin, Adapter, Summary string
}

// CategoryCards is a category and the cards in it, in order.
type CategoryCards struct {
	core.Category
	Cards []core.Card
}

// ProjectContext is everything a project chat's prompt says.
type ProjectContext struct {
	Now              time.Time
	Mode             llm.AIMode
	Web              bool
	UserContext      string
	Types            []TypeInfo
	VaultName        string
	VaultDescription string
	Brand            core.Brand
	Stream           core.Stream
	Project          core.Project
	// Workspace is nil when the project has none.
	Workspace *WorkspaceInfo
	Tags      []TagUse
	// Level is how much of the cards the prompt carries.
	Level      core.ProjectChatContextLevel
	Categories []CategoryCards
}

// ContextLevel is the level a project chat runs at: the one asked for,
// or everything when none, or one that isn't a level, was.
func ContextLevel(asked core.ProjectChatContextLevel) core.ProjectChatContextLevel {
	if asked == core.ProjectChatContextMetadata || asked == core.ProjectChatContextNone {
		return asked
	}
	return core.ProjectChatContextAll
}

// maxSnippet is how much of a card's text a project prompt carries.
const maxSnippet = 500

// ProjectPrompt is the system prompt of a chat about a project.
func ProjectPrompt(p ProjectContext) string {
	level := ContextLevel(p.Level)
	var sb strings.Builder
	fmt.Fprintf(&sb, "You are BRUV AI, a project assistant. Today is %s.\n\n", p.Now.Format("2006-01-02 (Monday)"))

	// Where the project is: small, and it gives the model its bearings.
	if p.VaultDescription != "" {
		fmt.Fprintf(&sb, "## Repository: %s\n%s\n\n", p.VaultName, p.VaultDescription)
	}
	fmt.Fprintf(&sb, "## Brand: %s\n", p.Brand.Name)
	if p.Brand.Description != "" {
		sb.WriteString(p.Brand.Description + "\n")
	}
	if p.Brand.SystemPrompt != "" {
		sb.WriteString("\nBrand instructions:\n" + p.Brand.SystemPrompt + "\n")
	}
	fmt.Fprintf(&sb, "\n## Stream: %s\n", p.Stream.Name)
	if p.Stream.Description != "" {
		sb.WriteString(p.Stream.Description + "\n")
	}
	fmt.Fprintf(&sb, "\n## Project: %s\n", p.Project.Name)
	if p.Project.Description != "" {
		sb.WriteString(p.Project.Description + "\n")
	}
	if p.Project.Icon != "" {
		fmt.Fprintf(&sb, "Icon: `%s`\n", p.Project.Icon)
	}
	fmt.Fprintf(&sb, "project_id: `%s`\n\n", p.Project.ID)

	// The workspace's summary is no more than metadata, so it is said at
	// both levels that say anything; what the files hold stays behind
	// workspace_read_file, which only the "all" level offers.
	if p.Workspace != nil && level != core.ProjectChatContextNone {
		sb.WriteString("## Workspace\n")
		fmt.Fprintf(&sb, "This project has an attached workspace (origin: %s, adapter: %s).\n", p.Workspace.Origin, p.Workspace.Adapter)
		if p.Workspace.Summary != "" {
			sb.WriteString(p.Workspace.Summary + "\n")
		}
		if level == core.ProjectChatContextAll {
			sb.WriteString("Tools: workspace_index (file tree), workspace_read_file (file contents), workspace_status (state).\n\n")
		} else {
			sb.WriteString("Tools: workspace_index (file tree), workspace_status (state). File contents are hidden at this context level.\n\n")
		}
	}

	if p.UserContext != "" {
		sb.WriteString("## User context\n" + p.UserContext + "\n\n")
	}
	if roster := typeRoster(p.Types); roster != "" {
		sb.WriteString("## Card types\n" + roster + "\n\n")
	}
	if len(p.Tags) > 0 {
		// The counts are what let the model answer "which tags are unused"
		// without a tool for it.
		sb.WriteString("## Project tags (the tag vocabulary)\nThese are the tags defined for this project. Each line shows usage count.\n")
		for _, tag := range p.Tags {
			line := fmt.Sprintf("- `%s` (id: `%s`, color: %s", tag.Name, tag.ID, tag.Color)
			if tag.Icon != "" {
				line += ", icon: `" + tag.Icon + "`"
			}
			line += fmt.Sprintf(", used by %d card", tag.Used)
			if tag.Used != 1 {
				line += "s"
			}
			if tag.Used == 0 {
				line += " — UNUSED"
			}
			sb.WriteString(line + ")\n")
		}
		sb.WriteString("\n")
	}

	projectCards(&sb, p.Categories, level)

	if p.Mode == llm.AIModeChat {
		sb.WriteString("## Your capabilities\nYou can't change anything in this chat: the user has turned changes off. If they ask for a change, say what you would change and that they can make it themselves, or switch the AI's mode in Settings.\n")
		if p.Web {
			sb.WriteString("\nWeb:\n" + projectWeb)
		}
		return sb.String()
	}

	sb.WriteString("## Your capabilities\n")
	sb.WriteString("You can read and modify any property of this project, its cards, its categories, and its tag vocabulary. ")
	sb.WriteString("USE THE TOOLS to make changes — do not just describe what would be done.\n\n")
	if p.Mode == llm.AIModeSuggest {
		sb.WriteString(stagedNote + "\n\n")
	}
	sb.WriteString("Cards — BRUV's standard board tools, scoped to this project (the same tools every BRUV surface uses):\n")
	sb.WriteString("- `get_card`, `list_cards`, `search_cards` — read cards. Always `get_card` a card before rewriting any of its content.\n")
	sb.WriteString("- `create_card` — create and fill a card; give `category` (a column of this project, created if missing). brand/stream/project default to this project.\n")
	sb.WriteString("- `update_card` — change one card's title, due date, tags and block values in one call; `set_card_title`, `set_card_description`, `set_card_type`, `set_card_due_date`, `add_card_tags`, `remove_card_tags`, `set_card_fields`, `add_card_blocks` for single changes.\n")
	sb.WriteString("- `create_card_type` — add a new card type. " + createTypeGuidance + "\n")
	sb.WriteString("- `update_cards` / `add_tags_to_cards` — batch edits across many cards. For tags there: `tags_to_add` appends, `tags_to_remove` drops, `tags` replaces the whole list only when the user asks.\n")
	sb.WriteString("- `move_card` — move a card between categories; `pin_card` / `unpin_card` for extra locations.\n")
	sb.WriteString("- `add_card_comment`, `list_card_comments`, `add_card_attachment`, `get_card_attachment`.\n\n")
	if p.Web {
		sb.WriteString("Web:\n" + projectWeb + "\n")
	}
	sb.WriteString("Project metadata:\n")
	sb.WriteString("- `update_project` — change the project's name, description, or icon.\n\n")
	sb.WriteString("Project tags (the tag vocabulary, listed above):\n")
	sb.WriteString("- `create_project_tag` — define a new tag.\n")
	sb.WriteString("- `update_project_tag` — rename, recolor, or set an icon for an existing tag. Identify by `tag_id` or `tag_name`.\n")
	sb.WriteString("- `delete_project_tag` — remove a tag from the project's vocabulary. The tag list above shows usage counts; tags marked UNUSED can usually be deleted directly.\n\n")
	sb.WriteString("Categories (columns):\n")
	sb.WriteString("- `list_categories` / `create_category` / `update_category` / `delete_category` — manage the columns. update_category can set name, description, icon, and accepted_types.\n")
	sb.WriteString("- `update_category` and `delete_category` accept either `category_id` (preferred) or `category_name`. Use the name when referring to a category you just created in the same conversation, since its ID won't be known yet.\n")
	sb.WriteString("- When chaining `create_category` with `move_card` or `create_card` in the same turn, refer to the new column by NAME (`to_category_name`, or create_card's `category`) — the apply phase resolves it after the create runs.\n")
	sb.WriteString("- `move_card` only requires `card_id` and the destination. The source (`from_category_id`) is auto-detected from the card's current pin in this project, so you usually don't need to supply it.\n\n")
	sb.WriteString("Icon names (for `icon` parameters on `update_project`, `update_category`, `create_project_tag`, `update_project_tag`):\n")
	sb.WriteString("Use ONLY these names — anything else will display as a placeholder. Names use kebab-case.\n")
	sb.WriteString(strings.Join(iconNames, ", "))
	sb.WriteString("\n\n")
	sb.WriteString("When creating cards, always pin them to the most appropriate category.\n")
	sb.WriteString("Link a card in any text as [Card title](bruv:card:<card id>).\n")
	return sb.String()
}

const projectWeb = "- `web_fetch` — fetch a URL and read its text. Use for known links.\n" +
	"- `web_search` — search the web via DuckDuckGo. Use for open-ended lookups; follow up with `web_fetch` on the best result if you need full content.\n" +
	"- YOU HAVE WEB ACCESS. If the user asks about current events, prices, news, or anything external to the project, CALL `web_search` — do NOT tell the user to look it up themselves. Cite source URLs in your reply.\n"

// projectCards lists the project's categories and cards, as much of them
// as the level allows. A card filed in two categories is listed once.
func projectCards(sb *strings.Builder, categories []CategoryCards, level core.ProjectChatContextLevel) {
	if level == core.ProjectChatContextNone {
		sb.WriteString("_Card details are hidden for this conversation. Use tools to query cards if needed._\n\n")
		return
	}
	if len(categories) == 0 {
		sb.WriteString("This project has no categories yet.\n\n")
		return
	}
	if level == core.ProjectChatContextMetadata {
		sb.WriteString("## Categories and cards (titles only)\n\n")
	} else {
		sb.WriteString("## Categories and cards\n\n")
	}
	seen := map[string]bool{}
	for _, category := range categories {
		fmt.Fprintf(sb, "### %s (category_id: %s)\n", category.Name, category.ID)
		if category.Icon != "" {
			fmt.Fprintf(sb, "Icon: `%s`\n", category.Icon)
		}
		if category.Description != "" {
			sb.WriteString(category.Description + "\n")
		}
		if len(category.AcceptedTypes) > 0 {
			sb.WriteString("Accepted card types: " + strings.Join(category.AcceptedTypes, ", ") + "\n")
		}
		if len(category.Cards) == 0 {
			sb.WriteString("  (empty)\n\n")
			continue
		}
		for _, card := range category.Cards {
			if seen[card.ID] {
				continue
			}
			seen[card.ID] = true
			if level == core.ProjectChatContextMetadata {
				fmt.Fprintf(sb, "- **%s** (id: `%s`, type: %s)\n", card.Title, card.ID, card.Type)
			} else {
				sb.WriteString(cardLine(card))
			}
		}
		sb.WriteString("\n")
	}
	if len(seen) == 0 {
		sb.WriteString("All categories are empty — no cards yet.\n\n")
	}
}

// cardLine is a card in a project prompt at the "all" level: its title,
// type, tags and due date, and the start of what it says.
func cardLine(card core.Card) string {
	line := fmt.Sprintf("- **%s** (id: `%s`, type: %s", card.Title, card.ID, card.Type)
	if len(card.Tags) > 0 {
		line += ", tags: " + strings.Join(card.Tags, ", ")
	}
	if card.DueDate != nil {
		line += ", due: " + card.DueDate.Format("2006-01-02")
	}
	line += ")\n"

	texts := []string{}
	if card.Description != "" {
		texts = append(texts, card.Description)
	}
	for _, block := range card.Blocks {
		if text, ok := block.Value.(string); ok && text != "" && block.Type == core.BlockText {
			texts = append(texts, text)
		}
	}
	if snippet := strings.Join(texts, " \n"); snippet != "" {
		line += "  > " + strings.ReplaceAll(clip(snippet, maxSnippet), "\n", "\n  > ") + "\n"
	}
	return line
}
