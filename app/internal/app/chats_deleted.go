package app

import (
	"context"
	"log/slog"

	"github.com/harvey-withington/bruv/app/internal/chat"
	"github.com/harvey-withington/bruv/app/internal/uncliengine"
)

// A chat a CLI answered goes with its card or project. It is a session of
// an UNCLI's (decision 0011): this server's, deleted here, or a desktop
// app's, whose window is told (TopicChatsDeleted) and deletes it there.

// projectChats is the chats of the projects that match.
func (v *vault) projectChats(match func(projectAt) bool) []chat.ChatRef {
	h, err := v.loaded()
	if err != nil {
		return nil
	}
	var out []chat.ChatRef
	for id, project := range h.projects {
		if match(project) {
			out = append(out, chat.ChatRef{Kind: chat.KindProject, ID: id})
		}
	}
	return out
}

// chatsDeleted says the cards or projects of these chats were deleted.
func (v *vault) chatsDeleted(chats ...chat.ChatRef) {
	if len(chats) == 0 {
		return
	}
	v.hub.Publish(TopicChatsDeleted, ChatsDeleted{Chats: chats})
	if v.chat == nil {
		return
	}
	for _, ref := range chats {
		v.chat.svc.deleteUncliChat(uncliengine.ChatMeta{Repo: v.repo.Manifest.ID, Kind: string(ref.Kind), ID: ref.ID})
	}
}

// deleteUncliChat deletes a chat's session on this server's UNCLI, if it
// has one. The card is gone whether or not that works, so a failure is
// only logged. Stopping a CLI takes a moment, which isn't waited for.
func (s *Service) deleteUncliChat(meta uncliengine.ChatMeta) {
	h := s.uncliHost()
	if h == nil {
		return
	}
	go func() {
		if err := h.engine.DeleteChat(context.Background(), h.chats, meta.String()); err != nil {
			slog.Warn("uncli: a deleted card's or project's chat is left", "chat", meta.String(), "error", err)
		}
	}()
}
