// Package slides holds what the backend knows about slide decks: the
// fields each kind of slide has, how a slide is added to a deck, the
// state of a deck that is being presented, and how a deck is made ready
// for the output page. A deck is the value of a card's slide_deck block;
// how slides look (templates, layouts, animations) is the renderers'
// business.
package slides

// FieldType says what a slide field holds, which decides how a card's
// block is read into it.
type FieldType string

const (
	FieldText     FieldType = "text"
	FieldLongText FieldType = "longtext"
	FieldImage    FieldType = "image"
	FieldVideo    FieldType = "video"
)

// field is one field of a content type.
type field struct {
	key string
	typ FieldType
}

// contentTypes are the built-in kinds of slide and their fields, in the
// order a form shows them. The frontend's renderers and the output page
// (remote/present.html) know the same list.
var contentTypes = map[string][]field{
	"title":       {{"title", FieldText}, {"subtitle", FieldText}},
	"statement":   {{"statement", FieldLongText}},
	"quote":       {{"quote", FieldLongText}, {"author", FieldText}},
	"image":       {{"image", FieldImage}, {"caption", FieldText}},
	"video":       {{"video", FieldVideo}, {"caption", FieldText}},
	"lower_third": {{"name", FieldText}, {"subtitle", FieldText}},
	"post": {
		{"author", FieldText}, {"handle", FieldText}, {"avatar", FieldImage}, {"text", FieldLongText},
		{"media", FieldImage}, {"video", FieldVideo}, {"date", FieldText}, {"url", FieldText}, {"platform", FieldText},
	},
}

// PostContentType is the kind of slide a captured post becomes.
const PostContentType = "post"

// Fields is the field keys of a content type, or nil for one the backend
// doesn't know (its values are then passed through as they are).
func Fields(contentType string) []string {
	fields, ok := contentTypes[contentType]
	if !ok {
		return nil
	}
	keys := make([]string, len(fields))
	for i, f := range fields {
		keys[i] = f.key
	}
	return keys
}

// fieldType is the type of a content type's field; text for a field or
// content type the backend doesn't know.
func fieldType(contentType, key string) FieldType {
	for _, f := range contentTypes[contentType] {
		if f.key == key {
			return f.typ
		}
	}
	return FieldText
}
