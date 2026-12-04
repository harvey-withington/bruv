package importer

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
)

// fixtureBoard is a small Trello board export with what the importer has
// to cope with: lists out of order, one of them closed and one with a
// name no folder can be made of; a closed card; labels that share a
// name, have no name, or a shade for a colour; checklists listed in the
// order they were made rather than shown; an upload, a link and a
// picture; comments newest first.
const fixtureBoard = `{
  "id": "5f0000000000000000000001",
  "name": "Demo Board",
  "desc": "  A board to import.  ",
  "labels": [
    {"id": "lbl-red", "name": "Bug", "color": "red"},
    {"id": "lbl-blue", "name": "", "color": "blue"},
    {"id": "lbl-dup", "name": "bug", "color": "green"},
    {"id": "lbl-shade", "name": "Later", "color": "sky_dark"},
    {"id": "lbl-plain", "name": "Plain", "color": null},
    {"id": "lbl-nothing", "name": "", "color": null}
  ],
  "lists": [
    {"id": "list-done", "name": "Done", "closed": true, "pos": 3000},
    {"id": "list-doing", "name": "進行中", "closed": false, "pos": 2000},
    {"id": "list-todo", "name": "To Do", "closed": false, "pos": 1000}
  ],
  "cards": [
    {
      "id": "507f1f77bcf86cd799439011",
      "name": "First card",
      "desc": "This is the description.\n",
      "closed": false,
      "idList": "list-todo",
      "idLabels": ["lbl-red", "lbl-dup", "lbl-gone"],
      "idChecklists": ["chk-2", "chk-1"],
      "idMembers": ["m-1"],
      "due": "2026-05-01T09:00:00.000Z",
      "dateLastActivity": "2026-04-12T08:00:00.000Z",
      "pos": 1000,
      "attachments": [
        {"id": "att-1", "name": "diagram", "url": "https://trello.com/1/cards/507f1f77bcf86cd799439011/attachments/att-1/download/diagram.png", "mimeType": "image/png", "isUpload": true},
        {"id": "att-2", "name": "Spec", "url": "https://example.com/spec.pdf", "isUpload": false},
        {"id": "att-3", "name": "Sketch", "url": "https://example.com/sketch.png", "isUpload": false}
      ]
    },
    {"id": "507f1f77bcf86cd799439022", "name": "Second card", "closed": false, "idList": "list-doing", "idLabels": ["lbl-blue"], "pos": 1000},
    {"id": "507f1f77bcf86cd799439033", "name": "Archived card", "closed": true, "idList": "list-todo", "pos": 2000},
    {"id": "507f1f77bcf86cd799439044", "name": "Zeroth card", "closed": false, "idList": "list-todo", "pos": 500},
    {"id": "507f1f77bcf86cd799439055", "name": "Old card", "closed": false, "idList": "list-done", "pos": 1},
    {"id": "507f1f77bcf86cd799439066", "name": "Lost card", "closed": false, "idList": "list-not-in-the-export", "pos": 1}
  ],
  "checklists": [
    {"id": "chk-1", "name": "Subtasks", "pos": 100, "checkItems": [
      {"id": "ci-2", "name": "Build it", "state": "incomplete", "pos": 2000},
      {"id": "ci-1", "name": "Sketch it", "state": "complete", "pos": 1000}
    ]},
    {"id": "chk-2", "name": "", "pos": 200, "checkItems": [
      {"id": "ci-3", "name": "Ship it", "state": "incomplete", "pos": 1}
    ]}
  ],
  "actions": [
    {"id": "a4", "type": "updateCard", "date": "2026-04-11T00:00:00.000Z",
     "data": {"card": {"id": "507f1f77bcf86cd799439022"}}},
    {"id": "a3", "type": "commentCard", "date": "2026-04-10T12:34:56.000Z",
     "memberCreator": {"fullName": "Harvey", "username": "harvey"},
     "data": {"text": "The later comment.", "card": {"id": "507f1f77bcf86cd799439011"}}},
    {"id": "a2", "type": "commentCard", "date": "2026-04-09T10:00:00.000Z",
     "memberCreator": {"fullName": "", "username": "sam"},
     "data": {"text": "The earlier comment.", "card": {"id": "507f1f77bcf86cd799439011"}}},
    {"id": "a1", "type": "commentCard", "date": "2026-04-08T10:00:00.000Z",
     "data": {"text": "   ", "card": {"id": "507f1f77bcf86cd799439011"}}}
  ],
  "members": [{"id": "m-1", "fullName": "Harvey", "username": "harvey"}]
}`

// fixtureCard is a single-card export as Trello's card menu makes it: no
// attachments list (they are only in the history, one of them deleted
// since), labels and checklists inside, a comment.
const fixtureCard = `{
  "id": "69b1160f42548362c382874c",
  "idBoard": "6911465e5a0ee615e42a65ac",
  "idList": "680c8ca98d24e6e53f22b803",
  "name": "Trip Planning",
  "desc": "Pack light.",
  "closed": false,
  "due": null,
  "idChecklists": ["chk-bag", "chk-leave"],
  "labels": [
    {"id": "lbl-1", "name": "Type: Trip", "color": "purple"},
    {"id": "lbl-2", "name": "", "color": "green"}
  ],
  "checklists": [
    {"id": "chk-bag", "name": "Packing", "pos": 33248, "checkItems": [
      {"id": "ci-2", "name": "Pens", "state": "complete", "pos": 2760},
      {"id": "ci-1", "name": "Passport", "state": "complete", "pos": 2048}
    ]},
    {"id": "chk-leave", "name": "Before leaving", "pos": 320, "checkItems": [
      {"id": "ci-3", "name": "SIM card", "state": "incomplete", "pos": 1}
    ]}
  ],
  "actions": [
    {"id": "a4", "type": "commentCard", "date": "2026-03-30T05:18:30.919Z",
     "memberCreator": {"fullName": "Harv", "username": "harv"},
     "data": {"text": "Flight moved.", "card": {"id": "69b1160f42548362c382874c"}}},
    {"id": "a3", "type": "deleteAttachmentFromCard", "date": "2026-03-23T19:11:29.006Z",
     "data": {"attachment": {"id": "att-lease", "name": "Lease"}, "card": {"id": "69b1160f42548362c382874c"}}},
    {"id": "a2", "type": "addAttachmentToCard", "date": "2026-03-14T16:01:08.061Z",
     "data": {"attachment": {"id": "att-pdf", "name": "booking.pdf",
       "url": "https://trello.com/1/cards/69b1160f42548362c382874c/attachments/att-pdf/download/booking.pdf"},
       "card": {"id": "69b1160f42548362c382874c"}}},
    {"id": "a1", "type": "addAttachmentToCard", "date": "2026-03-11T13:52:04.911Z",
     "data": {"attachment": {"id": "att-lease", "name": "Lease",
       "url": "https://trello.com/1/cards/69b1160f42548362c382874c/attachments/att-lease/download/lease.jpg"},
       "card": {"id": "69b1160f42548362c382874c"}}}
  ]
}`

// The slugs of the brand and stream newVault makes.
const (
	testBrand  = "test-brand"
	testStream = "main"
)

// newVault is an empty vault with a brand and a stream to import into.
func newVault(t *testing.T) *repo.Repository {
	t.Helper()
	r, err := repo.Init(t.TempDir(), "Vault")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.CreateBrand("Test Brand"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.CreateStream(testBrand, "Main"); err != nil {
		t.Fatal(err)
	}
	return r
}

// newCategory makes a project with one category and returns the
// project's slug and the category's id.
func newCategory(t *testing.T, r *repo.Repository) (projectSlug, categoryID string) {
	t.Helper()
	project, err := r.CreateProject(testBrand, testStream, "Travel")
	if err != nil {
		t.Fatal(err)
	}
	category, err := r.CreateCategory(testBrand, testStream, project.Slug, "Trips", 0)
	if err != nil {
		t.Fatal(err)
	}
	return project.Slug, category.ID
}

// fakeTrello stands in for Trello: it answers every request itself, so a
// test never touches the network, and keeps what it was asked.
type fakeTrello struct {
	answer   func(*http.Request) *http.Response
	requests []*http.Request
}

func (f *fakeTrello) Do(req *http.Request) (*http.Response, error) {
	f.requests = append(f.requests, req)
	return f.answer(req), nil
}

// asked is the URLs the fake was asked for.
func (f *fakeTrello) asked() []string {
	urls := []string{}
	for _, req := range f.requests {
		urls = append(urls, req.URL.String())
	}
	return urls
}

// answering is a fake Trello that gives every request the same answer.
func answering(status int, contentType, body string) *fakeTrello {
	return &fakeTrello{answer: func(*http.Request) *http.Response { return response(status, contentType, body) }}
}

func response(status int, contentType, body string) *http.Response {
	rec := httptest.NewRecorder()
	if contentType != "" {
		rec.Header().Set("Content-Type", contentType)
	}
	rec.WriteHeader(status)
	rec.WriteString(body)
	return rec.Result()
}

// signedIn is access to a fake Trello with a key and a token.
func signedIn(trello *fakeTrello) Access {
	return Access{APIKey: "key", APIToken: "token", Client: trello}
}

func mustParseBoard(t *testing.T, data string) *Board {
	t.Helper()
	board, err := ParseBoard([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	return board
}

func mustParseCard(t *testing.T, data string) *SingleCard {
	t.Helper()
	single, err := ParseCard([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	return single
}

// layout is a project's categories by name, each with its cards' titles
// in order: "To Do: Zeroth card, First card".
func layout(t *testing.T, r *repo.Repository, projectSlug string) []string {
	t.Helper()
	categories, err := r.ListCategories(testBrand, testStream, projectSlug)
	if err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, category := range categories {
		pins, err := r.ListCardsInCategory(category.ID)
		if err != nil {
			t.Fatal(err)
		}
		line := category.Name + ":"
		for i, pin := range pins {
			card, err := r.GetCard(pin.CardID)
			if err != nil {
				t.Fatal(err)
			}
			if pin.Position != i {
				t.Errorf("%s: %q is at position %d, want %d", category.Name, card.Title, pin.Position, i)
			}
			if i > 0 {
				line += ","
			}
			line += " " + card.Title
		}
		out = append(out, line)
	}
	return out
}

// cardTitled finds a card of the vault by its title.
func cardTitled(t *testing.T, r *repo.Repository, title string) *core.Card {
	t.Helper()
	cards, err := r.ListCards()
	if err != nil {
		t.Fatal(err)
	}
	for i := range cards {
		if cards[i].Title == title {
			return &cards[i]
		}
	}
	t.Fatalf("no card titled %q", title)
	return nil
}

func blocksOfType(card *core.Card, blockType string) []core.Block {
	var out []core.Block
	for _, block := range card.Blocks {
		if block.Type == blockType {
			out = append(out, block)
		}
	}
	return out
}

func same(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: got %q, want %q", what, got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("%s: got %q, want %q", what, got, want)
		}
	}
}
