package app

import (
	"github.com/harvey-withington/bruv/app/internal/chat"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/llm"
	"github.com/harvey-withington/bruv/app/internal/notify"
	"github.com/harvey-withington/bruv/app/internal/uncliengine"
)

// A chat a CLI answers, through UNCLI (decision 0011), reaches the board
// over MCP with the tools BRUV's own chats have, held to the chat's
// project. What the user lets the AI do (the mode: Chat, Suggest, Edit)
// is asked at each call, since UNCLI asks BRUV before each of its tools
// runs (Decide), and the user can change the mode mid-chat.

// cliActor is who the activity log says made a CLI chat's changes: the
// model behind a CLI is the CLI's business.
const cliActor = "CLI chat"

// CLIChat is one chat's tools for a CLI.
type CLIChat struct {
	// Tools are offered as in Edit mode: the mode is applied call by call
	// (Decide), so a change of mode needs no restart of the CLI.
	Tools chat.Toolset
	// Brief is what the chat is about and how to work in it: the prompt
	// BRUV's own chat starts a turn with, given as the MCP server's
	// instructions.
	Brief string
	// VaultName names the server to the CLI.
	VaultName string
	svc       *Service
	// agent: the tools of an agent's run (agent_cli.go), which has no
	// mode to follow: it was given only the tools it may use.
	agent bool
}

// CLIChat is the tools of the chat about a card or a project (kind
// "card" or "project", and its id), for a CLI. A card or project that
// isn't there is ErrNotFound.
func (s *Service) CLIChat(repoID, kind, id string) (*CLIChat, error) {
	if kind == uncliengine.KindAgent {
		return s.agentCLIChat(repoID, id)
	}
	ref := chat.ChatRef{Kind: chat.ChatKind(kind), ID: id}
	api, err := s.Repo(repoID)
	if err != nil {
		return nil, err
	}
	factory := api.v.chat.factory()
	if factory == nil {
		return nil, core.Errorf(core.ErrUnavailable, "this build has no board tools")
	}
	config, err := s.llm.Config()
	if err != nil {
		return nil, core.Errorf(core.ErrUnavailable, "the AI's settings can't be read: %v", err)
	}
	acting := &Tools{RepoAPI: &RepoAPI{v: api.v, repos: api.repos, urls: api.urls, llmActor: cliActor}}
	request := ChatToolsRequest{Vault: acting, Chat: ref, Mode: llm.AIModeEdit, MinConfidence: config.MinConfidence, ContextLevel: core.ProjectChatContextAll}
	var brief string
	switch ref.Kind {
	case chat.KindCard:
		request.ProjectID, brief, err = api.cardChatContext(ref.ID, config, s.now())
	case chat.KindProject:
		if !api.hasProject(ref.ID) {
			return nil, core.Errorf(core.ErrNotFound, "no project %q", ref.ID)
		}
		request.ProjectID = ref.ID
		brief, err = api.projectChatContext(ref.ID, config, request.ContextLevel, s.now())
	default:
		return nil, core.Errorf(core.ErrInvalid, "%q is not a kind of chat", ref.Kind)
	}
	if err != nil {
		return nil, err
	}
	return &CLIChat{Tools: factory(request), Brief: brief, VaultName: acting.VaultName(), svc: s}, nil
}

// Decision is BRUV's word on one tool call of a CLI chat, as UNCLI's
// HostToolPolicy takes it: "allow", "deny" (Reason is told to the
// model) or "ask" (UNCLI asks the user, showing Title and Detail).
type Decision struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason,omitempty"`
	Title    string `json:"title,omitempty"`
	Detail   string `json:"detail,omitempty"`
}

// The decisions.
const (
	DecisionAllow = "allow"
	DecisionDeny  = "deny"
	DecisionAsk   = "ask"
)

// Decide says whether a call may run, by the mode the user has chosen
// now. Reading always may. In Chat mode nothing changes the board; in
// Suggest mode the user is asked first, with the change in BRUV's words;
// in Edit mode it runs.
func (c *CLIChat) Decide(call llm.ToolCall) Decision {
	if c.agent || !c.Tools.IsWrite(call.Name) {
		return Decision{Decision: DecisionAllow}
	}
	config, err := c.svc.llm.Config()
	if err != nil {
		return Decision{Decision: DecisionDeny, Reason: "BRUV couldn't read what the user lets the AI do, so it changed nothing: " + err.Error()}
	}
	switch config.AIMode {
	case llm.AIModeEdit:
		return Decision{Decision: DecisionAllow}
	case llm.AIModeSuggest:
		staged := c.Tools.Stage(call)
		if len(staged.Edits) == 0 {
			// Refused before anyone is asked: the model reads why.
			return Decision{Decision: DecisionDeny, Reason: staged.Text}
		}
		return Decision{Decision: DecisionAsk, Title: suggestTitle(len(staged.Edits)), Detail: editLabels(staged.Edits)}
	}
	return Decision{Decision: DecisionDeny, Reason: "The user has BRUV's AI in Chat mode: the board can't be changed. Say what you would change instead, and they can switch to Suggest or Edit."}
}

func suggestTitle(n int) string {
	if n == 1 {
		return "Make this change to the board?"
	}
	return "Make these changes to the board?"
}

func editLabels(edits []chat.ProposedEdit) string {
	out := ""
	for i, e := range edits {
		if i > 0 {
			out += "\n"
		}
		out += e.Label
	}
	return out
}

// hasProject reports whether the vault has the project.
func (a *RepoAPI) hasProject(projectID string) bool {
	h, err := a.v.loaded()
	if err != nil {
		return false
	}
	_, ok := h.projects[projectID]
	return ok
}

// sourceChat marks a notification about a chat.
const sourceChat = "chat"

// NotifyChatWaiting tells the user a CLI chat on this computer is waiting
// on them (an approval, a question), in the app and through the OS. what
// is what it asks, in UNCLI's or BRUV's words.
func (s *Service) NotifyChatWaiting(what string) {
	s.notifier.Send(notify.Request{Title: "A chat is waiting for you", Body: what, Source: sourceChat, Channels: notify.ParseChannels("system")})
}
