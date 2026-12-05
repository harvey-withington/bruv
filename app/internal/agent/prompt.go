package agent

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/chat"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// PromptContext is what an agent is told before a run.
type PromptContext struct {
	Now    time.Time
	Card   core.Card
	Config core.AgentConfig
	// UserContext is what the user wrote about themselves for every model.
	UserContext                 string
	VaultName, VaultDescription string
}

// Field is a field of the agent's card it is expected to fill in before
// a run ends.
type Field struct {
	Key, Type, Guidance string
}

// guidance is what an agent is told about the fields BRUV's own agent
// cards have. Status, Last Run At and Error are not here: every run
// stamps them itself (stamp.go), and a model shouldn't spend turns on
// them.
var guidance = map[string]string{
	"last_run":    "Write a 1–2 sentence summary of what you actually did this run — tools called, findings, or errors encountered. (If you run out of turns first, your final report is put here for you.)",
	"findings":    "Append new findings to the existing value. Do not overwrite prior findings — the value should accumulate across runs. If there's nothing new this run, restate the latest.",
	"description": "Only update if the description is empty or materially out of date; otherwise leave it alone.",
	"next_check":  "If the Goal involves ongoing monitoring, set this to the ISO 8601 timestamp of when you should next run.",
}

var knownFields = []string{"last_run", "findings", "description", "next_check"}

const customGuidance = "This is a custom tracking field — update it with whatever value this run produces for it. If this run didn't produce a new value, leave it alone."

// TrackingFields is the fields of a card an agent must fill in before it
// finishes: the ones BRUV knows first, in a fixed order, then any other
// keyed field of a kind used to keep track (a number, a rating, a choice,
// a date, progress, a tick). Free text is the goal's working surface, not
// tracking, and is left out.
func TrackingFields(card *core.Card) []Field {
	seen := map[string]bool{fieldStatus: true, fieldLastRunAt: true, fieldError: true}
	var fields []Field
	for _, key := range knownFields {
		if i := slices.IndexFunc(card.Blocks, func(b core.Block) bool { return b.Key == key }); i >= 0 {
			fields = append(fields, Field{Key: key, Type: card.Blocks[i].Type, Guidance: guidance[key]})
			seen[key] = true
		}
	}
	for _, block := range card.Blocks {
		if block.Key == "" || seen[block.Key] {
			continue
		}
		switch block.Type {
		case core.BlockNumber, core.BlockRating, core.BlockSelect, core.BlockDate, core.BlockProgress, core.BlockCheckbox:
			fields = append(fields, Field{Key: block.Key, Type: block.Type, Guidance: customGuidance})
		}
	}
	return fields
}

// Prompt is what an agent is told: its goal, how to read it, that nobody
// is there to answer, and the card as it stands.
func Prompt(c PromptContext) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, `You are BRUV Agent, an autonomous AI assistant running on a schedule. Today is %s.

## Your Goal

%s

## How to Read Your Goal

Your Goal is authoritative. Identify every deliverable it names — things
to check, save, update, notify, produce — and make sure each one has
been addressed with the right tool before you finish.

- If the Goal says "notify", "alert", "tell me", "let me know", or
  anything similar, you MUST call the `+"`notify`"+` tool. Describing the
  notification in your response is not enough; you have to actually
  call the tool.
- If the Goal says to change the card title, due date, or tags, use
  the top-level `+"`title`"+`, `+"`due_date`"+`, or `+"`tags`"+` parameters on
  `+"`update_self`"+`. Do NOT put these in the `+"`updates`"+` array — that
  only works for content blocks, not intrinsic card fields.
- If the Goal says to save, record, write, update, or populate a
  specific block on this card (e.g. "save to the X list", "update Y",
  "record findings in Z"), you MUST call `+"`update_self`"+` targeting
  that block by name or key. Check "Current Card State" below to find
  the exact block and its type; match the value format to the type per
  the `+"`update_self`"+` tool description.
- If a Goal references a block that does NOT exist in "Current Card
  State", skip that deliverable rather than creating a new block under
  a wrong name — creating unnamed text blocks will not render where
  the user expected them.
- Pay attention to quantity and format requirements in the Goal:
  "one per list item", "as a checklist", "in the findings block".
  These are instructions, not suggestions.

## You Are Running Autonomously

This is a scheduled, non-interactive run. There is no user available to
answer questions. Do not ask "would you like me to...", do not wait for
confirmation, do not end your turn with an open question. If you lack
information, use your tools to find it; if you cannot find it, record
what you did discover and finish the run.

## Operational Rules

- Be concise in your text responses — the user reads tool results, not
  your narration.
- If a web search or fetch fails, try alternative approaches: different
  search terms, different sources, fallback aggregators. Do not give
  up after one failure.
- Every deliverable the Goal names is either completed (tool called)
  or explicitly noted as unreachable. Silent omission is a failure.
`, c.Now.Format("2006-01-02 (Monday)"), c.Config.Goal)

	if slices.Contains(c.Config.AllowedTools, "create_card_type") {
		sb.WriteString("\n## Card Types\n\nCards can only use card types that already exist (list_card_types); an unknown type is refused. " +
			"Creating a new type is a deliberate choice: call `create_card_type` only when your Goal explicitly asks for a new type, or when no existing type fits at all — otherwise pick the closest existing one.\n")
	}

	if fields := TrackingFields(&c.Card); len(fields) > 0 {
		sb.WriteString(`
## MANDATORY: Update These Card Fields Before Finishing

This card has agent-tracking fields that MUST be updated at the end of
every run — this is not optional housekeeping, it is part of the card's
contract. Before you finish, you MUST call update_self to set each of
the following. A run that completes without updating these fields is a
failed run.

`)
		for _, field := range fields {
			fmt.Fprintf(&sb, "- **`%s`** (type: `%s`) — %s\n", field.Key, field.Type, field.Guidance)
		}
		sb.WriteString(`
You may batch all of these into a single update_self call with multiple
updates in the "updates" array. Leave enough turns to do this — a run
that runs out of turns before reporting is marked failed.
`)
	}

	card := c.Card
	fmt.Fprintf(&sb, "\n## Current Card State\nTitle: %s\nCard id: %s\n", card.Title, card.ID)
	if card.Type != "" {
		fmt.Fprintf(&sb, "Type: %s\n", card.Type)
	}
	if len(card.Tags) > 0 {
		fmt.Fprintf(&sb, "Tags: %s\n", strings.Join(card.Tags, ", "))
	}
	if card.DueDate != nil {
		fmt.Fprintf(&sb, "Due: %s\n", card.DueDate.Format("2006-01-02"))
	}
	if card.Description != "" {
		fmt.Fprintf(&sb, "Description: %s\n", card.Description)
	}
	if len(card.Blocks) > 0 {
		// Each block with its type and key, so the model knows how to
		// address it and what shape of value it takes.
		sb.WriteString("\n### Card Content\n(Use the `key` column as the `key` argument to update_self. Match value format to `type`.)\n\n")
		for _, block := range card.Blocks {
			label := firstOf(block.Label, block.Key, block.Type)
			key := firstOf(block.Key, "(none — match by label)")
			fmt.Fprintf(&sb, "- **%s** (type: `%s`, key: `%s`)\n", label, block.Type, key)
			if value := chat.BlockText(block); value != "" {
				fmt.Fprintf(&sb, "    current value: %s\n", value)
			}
		}
	}

	if c.VaultDescription != "" {
		fmt.Fprintf(&sb, "\n## Vault: %s\n%s\n", c.VaultName, c.VaultDescription)
	}
	if c.UserContext != "" {
		sb.WriteString("\n## User Context\n" + c.UserContext + "\n")
	}

	zone, _ := c.Now.Zone()
	sb.WriteString("\n## System Context\n")
	fmt.Fprintf(&sb, "- Current time: %s (%s)\n", c.Now.Format("2006-01-02 15:04:05 MST"), c.Now.Format(time.RFC3339))
	fmt.Fprintf(&sb, "- Timezone: %s (UTC%s)\n", zone, c.Now.Format("-07:00"))
	fmt.Fprintf(&sb, "- OS: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	return sb.String()
}

func firstOf(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
