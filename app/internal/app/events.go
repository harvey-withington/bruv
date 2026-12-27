package app

import (
	"github.com/harvey-withington/bruv/app/internal/chat"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/notify"
)

// The topics a vault's feed carries. Each has one payload type; the
// contract generator pairs them for the frontend (contract.BRUV.Events).
const (
	// TopicTreeChanged: a brand, stream, project or category was added,
	// changed, moved or deleted. Reload the tree.
	TopicTreeChanged = "tree.changed"
	// TopicProjectChanged: which cards a project's categories hold, or
	// their order, changed. Reload that project's view.
	TopicProjectChanged = "project.changed"
	// TopicCardUpdated: a card was created or its content changed.
	TopicCardUpdated = "card.updated"
	// TopicCardDeleted: a card is gone.
	TopicCardDeleted = "card.deleted"
	// TopicChatsDeleted: cards or projects were deleted in BRUV, so their
	// chats are too: a desktop app deletes those its own CLIs have. Files
	// that only went missing outside BRUV (a git checkout) don't say so.
	TopicChatsDeleted = "chats.deleted"
	// TopicCardTypesChanged: a card type or a card template was added,
	// changed or deleted. Reload both lists.
	TopicCardTypesChanged = "cardtypes.changed"
	// TopicTagsChanged: a project's tags changed, or the vault-wide tag
	// colours did.
	TopicTagsChanged = "tags.changed"
	// TopicCommentsChanged: a comment on a card was added, changed or
	// deleted. Reload that card's comments.
	TopicCommentsChanged = "comments.changed"
)

// TreeChanged is TopicTreeChanged's payload: nothing but the fact.
type TreeChanged struct{}

// ProjectChanged is TopicProjectChanged's payload.
type ProjectChanged struct {
	ProjectID string `json:"project_id"`
}

// CardUpdated is TopicCardUpdated's payload: the card as it now is, and
// its tile.
type CardUpdated struct {
	Card    core.Card   `json:"card"`
	Summary CardSummary `json:"summary"`
}

// CardDeleted is TopicCardDeleted's payload.
type CardDeleted struct {
	CardID string `json:"card_id"`
}

// ChatsDeleted is TopicChatsDeleted's payload.
type ChatsDeleted struct {
	Chats []chat.ChatRef `json:"chats"`
}

// CardTypesChanged is TopicCardTypesChanged's payload: nothing but the
// fact.
type CardTypesChanged struct{}

// TagsChanged is TopicTagsChanged's payload. An empty ProjectID means the
// vault-wide tag colours.
type TagsChanged struct {
	ProjectID string `json:"project_id"`
}

// CommentsChanged is TopicCommentsChanged's payload.
type CommentsChanged struct {
	CardID string `json:"card_id"`
}

// The topics below concern the machine, not one vault: they are published
// on the server's feed (Service.ServerEvents), beside the devices' own.
const (
	// ServerTopicNotificationCreated: a notification arrived.
	ServerTopicNotificationCreated = "notification.created"
	// ServerTopicNotificationsChanged: notifications were read, deleted
	// or cleared. Reload the list.
	ServerTopicNotificationsChanged = "notifications.changed"
	// ServerTopicSettingsChanged: the server's preferences, how it
	// notifies, the profile or the AI's settings changed. Reload the one
	// named.
	ServerTopicSettingsChanged = "settings.changed"
)

// NotificationCreated is ServerTopicNotificationCreated's payload: the
// notification, and how many are now unread.
type NotificationCreated struct {
	Notification notify.Notification `json:"notification"`
	Unread       int                 `json:"unread"`
}

// NotificationsChanged is ServerTopicNotificationsChanged's payload: how many
// are now unread.
type NotificationsChanged struct {
	Unread int `json:"unread"`
}

// SettingsKind names one group of the server's settings.
type SettingsKind string

const (
	SettingsPreferences  SettingsKind = "preferences"
	SettingsNotifyConfig SettingsKind = "notify_config"
	SettingsProfile      SettingsKind = "profile"
)

// SettingsChanged is ServerTopicSettingsChanged's payload: which group changed.
type SettingsChanged struct {
	Kind SettingsKind `json:"kind"`
}
