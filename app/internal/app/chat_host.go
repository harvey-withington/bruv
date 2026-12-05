package app

import (
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/harvey-withington/bruv-2.0/app/internal/chat"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
	"github.com/harvey-withington/bruv-2.0/app/internal/webtool"
)

// ChatToolsRequest describes the turn a set of tools is wanted for.
type ChatToolsRequest struct {
	// Vault is the vault the tools work on. What they change is logged as
	// the model's doing, not the user's.
	Vault *Tools
	// Chat is the card or project the chat is about.
	Chat chat.ChatRef
	// ProjectID is the project the tools are held to: the chat's own, or
	// the one its card is filed in. Empty is a card filed nowhere, which
	// reaches only itself.
	ProjectID string
	// Mode is what the AI may do: in chat mode nothing that changes the
	// vault is offered.
	Mode llm.AIMode
	// MinConfidence is how sure the model must be of where a card belongs
	// for the card to be filed there.
	MinConfidence llm.Confidence
	// ContextLevel is a project chat's level: it decides how much of the
	// project's workspace the tools open up.
	ContextLevel core.ProjectChatContextLevel
	// Web runs the web tools; nil offers none.
	Web *webtool.Client
}

// ChatToolsFactory builds the tools for a turn.
type ChatToolsFactory func(ChatToolsRequest) chat.Toolset

var (
	chatToolsMu sync.RWMutex
	chatTools   ChatToolsFactory
)

// RegisterChatTools says where a chat's tools come from. The board tools
// are written over this package (internal/mcp), so this package can't
// reach for them itself: the package that has them registers them here
// when it is linked in, as a database driver does. A build without it
// still chats, with no tools.
func RegisterChatTools(factory ChatToolsFactory) {
	chatToolsMu.Lock()
	defer chatToolsMu.Unlock()
	chatTools = factory
}

func registeredChatTools() ChatToolsFactory {
	chatToolsMu.RLock()
	defer chatToolsMu.RUnlock()
	return chatTools
}

// chatHost is one vault's chats: the engine that runs them, made when a
// chat is first asked for, and what the engine is given to work with.
type chatHost struct {
	svc *Service
	v   *vault

	once   sync.Once
	engine *chat.Engine
	// live is engine once started, for busy to read without starting it.
	live   atomic.Pointer[chat.Engine]
	err    error
	closed bool // set under once: a vault closed before it ever chatted

	// What a turn runs on. Tests replace them: no test calls a provider
	// or the web.
	selectModel func(llm.SelectRequest) (*llm.Selection, error)
	tools       ChatToolsFactory // nil is whatever is registered
	web         *webtool.Client
}

func newChatHost(s *Service, v *vault) *chatHost {
	return &chatHost{svc: s, v: v, selectModel: s.llm.Select, web: webtool.New(nil)}
}

// open is the vault's chat engine, started on first use. Its chats are in
// the data folder under the vault's id (chats/<repo-id>), where BRUV 1.0
// kept them: personal, and never in the vault, which may be shared.
func (h *chatHost) open() (*chat.Engine, error) {
	h.once.Do(func() {
		if h.closed {
			h.err = core.Errorf(core.ErrUnavailable, "this vault is closing")
			return
		}
		probe, err := h.svc.data.Server("chats", h.v.repo.Manifest.ID, "model_choices.json")
		if err != nil {
			h.err = err
			return
		}
		h.engine = chat.NewEngine(chat.NewStore(filepath.Dir(probe)), chat.Hooks{
			Progress: func(ref chat.ChatRef, turn chat.ChatTurn, text string) {
				h.v.hub.Publish(TopicChatProgress, ChatProgress{
					Chat: ref, Seq: turn.Seq, Call: turn.Call, Text: text,
					Used: turn.Used, Budget: turn.Budget, OverBudget: turn.OverBudget,
				})
			},
			Changed: func(ref chat.ChatRef, running bool) {
				h.v.hub.Publish(TopicChatChanged, ChatChanged{Chat: ref, Running: running})
			},
		})
		h.live.Store(h.engine)
	})
	return h.engine, h.err
}

// busy is whether a turn is under way in any of the vault's chats.
func (h *chatHost) busy() bool {
	if h == nil {
		return false
	}
	engine := h.live.Load()
	return engine != nil && engine.Busy() > 0
}

// close stops every turn and waits for each to save what it had. It runs
// before the vault's feed and index close: a turn may be part-way through
// a change.
func (h *chatHost) close() {
	if h == nil {
		return
	}
	h.once.Do(func() { h.closed = true })
	if h.engine != nil {
		h.engine.Close()
	}
}

// factory is where this vault's chat tools come from; nil when none are
// linked in.
func (h *chatHost) factory() ChatToolsFactory {
	if h.tools != nil {
		return h.tools
	}
	return registeredChatTools()
}

// offersWeb reports whether a turn is given the web tools.
func (h *chatHost) offersWeb() bool { return h.web != nil && h.factory() != nil }

// toolset is the tools for a turn; nil when no tools are linked in.
func (h *chatHost) toolset(req ChatToolsRequest) chat.Toolset {
	factory := h.factory()
	if factory == nil {
		return nil
	}
	req.Web = h.web
	return factory(req)
}
