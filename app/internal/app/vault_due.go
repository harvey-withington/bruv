package app

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/duedate"
	"github.com/harvey-withington/bruv-2.0/app/internal/notify"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
)

// Where a notification came from (notify.Notification.Source).
const (
	sourceDueDate = "due_date"
	sourceAlarm   = "alarm"
)

// dueFirstScan is how long after a vault opens its cards are first
// scanned. The package's tests make it an hour, so that only the scans
// they ask for happen.
var dueFirstScan = duedate.DefaultFirstDelay

// watchDueDates starts the scanner that raises a notification for each
// card of the vault that comes due and each alarm that goes off. It runs
// until the vault closes.
func (s *Service) watchDueDates(v *vault) {
	cards := filepath.Join(v.repo.Root, "cards")
	v.due = duedate.New(duedate.Options{
		Cards:           v.repo.ListCards,
		Settings:        s.dueDateSettings,
		Notify:          func(event duedate.Event) { s.raise(v, event) },
		StatePath:       duedate.StateFile(s.data.Root(), cards),
		LegacyStatePath: duedate.LegacyStateFile(s.data.Root()),
		Now:             s.now,
		FirstDelay:      dueFirstScan,
	})
	v.due.Start()
}

// dueDateSettings is the preferences the scanner goes by, read at each
// scan. Preferences that can't be read raise nothing for due dates.
func (s *Service) dueDateSettings() duedate.Settings {
	prefs, err := s.settings.Preferences()
	if err != nil {
		slog.Warn("due dates: couldn't read the preferences", "err", err)
		return duedate.Settings{}
	}
	return duedate.Settings{Enabled: prefs.DueDateNotify, Thresholds: prefs.DueDateThresholds}
}

// raise turns what the scanner found into a notification.
func (s *Service) raise(v *vault, event duedate.Event) {
	prefs, err := s.settings.Preferences()
	if err != nil {
		slog.Warn("due dates: couldn't read the preferences", "err", err)
	}
	req := notify.Request{
		Source:    sourceDueDate,
		RepoID:    v.repo.Manifest.ID,
		CardID:    event.CardID,
		CardTitle: event.CardTitle,
		Channels:  notify.ParseChannels(prefs.DueDateChannels),
	}
	switch event.Kind {
	case duedate.KindAlarm:
		req.Source = sourceAlarm
		req.Title = "Alarm: " + event.CardTitle
		req.Body = "An alarm on this card has fired."
		if event.Channels != "" {
			req.Channels = notify.ParseChannels(event.Channels)
		}
	case duedate.KindOverdue:
		req.Title = "Overdue: " + event.CardTitle
		req.Body = "This card is past its due date."
	case duedate.KindDueNow:
		req.Title = "Due now: " + event.CardTitle
		req.Body = "This card is due now."
	default:
		in := spokenDuration(event.Before)
		req.Title = fmt.Sprintf("Due in %s: %s", in, event.CardTitle)
		req.Body = fmt.Sprintf("This card is due in %s.", in)
	}
	s.notifier.Send(req)
	if event.Kind == duedate.KindAlarm {
		v.alarmFired(event.CardID, event.BlockID)
	}
}

// alarmFired stamps an alarm block as fired, so every client shows it
// spent and no scan raises it again.
func (v *vault) alarmFired(cardID, blockID string) {
	card, err := v.repo.MutateCard(cardID, func(card *core.Card) error {
		for i := range card.Blocks {
			if card.Blocks[i].ID != blockID {
				continue
			}
			if card.Blocks[i].Meta == nil {
				card.Blocks[i].Meta = map[string]any{}
			}
			card.Blocks[i].Meta["alarm_fired"] = true
			return nil
		}
		return repo.ErrNoChange // the block was removed meanwhile
	})
	if err == nil {
		err = (&RepoAPI{v: v}).cardWritten(card)
	}
	if err != nil {
		slog.Warn("alarm: couldn't mark the block fired", "card", cardID, "err", err)
	}
}

// spokenDuration says a threshold the way a notification reads: whole
// hours when it is whole hours, minutes otherwise.
func spokenDuration(d time.Duration) string {
	count, unit := int(d.Minutes()), "minute"
	if d >= time.Hour && d%time.Hour == 0 {
		count, unit = int(d.Hours()), "hour"
	}
	if count != 1 {
		unit += "s"
	}
	return fmt.Sprintf("%d %s", count, unit)
}
