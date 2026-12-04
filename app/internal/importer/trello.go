// Package importer turns what other tools export (a Trello board, a Trello
// card) into a vault's projects and cards, and a project into a document
// that can be kept outside the vault. It writes through internal/repo and
// knows nothing of the index, the event feed or the activity log: those
// are the service layer's to bring up to date afterwards.
package importer

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// ---- Trello's JSON, the part that is read ------------------------------------

// Board is a Trello board export ("Print, export and share" → "Export as
// JSON"), with its checklists by id.
type Board struct {
	Name       string
	Desc       string
	Lists      []List
	Cards      []Card
	Labels     []Label
	Actions    []Action
	Members    []Member
	Checklists map[string]Checklist
}

// SingleCard is a Trello card export (a card's "Share" → "Export JSON"):
// the card, with its labels, checklists and recent history.
type SingleCard struct {
	Card       Card
	Labels     []Label
	Actions    []Action
	Checklists map[string]Checklist
}

// List is a Trello list: a category.
type List struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Closed bool    `json:"closed"`
	Pos    float64 `json:"pos"`
}

// Label is a Trello label: a tag.
type Label struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// Member is someone on a Trello board.
type Member struct {
	ID       string `json:"id"`
	FullName string `json:"fullName"`
	Username string `json:"username"`
}

// CheckItem is one item of a Trello checklist.
type CheckItem struct {
	Name  string  `json:"name"`
	State string  `json:"state"` // "complete" or "incomplete"
	Pos   float64 `json:"pos"`
}

// Checklist is a checklist on a Trello card.
type Checklist struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	CheckItems []CheckItem `json:"checkItems"`
	Pos        float64     `json:"pos"`
}

// Attachment is a file Trello holds for a card (an upload), or a link.
type Attachment struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	MimeType string `json:"mimeType"`
	IsUpload bool   `json:"isUpload"`
}

// Card is a Trello card.
type Card struct {
	ID               string       `json:"id"`
	Name             string       `json:"name"`
	Desc             string       `json:"desc"`
	Closed           bool         `json:"closed"`
	IDList           string       `json:"idList"`
	IDLabels         []string     `json:"idLabels"`
	IDChecklists     []string     `json:"idChecklists"`
	IDMembers        []string     `json:"idMembers"`
	Due              *time.Time   `json:"due"`
	DateLastActivity *time.Time   `json:"dateLastActivity"`
	Pos              float64      `json:"pos"`
	Attachments      []Attachment `json:"attachments"`
}

// Action is one entry of a card's history. Comments are read from it
// and, for a card export that lists no attachments, the attachments
// added and deleted.
type Action struct {
	Type          string    `json:"type"`
	Date          time.Time `json:"date"`
	MemberCreator struct {
		FullName string `json:"fullName"`
		Username string `json:"username"`
	} `json:"memberCreator"`
	Data struct {
		Text string `json:"text"`
		Card struct {
			ID string `json:"id"`
		} `json:"card"`
		Attachment struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"attachment"`
	} `json:"data"`
}

// The action types that are read.
const (
	actionComment          = "commentCard"
	actionAttachmentAdd    = "addAttachmentToCard"
	actionAttachmentDelete = "deleteAttachmentFromCard"
)

// ---- telling the two files apart ---------------------------------------------

// The refusals of a file that is not what was asked for. Each says where
// the file does go.
var (
	ErrNotJSON     = core.Errorf(core.ErrInvalid, "that file isn't valid JSON")
	ErrCardExport  = core.Errorf(core.ErrInvalid, "that's a single Trello card, not a board: import it with the Import card button at the foot of a category")
	ErrBoardExport = core.Errorf(core.ErrInvalid, "that's a Trello board, not a single card: import it with Import from Trello on a stream")
	ErrNotBoard    = core.Errorf(core.ErrInvalid, "that isn't a Trello board export: it has no board name")
	ErrNotCard     = core.Errorf(core.ErrInvalid, "that isn't a Trello card export: it has no card, board or list id")
)

// exportFile is either export as it is on the wire. A board has lists
// and cards; a card has its own fields at the top, and the ids of the
// board and list it came from.
type exportFile struct {
	Card
	IDBoard    string          `json:"idBoard"`
	Lists      []List          `json:"lists"`
	Cards      json.RawMessage `json:"cards"`
	Labels     []Label         `json:"labels"`
	Checklists []Checklist     `json:"checklists"`
	Actions    []Action        `json:"actions"`
	Members    []Member        `json:"members"`
}

func decode(data []byte) (*exportFile, error) {
	var file exportFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, ErrNotJSON
	}
	return &file, nil
}

// hasCards is true for a board, even one with no cards in it.
func (f *exportFile) hasCards() bool {
	return len(f.Cards) > 0 && string(f.Cards) != "null"
}

func (f *exportFile) checklistsByID() map[string]Checklist {
	byID := make(map[string]Checklist, len(f.Checklists))
	for _, checklist := range f.Checklists {
		byID[checklist.ID] = checklist
	}
	return byID
}

// ParseBoard reads a Trello board export. A card export is refused with
// ErrCardExport.
func ParseBoard(data []byte) (*Board, error) {
	file, err := decode(data)
	if err != nil {
		return nil, err
	}
	if file.IDList != "" && len(file.Lists) == 0 && !file.hasCards() {
		return nil, ErrCardExport
	}
	if strings.TrimSpace(file.Name) == "" {
		return nil, ErrNotBoard
	}
	var cards []Card
	if file.hasCards() {
		if err := json.Unmarshal(file.Cards, &cards); err != nil {
			return nil, ErrNotBoard
		}
	}
	return &Board{
		Name:       file.Name,
		Desc:       file.Desc,
		Lists:      file.Lists,
		Cards:      cards,
		Labels:     file.Labels,
		Actions:    file.Actions,
		Members:    file.Members,
		Checklists: file.checklistsByID(),
	}, nil
}

// ParseCard reads a Trello card export. A board export is refused with
// ErrBoardExport.
func ParseCard(data []byte) (*SingleCard, error) {
	file, err := decode(data)
	if err != nil {
		return nil, err
	}
	if file.hasCards() || len(file.Lists) > 0 {
		return nil, ErrBoardExport
	}
	if file.ID == "" || file.IDBoard == "" || file.IDList == "" {
		return nil, ErrNotCard
	}
	card := file.Card
	// An export that doesn't say which checklists are the card's means
	// all of them.
	if len(card.IDChecklists) == 0 {
		for _, checklist := range file.Checklists {
			card.IDChecklists = append(card.IDChecklists, checklist.ID)
		}
	}
	return &SingleCard{Card: card, Labels: file.Labels, Actions: file.Actions, Checklists: file.checklistsByID()}, nil
}

// ---- labels -------------------------------------------------------------------

// labelColors is Trello's label palette in the vault's tag colours.
// Trello's shades ("green_dark", "sky_light") take their base colour's.
var labelColors = map[string]string{
	"green":  "#61bd4f",
	"yellow": "#f2d600",
	"orange": "#ff9f1a",
	"red":    "#eb5a46",
	"purple": "#c377e0",
	"blue":   "#0079bf",
	"sky":    "#00c2e0",
	"lime":   "#51e898",
	"pink":   "#ff78cb",
	"black":  "#344563",
}

// fallbackLabelColor is the colour of a label whose Trello colour is
// none of the palette's, or that has none.
const fallbackLabelColor = "#b3bac5"

// tagColor is the tag colour a Trello label colour becomes.
func tagColor(trelloColor string) string {
	name := strings.ToLower(strings.TrimSpace(trelloColor))
	name = strings.TrimSuffix(strings.TrimSuffix(name, "_dark"), "_light")
	if color, ok := labelColors[name]; ok {
		return color
	}
	return fallbackLabelColor
}

// tagName is the tag a label becomes: its name, or its colour when it
// has no name, so a label that is only a colour is still seen. A label
// with neither is "".
func tagName(label Label) string {
	if name := clean(label.Name); name != "" {
		return name
	}
	return clean(label.Color)
}
