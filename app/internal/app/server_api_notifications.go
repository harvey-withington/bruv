package app

import "github.com/harvey-withington/bruv-2.0/app/internal/notify"

// NotificationSummary counts the notification history.
type NotificationSummary struct {
	Unread int `json:"unread"`
	Total  int `json:"total"`
}

// NotificationEdit changes a notification. Nil fields are left alone.
type NotificationEdit struct {
	Read *bool `json:"read,omitempty"`
}

// ListNotifications returns the notification history, newest first. It
// is one list for the whole server, whichever vault raised each, and
// keeps the last two hundred.
func (a *ServerAPI) ListNotifications() ([]notify.Notification, error) {
	return a.svc.notifications.List()
}

// GetNotificationSummary returns how many notifications there are, and
// how many are unread.
func (a *ServerAPI) GetNotificationSummary() (NotificationSummary, error) {
	list, err := a.svc.notifications.List()
	if err != nil {
		return NotificationSummary{}, err
	}
	summary := NotificationSummary{Total: len(list)}
	for _, n := range list {
		if !n.Read {
			summary.Unread++
		}
	}
	return summary, nil
}

// UpdateNotification marks a notification read or unread. One that has
// been cleared meanwhile is left alone, without an error.
func (a *ServerAPI) UpdateNotification(id string, edit NotificationEdit) error {
	if edit.Read == nil {
		return nil
	}
	return a.notificationsChanged(a.svc.notifications.SetRead(id, *edit.Read))
}

// UpdateNotifications marks every notification read or unread.
func (a *ServerAPI) UpdateNotifications(edit NotificationEdit) error {
	if edit.Read == nil {
		return nil
	}
	return a.notificationsChanged(a.svc.notifications.SetAllRead(*edit.Read))
}

// DeleteNotification removes a notification from the history. One that
// is already gone is not an error.
func (a *ServerAPI) DeleteNotification(id string) error {
	return a.notificationsChanged(a.svc.notifications.Delete(id))
}

// DeleteNotifications clears the notification history.
func (a *ServerAPI) DeleteNotifications() error {
	return a.notificationsChanged(0, a.svc.notifications.Clear())
}

// notificationsChanged ends a change to the history: every client is
// told how many are now unread.
func (a *ServerAPI) notificationsChanged(unread int, err error) error {
	if err != nil {
		return err
	}
	a.svc.broadcast(ServerTopicNotificationsChanged, NotificationsChanged{Unread: unread})
	return nil
}
