package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/events"
	"github.com/harvey-withington/bruv/app/internal/settings"
	"github.com/harvey-withington/bruv/app/internal/update"
)

// fakeUpdater stands in for the updater task: Start records the call,
// and Progress is whatever the test last set.
type fakeUpdater struct {
	mu       sync.Mutex
	ready    error
	starts   int
	progress *update.Progress
}

func (f *fakeUpdater) Ready() error { return f.ready }

func (f *fakeUpdater) Setup() string { return update.DesktopSetup }

func (f *fakeUpdater) Start() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.starts++
	return nil
}

func (f *fakeUpdater) Progress() (update.Progress, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.progress == nil {
		return update.Progress{}, false
	}
	return *f.progress, true
}

func (f *fakeUpdater) say(p update.Progress) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.progress = &p
}

func (f *fakeUpdater) started() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.starts
}

// newUpdatingService is a service on version, whose releases list holds
// latest, with updater as this computer's updater, on a clock the test
// moves.
func newUpdatingService(t *testing.T, version, latest string, updater Updater) (*Service, *time.Time) {
	t.Helper()
	svc, _ := newService(t)
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asset := func(name string) map[string]any {
			return map[string]any{"name": name, "browser_download_url": "https://example.invalid/" + name}
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{{
			"tag_name": "v" + latest, "html_url": "https://example.invalid/v" + latest,
			"assets": []map[string]any{asset(update.DesktopSetup), asset(update.SumsName)},
		}})
	}))
	t.Cleanup(gh.Close)
	now := time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)
	svc.setClock(func() time.Time { return now })
	svc.updates.url, svc.updates.http, svc.updates.poll = gh.URL, gh.Client(), time.Millisecond
	svc.updates.updater = updater
	svc.updates.status.Current, svc.updates.status.Dev = version, !update.Valid(version)
	return svc, &now
}

// waitFor polls until the status satisfies ok.
func waitFor(t *testing.T, svc *Service, ok func(UpdateStatus) bool) UpdateStatus {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if st := svc.updateStatus(); ok(st) {
			return st
		}
		time.Sleep(time.Millisecond)
	}
	st := svc.updateStatus()
	t.Fatalf("status never got there: %+v", st)
	return st
}

func TestADevelopmentBuildNeverLooksForUpdates(t *testing.T) {
	svc, _ := newUpdatingService(t, "dev-a4d7860", "2.0.1", &fakeUpdater{})
	st, err := svc.Server().ApplyUpdateCheck()
	wantCode(t, err, core.ErrUnavailable)
	if !st.Dev || st.Available {
		t.Errorf("status = %+v", st)
	}
}

func TestCheckFindsANewerRelease(t *testing.T) {
	svc, _ := newUpdatingService(t, "2.0.0", "2.0.1", &fakeUpdater{})
	sub := svc.ServerEvents().Subscribe(events.Cursor{})
	defer sub.Close()
	st, err := svc.Server().ApplyUpdateCheck()
	if err != nil {
		t.Fatal(err)
	}
	if !st.Available || st.Latest == nil || st.Latest.Version != "2.0.1" || !st.Auto || st.Blocked != "" || st.CheckedAt != "2026-12-05T09:00:00Z" {
		t.Errorf("status = %+v", st)
	}
	if ev := <-sub.Events; ev.Topic != ServerTopicUpdateStatus {
		t.Errorf("event = %+v", ev)
	}

	// The same release is no update.
	svc.updates.status.Current = "2.0.1+dev.4"
	if st, _ := svc.Server().ApplyUpdateCheck(); st.Available {
		t.Errorf("offered the build's own release: %+v", st)
	}
}

// A test build is named after the release it was built after
// (scripts/version.mjs), so a server running one can be updated to the
// next release, but isn't taken back to the one it is already past.
func TestATestBuildIsOfferedTheNextRelease(t *testing.T) {
	for release, offered := range map[string]bool{"2.0.0-alpha.4": true, "2.0.0-alpha.3": false} {
		svc, _ := newUpdatingService(t, "2.0.0-alpha.3+dev.5.f0b11f1", release, &fakeUpdater{})
		st := must(svc.Server().ApplyUpdateCheck())(t)
		if st.Dev || st.Available != offered {
			t.Errorf("%s: status = %+v", release, st)
		}
		if _, err := svc.Server().ApplyUpdateInstall(); (err == nil) != offered {
			t.Errorf("%s: installing it: %v", release, err)
		}
	}
}

func TestCheckSaysWhyThisComputerCantInstall(t *testing.T) {
	for _, c := range []struct {
		updater Updater
		want    string
	}{
		{nil, UpdateBlockedUnsupported},
		{&fakeUpdater{ready: update.ErrNoTask}, UpdateBlockedNoTask},
		{&fakeUpdater{ready: update.ErrUnsupported}, UpdateBlockedUnsupported},
	} {
		svc, _ := newUpdatingService(t, "2.0.0", "2.0.1", c.updater)
		st, _ := svc.Server().ApplyUpdateCheck()
		if st.Blocked != c.want {
			t.Errorf("blocked = %q, want %q", st.Blocked, c.want)
		}
		_, err := svc.Server().ApplyUpdateInstall()
		wantCode(t, err, core.ErrUnavailable)
	}
}

func TestInstallFollowsTheUpdater(t *testing.T) {
	updater := &fakeUpdater{}
	svc, now := newUpdatingService(t, "2.0.0", "2.0.1", updater)
	api := svc.Server()
	_, err := api.ApplyUpdateInstall()
	wantCode(t, err, core.ErrInvalid) // nothing found yet
	if _, err := api.ApplyUpdateCheck(); err != nil {
		t.Fatal(err)
	}
	// What an earlier install left is not this one's.
	updater.say(update.Progress{State: update.ProgressFailed, Error: "old", At: "2026-12-04T09:00:00Z"})
	st, err := api.ApplyUpdateInstall()
	if err != nil || st.State != UpdateDownloading || updater.started() != 1 {
		t.Fatalf("install = %+v, %v (started %d)", st, err, updater.started())
	}
	at := now.Format(time.RFC3339)
	updater.say(update.Progress{State: update.ProgressDownloading, Percent: 40, At: at})
	waitFor(t, svc, func(s UpdateStatus) bool { return s.Percent == 40 })
	updater.say(update.Progress{State: update.ProgressInstalling, At: at})
	waitFor(t, svc, func(s UpdateStatus) bool { return s.State == UpdateInstalling })
	updater.say(update.Progress{State: update.ProgressFailed, Error: "the installer didn't finish: exit status 2", At: at})
	st = waitFor(t, svc, func(s UpdateStatus) bool { return s.State == UpdateFailed })
	if st.Error != "the installer didn't finish: exit status 2" || !st.Available {
		t.Errorf("failed = %+v", st)
	}
}

func TestUpdatesInstallThemselvesOnlyWhenIdle(t *testing.T) {
	for _, mode := range []string{settings.UpdatesAuto, settings.UpdatesNotify, settings.UpdatesOff} {
		t.Run(mode, func(t *testing.T) {
			updater := &fakeUpdater{}
			svc, now := newUpdatingService(t, "2.0.0", "2.0.1", updater)
			if _, err := svc.Server().UpdatePreferences(settings.PreferencesEdit{Updates: ptr(mode)}); err != nil {
				t.Fatal(err)
			}
			svc.NoteActivity()
			// Due: the check runs, but someone used BRUV a moment ago.
			next := svc.updateTick(*now)
			if next != now.Add(updateEvery) && mode != settings.UpdatesOff {
				t.Errorf("next check at %v", next)
			}
			if updater.started() != 0 {
				t.Fatal("installed while BRUV was in use")
			}
			*now = now.Add(updateIdleFor)
			svc.updateTick(next)
			want := map[string]int{settings.UpdatesAuto: 1}[mode]
			if updater.started() != want {
				t.Errorf("started %d times, want %d", updater.started(), want)
			}
			if st := svc.updateStatus(); st.Available != (mode != settings.UpdatesOff) {
				t.Errorf("status = %+v", st)
			}
		})
	}
}

func TestUpdatesPreferenceIsChecked(t *testing.T) {
	svc, _ := newService(t)
	_, err := svc.Server().UpdatePreferences(settings.PreferencesEdit{Updates: ptr("sometimes")})
	wantCode(t, err, core.ErrInvalid)
	prefs, _ := svc.Server().GetPreferences()
	if prefs.Updates != settings.UpdatesAuto {
		t.Errorf("updates = %q", prefs.Updates)
	}
}
