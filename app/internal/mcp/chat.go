package mcp

import (
	"context"
	"fmt"
	"maps"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/chat"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
	"github.com/harvey-withington/bruv-2.0/app/internal/webtool"
)

// BRUV's own chats use the tools this server offers everyone else, held
// to the chat's project (chat_scope.go), with a few of their own
// (chat_own.go) and the web tools beside them. Linking this package in
// is what gives a chat its tools.
func init() { app.RegisterChatTools(NewChatTools) }

// chatTools is the tools of one turn of one chat. It is made for the
// turn, so it also remembers what the turn has done so far.
type chatTools struct {
	req   app.ChatToolsRequest
	v     *app.Tools
	reach reach
	// cardID is the card the chat is about; "" in a chat about a project.
	cardID string

	// stagedTypes is the type each card would have once the turn's staged
	// changes are made, so a staged pin is checked against it.
	stagedTypes map[string]string
	// What the turn has done and been reminded of, for Nudges.
	filledFields, askedPin, nudgedFields, nudgedPin bool
}

// NewChatTools is the tools for a turn of a chat.
func NewChatTools(req app.ChatToolsRequest) chat.Toolset {
	t := &chatTools{req: req, v: req.Vault, stagedTypes: map[string]string{}}
	if req.Chat.Kind == chat.KindCard {
		t.cardID = req.Chat.ID
	}
	t.reach = reachOf(req.Vault, req.ProjectID, t.cardID)
	return t
}

// offered reports whether this chat may call a tool at all.
func (t *chatTools) offered(name string) bool {
	if webtool.Is(name) {
		return t.req.Web != nil
	}
	aboutCard := t.cardID != ""
	if t.req.Mode == llm.AIModeChat {
		// Talk only: nothing that changes the vault, and of the reading
		// tools just the card's own files.
		return aboutCard && name == "read_card_file"
	}
	level := t.req.ContextLevel
	switch name {
	case toolSetFields, toolUpdateBlocks, toolAddField, toolSuggestPin, "read_card_file":
		return aboutCard
	case toolTagCards, toolUpdateCards, "template_list", "template_params":
		return !aboutCard
	case "workspace_index", "workspace_status":
		return !aboutCard && level != core.ProjectChatContextNone
	case "workspace_read_file":
		return !aboutCard && level == core.ProjectChatContextAll
	}
	switch scopes[name] {
	case scopeUnclassified, scopeVaultOnly:
		return false
	case scopeLocation, scopeCardAndLocation, scopeResults:
		return t.reach.project != nil
	}
	return true
}

func (t *chatTools) Definitions() []llm.ToolDef {
	var defs []llm.ToolDef
	switch {
	case t.req.Mode == llm.AIModeChat:
	case t.cardID != "":
		defs = cardChatDefinitions(t.unfiled(), t.categoryIDs(), t.req.MinConfidence != llm.ConfidenceAny)
	default:
		typeDesc := "An existing card type, by id or label (see list_card_types). Unknown types are refused."
		if roster := typeRoster(t.v); roster != "" {
			typeDesc = "One of: " + roster + " (matched by id or label; unknown types are refused)."
		}
		defs = projectChatDefinitions(typeDesc)
	}
	for _, tool := range Definitions(t.v) {
		if t.offered(tool.Name) {
			defs = append(defs, llm.ToolDef{Name: tool.Name, Description: tool.Description, Parameters: tool.InputSchema})
		}
	}
	if t.req.Web != nil {
		defs = append(defs, webtool.Definitions()...)
	}
	return defs
}

// unfiled reports whether the chat's card is filed nowhere.
func (t *chatTools) unfiled() bool {
	detail, err := t.v.GetCard(t.cardID)
	return err == nil && len(detail.CategoryIDs) == 0
}

// categoryIDs is every category in the vault, for suggest_pin to choose
// from.
func (t *chatTools) categoryIDs() []any {
	tree, err := t.v.GetTree()
	if err != nil {
		return nil
	}
	var ids []any
	for _, brand := range tree.Brands {
		for _, stream := range brand.Streams {
			for _, project := range stream.Projects {
				for _, category := range project.Categories {
					ids = append(ids, category.ID)
				}
			}
		}
	}
	return ids
}

func (t *chatTools) IsWrite(name string) bool {
	switch {
	case isOwnTool(name):
		return true
	case webtool.Is(name):
		return false
	}
	return IsWrite(name)
}

func refused(format string, a ...any) chat.ToolResult {
	text := "error: " + fmt.Sprintf(format, a...)
	return chat.ToolResult{Text: text, IsError: true}
}

func (t *chatTools) Call(ctx context.Context, call llm.ToolCall) chat.ToolResult {
	if !t.offered(call.Name) {
		return refused("%s isn't available in this chat", call.Name)
	}
	if webtool.Is(call.Name) {
		text, summary, failed, _ := t.req.Web.Call(ctx, call.Name, call.Arguments)
		return chat.ToolResult{Text: text, Summary: summary, IsError: failed}
	}
	a := args(maps.Clone(call.Arguments))
	if a == nil {
		a = args{}
	}
	switch call.Name {
	case toolSetFields, toolUpdateBlocks:
		return t.native("set_card_fields", args{"card_id": t.cardID, "fields": a["fields"]})
	case toolAddField:
		made, err := addFieldCall(t.cardID, a)
		if err != nil {
			return refused("%v", err)
		}
		return t.native("add_card_blocks", made)
	case toolSuggestPin:
		return t.pin(a)
	case toolTagCards:
		return t.tagCards(a)
	case toolUpdateCards:
		return t.updateCards(a)
	}
	return t.native(call.Name, a)
}

// native runs one of the board tools within the chat's reach.
func (t *chatTools) native(name string, a args) chat.ToolResult {
	if err := t.reach.check(name, a); err != nil {
		return refused("%v", err)
	}
	if name == "set_card_fields" && a.str("card_id") == t.cardID {
		t.filledFields = true
	}
	result := Call(t.v, name, a)
	text := flatten(result)
	if result.IsError {
		return chat.ToolResult{Text: text, IsError: true}
	}
	text = t.reach.narrow(name, text)
	return chat.ToolResult{Text: text, Summary: Summary(name, a, text)}
}

// pin files the chat's card where suggest_pin points, when the model is
// sure enough; otherwise the suggestion is kept for the user.
func (t *chatTools) pin(a args) chat.ToolResult {
	t.askedPin = true
	detail, err := t.v.GetCard(t.cardID)
	if err != nil {
		return refused("%v", err)
	}
	if len(detail.CategoryIDs) > 0 {
		return refused("this card is already filed; the user moves cards by hand")
	}
	target, err := findPinTarget(t.v, a)
	if err != nil {
		return refused("%v", err)
	}
	if conflict := pinTypeConflict(target, detail.Card.Type); conflict != "" {
		return chat.ToolResult{Text: conflict, IsError: true}
	}
	suggestion := &core.PinSuggestion{
		CategoryID: target.category.ID, CategoryName: firstNonEmpty(target.category.Name, target.loc.category),
		Breadcrumb: target.breadcrumb, Reason: a.str("reason"), Confidence: a.str("confidence"), Status: "pending",
	}
	if sure := llm.Confidence(a.str("confidence")); !sure.Meets(t.req.MinConfidence) {
		text := fmt.Sprintf("Not filed: the user wants the AI to be at least %s sure before a card is filed. The suggestion (%s) is left for the user to decide.", t.req.MinConfidence, target.breadcrumb)
		return chat.ToolResult{Text: text, Summary: "Suggested " + target.breadcrumb + " (not sure enough to file it)", Pin: suggestion}
	}
	if target.category.ID == "" {
		if target.category, target.breadcrumb, err = ensureCategory(t.v, target.loc); err != nil {
			return refused("%v", err)
		}
		suggestion.CategoryID, suggestion.CategoryName, suggestion.Breadcrumb = target.category.ID, target.category.Name, target.breadcrumb
	}
	if err := t.v.PinCard(t.cardID, target.category.ID, ""); err != nil {
		return refused("pin card: %v", err)
	}
	suggestion.Status = "accepted"
	text := "Pinned to " + target.breadcrumb
	return chat.ToolResult{Text: text, Summary: text, Pin: suggestion}
}

// tagCards adds the same tags to several cards.
func (t *chatTools) tagCards(a args) chat.ToolResult {
	ids, tags := a.strs("card_ids"), a.strs("tags")
	if len(ids) == 0 || len(tags) == 0 {
		return refused("card_ids and tags are required")
	}
	var failures []string
	for _, id := range ids {
		if result := t.native("add_card_tags", args{"card_id": id, "tags": a["tags"]}); result.IsError {
			failures = append(failures, "card "+id+": "+strings.TrimPrefix(result.Text, "error: "))
		}
	}
	summary := fmt.Sprintf("Tagged %d card(s) with %s", len(ids)-len(failures), strings.Join(tags, ", "))
	text := summary
	if len(failures) > 0 {
		text += "\nFailed:\n" + strings.Join(failures, "\n")
	}
	return chat.ToolResult{Text: text, Summary: summary, IsError: len(failures) == len(ids)}
}

// updateCards makes each entry's changes, card by card; one that fails
// doesn't stop the rest.
func (t *chatTools) updateCards(a args) chat.ToolResult {
	entries, _ := a["updates"].([]any)
	if len(entries) == 0 {
		return refused("updates is required and must be a non-empty array")
	}
	var lines []string
	done := 0
	for _, item := range entries {
		entry, _ := item.(map[string]any)
		line, ok := t.updateOne(entry)
		lines = append(lines, line)
		if ok {
			done++
		}
	}
	return chat.ToolResult{Text: strings.Join(lines, "\n"), Summary: fmt.Sprintf("Updated %d card(s)", done), IsError: done == 0}
}

func (t *chatTools) updateOne(entry args) (line string, ok bool) {
	id := entry.str("card_id")
	if err := t.reach.checkCard(entry); err != nil {
		return "card " + id + ": failed: " + err.Error(), false
	}
	calls, what, err := cardUpdate(t.v, entry)
	if err != nil {
		return "card " + id + ": failed: " + err.Error(), false
	}
	for i, call := range calls {
		if result := Call(t.v, call.tool, call.args); result.IsError {
			return fmt.Sprintf("card %s: failed at %s: %s", id, what[i], strings.TrimPrefix(flatten(result), "error: ")), false
		}
	}
	return "card " + id + ": changed " + strings.Join(what, ", "), true
}

func (t *chatTools) Nudges(_ []llm.ToolCall, _ []core.PendingEdit) []string {
	if t.cardID == "" || t.req.Mode == llm.AIModeChat {
		return nil
	}
	detail, err := t.v.GetCard(t.cardID)
	if err != nil {
		return nil
	}
	var nudges []string
	if keys := chat.EmptyFieldKeys(&detail.Card); len(keys) > 0 && !t.filledFields && !t.nudgedFields {
		t.nudgedFields = true
		nudges = append(nudges, fmt.Sprintf("[System: The card has empty fields that need content: %s. Use set_fields to fill them based on the conversation.]", strings.Join(keys, ", ")))
	}
	if len(detail.CategoryIDs) == 0 && !t.askedPin && !t.nudgedPin {
		t.nudgedPin = true
		nudges = append(nudges, "[System: This card has no pin location yet. Use suggest_pin to pin it to the best-fit category.]")
	}
	return nudges
}
