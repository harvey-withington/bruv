package bridge

import (
	"fmt"
	"log/slog"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
)

// The tray icon's own words. They are the only text the desktop shell
// shows outside the window, so they are here rather than in the
// frontend's strings.
const (
	trayTitle         = "BRUV"
	trayTooltip       = "BRUV: your most organised best bud"
	trayShow          = "Show BRUV"
	trayShowHint      = "Bring the window back"
	trayPause         = "Pause agents"
	trayPauseHint     = "Hold back every vault's scheduled agent runs until this is unticked or BRUV restarts"
	trayDataFolder    = "Open data folder"
	trayDataHint      = "Where BRUV keeps its settings, logs and crash reports on this computer"
	trayQuit          = "Quit"
	trayQuitHint      = "Close BRUV, and stop its agents"
	trayUnreadOne     = "BRUV: 1 unread notification"
	trayUnreadSeveral = "BRUV: %d unread notifications"
)

// trayActions is what the tray's menu does.
type trayActions struct {
	show       func()
	quit       func()
	dataFolder func() error
	// pauseAgents holds every vault's scheduled runs back, or lets them go.
	pauseAgents func(paused bool)
	// unread is how many notifications are unread.
	unread func() int
}

// tooltip is what hovering the tray icon says.
func tooltip(unread int) string {
	switch {
	case unread == 1:
		return trayUnreadOne
	case unread > 1:
		return fmt.Sprintf(trayUnreadSeveral, unread)
	}
	return trayTooltip
}

// pauseAgents holds back the scheduled agent runs of every vault that is
// on, or lets them go again. A vault that can't be reached is skipped:
// the others are still worth pausing.
func pauseAgents(svc *app.Service, paused bool) {
	for _, repo := range svc.Server().ListRepos() {
		if repo.Disabled {
			continue
		}
		api, err := svc.Repo(repo.ID)
		if err == nil {
			_, err = api.UpdateAgentScheduler(paused)
		}
		if err != nil {
			slog.Warn("the tray couldn't pause a vault's agents", "vault", repo.Name, "paused", paused, "error", err)
		}
	}
}

// unreadNotifications is how many notifications are unread; none when
// they can't be read.
func unreadNotifications(svc *app.Service) int {
	summary, err := svc.Server().GetNotificationSummary()
	if err != nil {
		return 0
	}
	return summary.Unread
}
