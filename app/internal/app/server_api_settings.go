package app

import (
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/duedate"
	"github.com/harvey-withington/bruv/app/internal/notify"
	"github.com/harvey-withington/bruv/app/internal/repo"
	"github.com/harvey-withington/bruv/app/internal/settings"
)

// GetPreferences returns the server's preferences: the settings every
// device that talks to this server shares. (A device's own, such as its
// theme, are the shell's UI preferences.)
func (a *ServerAPI) GetPreferences() (settings.Preferences, error) {
	return a.svc.settings.Preferences()
}

// UpdatePreferences changes the server's preferences and returns them as
// saved. Due-date settings take effect at the next scan, within a minute.
func (a *ServerAPI) UpdatePreferences(edit settings.PreferencesEdit) (settings.Preferences, error) {
	if err := cleanPreferences(&edit); err != nil {
		return settings.Preferences{}, err
	}
	prefs, err := a.svc.settings.UpdatePreferences(edit)
	if err == nil && edit.Updates != nil {
		// Whether BRUV installs updates by itself is part of the status.
		a.svc.setUpdate(func(*UpdateStatus) {})
	}
	return prefs, a.settingsChanged(SettingsPreferences, err)
}

// cleanPreferences tidies an edit's values, or refuses them.
func cleanPreferences(edit *settings.PreferencesEdit) error {
	if edit.DefaultCategoryName != nil {
		name := cleanLine(*edit.DefaultCategoryName)
		if name == "" {
			return core.Errorf(core.ErrInvalid, "the default category needs a name")
		}
		edit.DefaultCategoryName = &name
	}
	if edit.Updates != nil && !slices.Contains([]string{settings.UpdatesAuto, settings.UpdatesNotify, settings.UpdatesOff}, *edit.Updates) {
		return core.Errorf(core.ErrInvalid, "%q is not what to do about updates: use auto, notify or off", *edit.Updates)
	}
	if edit.ServerName != nil {
		name := strings.Join(strings.Fields(cleanLine(*edit.ServerName)), " ")
		if utf8.RuneCountInString(name) > maxServerName {
			return core.Errorf(core.ErrInvalid, "a server's name can be %d characters at most", maxServerName)
		}
		edit.ServerName = &name
	}
	trim(edit.TrelloAPIKey)
	trim(edit.TrelloAPIToken)
	if err := cleanDeviceAddress(edit.DeviceAddress); err != nil {
		return err
	}
	if edit.DueDateThresholds != nil {
		thresholds := []string{}
		for _, text := range *edit.DueDateThresholds {
			text = strings.TrimSpace(text)
			if _, ok := duedate.ParseThreshold(text); !ok {
				return core.Errorf(core.ErrInvalid, "%q is not a time before a due date: use the likes of 24h, 1h, 30m, 0 or overdue", text)
			}
			if !slices.Contains(thresholds, text) {
				thresholds = append(thresholds, text)
			}
		}
		edit.DueDateThresholds = &thresholds
	}
	if edit.DueDateChannels != nil {
		if unknown := notify.UnknownChannels(*edit.DueDateChannels); len(unknown) > 0 {
			return core.Errorf(core.ErrInvalid, "%q is not a way to notify: use in-app, system, email or webhook", unknown[0])
		}
		// As it will be used: in-app is always part of it.
		parts := []string{}
		for _, channel := range notify.ParseChannels(*edit.DueDateChannels) {
			if !slices.Contains(parts, string(channel)) {
				parts = append(parts, string(channel))
			}
		}
		channels := strings.Join(parts, ",")
		edit.DueDateChannels = &channels
	}
	return nil
}

// GetNotifyConfig returns how the server sends notifications beyond the
// app itself: email and a webhook.
func (a *ServerAPI) GetNotifyConfig() (settings.NotifyConfig, error) {
	return a.svc.settings.NotifyConfig()
}

// UpdateNotifyConfig changes how the server sends notifications and
// returns the settings as saved.
func (a *ServerAPI) UpdateNotifyConfig(edit settings.NotifyConfigEdit) (settings.NotifyConfig, error) {
	for _, field := range []*string{edit.SMTPHost, edit.SMTPUsername, edit.SMTPFromAddr, edit.SMTPToAddr, edit.WebhookURL, edit.WebhookAuthHeader} {
		trim(field)
	}
	if edit.SMTPPort != nil && (*edit.SMTPPort < 0 || *edit.SMTPPort > 65535) {
		return settings.NotifyConfig{}, core.Errorf(core.ErrInvalid, "%d is not a port", *edit.SMTPPort)
	}
	if edit.WebhookURL != nil && *edit.WebhookURL != "" {
		target, err := url.Parse(*edit.WebhookURL)
		if err != nil || (target.Scheme != "http" && target.Scheme != "https") || target.Host == "" {
			return settings.NotifyConfig{}, core.Errorf(core.ErrInvalid, "a webhook needs an http or https address")
		}
	}
	config, err := a.svc.settings.UpdateNotifyConfig(edit)
	return config, a.settingsChanged(SettingsNotifyConfig, err)
}

// GetProfile returns who uses this server: the name activity and
// comments are signed with. It starts as the name of the account BRUV
// runs as.
func (a *ServerAPI) GetProfile() (settings.Profile, error) {
	return a.svc.settings.Profile()
}

// UpdateProfile changes the profile and returns it as saved.
func (a *ServerAPI) UpdateProfile(edit settings.ProfileEdit) (settings.Profile, error) {
	for _, field := range []*string{edit.DisplayName, edit.Role, edit.AvatarURL} {
		if field != nil {
			*field = cleanLine(*field)
		}
	}
	if edit.Bio != nil {
		*edit.Bio = strings.TrimSpace(repo.SanitizeText(*edit.Bio))
	}
	if edit.Expertise != nil {
		expertise := []string{}
		for _, item := range *edit.Expertise {
			if item = cleanLine(item); item != "" && !slices.Contains(expertise, item) {
				expertise = append(expertise, item)
			}
		}
		edit.Expertise = &expertise
	}
	profile, err := a.svc.settings.UpdateProfile(edit)
	return profile, a.settingsChanged(SettingsProfile, err)
}

// settingsChanged ends a change to the server's settings: every client is
// told which group to reload.
func (a *ServerAPI) settingsChanged(kind SettingsKind, err error) error {
	if err != nil {
		return err
	}
	a.svc.broadcast(ServerTopicSettingsChanged, SettingsChanged{Kind: kind})
	return nil
}

// cleanLine is one line of text as it is stored.
func cleanLine(text string) string {
	return strings.TrimSpace(repo.SanitizeText(text))
}

// trim trims the text an edit's field points at, if it has one.
func trim(field *string) {
	if field != nil {
		*field = strings.TrimSpace(*field)
	}
}
