package app

import (
	"context"

	"github.com/harvey-withington/bruv-2.0/app/internal/chat"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

// Suggested changes. When the AI's mode is "suggest", a turn changes
// nothing: each change it would have made is kept on its reply as a
// pending edit (ChatMessage.pending_edits), for the user to accept or
// reject. Reading goes on as usual, so the AI still sees the vault as it
// is, without the changes it has only proposed.

// ApplyChatEdits settles suggested changes on one message: the accepted
// are made, in the order the AI proposed them, and the rejected dropped.
// One the vault refuses becomes "failed" and says why; the rest still go
// ahead. An edit named in neither list stays pending, and one already
// settled is left alone.
func (a *RepoAPI) ApplyChatEdits(ctx context.Context, ref chat.ChatRef, messageID string, decision ChatEditDecision) (Chat, error) {
	engine, err := a.chatEngine(ref)
	if err != nil {
		return Chat{}, err
	}
	file, err := engine.Decide(ctx, ref, messageID, decision.Accept, decision.Reject, func(message core.ChatMessage) chat.Toolset {
		return a.editTools(ref, message)
	})
	if err != nil {
		return Chat{}, err
	}
	return a.chatView(engine, ref, file)
}

// editTools is the tools an accepted edit is made with: the ones the
// turn that proposed it had, now allowed to write. The change is logged
// as the model's that proposed it; the user only let it through.
func (a *RepoAPI) editTools(ref chat.ChatRef, message core.ChatMessage) chat.Toolset {
	acting := &Tools{RepoAPI: &RepoAPI{v: a.v, repos: a.repos, urls: a.urls}}
	if message.Route != nil {
		acting.llmActor = message.Route.Model
	}
	request := ChatToolsRequest{Vault: acting, Chat: ref, Mode: llm.AIModeEdit, ContextLevel: core.ProjectChatContextAll, ProjectID: ref.ID}
	if ref.Kind == chat.KindCard {
		request.ProjectID = ""
		if h, err := a.v.loaded(); err == nil {
			request.ProjectID = h.categories[a.firstCategory(ref.ID)].ProjectID
		}
	}
	if tools := a.v.chat.toolset(request); tools != nil {
		return tools
	}
	return noTools{}
}

// noTools stands in when no tools are linked in: an accepted edit then
// fails with the reason rather than seeming to be made.
type noTools struct{}

func (noTools) Definitions() []llm.ToolDef { return nil }
func (noTools) IsWrite(string) bool        { return true }
func (noTools) Call(context.Context, llm.ToolCall) chat.ToolResult {
	return chat.ToolResult{Text: "error: this BRUV has no tools to make the change with", IsError: true}
}
func (noTools) Stage(llm.ToolCall) chat.Staging {
	return chat.Staging{Text: "error: this BRUV has no tools"}
}
func (noTools) Nudges([]llm.ToolCall, []core.PendingEdit) []string { return nil }
