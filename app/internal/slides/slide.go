package slides

// Slide is one slide of a deck, as a client adds it. The names are the
// stored deck's own (camelCase): the deck is a block value that BRUV 1.0
// vaults and the clipper extension already hold in this shape.
type Slide struct {
	// ID is stamped when empty.
	ID string `json:"id,omitempty"`
	// ContentTypeID names the kind of slide; "title" when empty.
	ContentTypeID string `json:"contentTypeId"`
	// TemplateID names how it looks; "auto" lets the renderer pick from
	// the slide's url.
	TemplateID string `json:"templateId,omitempty"`
	// CardID is the card the bindings read from.
	CardID string `json:"cardId,omitempty"`
	// Values are the slide's own field values, by field key.
	Values map[string]string `json:"values"`
	// Bindings name, by field key, the block of CardID a field shows. A
	// bound field follows the card; its own value is the fallback.
	Bindings    map[string]string `json:"bindings,omitempty"`
	Title       string            `json:"title,omitempty"`
	DurationSec int               `json:"durationSec,omitempty"`
	Notes       string            `json:"notes,omitempty"`
	Thumbnail   string            `json:"thumbnail,omitempty"`
	// Overflow is "fit" (shrink to fit, the default) or "scroll".
	Overflow string `json:"overflow,omitempty"`
}

// asValue is the slide as a deck value holds it, before coercion.
func (s Slide) asValue() map[string]any {
	out := map[string]any{"contentTypeId": s.ContentTypeID, "values": stringMap(s.Values)}
	for key, value := range map[string]string{
		"id": s.ID, "templateId": s.TemplateID, "cardId": s.CardID, "title": s.Title,
		"notes": s.Notes, "thumbnail": s.Thumbnail, "overflow": s.Overflow,
	} {
		if value != "" {
			out[key] = value
		}
	}
	if len(s.Bindings) > 0 {
		out["bindings"] = stringMap(s.Bindings)
	}
	if s.DurationSec > 0 {
		out["durationSec"] = float64(s.DurationSec)
	}
	return out
}

func stringMap(in map[string]string) map[string]any {
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

// Append is the deck value with one more slide at the end. The deck's
// theme and its slides are kept as they are; anything else the value
// held is dropped, as the deck's coercion would drop it. The result still
// needs that coercion (blockvalue), which stamps the new slide's id.
func Append(deck any, slide Slide) map[string]any {
	var slides []any
	next := map[string]any{}
	if current, ok := deck.(map[string]any); ok {
		slides, _ = current["slides"].([]any)
		if theme, ok := current["theme"]; ok && theme != nil {
			next["theme"] = theme
		}
	}
	next["slides"] = append(append(make([]any, 0, len(slides)+1), slides...), slide.asValue())
	return next
}
