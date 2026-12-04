package blockvalue

import (
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// slideContentTypeFields lists the allowed field keys per built-in content
// type, mirroring shared/slideContentTypes.ts, so AI-authored slides keep only
// recognised fields. An unknown content type passes its values through as-is.
var slideContentTypeFields = map[string][]string{
	"title":       {"title", "subtitle"},
	"statement":   {"statement"},
	"quote":       {"quote", "author"},
	"image":       {"image", "caption"},
	"video":       {"video", "caption"},
	"lower_third": {"name", "subtitle"},
	"post":        {"author", "handle", "avatar", "text", "media", "video", "date", "url", "platform"},
}

// coerceSlideDeck normalises an AI/MCP-authored slide_deck value into the
// {slides:[{id,contentTypeId,values,...}]} shape the frontend expects.
// Accepts the full object, a bare array of slides, or bare strings (each
// becomes a title slide), and stamps a stable id on any slide missing one.
// A supplied currentIndex is dropped: live presentation position is block
// live state (SetBlockLiveState), not persisted card content.
func coerceSlideDeck(val any) map[string]any {
	var rawSlides []any
	var theme any
	switch v := val.(type) {
	case map[string]any:
		rawSlides, _ = v["slides"].([]any)
		theme = v["theme"]
	case []any:
		rawSlides = v
	}
	slides := make([]map[string]any, 0, len(rawSlides))
	for _, item := range rawSlides {
		m, ok := item.(map[string]any)
		if !ok {
			// A bare string becomes a title slide carrying that text.
			s, isStr := item.(string)
			if !isStr || strings.TrimSpace(s) == "" {
				continue
			}
			m = map[string]any{"contentTypeId": "title", "values": map[string]any{"title": s}}
		}
		slides = append(slides, coerceSlide(m))
	}
	out := map[string]any{"slides": slides}
	if t, ok := theme.(map[string]any); ok {
		out["theme"] = t
	}
	return out
}

// coerceSlide normalises one slide map: stable id, a content type (default
// "title"), a string→string values map filtered to the content type's known
// fields, and pass-through of the optional reference/meta fields.
func coerceSlide(m map[string]any) map[string]any {
	id, _ := m["id"].(string)
	if strings.TrimSpace(id) == "" {
		id = fmt.Sprintf("sld-%s", uuid.New().String()[:8])
	}
	contentTypeID, _ := m["contentTypeId"].(string)
	contentTypeID = strings.TrimSpace(contentTypeID)
	if contentTypeID == "" {
		contentTypeID = "title"
	}
	values := map[string]any{}
	if rawVals, ok := m["values"].(map[string]any); ok {
		allowed := slideContentTypeFields[contentTypeID]
		for k, v := range rawVals {
			if allowed != nil && !slices.Contains(allowed, k) {
				continue
			}
			if s, ok := v.(string); ok {
				values[k] = s
			}
		}
	}
	slide := map[string]any{
		"id":            id,
		"contentTypeId": contentTypeID,
		"values":        values,
	}
	for _, k := range []string{"templateId", "cardId", "title", "notes", "thumbnail", "overflow"} {
		if s, ok := m[k].(string); ok && strings.TrimSpace(s) != "" {
			slide[k] = s
		}
	}
	if raw, ok := m["bindings"].(map[string]any); ok {
		bindings := map[string]any{}
		for k, v := range raw {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				bindings[k] = s
			}
		}
		if len(bindings) > 0 {
			slide["bindings"] = bindings
		}
	}
	if d := int(coerceNumber(m["durationSec"])); d > 0 {
		slide["durationSec"] = d
	}
	return slide
}
