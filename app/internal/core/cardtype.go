package core

// UserCardType is a card type created by the user.
type UserCardType struct {
	ID          string `json:"id"` // auto-slugged from label, immutable after create
	Label       string `json:"label"`
	Color       string `json:"color"`          // hex, e.g. "#6366f1"
	Icon        string `json:"icon,omitempty"` // lucide icon name, e.g. "rocket"
	Description string `json:"description"`
	AIHint      string `json:"ai_hint,omitempty"`
	TemplateID  string `json:"template_id,omitempty"` // references CardTemplate.ID
}

// CardTemplate is a reusable block layout shared across card types.
type CardTemplate struct {
	ID     string  `json:"id"` // uuid
	Name   string  `json:"name"`
	Blocks []Block `json:"blocks"`
}

// BuiltinOverride stores user customisations for a built-in card type.
type BuiltinOverride struct {
	Color      string `json:"color,omitempty"`
	Icon       string `json:"icon,omitempty"` // lucide icon name; empty keeps the default
	TemplateID string `json:"template_id,omitempty"`
}

// UserTypeStore is the on-disk root for .bruv/card_types.json: the repo's
// own card types, its templates, and its customisations of built-in types.
type UserTypeStore struct {
	Seeded                 bool                       `json:"seeded"`
	StarterTemplatesSeeded bool                       `json:"starter_templates_seeded,omitempty"`
	Types                  []UserCardType             `json:"types"`
	Templates              []CardTemplate             `json:"templates"`
	BuiltinOverrides       map[string]BuiltinOverride `json:"builtin_overrides,omitempty"`
}

// CardTypeInfo is a card type as a client lists it: a built-in type with
// the repo's overrides applied, or one of the repo's own.
type CardTypeInfo struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Color       string `json:"color"`
	Icon        string `json:"icon,omitempty"`
	Description string `json:"description"`
	AIHint      string `json:"ai_hint,omitempty"`
	TemplateID  string `json:"template_id,omitempty"`
	Builtin     bool   `json:"builtin"`
}

// CardTypesFormat is the Format of every card types export.
const CardTypesFormat = "bruv-card-types"

// CardTypesExport is the portable document a repo's card types are
// exported as and imported from.
type CardTypesExport struct {
	Format           string                     `json:"format"`
	Version          int                        `json:"version"`
	Types            []UserCardType             `json:"types"`
	Templates        []CardTemplate             `json:"templates"`
	BuiltinOverrides map[string]BuiltinOverride `json:"builtin_overrides,omitempty"`
}

// CardTypesImportMode says what an import does with what the repo
// already has.
type CardTypesImportMode string

const (
	// ImportReplace swaps the repo's types and templates for the import's.
	ImportReplace CardTypesImportMode = "replace"
	// ImportMerge adds what the repo lacks and skips what it has.
	ImportMerge CardTypesImportMode = "merge"
	// ImportMergeOverwrite adds what the repo lacks and overwrites what
	// it has.
	ImportMergeOverwrite CardTypesImportMode = "merge_overwrite"
)

// CardTypesImportResult reports what an import actually did.
type CardTypesImportResult struct {
	TypesAdded           int `json:"types_added"`
	TypesOverwritten     int `json:"types_overwritten"`
	TypesSkipped         int `json:"types_skipped"`
	TemplatesAdded       int `json:"templates_added"`
	TemplatesOverwritten int `json:"templates_overwritten"`
	TemplatesSkipped     int `json:"templates_skipped"`
}
