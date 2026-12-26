package settings

import (
	"os"
	"os/user"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/fsutil"
)

// Preferences are the server's settings: what describes the data or how
// the backend behaves, shared by every device that talks to it
// (preferences.json).
type Preferences struct {
	// DefaultCategoryName names the category a new project starts with.
	DefaultCategoryName string `json:"default_category_name"`
	TrelloAPIKey        string `json:"trello_api_key"`
	TrelloAPIToken      string `json:"trello_api_token"`
	// DueDateNotify turns notifications for cards coming due on or off.
	DueDateNotify bool `json:"due_date_notify"`
	// DueDateThresholds says when to notify: a time before the due date
	// ("24h", "1h", "30m"), "0" for when it is due, "overdue" for after.
	DueDateThresholds []string `json:"due_date_thresholds"`
	// DueDateChannels lists how, separated by commas: "in-app", "system",
	// "email", "webhook". In-app is always used.
	DueDateChannels string `json:"due_date_channels"`
	// Updates says what BRUV does about a newer release: UpdatesAuto
	// installs it once BRUV is idle, UpdatesNotify only says it's there,
	// UpdatesOff doesn't look.
	Updates string `json:"updates"`
	// DeviceAddress is the address a new device opens to reach this
	// server ("https://bruv.example", "http://192.168.1.20:9870"): what a
	// pairing code's link and QR code are built on when the device
	// showing the code doesn't give one. Empty until someone sets it.
	DeviceAddress string `json:"device_address,omitempty"`
	// ServerName is what this server is called on every device that uses
	// it ("RIPPED"). Empty, it is called by its computer's name.
	ServerName string `json:"server_name,omitempty"`
}

// What Preferences.Updates may be.
const (
	UpdatesAuto   = "auto"
	UpdatesNotify = "notify"
	UpdatesOff    = "off"
)

// PreferencesEdit changes the server's preferences. Nil fields are left
// alone.
type PreferencesEdit struct {
	DefaultCategoryName *string   `json:"default_category_name,omitempty"`
	TrelloAPIKey        *string   `json:"trello_api_key,omitempty"`
	TrelloAPIToken      *string   `json:"trello_api_token,omitempty"`
	DueDateNotify       *bool     `json:"due_date_notify,omitempty"`
	DueDateThresholds   *[]string `json:"due_date_thresholds,omitempty"`
	DueDateChannels     *string   `json:"due_date_channels,omitempty"`
	Updates             *string   `json:"updates,omitempty"`
	// DeviceAddress set to "" forgets the address.
	DeviceAddress *string `json:"device_address,omitempty"`
	// ServerName set to "" goes back to the computer's name.
	ServerName *string `json:"server_name,omitempty"`
}

// DefaultPreferences is what a new install starts with.
func DefaultPreferences() Preferences {
	return Preferences{
		DefaultCategoryName: "Ideas",
		DueDateNotify:       true,
		DueDateThresholds:   []string{"24h", "1h", "0"},
		DueDateChannels:     "in-app,system",
		Updates:             UpdatesAuto,
	}
}

// NotifyConfig is how notifications leave the server (notify_config.json).
type NotifyConfig struct {
	// SystemEnabled is the switch for OS notifications.
	SystemEnabled bool   `json:"system_enabled"`
	SMTPHost      string `json:"smtp_host,omitempty"`
	SMTPPort      int    `json:"smtp_port,omitempty"`
	SMTPUsername  string `json:"smtp_username,omitempty"`
	SMTPPassword  string `json:"smtp_password,omitempty"`
	// SMTPFromAddr is who the mail is from; empty means the username.
	SMTPFromAddr string `json:"smtp_from_addr,omitempty"`
	SMTPToAddr   string `json:"smtp_to_addr,omitempty"`
	// SMTPTLS connects with TLS from the start; otherwise STARTTLS is
	// used when the server offers it.
	SMTPTLS    bool   `json:"smtp_tls"`
	WebhookURL string `json:"webhook_url,omitempty"`
	// WebhookAuthHeader is sent as the webhook call's Authorization header.
	WebhookAuthHeader string `json:"webhook_auth_header,omitempty"`
}

// NotifyConfigEdit changes how notifications are sent. Nil fields are
// left alone.
type NotifyConfigEdit struct {
	SystemEnabled     *bool   `json:"system_enabled,omitempty"`
	SMTPHost          *string `json:"smtp_host,omitempty"`
	SMTPPort          *int    `json:"smtp_port,omitempty"`
	SMTPUsername      *string `json:"smtp_username,omitempty"`
	SMTPPassword      *string `json:"smtp_password,omitempty"`
	SMTPFromAddr      *string `json:"smtp_from_addr,omitempty"`
	SMTPToAddr        *string `json:"smtp_to_addr,omitempty"`
	SMTPTLS           *bool   `json:"smtp_tls,omitempty"`
	WebhookURL        *string `json:"webhook_url,omitempty"`
	WebhookAuthHeader *string `json:"webhook_auth_header,omitempty"`
}

// DefaultNotifyConfig is what a new install starts with.
func DefaultNotifyConfig() NotifyConfig {
	return NotifyConfig{SystemEnabled: true, SMTPPort: 587, SMTPTLS: true}
}

// Profile is who uses this server, as collaborators and activity entries
// name them (profile.json).
type Profile struct {
	DisplayName string   `json:"display_name"`
	Role        string   `json:"role"`
	Bio         string   `json:"bio"`
	Expertise   []string `json:"expertise"`
	AvatarURL   string   `json:"avatar_url"`
}

// ProfileEdit changes the profile. Nil fields are left alone.
type ProfileEdit struct {
	DisplayName *string   `json:"display_name,omitempty"`
	Role        *string   `json:"role,omitempty"`
	Bio         *string   `json:"bio,omitempty"`
	Expertise   *[]string `json:"expertise,omitempty"`
	AvatarURL   *string   `json:"avatar_url,omitempty"`
}

// Store is the server's settings files.
type Store struct {
	prefs   *file[Preferences]
	notify  *file[NotifyConfig]
	profile *file[Profile]

	deviceMu   sync.Mutex
	devicePath string
	deviceID   string
	// profilePath is where older builds kept the device's id.
	profilePath string
}

// Open is the settings kept in the data folder. Nothing is read until
// it is asked for.
func Open(data datadir.Dir) (*Store, error) {
	prefs, err := data.Server("preferences.json")
	if err != nil {
		return nil, err
	}
	notify, err := data.Server("notify_config.json")
	if err != nil {
		return nil, err
	}
	profile, err := data.Server("profile.json")
	if err != nil {
		return nil, err
	}
	device, err := data.Client("device-id.txt")
	if err != nil {
		return nil, err
	}
	return &Store{
		prefs: &file[Preferences]{path: prefs, defaults: DefaultPreferences, tidy: func(p *Preferences) {
			p.DueDateThresholds = orEmpty(p.DueDateThresholds)
			if p.Updates != UpdatesNotify && p.Updates != UpdatesOff {
				p.Updates = UpdatesAuto
			}
		}},
		notify: &file[NotifyConfig]{path: notify, defaults: DefaultNotifyConfig},
		profile: &file[Profile]{
			path:     profile,
			defaults: func() Profile { return Profile{Expertise: []string{}} },
			first:    func(p *Profile) { p.DisplayName = accountName() },
			tidy:     func(p *Profile) { p.Expertise = orEmpty(p.Expertise) },
		},
		devicePath:  device,
		profilePath: profile,
	}, nil
}

// Preferences returns the server's preferences.
func (s *Store) Preferences() (Preferences, error) { return s.prefs.get() }

// UpdatePreferences applies an edit and returns the preferences as saved.
func (s *Store) UpdatePreferences(edit PreferencesEdit) (Preferences, error) {
	return s.prefs.update(func(p *Preferences) error {
		set(&p.DefaultCategoryName, edit.DefaultCategoryName)
		set(&p.TrelloAPIKey, edit.TrelloAPIKey)
		set(&p.TrelloAPIToken, edit.TrelloAPIToken)
		set(&p.DueDateNotify, edit.DueDateNotify)
		set(&p.DueDateThresholds, edit.DueDateThresholds)
		set(&p.DueDateChannels, edit.DueDateChannels)
		set(&p.Updates, edit.Updates)
		set(&p.DeviceAddress, edit.DeviceAddress)
		set(&p.ServerName, edit.ServerName)
		return nil
	})
}

// NotifyConfig returns how notifications are sent.
func (s *Store) NotifyConfig() (NotifyConfig, error) { return s.notify.get() }

// UpdateNotifyConfig applies an edit and returns the config as saved.
func (s *Store) UpdateNotifyConfig(edit NotifyConfigEdit) (NotifyConfig, error) {
	return s.notify.update(func(c *NotifyConfig) error {
		set(&c.SystemEnabled, edit.SystemEnabled)
		set(&c.SMTPHost, edit.SMTPHost)
		set(&c.SMTPPort, edit.SMTPPort)
		set(&c.SMTPUsername, edit.SMTPUsername)
		set(&c.SMTPPassword, edit.SMTPPassword)
		set(&c.SMTPFromAddr, edit.SMTPFromAddr)
		set(&c.SMTPToAddr, edit.SMTPToAddr)
		set(&c.SMTPTLS, edit.SMTPTLS)
		set(&c.WebhookURL, edit.WebhookURL)
		set(&c.WebhookAuthHeader, edit.WebhookAuthHeader)
		return nil
	})
}

// Profile returns the profile. The first time, it is named after the
// account BRUV runs as.
func (s *Store) Profile() (Profile, error) {
	return s.profile.getOrCreate()
}

// UpdateProfile applies an edit and returns the profile as saved.
func (s *Store) UpdateProfile(edit ProfileEdit) (Profile, error) {
	return s.profile.update(func(p *Profile) error {
		set(&p.DisplayName, edit.DisplayName)
		set(&p.Role, edit.Role)
		set(&p.Bio, edit.Bio)
		set(&p.Expertise, edit.Expertise)
		set(&p.AvatarURL, edit.AvatarURL)
		return nil
	})
}

// accountName is the OS account's display name, or its login.
func accountName() string {
	account, err := user.Current()
	if err != nil {
		return ""
	}
	return personalName(account)
}

// serviceSIDs are Windows' own accounts a service runs as: LocalSystem,
// LocalService and NetworkService.
var serviceSIDs = []string{"S-1-5-18", "S-1-5-19", "S-1-5-20"}

// personalName is what an account calls the person using it, or "" for
// an account no person signs in as. A server installed as a service runs
// as one of Windows' own, which names the machine (WORKGROUP\RIPPED$):
// signing activity with that would name no one.
func personalName(account *user.User) string {
	login := account.Username
	if slices.Contains(serviceSIDs, account.Uid) || strings.HasSuffix(login, "$") || strings.HasPrefix(strings.ToUpper(login), `NT AUTHORITY\`) {
		return ""
	}
	if account.Name != "" {
		return account.Name
	}
	return login
}

// DeviceID is this machine's stable id, made the first time it is asked
// for (clientdata/device-id.txt). It names the file this machine's
// activity is written to, so two machines sharing a vault never append
// to the same one. If it can't be saved it still holds for as long as the
// process runs: identity must never stop a real action.
func (s *Store) DeviceID() string {
	s.deviceMu.Lock()
	defer s.deviceMu.Unlock()
	if s.deviceID != "" {
		return s.deviceID
	}
	if raw, err := os.ReadFile(s.devicePath); err == nil {
		if id := strings.TrimSpace(string(raw)); id != "" {
			s.deviceID = id
			return id
		}
	}
	id := s.legacyDeviceID()
	if id == "" {
		id = uuid.NewString()
	}
	_ = fsutil.WriteFileAtomic(s.devicePath, []byte(id+"\n"), 0o644)
	s.deviceID = id
	return id
}

// legacyDeviceID is the id an older build kept in profile.json as
// "user_id", so that machine's activity stays in one file.
func (s *Store) legacyDeviceID() string {
	s.profile.mu.Lock()
	defer s.profile.mu.Unlock()
	_, keys, _, err := s.profile.read()
	if err != nil {
		return ""
	}
	var id string
	if raw, ok := keys["user_id"]; ok && jsonString(raw, &id) {
		return strings.TrimSpace(id)
	}
	return ""
}

func orEmpty(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}
