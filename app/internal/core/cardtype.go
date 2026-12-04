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
