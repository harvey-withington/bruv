package app

import (
	"github.com/harvey-withington/bruv-2.0/app/internal/chat"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
)

// Chats: a conversation with the AI about a card, or about a project.
// There is one for each, named by a ChatRef. A chat is personal: it is
// kept in the data folder, never in the vault.
//
// A turn (the AI answering a message) outlives the call that starts it.
// CreateChatMessage returns as soon as the message is saved; what the AI
// writes arrives on the feed as chat.progress, and chat.changed says when
// the history has something new, which is when to call GetChat again.

const (
	// TopicChatProgress: the AI got further with its answer. The payload
	// carries what was written since the last one.
	TopicChatProgress = "chat.progress"
	// TopicChatChanged: a chat's history changed (a message, a bookmark,
	// a suggested change settled, the history cleared), or its turn
	// started or ended. Reload that chat.
	TopicChatChanged = "chat.changed"
)

// ChatProgress is TopicChatProgress's payload. Events of one turn are
// numbered: one whose Seq is not the last one's plus one means some were
// missed, and GetChat has the whole of the turn so far.
type ChatProgress struct {
	Chat chat.ChatRef `json:"chat"`
	Seq  int          `json:"seq"`
	// Call is which of the turn's calls to the model this is, from 1. A
	// turn that uses tools makes several, and each starts its text anew.
	Call int `json:"call"`
	// Text is what the model wrote since the last event of this call.
	Text string `json:"text"`
	// Used is the turn's output so far, in tokens, against Budget.
	Used   int `json:"used"`
	Budget int `json:"budget"`
	// OverBudget is true once the turn has passed a budget that only
	// warns: the user may want to stop it.
	OverBudget bool `json:"over_budget"`
}

// ChatChanged is TopicChatChanged's payload.
type ChatChanged struct {
	Chat chat.ChatRef `json:"chat"`
	// Running is true while the AI is answering.
	Running bool `json:"running"`
}

// Chat is a conversation as its panel shows it.
type Chat struct {
	Chat     chat.ChatRef       `json:"chat"`
	Messages []core.ChatMessage `json:"messages"`
	// Turn is the answer in progress; absent when the AI isn't answering.
	Turn *chat.ChatTurn `json:"turn,omitempty"`
	// Model is the model or router this chat uses in place of the one
	// its task is given; empty when it has none of its own.
	Model llm.ModelRef `json:"model"`
	// Engine is the chat engine the AI's settings ask for. This BRUV
	// answers with the built-in one whatever it says.
	Engine llm.ChatEngine `json:"engine"`
}

// ChatMessageDraft is a message to send.
type ChatMessageDraft struct {
	Text string `json:"text"`
	// ContextLevel is how much of the project a project chat's answer is
	// told about: all (the default), metadata or none. A card chat takes
	// its level from the card.
	ContextLevel core.ProjectChatContextLevel `json:"context_level,omitempty"`
	// Populate makes this a "create with AI" turn on a card: its changes
	// are made at once whatever the AI's mode, by the model set for that
	// task rather than the chat's own.
	Populate bool `json:"populate,omitempty"`
}

// ChatMessageEdit changes a message. Nil fields are left alone.
type ChatMessageEdit struct {
	// Bookmarked marks a message as one to come back to.
	Bookmarked *bool `json:"bookmarked,omitempty"`
}

// ChatEditDecision settles changes the AI suggested on one message.
// Those in Accept are made, in the order the AI proposed them; those in
// Reject are dropped; the rest stay pending.
type ChatEditDecision struct {
	Accept []string `json:"accept"`
	Reject []string `json:"reject"`
}

// chatEngine is the vault's chat engine, once the chat is known to be
// about something that exists.
func (a *RepoAPI) chatEngine(ref chat.ChatRef) (*chat.Engine, error) {
	if a.v.chat == nil {
		return nil, core.Errorf(core.ErrUnavailable, "this vault has no chats")
	}
	if _, err := ref.FileID(); err != nil {
		return nil, err
	}
	var err error
	switch ref.Kind {
	case chat.KindCard:
		_, err = a.v.repo.GetCard(ref.ID)
	case chat.KindProject:
		_, err = a.v.project(ref.ID)
	}
	if err != nil {
		return nil, err
	}
	return a.v.chat.open()
}

// chatView is a chat as GetChat returns it, around a history just read.
func (a *RepoAPI) chatView(engine *chat.Engine, ref chat.ChatRef, file *core.ChatFile) (Chat, error) {
	model, err := engine.Store().ModelChoice(ref)
	if err != nil {
		return Chat{}, err
	}
	return Chat{
		Chat:     ref,
		Messages: file.Messages,
		Turn:     engine.Turn(ref),
		Model:    model,
		Engine:   a.v.chat.svc.llm.ChatEngine(),
	}, nil
}

// GetChat returns a chat: its messages, the answer in progress if there
// is one, and the model it uses. A chat nobody has written in is empty.
func (a *RepoAPI) GetChat(ref chat.ChatRef) (Chat, error) {
	engine, err := a.chatEngine(ref)
	if err != nil {
		return Chat{}, err
	}
	// The turn is read before the history: read after, a turn that ended
	// in between would be gone with its reply not among the messages.
	turn := engine.Turn(ref)
	file, err := engine.Store().Load(ref)
	if err != nil {
		return Chat{}, err
	}
	view, err := a.chatView(engine, ref, file)
	view.Turn = turn
	return view, err
}

// CreateChatMessage sends a message and starts the AI's answer. It
// returns once the message is saved, with the answer still to come: see
// chat.progress and chat.changed. A chat that is still answering refuses
// another message, and when no model is set up nothing is saved.
func (a *RepoAPI) CreateChatMessage(ref chat.ChatRef, draft ChatMessageDraft) (Chat, error) {
	engine, err := a.chatEngine(ref)
	if err != nil {
		return Chat{}, err
	}
	if draft.Populate && ref.Kind != chat.KindCard {
		return Chat{}, core.Errorf(core.ErrInvalid, "only a card can be filled in by the AI")
	}
	file, err := engine.Start(ref, repo.SanitizeText(draft.Text), func(history []core.ChatMessage) (chat.Prepared, error) {
		return a.prepareTurn(engine, ref, draft, history)
	})
	if err != nil {
		return Chat{}, err
	}
	return a.chatView(engine, ref, file)
}

// DeleteChatTurn stops the AI's answer, and reports whether there was one
// to stop. What it had written is kept, marked as stopped.
func (a *RepoAPI) DeleteChatTurn(ref chat.ChatRef) (bool, error) {
	engine, err := a.chatEngine(ref)
	if err != nil {
		return false, err
	}
	return engine.Stop(ref), nil
}

// DeleteChatMessages clears a chat's history. The model it uses is kept.
func (a *RepoAPI) DeleteChatMessages(ref chat.ChatRef) error {
	engine, err := a.chatEngine(ref)
	if err != nil {
		return err
	}
	return engine.Clear(ref)
}

// UpdateChatMessage bookmarks a message, or takes its bookmark off.
func (a *RepoAPI) UpdateChatMessage(ref chat.ChatRef, messageID string, edit ChatMessageEdit) (Chat, error) {
	engine, err := a.chatEngine(ref)
	if err != nil {
		return Chat{}, err
	}
	var file *core.ChatFile
	if edit.Bookmarked != nil {
		file, err = engine.SetBookmark(ref, messageID, *edit.Bookmarked)
	} else {
		file, err = engine.Store().Load(ref)
	}
	if err != nil {
		return Chat{}, err
	}
	return a.chatView(engine, ref, file)
}

// UpdateChatModel sets the model or router a chat uses in place of its
// task's: "model:<id>", "router:<id>" or "tier:<name>". Empty goes back
// to the task's. One that has since been deleted or turned off is passed
// over when a turn runs, and the answer's route says so.
func (a *RepoAPI) UpdateChatModel(ref chat.ChatRef, model llm.ModelRef) (Chat, error) {
	engine, err := a.chatEngine(ref)
	if err != nil {
		return Chat{}, err
	}
	if model != "" {
		if kind, _ := model.Parse(); kind == llm.RefNone {
			return Chat{}, core.Errorf(core.ErrInvalid, "%q doesn't name a model, a router or a tier", model)
		}
	}
	if err := engine.Store().SetModelChoice(ref, model); err != nil {
		return Chat{}, err
	}
	a.v.hub.Publish(TopicChatChanged, ChatChanged{Chat: ref, Running: engine.Turn(ref) != nil})
	return a.GetChat(ref)
}
