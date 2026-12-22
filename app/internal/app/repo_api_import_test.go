package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/importer"
	"github.com/harvey-withington/bruv/app/internal/settings"
)

// trelloBoard is a small Trello board export: two open lists, a closed
// card, a label, a checklist, an uploaded file and a comment.
const trelloBoard = `{
  "name": "Launch",
  "desc": "Everything for the launch.",
  "labels": [{"id": "lbl-1", "name": "Urgent", "color": "red"}],
  "lists": [
    {"id": "list-b", "name": "Doing", "closed": false, "pos": 2},
    {"id": "list-a", "name": "Backlog", "closed": false, "pos": 1}
  ],
  "cards": [
    {"id": "507f1f77bcf86cd799439011", "name": "Book the venue", "desc": "Somewhere central.", "idList": "list-a", "pos": 2,
     "idLabels": ["lbl-1"], "idChecklists": ["chk-1"],
     "attachments": [{"id": "att-1", "name": "floorplan.pdf", "isUpload": true,
       "url": "https://trello.com/1/cards/507f1f77bcf86cd799439011/attachments/att-1/download/floorplan.pdf"}]},
    {"id": "507f1f77bcf86cd799439022", "name": "Write the invite", "idList": "list-a", "pos": 1},
    {"id": "507f1f77bcf86cd799439033", "name": "Print posters", "idList": "list-b", "pos": 1},
    {"id": "507f1f77bcf86cd799439044", "name": "Hire a band", "idList": "list-b", "pos": 2, "closed": true}
  ],
  "checklists": [{"id": "chk-1", "name": "Steps", "pos": 1, "checkItems": [
    {"name": "Call", "state": "complete", "pos": 1}, {"name": "Pay", "state": "incomplete", "pos": 2}]}],
  "actions": [{"type": "commentCard", "date": "2026-04-10T12:00:00.000Z", "memberCreator": {"fullName": "Harvey"},
    "data": {"text": "Ask about parking.", "card": {"id": "507f1f77bcf86cd799439011"}}}]
}`

// trelloCard is a single Trello card's export, its one attachment known
// only from its history.
const trelloCard = `{
  "id": "69b1160f42548362c382874c", "idBoard": "6911465e5a0ee615e42a65ac", "idList": "680c8ca98d24e6e53f22b803",
  "name": "Trip Planning", "desc": "Pack light.",
  "labels": [{"id": "lbl-1", "name": "Travel", "color": "purple"}],
  "checklists": [{"id": "chk-1", "name": "Packing", "pos": 1, "checkItems": [{"name": "Passport", "state": "complete", "pos": 1}]}],
  "actions": [
    {"type": "commentCard", "date": "2026-03-30T05:18:30.919Z", "memberCreator": {"fullName": "Harv"},
     "data": {"text": "Flight moved.", "card": {"id": "69b1160f42548362c382874c"}}},
    {"type": "addAttachmentToCard", "date": "2026-03-14T16:01:08.061Z",
     "data": {"attachment": {"id": "att-pdf", "name": "booking.pdf",
       "url": "https://trello.com/1/cards/69b1160f42548362c382874c/attachments/att-pdf/download/booking.pdf"},
       "card": {"id": "69b1160f42548362c382874c"}}}
  ]
}`

// fakeTrello stands in for Trello, so no test touches the network: it
// lists no attachments for a card, serves a few bytes for any download,
// and keeps the Authorization header of each request.
type fakeTrello struct {
	authorizations []string
}

func (f *fakeTrello) Do(req *http.Request) (*http.Response, error) {
	f.authorizations = append(f.authorizations, req.Header.Get("Authorization"))
	rec := httptest.NewRecorder()
	if strings.HasSuffix(req.URL.Path, "/attachments") {
		rec.WriteString(`[{"id": "att-pdf", "name": "booking.pdf", "isUpload": true, "url": "https://trello.com/1/cards/c/attachments/att-pdf/download/booking.pdf"}]`)
	} else {
		rec.WriteString("%PDF")
	}
	return rec.Result(), nil
}

// withTrello gives the fixture's service a fake Trello to ask.
func (f *fixture) withTrello() *fakeTrello {
	trello := &fakeTrello{}
	f.svc.trelloClient = trello
	return trello
}

func (f *fixture) saveTrelloCredentials(t *testing.T, key, token string) {
	t.Helper()
	must(f.svc.Server().UpdatePreferences(settings.PreferencesEdit{TrelloAPIKey: &key, TrelloAPIToken: &token}))(t)
}

func trelloAuth(key, token string) string {
	return `OAuth oauth_consumer_key="` + key + `", oauth_token="` + token + `"`
}

func TestTheAttachmentCapIsOne(t *testing.T) {
	if importer.MaxAttachmentBytes != MaxAttachmentBytes {
		t.Errorf("an import takes attachments up to %d bytes, an upload up to %d", importer.MaxAttachmentBytes, MaxAttachmentBytes)
	}
}

func TestCreateProjectFromTrello(t *testing.T) {
	f := newFixture(t)
	f.topics()
	result := must(f.api.CreateProjectFromTrello(f.stream, TrelloBoardImport{JSON: trelloBoard}))(t)
	wantNoNullLists(t, "CreateProjectFromTrello", result)

	want := TrelloImportResult{Project: result.Project, Categories: 3, Cards: 4, Tags: 1, Comments: 1, LinkedAttachments: 1, Archived: 1}
	if *result != want {
		t.Errorf("result = %+v, want %+v", *result, want)
	}
	if result.Project.Name != "Launch" || result.Project.Description != "Everything for the launch." || result.Project.StreamID != f.stream {
		t.Errorf("project = %+v", result.Project)
	}

	// Everyone is told of the new project, and that there are cards in it.
	topics := f.topics()
	for _, topic := range []string{TopicTreeChanged, TopicProjectChanged, TopicTagsChanged} {
		if !slices.Contains(topics, topic) {
			t.Errorf("topics = %v, want %s among them", topics, topic)
		}
	}

	// The tree has it, after the project that was there.
	projects := must(f.api.GetTree())(t).Brands[0].Streams[0].Projects
	if len(projects) != 2 || projects[1].ID != result.Project.ID {
		t.Fatalf("projects = %+v", projects)
	}

	// Its page shows the cards, each list's in order: the index knows them.
	view := must(f.api.GetProjectView(result.Project.ID))(t)
	layout := []string{}
	for _, category := range view.Categories {
		layout = append(layout, category.Name+": "+strings.Join(summaryTitles(category.Cards), ", "))
	}
	same(t, layout, "Backlog: Write the invite, Book the venue", "Doing: Print posters", "Archive: Hire a band")
	if len(view.Tags) != 1 || view.Tags[0].Name != "Urgent" || view.Tags[0].Color != "#eb5a46" {
		t.Errorf("tags = %+v", view.Tags)
	}
	venue := view.Categories[0].Cards[1]
	if venue.ChecklistTotal != 2 || venue.ChecklistDone != 1 || !venue.HasDescription || !slices.Equal(venue.Tags, []string{"Urgent"}) {
		t.Errorf("tile = %+v", venue)
	}
	if comments := must(f.api.ListCardComments(venue.ID))(t); len(comments) != 1 || comments[0].Author != "Harvey" {
		t.Errorf("comments = %+v", comments)
	}
	if found := must(f.api.SearchCards("venue", 0))(t); len(found) != 1 || !strings.Contains(found[0].ProjectContext, "Launch") {
		t.Errorf("search = %+v", found)
	}
	// A board's worth of cards is not a board's worth of news.
	if log := f.activity(t); len(log) != 0 {
		t.Errorf("activity = %v, want none", log)
	}
}

func TestCreateProjectFromTrelloArchiveModes(t *testing.T) {
	cases := []struct {
		mode                              string
		categories, cards, archived, left int
	}{
		{"", 3, 4, 1, 0},
		{"archive", 3, 4, 1, 0},
		{"skip", 2, 3, 0, 1},
		{"inline", 2, 4, 1, 0},
	}
	for _, c := range cases {
		t.Run("mode "+c.mode, func(t *testing.T) {
			f := newFixture(t)
			result := must(f.api.CreateProjectFromTrello(f.stream, TrelloBoardImport{JSON: trelloBoard, ArchiveMode: c.mode}))(t)
			if result.Categories != c.categories || result.Cards != c.cards || result.Archived != c.archived || result.SkippedClosed != c.left {
				t.Errorf("result = %+v", *result)
			}
		})
	}
}

func TestTrelloImportsRefuseWhatTheyCannotUse(t *testing.T) {
	f := newFixture(t)
	board := func(draft TrelloBoardImport, stream string) error {
		_, err := f.api.CreateProjectFromTrello(stream, draft)
		return err
	}
	card := func(json, category string) error {
		_, err := f.api.CreateCardFromTrello(category, TrelloCardImport{JSON: json})
		return err
	}
	cases := []struct {
		name string
		err  error
		code core.ErrorCode
		says string
	}{
		{"a card as a board", board(TrelloBoardImport{JSON: trelloCard}, f.stream), core.ErrInvalid, "that's a single Trello card, not a board: import it with the Import card button on a category"},
		{"a board as a card", card(trelloBoard, f.todo), core.ErrInvalid, "that's a Trello board, not a single card: import it with Import from Trello on a stream"},
		{"not JSON as a board", board(TrelloBoardImport{JSON: "nope"}, f.stream), core.ErrInvalid, "that file isn't valid JSON"},
		{"not JSON as a card", card("nope", f.todo), core.ErrInvalid, "that file isn't valid JSON"},
		{"other JSON as a board", board(TrelloBoardImport{JSON: `{}`}, f.stream), core.ErrInvalid, "that isn't a Trello board export"},
		{"other JSON as a card", card(`{}`, f.todo), core.ErrInvalid, "that isn't a Trello card export"},
		{"an unknown archive mode", board(TrelloBoardImport{JSON: trelloBoard, ArchiveMode: "burn"}, f.stream), core.ErrInvalid, "use archive, skip or inline"},
		{"an unknown stream", board(TrelloBoardImport{JSON: trelloBoard}, "nowhere"), core.ErrNotFound, "no stream"},
		{"an unknown category", card(trelloCard, "nowhere"), core.ErrNotFound, "no category"},
	}
	for _, c := range cases {
		wantCode(t, c.err, c.code)
		if c.err == nil || !strings.Contains(c.err.Error(), c.says) {
			t.Errorf("%s: got %q, want it to say %q", c.name, c.err, c.says)
		}
	}
	// Nothing was made of any of them.
	if projects := must(f.api.GetTree())(t).Brands[0].Streams[0].Projects; len(projects) != 1 {
		t.Errorf("projects = %d, want the one that was there", len(projects))
	}
	if found := must(f.api.ListRecentCards(0))(t); len(found) != 0 {
		t.Errorf("cards = %+v, want none", found)
	}
}

func TestTrelloCredentialsAreTheSavedOnesUnlessGiven(t *testing.T) {
	cases := []struct {
		name  string
		given TrelloCredentials
		// want is the Authorization Trello saw; "" means it was not asked.
		want string
	}{
		{"none given: the saved ones", TrelloCredentials{}, trelloAuth("saved-key", "saved-token")},
		{"both given", TrelloCredentials{APIKey: ptr("new-key"), APIToken: ptr(" new-token ")}, trelloAuth("new-key", "new-token")},
		{"one given: the other is the saved one", TrelloCredentials{APIToken: ptr("new-token")}, trelloAuth("saved-key", "new-token")},
		{"given as empty: none, whatever is saved", TrelloCredentials{APIKey: ptr(""), APIToken: ptr("")}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t)
			trello := f.withTrello()
			f.saveTrelloCredentials(t, "saved-key", "saved-token")
			result := must(f.api.CreateProjectFromTrello(f.stream, TrelloBoardImport{JSON: trelloBoard, TrelloCredentials: c.given}))(t)
			if c.want == "" {
				if len(trello.authorizations) != 0 || result.Attachments != 0 || result.LinkedAttachments != 1 {
					t.Fatalf("Trello was asked %d times; result = %+v", len(trello.authorizations), *result)
				}
				return
			}
			same(t, trello.authorizations, c.want)
			if result.Attachments != 1 || result.LinkedAttachments != 0 {
				t.Errorf("result = %+v, want the file attached", *result)
			}
			// An import saves nothing: that is the preferences' own call.
			prefs := must(f.svc.Server().GetPreferences())(t)
			if prefs.TrelloAPIKey != "saved-key" || prefs.TrelloAPIToken != "saved-token" {
				t.Errorf("saved credentials are now %q, %q", prefs.TrelloAPIKey, prefs.TrelloAPIToken)
			}
		})
	}
}

func TestCreateCardFromTrello(t *testing.T) {
	f := newFixture(t)
	f.card(t, "Already here", f.todo)
	f.topics()

	result := must(f.api.CreateCardFromTrello(f.todo, TrelloCardImport{JSON: trelloCard}))(t)
	wantNoNullLists(t, "CreateCardFromTrello", result)
	card := result.Card
	if card.Title != "Trip Planning" || card.Type != "" || card.Description != "Pack light." {
		t.Errorf("card = %+v", card)
	}
	same(t, card.Tags, "Travel")
	// No key and token saved: the upload is a link, and the result says so.
	same(t, result.LinkedAttachments, "booking.pdf")
	if result.Comments != 1 {
		t.Errorf("comments = %d, want 1", result.Comments)
	}

	same(t, f.titles(t, f.todo), "Already here", "Trip Planning")
	topics := f.topics()
	for _, topic := range []string{TopicProjectChanged, TopicCardUpdated, TopicCommentsChanged, TopicTagsChanged} {
		if !slices.Contains(topics, topic) {
			t.Errorf("topics = %v, want %s among them", topics, topic)
		}
	}
	// Its tag is now one of the project's, in Trello's colour.
	tags := must(f.api.GetProjectView(f.project))(t).Tags
	if len(tags) != 1 || tags[0].Name != "Travel" || tags[0].Color != "#c377e0" {
		t.Errorf("project tags = %+v", tags)
	}
	if e := f.latest(t); e.Action != core.ActivityCreated || e.CardID != card.ID {
		t.Errorf("latest activity = %+v", e)
	} else {
		f.wantPlace(t, e.Place, f.todo, "To do")
	}
	if found := must(f.api.SearchCards("trip", 0))(t); len(found) != 1 || found[0].CardID != card.ID {
		t.Errorf("search = %+v", found)
	}
	tile := must(f.api.GetProjectView(f.project))(t).Categories[0].Cards[1]
	if tile.ChecklistTotal != 1 || tile.ChecklistDone != 1 {
		t.Errorf("tile = %+v", tile)
	}
}

func TestCreateCardFromTrelloDownloadsWithTheSavedCredentials(t *testing.T) {
	f := newFixture(t)
	trello := f.withTrello()
	f.saveTrelloCredentials(t, "saved-key", "saved-token")
	result := must(f.api.CreateCardFromTrello(f.todo, TrelloCardImport{JSON: trelloCard}))(t)
	// Asked twice, for the card's attachments and for the one there is.
	same(t, trello.authorizations, trelloAuth("saved-key", "saved-token"), trelloAuth("saved-key", "saved-token"))
	atts := result.Card.FileAttachments
	if len(atts) != 1 || atts[0].Name != "booking.pdf" || atts[0].Mime != "application/pdf" || len(result.LinkedAttachments) != 0 {
		t.Errorf("attachments = %+v, linked = %v", atts, result.LinkedAttachments)
	}
	if tile := must(f.api.GetProjectView(f.project))(t).Categories[0].Cards[0]; tile.AttachmentCount != 1 {
		t.Errorf("tile = %+v", tile)
	}
}

func TestExportProject(t *testing.T) {
	f := newFixture(t)
	empty := must(f.api.ExportProject(f.project))(t)
	wantNoNullLists(t, "ExportProject (no cards)", empty)

	id := f.card(t, "Ship it", f.todo)
	must(f.api.UpdateCard(id, core.CardEdit{Tags: ptr([]string{"launch"})}))(t)
	must(f.api.CreateCardComment(id, CommentDraft{Text: "Soon."}))(t)
	ok(t, f.api.PinCard(id, f.done, ""))
	f.card(t, "Later", f.done)

	export := must(f.api.ExportProject(f.project))(t)
	wantNoNullLists(t, "ExportProject", export)
	if export.FormatVersion != 1 || export.Source != "bruv" || export.Project.ID != f.project || export.BrandSlug != "good-egg" || export.StreamSlug != "apps" {
		t.Errorf("export = %+v", export)
	}
	if len(export.Categories) != 2 || len(export.Labels) != 1 || len(export.Cards) != 2 {
		t.Fatalf("export has %d categories, %d labels, %d cards", len(export.Categories), len(export.Labels), len(export.Cards))
	}
	shipped := export.Cards[0]
	if shipped.Card.ID != id || shipped.CategoryID != f.todo || shipped.Position != 0 || len(shipped.Comments) != 1 ||
		len(shipped.OtherPins) != 1 || shipped.OtherPins[0].CategoryID != f.done {
		t.Errorf("first card = %+v", shipped)
	}
	if export.TagColors["launch"] == "" {
		t.Errorf("tag colours = %v", export.TagColors)
	}

	// As the client gets it: the names BRUV 1.0 wrote.
	data, err := json.Marshal(export)
	ok(t, err)
	var keys map[string]json.RawMessage
	ok(t, json.Unmarshal(data, &keys))
	for _, key := range []string{"format_version", "exported_at", "source", "brand_slug", "stream_slug", "project", "categories", "labels", "cards", "tag_colors"} {
		if _, there := keys[key]; !there {
			t.Errorf("the export has no %q", key)
		}
	}

	_, err = f.api.ExportProject("nowhere")
	wantCode(t, err, core.ErrNotFound)
}
