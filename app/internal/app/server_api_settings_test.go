package app

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
	"github.com/harvey-withington/bruv-2.0/app/internal/settings"
)

func newData(t *testing.T) datadir.Dir {
	t.Helper()
	return datadir.At(t.TempDir())
}

func (f *fixture) wantSettingsChanged(t *testing.T, kind SettingsKind) {
	t.Helper()
	got := f.serverEvents()
	if len(got) != 1 || got[0].Topic != ServerTopicSettingsChanged || got[0].Payload != (SettingsChanged{Kind: kind}) {
		t.Fatalf("events = %+v, want one settings.changed for %s", got, kind)
	}
}

func TestPreferencesDefaultAndChange(t *testing.T) {
	f := newFixture(t)
	api := f.svc.Server()
	if got := must(api.GetPreferences())(t); !reflect.DeepEqual(got, settings.DefaultPreferences()) {
		t.Fatalf("defaults = %+v", got)
	}

	got := must(api.UpdatePreferences(settings.PreferencesEdit{
		DefaultCategoryName: ptr("  Backlog "),
		TrelloAPIKey:        ptr(" key "),
		DueDateThresholds:   ptr([]string{" 2h", "overdue", "2h", "0"}),
		DueDateChannels:     ptr("email, system"),
	}))(t)
	want := settings.Preferences{
		DefaultCategoryName: "Backlog", TrelloAPIKey: "key", DueDateNotify: true,
		DueDateThresholds: []string{"2h", "overdue", "0"}, DueDateChannels: "in-app,email,system",
		Updates: settings.UpdatesAuto,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("saved = %+v\nwant    %+v", got, want)
	}
	f.wantSettingsChanged(t, SettingsPreferences)
	if reread := must(api.GetPreferences())(t); !reflect.DeepEqual(reread, want) {
		t.Errorf("reread = %+v", reread)
	}

	// Nil fields are left alone; an empty list of thresholds is a choice.
	got = must(api.UpdatePreferences(settings.PreferencesEdit{DueDateNotify: ptr(false), DueDateThresholds: ptr([]string{}), DueDateChannels: ptr("")}))(t)
	if got.DueDateNotify || len(got.DueDateThresholds) != 0 || got.DueDateChannels != "in-app" || got.DefaultCategoryName != "Backlog" || got.TrelloAPIKey != "key" {
		t.Errorf("after the second edit = %+v", got)
	}
}

func TestPreferencesRefuseWhatTheyCannotUse(t *testing.T) {
	f := newFixture(t)
	api := f.svc.Server()
	for name, edit := range map[string]settings.PreferencesEdit{
		"empty category": {DefaultCategoryName: ptr("  ")},
		"threshold":      {DueDateThresholds: ptr([]string{"24h", "next week"})},
		"negative":       {DueDateThresholds: ptr([]string{"-1h"})},
		"channel":        {DueDateChannels: ptr("in-app,pigeon")},
	} {
		_, err := api.UpdatePreferences(edit)
		wantCode(t, err, core.ErrInvalid)
		if got := f.serverEvents(); len(got) != 0 {
			t.Errorf("%s: a refused edit announced %+v", name, got)
		}
	}
	if got := must(api.GetPreferences())(t); !reflect.DeepEqual(got, settings.DefaultPreferences()) {
		t.Errorf("a refused edit changed the preferences: %+v", got)
	}
}

// A data folder from BRUV 1.0 loads as it is, and a save keeps what
// this build has no use for.
func TestABRUV1DataFolderLoads(t *testing.T) {
	data := newData(t)
	files := map[string]string{
		"preferences.json":               `{"default_category_name":"Inbox","trello_api_key":"k","trello_api_token":"t","due_date_notify":false,"due_date_thresholds":["1h","overdue"],"due_date_channels":"in-app","theme":"light","llm_nudge_shown":true}`,
		"notify_config.json":             `{"system_enabled":false,"smtp_host":"mail.example","smtp_port":465,"smtp_username":"u","smtp_password":"p","smtp_to_addr":"me@example.com","smtp_tls":true,"webhook_url":"https://hook.example/x"}`,
		"profile.json":                   `{"display_name":"Harvey","role":"Maker","bio":"","expertise":["go"],"avatar_url":""}`,
		"clientdata/device-id.txt":       "device-from-v1\n",
		"notifications.json":             `[{"id":"1a2b3c4d","title":"Overdue: Ship","body":"late","source":"due_date","card_id":"c1","card_title":"Ship","created_at":"2026-03-01T09:00:00Z","read":false}]`,
		"llm_config.json":                `{"ai_mode":"suggest","chat_budget_tokens":16000}`,
		"clientdata/ui_preferences.json": `{"theme":"system","locale":"es","sidebar_width":300}`,
	}
	for name, content := range files {
		path := filepath.Join(data.Root(), filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	svc, err := New(Options{Data: data})
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close()
	api := svc.Server()

	prefs := must(api.GetPreferences())(t)
	if prefs.DefaultCategoryName != "Inbox" || prefs.TrelloAPIToken != "t" || prefs.DueDateNotify || prefs.DueDateChannels != "in-app" || !reflect.DeepEqual(prefs.DueDateThresholds, []string{"1h", "overdue"}) {
		t.Errorf("preferences = %+v", prefs)
	}
	config := must(api.GetNotifyConfig())(t)
	if config.SystemEnabled || config.SMTPHost != "mail.example" || config.SMTPPort != 465 || config.SMTPPassword != "p" || !config.SMTPTLS || config.WebhookURL != "https://hook.example/x" {
		t.Errorf("notify config = %+v", config)
	}
	if profile := must(api.GetProfile())(t); profile.DisplayName != "Harvey" || profile.Role != "Maker" || profile.Expertise[0] != "go" {
		t.Errorf("profile = %+v", profile)
	}
	if who := svc.user(); who.id != "device-from-v1" || who.name != "Harvey" {
		t.Errorf("user = %+v", who)
	}
	if list := must(api.ListNotifications())(t); len(list) != 1 || list[0].CardID != "c1" {
		t.Errorf("notifications = %+v", list)
	}

	must(api.UpdatePreferences(settings.PreferencesEdit{DueDateNotify: ptr(true)}))(t)
	saved := readJSONFile(t, filepath.Join(data.Root(), "preferences.json"))
	if saved["theme"] != "light" || saved["llm_nudge_shown"] != true || saved["due_date_notify"] != true || saved["trello_api_key"] != "k" {
		t.Errorf("preferences.json after a save = %v", saved)
	}
	// What this build never touches is as it was.
	if raw, _ := os.ReadFile(filepath.Join(data.Root(), "llm_config.json")); string(raw) != files["llm_config.json"] {
		t.Errorf("llm_config.json = %s", raw)
	}
}

func TestNotifyConfigDefaultAndChange(t *testing.T) {
	f := newFixture(t)
	api := f.svc.Server()
	if got := must(api.GetNotifyConfig())(t); got != settings.DefaultNotifyConfig() {
		t.Fatalf("defaults = %+v", got)
	}
	got := must(api.UpdateNotifyConfig(settings.NotifyConfigEdit{
		SMTPHost: ptr(" mail.example "), SMTPPort: ptr(2525), SMTPPassword: ptr(" spaced secret "), WebhookURL: ptr(" https://hook.example/x "),
	}))(t)
	if got.SMTPHost != "mail.example" || got.SMTPPort != 2525 || got.SMTPPassword != " spaced secret " || got.WebhookURL != "https://hook.example/x" || !got.SystemEnabled {
		t.Fatalf("saved = %+v", got)
	}
	f.wantSettingsChanged(t, SettingsNotifyConfig)

	for name, edit := range map[string]settings.NotifyConfigEdit{
		"port":           {SMTPPort: ptr(70000)},
		"webhook scheme": {WebhookURL: ptr("ftp://hook.example")},
		"webhook host":   {WebhookURL: ptr("https://")},
		"webhook text":   {WebhookURL: ptr("call me")},
	} {
		if _, err := api.UpdateNotifyConfig(edit); core.CodeOf(err) != core.ErrInvalid {
			t.Errorf("%s: err = %v, want invalid", name, err)
		}
	}
	// A webhook can be cleared.
	if got := must(api.UpdateNotifyConfig(settings.NotifyConfigEdit{WebhookURL: ptr("")}))(t); got.WebhookURL != "" || got.SMTPPort != 2525 {
		t.Errorf("after clearing the webhook = %+v", got)
	}
}

func TestProfileChange(t *testing.T) {
	f := newFixture(t)
	api := f.svc.Server()
	got := must(api.UpdateProfile(settings.ProfileEdit{
		DisplayName: ptr("  Ada Lovelace "), Role: ptr("Analyst"), Bio: ptr(" First\nprogrammer. "),
		Expertise: ptr([]string{" maths ", "", "maths", "engines"}), AvatarURL: ptr("https://example.com/a.png"),
	}))(t)
	want := settings.Profile{DisplayName: "Ada Lovelace", Role: "Analyst", Bio: "First\nprogrammer.", Expertise: []string{"maths", "engines"}, AvatarURL: "https://example.com/a.png"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("saved = %+v\nwant    %+v", got, want)
	}
	f.wantSettingsChanged(t, SettingsProfile)
	if reread := must(api.GetProfile())(t); !reflect.DeepEqual(reread, want) {
		t.Errorf("reread = %+v", reread)
	}
	// It names the activity that follows.
	f.card(t, "A", f.todo)
	if e := f.latest(t); e.Actor != "Ada Lovelace" {
		t.Errorf("actor = %q", e.Actor)
	}
}

// A new install's profile is named after the account BRUV runs as.
func TestANewProfileIsNamedAfterTheAccount(t *testing.T) {
	svc, _ := newService(t)
	profile := must(svc.Server().GetProfile())(t)
	if profile.Expertise == nil {
		t.Error("expertise is null")
	}
	if who := svc.user(); who.name != profile.DisplayName || who.id == "" {
		t.Errorf("user = %+v, profile name %q", who, profile.DisplayName)
	}
}
