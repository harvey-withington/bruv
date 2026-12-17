package app

import (
	"context"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/llm"
	"github.com/harvey-withington/bruv/app/internal/uncliengine"
)

// ServerUncli is this server's UNCLI as a device without one of its own
// sees it: whether it may chat through it, and whether it runs.
type ServerUncli struct {
	// Offered is true when the AI settings say chats run on it, for
	// devices that have no CLI of their own (LLMConfig.ChatEngine),
	// whether or not it runs.
	Offered bool `json:"offered"`
	// Ready is true when it runs. It is served at the server's /uncli.
	Ready bool `json:"ready"`
	// Reason says why it isn't running (uncliengine's Reason…).
	Reason string `json:"reason,omitempty"`
	// Account is the Windows service account it refused to run as.
	Account string `json:"account,omitempty"`
	// Detail is the error it failed to start with.
	Detail string `json:"detail,omitempty"`
}

// GetUncli returns whether devices without a CLI of their own may chat through this server's UNCLI (the chat engine that drives a CLI on the server's computer), and whether it runs.
func (a *ServerAPI) GetUncli() (ServerUncli, error) {
	offered := a.svc.llm.ChatEngine() == llm.EngineUncli
	h := a.svc.uncliHost()
	if h == nil {
		return ServerUncli{Offered: offered, Reason: uncliengine.ReasonFailed, Detail: "this server runs no UNCLI"}, nil
	}
	status := h.engine.Status()
	return ServerUncli{
		Offered: offered,
		Ready:   status.Ready,
		Reason:  status.Reason,
		Account: status.Account,
		Detail:  status.Detail,
	}, nil
}

// ListUncliProviders lists the CLIs this server's UNCLI can run chats on, the default first, whether each is ready, and its models; none when it isn't running. Checking a CLI's sign-in can take a few seconds.
func (a *ServerAPI) ListUncliProviders() ([]uncliengine.UncliProvider, error) {
	h := a.svc.uncliHost()
	if h == nil {
		return []uncliengine.UncliProvider{}, nil
	}
	return h.engine.Providers(context.Background()), nil
}

// GetUncliChat returns the session of this server's UNCLI that is a chat's, by the chat's meta; "" when it has none yet.
func (a *ServerAPI) GetUncliChat(meta string) (string, error) {
	h, err := a.sharedUncli()
	if err != nil {
		return "", err
	}
	return h.chats.Get(meta)
}

// UpdateUncliChat records a session of this server's UNCLI as a chat's, by the chat's meta; "" forgets it. Its CLI gets this server's board tools for the chat.
func (a *ServerAPI) UpdateUncliChat(meta, session string) error {
	h, err := a.sharedUncli()
	if err != nil {
		return err
	}
	if _, ok := uncliengine.ParseChatMeta(meta); !ok {
		return core.Errorf(core.ErrInvalid, "%q is no chat's meta", meta)
	}
	return h.chats.Set(meta, uncliengine.Chat{Session: session})
}

// sharedUncli is the UNCLI devices may chat through, or why they may not.
func (a *ServerAPI) sharedUncli() (*uncliHost, error) {
	if !a.svc.UncliShared() {
		return nil, core.Errorf(core.ErrUnavailable, "this server doesn't let devices chat through its CLIs")
	}
	return a.svc.uncliHost(), nil
}
