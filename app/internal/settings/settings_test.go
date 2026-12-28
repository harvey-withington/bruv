package settings

import (
	"encoding/json"
	"os"
	"os/user"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/llm"
)

func ptr[T any](v T) *T { return &v }

func open(t *testing.T) (*Store, datadir.Dir) {
	t.Helper()
	data := datadir.At(t.TempDir())
	store, err := Open(data)
	if err != nil {
		t.Fatal(err)
	}
	return store, data
}

func must[T any](v T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// keys reads a JSON file's top level.
func keys(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return out
}

// sameJSON compares a value's JSON with the JSON expected, key for key.
func sameJSON(t *testing.T, got any, want string) {
	t.Helper()
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var g, w any
	if err := json.Unmarshal(raw, &g); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("got  %s\nwant %s", raw, want)
	}
}

// Every key BRUV 1.0 had, under its name, with its default (and updates,
// which is 2.0's own).
func TestDefaultsAreBRUV1s(t *testing.T) {
	store, data := open(t)
	sameJSON(t, must(store.Preferences())(t), `{
		"default_category_name": "Ideas",
		"trello_api_key": "",
		"trello_api_token": "",
		"due_date_notify": true,
		"due_date_thresholds": ["24h", "1h", "0"],
		"due_date_channels": "in-app,system",
		"updates": "auto"
	}`)
	// The omitted keys are the empty ones (host, addresses, webhook).
	sameJSON(t, must(store.NotifyConfig())(t), `{"system_enabled": true, "smtp_port": 587, "smtp_tls": true}`)

	ui, err := OpenUI(data)
	if err != nil {
		t.Fatal(err)
	}
	sameJSON(t, must(ui.Get())(t), `{
		"reopen_last_repo": true,
		"theme": "dark",
		"locale": "en",
		"confirm_before_delete": true,
		"sidebar_width": 260,
		"type_badge_display": "color",
		"inbox_recent_cards_limit": 21,
		"inbox_activity_limit": 25,
		"sidebar_collapse_default": false,
		"llm_nudge_shown": false,
		"local_server_port": 0,
		"document_layouts": {},
		"document_outline": true,
		"chat_engine": "builtin",
		"uncli_runs_on": {"provider": "", "model": ""},
		"uncli_project_runs_on": {"provider": "", "model": ""},
		"uncli_carry_on": false
	}`)

	profile := must(store.Profile())(t)
	profile.DisplayName = "" // the OS account's, checked elsewhere
	sameJSON(t, profile, `{"display_name": "", "role": "", "bio": "", "expertise": [], "avatar_url": ""}`)
}

// Reading the defaults writes nothing: a file appears when something is
// chosen.
func TestReadingPreferencesWritesNothing(t *testing.T) {
	store, data := open(t)
	must(store.Preferences())(t)
	must(store.NotifyConfig())(t)
	for _, name := range []string{"preferences.json", "notify_config.json"} {
		if _, err := os.Stat(filepath.Join(data.Root(), name)); !os.IsNotExist(err) {
			t.Errorf("%s was written by a read (%v)", name, err)
		}
	}
}

func TestUpdatePreferencesChangesOnlyWhatTheEditNames(t *testing.T) {
	store, data := open(t)
	got := must(store.UpdatePreferences(PreferencesEdit{
		DefaultCategoryName: ptr("Backlog"),
		DueDateThresholds:   ptr([]string{"overdue"}),
	}))(t)
	if got.DefaultCategoryName != "Backlog" || !reflect.DeepEqual(got.DueDateThresholds, []string{"overdue"}) {
		t.Errorf("saved = %+v", got)
	}
	if !got.DueDateNotify || got.DueDateChannels != "in-app,system" {
		t.Errorf("fields the edit left alone changed: %+v", got)
	}
	// Another store on the same folder reads what was saved.
	again, err := Open(data)
	if err != nil {
		t.Fatal(err)
	}
	if reread := must(again.Preferences())(t); !reflect.DeepEqual(reread, got) {
		t.Errorf("reread = %+v, want %+v", reread, got)
	}
	got = must(store.UpdatePreferences(PreferencesEdit{DueDateNotify: ptr(false), DueDateThresholds: ptr([]string{})}))(t)
	if got.DueDateNotify || len(got.DueDateThresholds) != 0 || got.DefaultCategoryName != "Backlog" {
		t.Errorf("after turning off = %+v", got)
	}
}

// A BRUV 1.0 preferences.json from before UI preferences moved out holds
// keys this type doesn't have. They load, and a save keeps them.
func TestAnOlderPreferencesFileKeepsItsOtherKeys(t *testing.T) {
	store, data := open(t)
	path := filepath.Join(data.Root(), "preferences.json")
	write(t, path, `{
		"default_category_name": "Inbox",
		"due_date_notify": false,
		"theme": "light",
		"sidebar_width": 310,
		"llm_nudge_shown": true,
		"agents": {"max_parallel": 3}
	}`)

	prefs := must(store.Preferences())(t)
	if prefs.DefaultCategoryName != "Inbox" || prefs.DueDateNotify {
		t.Errorf("loaded = %+v", prefs)
	}
	// A key the file doesn't have keeps its default.
	if prefs.DueDateChannels != "in-app,system" || len(prefs.DueDateThresholds) != 3 {
		t.Errorf("missing keys didn't default: %+v", prefs)
	}

	must(store.UpdatePreferences(PreferencesEdit{TrelloAPIKey: ptr("k")}))(t)
	saved := keys(t, path)
	if saved["theme"] != "light" || saved["sidebar_width"] != float64(310) || saved["llm_nudge_shown"] != true {
		t.Errorf("the older keys were lost: %v", saved)
	}
	if agents, _ := saved["agents"].(map[string]any); agents["max_parallel"] != float64(3) {
		t.Errorf("a nested unknown key was lost: %v", saved)
	}
	if saved["trello_api_key"] != "k" || saved["default_category_name"] != "Inbox" || saved["due_date_notify"] != false {
		t.Errorf("saved = %v", saved)
	}
}

// A file that can't be parsed is an error, and is never written over.
func TestADamagedFileIsNotOverwritten(t *testing.T) {
	store, data := open(t)
	path := filepath.Join(data.Root(), "preferences.json")
	write(t, path, `{"default_category_name": "Inb`)

	if _, err := store.Preferences(); err == nil {
		t.Error("Preferences read a damaged file without an error")
	}
	if _, err := store.UpdatePreferences(PreferencesEdit{TrelloAPIKey: ptr("k")}); err == nil {
		t.Error("UpdatePreferences saved over a damaged file")
	}
	if raw, _ := os.ReadFile(path); string(raw) != `{"default_category_name": "Inb` {
		t.Errorf("the damaged file was changed: %s", raw)
	}
}

func TestNullListsReadAsEmpty(t *testing.T) {
	store, data := open(t)
	write(t, filepath.Join(data.Root(), "preferences.json"), `{"due_date_thresholds": null}`)
	write(t, filepath.Join(data.Root(), "profile.json"), `{"display_name": "Ada", "expertise": null}`)
	if prefs := must(store.Preferences())(t); prefs.DueDateThresholds == nil {
		t.Error("thresholds are nil: they would cross the API as null")
	}
	if profile := must(store.Profile())(t); profile.Expertise == nil || profile.DisplayName != "Ada" {
		t.Errorf("profile = %+v", profile)
	}
}

// A setting cleared to empty must not come back from the file's old value
// (its key is omitted when empty).
func TestClearingAnOmittedKeyRemovesIt(t *testing.T) {
	store, data := open(t)
	path := filepath.Join(data.Root(), "notify_config.json")
	got := must(store.UpdateNotifyConfig(NotifyConfigEdit{
		SMTPHost: ptr("mail.example"), SMTPPassword: ptr("s3cret"), WebhookURL: ptr("https://hook.example/x"), SMTPTLS: ptr(false),
	}))(t)
	if got.SMTPHost != "mail.example" || got.SMTPPort != 587 || got.SMTPTLS || !got.SystemEnabled {
		t.Errorf("saved = %+v", got)
	}
	if saved := keys(t, path); saved["smtp_password"] != "s3cret" || saved["smtp_tls"] != false {
		t.Errorf("file = %v", saved)
	}

	got = must(store.UpdateNotifyConfig(NotifyConfigEdit{SMTPHost: ptr(""), WebhookURL: ptr("")}))(t)
	if got.SMTPHost != "" || got.WebhookURL != "" || got.SMTPPassword != "s3cret" {
		t.Errorf("after clearing = %+v", got)
	}
	saved := keys(t, path)
	if _, there := saved["smtp_host"]; there {
		t.Errorf("the cleared host is still in the file: %v", saved)
	}
	if reread := must(store.NotifyConfig())(t); reread != got {
		t.Errorf("reread = %+v, want %+v", reread, got)
	}
}

func TestSettingsFilesAreNotWorldReadable(t *testing.T) {
	store, data := open(t)
	must(store.UpdateNotifyConfig(NotifyConfigEdit{SMTPPassword: ptr("s3cret")}))(t)
	info, err := os.Stat(filepath.Join(data.Root(), "notify_config.json"))
	if err != nil {
		t.Fatal(err)
	}
	// Windows has no group or other bits to check.
	if mode := info.Mode().Perm(); mode&0o077 != 0 && os.PathSeparator == '/' {
		t.Errorf("mode = %o: it holds a password", mode)
	}
}

func TestProfileStartsNamedAfterTheAccount(t *testing.T) {
	store, data := open(t)
	path := filepath.Join(data.Root(), "profile.json")
	profile := must(store.Profile())(t)
	if profile.DisplayName != accountName() {
		t.Errorf("display name = %q, want the account's %q", profile.DisplayName, accountName())
	}
	// Written, so the name is the same next time even if the account's changes.
	if saved := keys(t, path); saved["display_name"] != accountName() {
		t.Errorf("file = %v", saved)
	}

	got := must(store.UpdateProfile(ProfileEdit{DisplayName: ptr("Ada"), Expertise: ptr([]string{"maths"})}))(t)
	if got.DisplayName != "Ada" || !reflect.DeepEqual(got.Expertise, []string{"maths"}) {
		t.Errorf("saved = %+v", got)
	}
	// A cleared name stays cleared: only a missing file takes the account's.
	must(store.UpdateProfile(ProfileEdit{DisplayName: ptr("")}))(t)
	if profile := must(store.Profile())(t); profile.DisplayName != "" || profile.Expertise[0] != "maths" {
		t.Errorf("after clearing = %+v", profile)
	}
}

// A server running as a service starts with no name rather than the
// machine's: activity says "User" until the person gives theirs.
func TestAServiceAccountNamesNoOne(t *testing.T) {
	for _, account := range []user.User{
		{Uid: "S-1-5-18", Username: `WORKGROUP\RIPPED$`},
		{Uid: "S-1-5-19", Username: `NT AUTHORITY\LOCAL SERVICE`, Name: "LOCAL SERVICE"},
		{Uid: "S-1-5-21-1-2-3-1001", Username: `CORP\BUILD01$`},
		{Uid: "S-1-5-20", Username: `nt authority\network service`},
	} {
		if got := personalName(&account); got != "" {
			t.Errorf("%s named %q", account.Username, got)
		}
	}
	for want, account := range map[string]user.User{
		"Harvey":         {Uid: "S-1-5-21-1-2-3-1001", Username: `RIPPED\beelink`, Name: "Harvey"},
		`RIPPED\beelink`: {Uid: "S-1-5-21-1-2-3-1002", Username: `RIPPED\beelink`},
		"harvey":         {Uid: "1000", Username: "harvey"},
	} {
		if got := personalName(&account); got != want {
			t.Errorf("%s named %q, want %q", account.Username, got, want)
		}
	}
}

// An edit made before the profile was ever read still starts from the
// account's name.
func TestTheFirstProfileEditKeepsTheAccountName(t *testing.T) {
	store, _ := open(t)
	got := must(store.UpdateProfile(ProfileEdit{Role: ptr("Editor")}))(t)
	if got.Role != "Editor" || got.DisplayName != accountName() {
		t.Errorf("saved = %+v", got)
	}
}

func TestDeviceIDIsMadeOnceAndKept(t *testing.T) {
	store, data := open(t)
	id := store.DeviceID()
	if len(id) != 36 {
		t.Fatalf("id = %q, want a uuid", id)
	}
	if again := store.DeviceID(); again != id {
		t.Errorf("second call = %q, want %q", again, id)
	}
	raw, err := os.ReadFile(filepath.Join(data.Root(), "clientdata", "device-id.txt"))
	if err != nil || strings.TrimSpace(string(raw)) != id {
		t.Errorf("device-id.txt = %q, %v", raw, err)
	}
	// A new process reads the same one.
	next, err := Open(data)
	if err != nil {
		t.Fatal(err)
	}
	if got := next.DeviceID(); got != id {
		t.Errorf("after a restart = %q, want %q", got, id)
	}
}

func TestDeviceIDReadsBRUV1sFile(t *testing.T) {
	store, data := open(t)
	write(t, filepath.Join(data.Root(), "clientdata", "device-id.txt"), "abc-123\n")
	if got := store.DeviceID(); got != "abc-123" {
		t.Errorf("id = %q", got)
	}
}

// Builds before the device id had its own file kept it in profile.json.
// It carries over, so that machine's activity stays in one file.
func TestDeviceIDComesFromAnOlderProfile(t *testing.T) {
	store, data := open(t)
	write(t, filepath.Join(data.Root(), "profile.json"), `{"display_name": "Ada", "user_id": "old-user-id"}`)
	if got := store.DeviceID(); got != "old-user-id" {
		t.Errorf("id = %q, want the profile's user_id", got)
	}
	raw, _ := os.ReadFile(filepath.Join(data.Root(), "clientdata", "device-id.txt"))
	if strings.TrimSpace(string(raw)) != "old-user-id" {
		t.Errorf("device-id.txt = %q", raw)
	}
	if profile := must(store.Profile())(t); profile.DisplayName != "Ada" {
		t.Errorf("profile = %+v", profile)
	}
}

func TestDeviceIDSurvivesAFolderItCannotWriteTo(t *testing.T) {
	store, data := open(t)
	// A folder where the file should be: the id can't be saved.
	if err := os.MkdirAll(filepath.Join(data.Root(), "clientdata", "device-id.txt"), 0o755); err != nil {
		t.Fatal(err)
	}
	id := store.DeviceID()
	if id == "" || store.DeviceID() != id {
		t.Errorf("id = %q then %q: it must hold for the life of the process", id, store.DeviceID())
	}
}

func TestUIPreferencesAreSeededFromTheOlderPreferencesFile(t *testing.T) {
	data := datadir.At(t.TempDir())
	legacy := filepath.Join(data.Root(), "preferences.json")
	write(t, legacy, `{"default_category_name": "Inbox", "theme": "light", "sidebar_width": 310, "document_layouts": {"markdown": "split"}}`)
	ui, err := OpenUI(data)
	if err != nil {
		t.Fatal(err)
	}
	got := must(ui.Get())(t)
	if got.Theme != "light" || got.SidebarWidth != 310 || got.DocumentLayouts["markdown"] != "split" {
		t.Errorf("seeded = %+v", got)
	}
	if got.Locale != "en" || !got.DocumentOutline || got.ChatEngine != llm.EngineBuiltin {
		t.Errorf("keys the older file lacks didn't default: %+v", got)
	}

	saved := must(ui.Update(UIPreferencesEdit{Locale: ptr("es")}))(t)
	if saved.Theme != "light" || saved.Locale != "es" {
		t.Errorf("saved = %+v", saved)
	}
	own := keys(t, filepath.Join(data.Root(), "clientdata", "ui_preferences.json"))
	if own["theme"] != "light" || own["locale"] != "es" {
		t.Errorf("ui_preferences.json = %v", own)
	}
	if _, there := own["default_category_name"]; there {
		t.Errorf("a server preference leaked into the device's file: %v", own)
	}
	// Once the device has its own file the older one no longer counts.
	write(t, legacy, `{"theme": "system"}`)
	if got := must(ui.Get())(t); got.Theme != "light" {
		t.Errorf("theme = %q: the older file was read again", got.Theme)
	}
}

func TestUIPreferencesRoundTripEveryKey(t *testing.T) {
	data := datadir.At(t.TempDir())
	ui, err := OpenUI(data)
	if err != nil {
		t.Fatal(err)
	}
	want := UIPreferences{
		ReopenLastRepo: false, Theme: "system", Locale: "fr", ConfirmBeforeDelete: false, SidebarWidth: 300,
		TypeBadgeDisplay: "hidden", InboxRecentCardsLimit: 5, InboxActivityLimit: 9, SidebarCollapseDefault: true,
		LLMNudgeShown: true, LocalServerPort: 9871, DocumentLayouts: map[string]string{"fountain": "preview"}, DocumentOutline: false,
		ChatEngine: llm.EngineServer, UncliRunsOn: llm.UncliRunsOn{Provider: "claude", Model: "sonnet"},
		UncliProjectRunsOn: llm.UncliRunsOn{Provider: "antigravity", Model: "flash"}, UncliCarryOn: true,
	}
	got := must(ui.Update(UIPreferencesEdit{
		ReopenLastRepo: &want.ReopenLastRepo, Theme: &want.Theme, Locale: &want.Locale,
		ConfirmBeforeDelete: &want.ConfirmBeforeDelete, SidebarWidth: &want.SidebarWidth,
		TypeBadgeDisplay: &want.TypeBadgeDisplay, InboxRecentCardsLimit: &want.InboxRecentCardsLimit,
		InboxActivityLimit: &want.InboxActivityLimit, SidebarCollapseDefault: &want.SidebarCollapseDefault,
		LLMNudgeShown: &want.LLMNudgeShown, LocalServerPort: &want.LocalServerPort,
		DocumentLayouts: &want.DocumentLayouts, DocumentOutline: &want.DocumentOutline,
		ChatEngine: &want.ChatEngine, UncliRunsOn: &want.UncliRunsOn, UncliProjectRunsOn: &want.UncliProjectRunsOn, UncliCarryOn: &want.UncliCarryOn,
	}))(t)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("saved = %+v\nwant    %+v", got, want)
	}
	if reread := must(ui.Get())(t); !reflect.DeepEqual(reread, want) {
		t.Errorf("reread = %+v", reread)
	}
}

func TestUIPreferencesRefuseWhatIsNotAChoice(t *testing.T) {
	data := datadir.At(t.TempDir())
	ui, err := OpenUI(data)
	if err != nil {
		t.Fatal(err)
	}
	for name, edit := range map[string]UIPreferencesEdit{
		"theme":      {Theme: ptr("sepia")},
		"badge":      {TypeBadgeDisplay: ptr("icon")},
		"locale":     {Locale: ptr(" ")},
		"width":      {SidebarWidth: ptr(0)},
		"recent":     {InboxRecentCardsLimit: ptr(-1)},
		"activity":   {InboxActivityLimit: ptr(0)},
		"port":       {LocalServerPort: ptr(70000)},
		"doc layout": {DocumentLayouts: ptr(map[string]string{"markdown": "sideways"})},
		"engine":     {ChatEngine: ptr(llm.ChatEngine("api"))},
	} {
		if _, err := ui.Update(edit); core.CodeOf(err) != core.ErrInvalid {
			t.Errorf("%s: err = %v, want invalid", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(data.Root(), "clientdata", "ui_preferences.json")); !os.IsNotExist(err) {
		t.Error("a refused edit wrote the file")
	}
}
