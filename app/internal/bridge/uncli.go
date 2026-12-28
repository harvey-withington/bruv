package bridge

import (
	"context"

	"github.com/harvey-withington/bruv/app/internal/uncliengine"
)

// The desktop app's UNCLI runs in its own server, on this computer, with
// this computer's CLIs and their sign-in (decision 0011). The window
// reaches it there whichever server it shows: its chats are this
// computer's, while the cards they talk about may be on another server.

// LocalUncli is where the window reaches the app's own UNCLI, and whether
// it runs.
type LocalUncli struct {
	// URL is UNCLI's address on the app's own server, for <uncli-chat src>.
	URL string `json:"url"`
	// Token is the window's own token for that server, sent with each of
	// the chat's requests. The app's own server is this computer's, so
	// this is no other server's token.
	Token string `json:"token"`
	Ready bool   `json:"ready"`
	// Reason says why it isn't running (uncliengine's Reason…).
	Reason string `json:"reason,omitempty"`
	// Account is the Windows service account it refused to run as.
	Account string `json:"account,omitempty"`
	// Detail is the error it failed to start with.
	Detail string `json:"detail,omitempty"`
}

// GetLocalUncli returns where the window reaches this computer's own UNCLI (the chat engine that drives a CLI here), and whether it runs.
func (s *Shell) GetLocalUncli() (LocalUncli, error) {
	status := s.uncli.Status()
	return LocalUncli{
		URL:     s.local.URL + "/uncli",
		Token:   s.local.Token,
		Ready:   status.Ready,
		Reason:  status.Reason,
		Account: status.Account,
		Detail:  status.Detail,
	}, nil
}

// ListLocalUncliProviders lists the CLIs this computer's UNCLI can run chats on, the default first, whether each is ready, and its models; none when UNCLI isn't running. Checking a CLI's sign-in can take a few seconds.
func (s *Shell) ListLocalUncliProviders() ([]uncliengine.UncliProvider, error) {
	return s.uncli.Providers(context.Background()), nil
}

// GetLocalUncliChat returns the session of this computer's UNCLI that is a chat's, by the chat's meta; "" when it has none yet.
func (s *Shell) GetLocalUncliChat(meta string) (string, error) {
	return s.uncliChats.Get(meta)
}

// UpdateLocalUncliChat records a session of this computer's UNCLI as a chat's, by the chat's meta, on the server in use; "" forgets it. Its CLI gets the board tools of that server.
func (s *Shell) UpdateLocalUncliChat(meta, session string) error {
	active, err := s.GetActiveServer()
	if err != nil {
		return err
	}
	return s.uncliChats.Set(meta, uncliengine.Chat{Session: session, Connection: active.ConnectionID})
}

// DeleteLocalUncliChat deletes a chat's session of this computer's UNCLI, by the chat's meta, once its card or project is deleted; nothing for a chat that has none.
func (s *Shell) DeleteLocalUncliChat(meta string) error {
	return s.uncli.DeleteChat(context.Background(), s.uncliChats, meta)
}
