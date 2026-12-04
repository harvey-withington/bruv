package app

import (
	"log/slog"
	"slices"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
)

// A vault's own preferences: how it captures, and how its slides pick a
// template. They are files in the vault (capture_prefs.json,
// template_prefs.json), not settings of the machine, because every
// device that captures into a vault, or presents from it, must agree.

// TopicRepoPrefsChanged: one of the vault's own preferences changed.
// Reload the one named.
const TopicRepoPrefsChanged = "repoprefs.changed"

// RepoPrefsKind names one group of a vault's preferences.
type RepoPrefsKind string

const (
	RepoPrefsCapture        RepoPrefsKind = "capture"
	RepoPrefsSlideTemplates RepoPrefsKind = "slide_templates"
)

// RepoPrefsChanged is TopicRepoPrefsChanged's payload: which group
// changed.
type RepoPrefsChanged struct {
	Kind RepoPrefsKind `json:"kind"`
}

// The most a vault's preferences may hold, so a client can't fill the
// file.
const (
	maxSlideTemplatePrefs = 200
	maxTemplateIDLength   = 100
	maxURLHintLength      = 500
	maxCaptureMB          = 100_000
	maxGalleryCount       = 1000
)

// GetCapturePrefs returns how the vault captures by default: what it
// does with videos and pictures, and when it asks first. A vault that
// has never set them gets BRUV's defaults.
func (a *RepoAPI) GetCapturePrefs() (repo.CapturePrefs, error) {
	return a.v.repo.GetCapturePrefs()
}

// UpdateCapturePrefs replaces the vault's capture preferences. A mode
// left empty goes back to its default.
func (a *RepoAPI) UpdateCapturePrefs(prefs repo.CapturePrefs) (repo.CapturePrefs, error) {
	if err := checkCapturePrefs(prefs); err != nil {
		return repo.CapturePrefs{}, err
	}
	if err := a.v.repo.SaveCapturePrefs(prefs); err != nil {
		return repo.CapturePrefs{}, err
	}
	a.v.hub.Publish(TopicRepoPrefsChanged, RepoPrefsChanged{Kind: RepoPrefsCapture})
	return a.v.repo.GetCapturePrefs()
}

func checkCapturePrefs(prefs repo.CapturePrefs) error {
	oneOf := func(what, value string, allowed ...string) error {
		if value == "" || slices.Contains(allowed, value) {
			return nil
		}
		return core.Errorf(core.ErrInvalid, "%s can be %s, not %q", what, strings.Join(allowed, ", "), value)
	}
	if err := oneOf("what to do with a video", prefs.VideoMode,
		repo.VideoModeFit, repo.VideoModeBest, repo.VideoModeSmallest, repo.VideoModeLink, repo.VideoModeSkip); err != nil {
		return err
	}
	if err := oneOf("what to do with pictures", prefs.ImageMode,
		repo.ImageModeAll, repo.ImageModeFirst, repo.ImageModeLink, repo.ImageModeSkip); err != nil {
		return err
	}
	if err := oneOf("when to ask", prefs.AskMode, repo.AskAlways, repo.AskTriggers, repo.AskNever); err != nil {
		return err
	}
	switch {
	case prefs.VideoBudgetMB < 0 || prefs.VideoBudgetMB > maxCaptureMB:
		return core.Errorf(core.ErrInvalid, "the video budget is a number of MB from 1 to %d", maxCaptureMB)
	case prefs.Triggers.VideoOverMB < 0 || prefs.Triggers.VideoOverMB > maxCaptureMB:
		return core.Errorf(core.ErrInvalid, "the video size to ask at is a number of MB up to %d, or 0 for never", maxCaptureMB)
	case prefs.Triggers.GalleryOverCount < 0 || prefs.Triggers.GalleryOverCount > maxGalleryCount:
		return core.Errorf(core.ErrInvalid, "the gallery size to ask at is a number of pictures up to %d, or 0 for never", maxGalleryCount)
	}
	return nil
}

// capturePrefs is the vault's capture preferences, or the defaults when
// they can't be read: a capture never fails over its preferences.
func (a *RepoAPI) capturePrefs() repo.CapturePrefs {
	prefs, err := a.v.repo.GetCapturePrefs()
	if err != nil {
		slog.Warn("capture: couldn't read the capture preferences; using the defaults", "err", err)
		return repo.DefaultCapturePrefs()
	}
	return prefs
}

// GetSlideTemplatePrefs returns how the vault's slides pick a template
// when left on Auto: the order templates are tried in, and for any
// template the pattern of the URLs it is for.
func (a *RepoAPI) GetSlideTemplatePrefs() (repo.TemplatePrefs, error) {
	return a.v.repo.GetTemplatePrefs()
}

// UpdateSlideTemplatePrefs replaces the vault's slide template
// preferences. A URL pattern is kept as it is given: it is the
// renderers' regular expression, and one they can't read falls back to
// the template's own.
func (a *RepoAPI) UpdateSlideTemplatePrefs(prefs repo.TemplatePrefs) (repo.TemplatePrefs, error) {
	if err := checkSlideTemplatePrefs(prefs); err != nil {
		return repo.TemplatePrefs{}, err
	}
	if err := a.v.repo.SaveTemplatePrefs(prefs); err != nil {
		return repo.TemplatePrefs{}, err
	}
	a.v.hub.Publish(TopicRepoPrefsChanged, RepoPrefsChanged{Kind: RepoPrefsSlideTemplates})
	return prefs, nil
}

func checkSlideTemplatePrefs(prefs repo.TemplatePrefs) error {
	if len(prefs.Order) > maxSlideTemplatePrefs || len(prefs.URLOverrides) > maxSlideTemplatePrefs {
		return core.Errorf(core.ErrInvalid, "slide template preferences can name at most %d templates", maxSlideTemplatePrefs)
	}
	badID := func(id string) bool { return strings.TrimSpace(id) == "" || len(id) > maxTemplateIDLength }
	if slices.ContainsFunc(prefs.Order, badID) {
		return core.Errorf(core.ErrInvalid, "the template order names a template that can't exist")
	}
	for id, pattern := range prefs.URLOverrides {
		if badID(id) {
			return core.Errorf(core.ErrInvalid, "a URL pattern is for a template that can't exist")
		}
		if len(pattern) > maxURLHintLength {
			return core.Errorf(core.ErrInvalid, "the URL pattern for %s can be at most %d characters", id, maxURLHintLength)
		}
	}
	return nil
}
