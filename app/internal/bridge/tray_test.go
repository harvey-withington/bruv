package bridge

import (
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
)

func TestTheTooltipCountsUnreadNotifications(t *testing.T) {
	for unread, want := range map[int]string{
		0: "BRUV: your most organised best bud",
		1: "BRUV: 1 unread notification",
		7: "BRUV: 7 unread notifications",
	} {
		if got := tooltip(unread); got != want {
			t.Errorf("tooltip(%d) = %q", unread, got)
		}
	}
}

func TestTheTrayPausesEveryVaultsAgentsAndLetsThemGo(t *testing.T) {
	d := newDeviceShell(t)
	paused := func() bool {
		t.Helper()
		state, err := d.api.GetAgentScheduler()
		if err != nil {
			t.Fatal(err)
		}
		return state.Paused
	}
	pauseAgents(d.svc, true)
	if !paused() {
		t.Error("not paused")
	}
	pauseAgents(d.svc, false)
	if paused() {
		t.Error("still paused")
	}

	// A vault that is off is left alone, and stops nothing.
	off := true
	if _, err := d.svc.Server().UpdateRepo(d.repo, app.RepoEdit{Disabled: &off}); err != nil {
		t.Fatal(err)
	}
	pauseAgents(d.svc, true)
}

func TestUnreadNotificationsIsNoneOnAFreshServer(t *testing.T) {
	d := newDeviceShell(t)
	if got := unreadNotifications(d.svc); got != 0 {
		t.Errorf("unread = %d", got)
	}
}
