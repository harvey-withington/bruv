package settings

import (
	"slices"
	"strings"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/datadir"
	"github.com/harvey-withington/bruv/app/internal/llm"
)

// What the choices among UI preferences may be.
var (
	themes          = []string{"dark", "light", "system"}
	typeBadges      = []string{"text", "color", "hidden"}
	documentLayouts = []string{"edit", "split", "preview"}
	chatEngines     = []llm.ChatEngine{llm.EngineBuiltin, llm.EngineUncli, llm.EngineServer}
)

// UIPreferences are one device's own presentation settings
// (clientdata/ui_preferences.json): each device keeps its theme, language
// and layout even when several share a server.
type UIPreferences struct {
	ReopenLastRepo bool `json:"reopen_last_repo"`
	// Theme is "dark", "light" or "system".
	Theme               string `json:"theme"`
	Locale              string `json:"locale"`
	ConfirmBeforeDelete bool   `json:"confirm_before_delete"`
	SidebarWidth        int    `json:"sidebar_width"`
	// TypeBadgeDisplay is "text", "color" or "hidden".
	TypeBadgeDisplay string `json:"type_badge_display"`
	// InboxRecentCardsLimit is how many recently updated cards are shown.
	InboxRecentCardsLimit int `json:"inbox_recent_cards_limit"`
	// InboxActivityLimit is how many activity entries are shown.
	InboxActivityLimit int `json:"inbox_activity_limit"`
	// SidebarCollapseDefault starts the tree fully collapsed.
	SidebarCollapseDefault bool `json:"sidebar_collapse_default"`
	// LLMNudgeShown is true once the AI set-up nudge has been shown here.
	LLMNudgeShown bool `json:"llm_nudge_shown"`
	// LocalServerPort pins the desktop app's own server to a port; 0
	// leaves the choice to the app. Applied on the next launch.
	LocalServerPort int `json:"local_server_port"`
	// DocumentLayouts is the document editor's layout ("edit", "split" or
	// "preview") by format id.
	DocumentLayouts map[string]string `json:"document_layouts"`
	// DocumentOutline shows the document editor's outline pane.
	DocumentOutline bool `json:"document_outline"`
	// ChatEngine is what this device's chats run on: BRUV's own engine,
	// a CLI on this computer through its UNCLI, or one on the server the
	// window shows, through the server's (decision 0011). A device's own,
	// since whose CLIs and sign-in it uses is.
	ChatEngine llm.ChatEngine `json:"chat_engine"`
	// UncliRunsOn is the CLI and model its new UNCLI chats open on.
	UncliRunsOn llm.UncliRunsOn `json:"uncli_runs_on"`
	// UncliProjectRunsOn is the same for project chats, when they have a
	// choice of their own; blank: as card chats, UncliRunsOn.
	UncliProjectRunsOn llm.UncliRunsOn `json:"uncli_project_runs_on"`
	// UncliCarryOn has its UNCLI chats that a restart cut off carry on by
	// themselves, each a turn of its CLI's.
	UncliCarryOn bool `json:"uncli_carry_on"`
}

// UIPreferencesEdit changes a device's UI preferences. Nil fields are
// left alone.
type UIPreferencesEdit struct {
	ReopenLastRepo         *bool              `json:"reopen_last_repo,omitempty"`
	Theme                  *string            `json:"theme,omitempty"`
	Locale                 *string            `json:"locale,omitempty"`
	ConfirmBeforeDelete    *bool              `json:"confirm_before_delete,omitempty"`
	SidebarWidth           *int               `json:"sidebar_width,omitempty"`
	TypeBadgeDisplay       *string            `json:"type_badge_display,omitempty"`
	InboxRecentCardsLimit  *int               `json:"inbox_recent_cards_limit,omitempty"`
	InboxActivityLimit     *int               `json:"inbox_activity_limit,omitempty"`
	SidebarCollapseDefault *bool              `json:"sidebar_collapse_default,omitempty"`
	LLMNudgeShown          *bool              `json:"llm_nudge_shown,omitempty"`
	LocalServerPort        *int               `json:"local_server_port,omitempty"`
	DocumentLayouts        *map[string]string `json:"document_layouts,omitempty"`
	DocumentOutline        *bool              `json:"document_outline,omitempty"`
	ChatEngine             *llm.ChatEngine    `json:"chat_engine,omitempty"`
	UncliRunsOn            *llm.UncliRunsOn   `json:"uncli_runs_on,omitempty"`
	UncliProjectRunsOn     *llm.UncliRunsOn   `json:"uncli_project_runs_on,omitempty"`
	UncliCarryOn           *bool              `json:"uncli_carry_on,omitempty"`
}

// DefaultUIPreferences is what a device starts with.
func DefaultUIPreferences() UIPreferences {
	return UIPreferences{
		ReopenLastRepo:        true,
		Theme:                 "dark",
		Locale:                "en",
		ConfirmBeforeDelete:   true,
		SidebarWidth:          260,
		TypeBadgeDisplay:      "color",
		InboxRecentCardsLimit: 21,
		InboxActivityLimit:    25,
		DocumentLayouts:       map[string]string{},
		DocumentOutline:       true,
		ChatEngine:            llm.EngineBuiltin,
	}
}

// UIStore is this device's UI preferences file.
type UIStore struct {
	prefs *file[UIPreferences]
}

// OpenUI is the UI preferences kept in the data folder's client zone.
// Until they are first saved they are read from preferences.json, where
// older builds kept them.
func OpenUI(data datadir.Dir) (*UIStore, error) {
	path, err := data.Client("ui_preferences.json")
	if err != nil {
		return nil, err
	}
	legacy, err := data.Server("preferences.json")
	if err != nil {
		return nil, err
	}
	return &UIStore{prefs: &file[UIPreferences]{path: path, seed: legacy, defaults: DefaultUIPreferences, tidy: func(p *UIPreferences) {
		if p.DocumentLayouts == nil {
			p.DocumentLayouts = map[string]string{}
		}
		if p.ChatEngine == "" {
			p.ChatEngine = llm.EngineBuiltin
		}
	}}}, nil
}

// Get returns this device's UI preferences.
func (s *UIStore) Get() (UIPreferences, error) { return s.prefs.get() }

// Update applies an edit and returns the preferences as saved. A value
// that isn't one of a preference's choices is refused, and nothing is
// saved.
func (s *UIStore) Update(edit UIPreferencesEdit) (UIPreferences, error) {
	if err := edit.check(); err != nil {
		return UIPreferences{}, err
	}
	return s.prefs.update(func(p *UIPreferences) error {
		set(&p.ReopenLastRepo, edit.ReopenLastRepo)
		set(&p.Theme, edit.Theme)
		set(&p.Locale, edit.Locale)
		set(&p.ConfirmBeforeDelete, edit.ConfirmBeforeDelete)
		set(&p.SidebarWidth, edit.SidebarWidth)
		set(&p.TypeBadgeDisplay, edit.TypeBadgeDisplay)
		set(&p.InboxRecentCardsLimit, edit.InboxRecentCardsLimit)
		set(&p.InboxActivityLimit, edit.InboxActivityLimit)
		set(&p.SidebarCollapseDefault, edit.SidebarCollapseDefault)
		set(&p.LLMNudgeShown, edit.LLMNudgeShown)
		set(&p.LocalServerPort, edit.LocalServerPort)
		set(&p.DocumentLayouts, edit.DocumentLayouts)
		set(&p.DocumentOutline, edit.DocumentOutline)
		set(&p.ChatEngine, edit.ChatEngine)
		set(&p.UncliRunsOn, edit.UncliRunsOn)
		set(&p.UncliProjectRunsOn, edit.UncliProjectRunsOn)
		set(&p.UncliCarryOn, edit.UncliCarryOn)
		return nil
	})
}

func (edit UIPreferencesEdit) check() error {
	if edit.Theme != nil && !slices.Contains(themes, *edit.Theme) {
		return core.Errorf(core.ErrInvalid, "%q is not a theme: use %s", *edit.Theme, strings.Join(themes, ", "))
	}
	if edit.TypeBadgeDisplay != nil && !slices.Contains(typeBadges, *edit.TypeBadgeDisplay) {
		return core.Errorf(core.ErrInvalid, "%q is not a way to show a card's type: use %s", *edit.TypeBadgeDisplay, strings.Join(typeBadges, ", "))
	}
	if edit.ChatEngine != nil && !slices.Contains(chatEngines, *edit.ChatEngine) {
		return core.Errorf(core.ErrInvalid, "%q is not a chat engine: use %s, %s or %s", *edit.ChatEngine, llm.EngineBuiltin, llm.EngineUncli, llm.EngineServer)
	}
	if edit.Locale != nil && strings.TrimSpace(*edit.Locale) == "" {
		return core.Errorf(core.ErrInvalid, "a language is needed")
	}
	for name, value := range map[string]*int{"the sidebar's width": edit.SidebarWidth, "the number of recent cards": edit.InboxRecentCardsLimit, "the number of activity entries": edit.InboxActivityLimit} {
		if value != nil && *value <= 0 {
			return core.Errorf(core.ErrInvalid, "%s must be more than zero", name)
		}
	}
	if port := edit.LocalServerPort; port != nil && (*port < 0 || *port > 65535) {
		return core.Errorf(core.ErrInvalid, "%d is not a port", *port)
	}
	if edit.DocumentLayouts != nil {
		for format, layout := range *edit.DocumentLayouts {
			if !slices.Contains(documentLayouts, layout) {
				return core.Errorf(core.ErrInvalid, "%q is not a layout for %s documents: use %s", layout, format, strings.Join(documentLayouts, ", "))
			}
		}
	}
	return nil
}
