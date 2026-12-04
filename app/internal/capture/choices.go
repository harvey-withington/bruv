package capture

import (
	"fmt"

	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
)

// What is taken of a clip's media is the user's decision, not BRUV's:
// the vault's capture preferences say what happens by default, and a
// capture dialog can say otherwise for one capture.

// Choices are the user's decisions for one capture. An empty field means
// "what the vault's preferences say".
type Choices struct {
	// VideoVariantID picks one of the video's variants.
	VideoVariantID string
	// VideoMode is one of repo's VideoMode values.
	VideoMode string
	// ImageMode is one of repo's ImageMode values.
	ImageMode string
}

const (
	noteVideoLinkedByChoice = "Video linked to the platform rather than stored (your capture setting): it will stop working if the platform removes it."
	noteVideoNotStored      = "Video couldn't be stored in the card, so it's linked to the platform: it will stop working if the platform removes it."
)

// Apply rewrites the clip's media to what the choices, and the
// preferences behind them, ask for. It is done before anything is
// downloaded: that is the point of asking first.
func Apply(clip *Clip, choices Choices, prefs repo.CapturePrefs) {
	videoMode := choices.VideoMode
	switch {
	case videoMode != "":
	case choices.VideoVariantID != "":
		// Picking a variant is asking for it to be stored, whatever the
		// vault does by default.
		videoMode = repo.VideoModeFit
	default:
		videoMode = prefs.VideoMode
	}
	imageMode := choices.ImageMode
	if imageMode == "" {
		imageMode = prefs.ImageMode
	}

	kept := make([]ClipMedia, 0, len(clip.Media))
	images := 0
	for _, m := range clip.Media {
		switch m.Kind {
		case MediaVideo:
			switch videoMode {
			case repo.VideoModeSkip:
				continue
			case repo.VideoModeLink:
				m.LinkOnly, m.Note = true, noteVideoLinkedByChoice
			default:
				if len(m.Variants) > 0 {
					// The mode may be this capture's own ("best" for once).
					picking := prefs
					picking.VideoMode = videoMode
					m = pickVariant(m, choices.VideoVariantID, picking)
				}
			}
		case MediaImage:
			switch imageMode {
			case repo.ImageModeSkip:
				continue
			case repo.ImageModeFirst:
				if images >= 1 {
					continue
				}
			case repo.ImageModeLink:
				m.LinkOnly = true
			}
			images++
		}
		kept = append(kept, m)
	}
	clip.Media = kept
}

// pickVariant settles which of a video's variants is taken: the one
// asked for by id, else the one the preferences pick. A variant asked
// for is stored however large (whoever picked 3.5 GB meant it). When the
// preferences pick none (nothing fits the budget) the smallest is kept
// as a link, with a note saying why.
func pickVariant(m ClipMedia, explicitID string, prefs repo.CapturePrefs) ClipMedia {
	for _, id := range []string{explicitID, DefaultVariantID(m, prefs)} {
		if id == "" {
			continue
		}
		for _, v := range m.Variants {
			if v.ID == id {
				m.URL, m.EstBytes = v.URL, v.EstBytes
				m.LinkOnly, m.Note = false, ""
				return m
			}
		}
	}
	smallest := m.Variants[0] // cheapest first
	m.URL, m.EstBytes, m.LinkOnly = smallest.URL, smallest.EstBytes, true
	m.Note = fmt.Sprintf("Video is ~%d MB even at its lowest quality, over your %d MB capture budget, so it's linked to the platform rather than stored in the card: it will stop working if the platform removes it.",
		smallest.EstBytes>>20, prefs.VideoBudgetMB)
	return m
}

// DefaultVariantID is the variant of a video the preferences would take:
// what a capture dialog has selected when it opens. It is "" when they
// would store none (link, skip, or nothing fits the budget).
func DefaultVariantID(m ClipMedia, prefs repo.CapturePrefs) string {
	if len(m.Variants) == 0 {
		return ""
	}
	switch prefs.VideoMode {
	case repo.VideoModeBest:
		return m.Variants[len(m.Variants)-1].ID
	case repo.VideoModeSmallest:
		return m.Variants[0].ID
	case repo.VideoModeLink, repo.VideoModeSkip:
		return ""
	}
	// Fit: the richest within the budget. A size that isn't known counts
	// as fitting; the download's own cap is what stops it.
	budget := int64(prefs.VideoBudgetMB) << 20
	for i := len(m.Variants) - 1; i >= 0; i-- {
		if size := m.Variants[i].EstBytes; size == 0 || size <= budget {
			return m.Variants[i].ID
		}
	}
	return ""
}
