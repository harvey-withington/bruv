package importer

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv/app/internal/core"
)

func TestEachParserRefusesWhatIsNotItsFile(t *testing.T) {
	parseBoard := func(data string) error { _, err := ParseBoard([]byte(data)); return err }
	parseCard := func(data string) error { _, err := ParseCard([]byte(data)); return err }
	cases := []struct {
		name  string
		parse func(string) error
		data  string
		want  error
		says  string
	}{
		{"a card given as a board", parseBoard, fixtureCard, ErrCardExport, "single Trello card, not a board"},
		{"a board given as a card", parseCard, fixtureBoard, ErrBoardExport, "Trello board, not a single card"},
		{"a board with no cards given as a card", parseCard, `{"name": "Empty", "lists": [{"id": "l"}], "cards": []}`, ErrBoardExport, "not a single card"},
		{"not JSON, as a board", parseBoard, `<html>`, ErrNotJSON, "isn't valid JSON"},
		{"not JSON, as a card", parseCard, ``, ErrNotJSON, "isn't valid JSON"},
		{"a board without a name", parseBoard, `{"lists": [], "cards": []}`, ErrNotBoard, "no board name"},
		{"some other JSON, as a board", parseBoard, `{"hello": "world"}`, ErrNotBoard, "isn't a Trello board export"},
		{"some other JSON, as a card", parseCard, `{"name": "x"}`, ErrNotCard, "isn't a Trello card export"},
		{"a card without its board", parseCard, `{"id": "c", "idList": "l", "name": "x"}`, ErrNotCard, "no card, board or list id"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.parse(c.data)
			if !errors.Is(err, c.want) {
				t.Fatalf("got %v, want %v", err, c.want)
			}
			if core.CodeOf(err) != core.ErrInvalid || !strings.Contains(err.Error(), c.says) {
				t.Errorf("got %q (%s), want an invalid error saying %q", err, core.CodeOf(err), c.says)
			}
		})
	}
}

func TestParsersTakeTheirOwnFile(t *testing.T) {
	board := mustParseBoard(t, fixtureBoard)
	if board.Name != "Demo Board" || len(board.Lists) != 3 || len(board.Cards) != 6 || len(board.Checklists) != 2 {
		t.Errorf("board read as %q with %d lists, %d cards, %d checklists", board.Name, len(board.Lists), len(board.Cards), len(board.Checklists))
	}
	// A board no card was ever added to is still a board.
	if _, err := ParseBoard([]byte(`{"name": "Empty", "lists": [], "cards": []}`)); err != nil {
		t.Errorf("an empty board was refused: %v", err)
	}
	single := mustParseCard(t, fixtureCard)
	if single.Card.Name != "Trip Planning" || len(single.Labels) != 2 || len(single.Actions) != 4 {
		t.Errorf("card read as %q with %d labels, %d actions", single.Card.Name, len(single.Labels), len(single.Actions))
	}
	// Without idChecklists, the checklists in the file are the card's.
	loose := mustParseCard(t, `{"id": "c", "idBoard": "b", "idList": "l", "checklists": [{"id": "one"}, {"id": "two"}]}`)
	same(t, "checklists", loose.Card.IDChecklists, "one", "two")
}

func TestTagColor(t *testing.T) {
	cases := map[string]string{
		"green":      "#61bd4f",
		"yellow":     "#f2d600",
		"orange":     "#ff9f1a",
		"red":        "#eb5a46",
		"purple":     "#c377e0",
		"blue":       "#0079bf",
		"sky":        "#00c2e0",
		"lime":       "#51e898",
		"pink":       "#ff78cb",
		"black":      "#344563",
		" Red ":      "#eb5a46",
		"green_dark": "#61bd4f",
		"sky_light":  "#00c2e0",
		"":           fallbackLabelColor,
		"chartreuse": fallbackLabelColor,
	}
	for trello, want := range cases {
		if got := tagColor(trello); got != want {
			t.Errorf("tagColor(%q) = %s, want %s", trello, got, want)
		}
	}
}

func TestParseArchiveMode(t *testing.T) {
	cases := map[string]ArchiveMode{"": ArchiveSeparate, "archive": ArchiveSeparate, "skip": ArchiveSkip, " Inline ": ArchiveInline}
	for given, want := range cases {
		if got, err := ParseArchiveMode(given); err != nil || got != want {
			t.Errorf("ParseArchiveMode(%q) = %q, %v; want %q", given, got, err, want)
		}
	}
	if _, err := ParseArchiveMode("burn"); core.CodeOf(err) != core.ErrInvalid {
		t.Errorf("an unknown mode gave %v, want an invalid error", err)
	}
}

func TestArchiveModes(t *testing.T) {
	cases := []struct {
		mode                              ArchiveMode
		layout                            []string
		cards, archived, skipped, removed int
	}{
		{
			mode:   ArchiveSkip,
			layout: []string{"To Do: Zeroth card, First card", "進行中: Second card"},
			cards:  3, skipped: 3, // the closed card, the closed list's, the one whose list is missing
		},
		{
			mode:   ArchiveSeparate,
			layout: []string{"To Do: Zeroth card, First card", "進行中: Second card", "Archive: Done: Old card", "Archive: Archived card"},
			cards:  5, archived: 2, skipped: 1,
		},
		{
			mode:   ArchiveInline,
			layout: []string{"To Do: Zeroth card, First card, Archived card", "進行中: Second card", "Done: Old card"},
			cards:  5, archived: 2, skipped: 1,
		},
	}
	for _, c := range cases {
		t.Run(string(c.mode), func(t *testing.T) {
			r := newVault(t)
			result, err := ImportBoard(r, testBrand, testStream, mustParseBoard(t, fixtureBoard), BoardOptions{Archive: c.mode})
			if err != nil {
				t.Fatal(err)
			}
			same(t, "layout", layout(t, r, result.Project.Slug), c.layout...)
			if len(result.CategoryIDs) != len(c.layout) {
				t.Errorf("categories = %d, want %d", len(result.CategoryIDs), len(c.layout))
			}
			if result.Cards != c.cards || result.Archived != c.archived || result.SkippedClosed != c.skipped {
				t.Errorf("cards, archived, skipped = %d, %d, %d; want %d, %d, %d",
					result.Cards, result.Archived, result.SkippedClosed, c.cards, c.archived, c.skipped)
			}
		})
	}
}

func TestImportBoardMakesTheProject(t *testing.T) {
	r := newVault(t)
	result, err := ImportBoard(r, testBrand, testStream, mustParseBoard(t, fixtureBoard), BoardOptions{Archive: ArchiveSkip})
	if err != nil {
		t.Fatal(err)
	}
	project := result.Project
	if project.Name != "Demo Board" || project.Description != "A board to import." {
		t.Errorf("project = %q, %q", project.Name, project.Description)
	}
	members, err := r.ListProjectMembers(testBrand, testStream, project.Slug)
	if err != nil || len(members) != 1 || members[0] != (core.ProjectMember{ID: "m-1", FullName: "Harvey", Username: "harvey"}) {
		t.Errorf("members = %+v, %v", members, err)
	}

	// Labels: two of one name are one tag, a nameless one is named for
	// its colour, one with neither is left out.
	tags, err := r.ListProjectTags(testBrand, testStream, project.Slug)
	if err != nil {
		t.Fatal(err)
	}
	named := []string{}
	for _, tag := range tags {
		named = append(named, tag.Name+" "+tag.Color)
	}
	same(t, "project tags", named, "Bug #eb5a46", "blue #0079bf", "Later #00c2e0", "Plain "+fallbackLabelColor)
	if result.Tags != 4 {
		t.Errorf("tags = %d, want 4", result.Tags)
	}
	colors, err := r.GetTagColors()
	if err != nil || colors["Bug"] != "#eb5a46" || colors["blue"] != "#0079bf" {
		t.Errorf("vault-wide colours = %v, %v", colors, err)
	}

	card := cardTitled(t, r, "First card")
	if card.Type != "" {
		t.Errorf("type = %q, want none", card.Type)
	}
	if card.Description != "This is the description." {
		t.Errorf("description = %q", card.Description)
	}
	if card.DueDate == nil || !card.DueDate.Equal(time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)) {
		t.Errorf("due = %v", card.DueDate)
	}
	same(t, "tags", card.Tags, "Bug")
	same(t, "project tag ids", card.ProjectTagIDs, tags[0].ID)
	same(t, "members", card.Members, "m-1")

	// Made when its Trello id says; last touched when the card says, which
	// is later than anything in its history.
	if want := time.Unix(0x507f1f77, 0).UTC(); !card.CreatedAt.Equal(want) {
		t.Errorf("created = %v, want %v", card.CreatedAt, want)
	}
	if want := time.Date(2026, 4, 12, 8, 0, 0, 0, time.UTC); !card.UpdatedAt.Equal(want) {
		t.Errorf("updated = %v, want %v", card.UpdatedAt, want)
	}
	// With nothing on the card itself, the latest action on it counts.
	if second, want := cardTitled(t, r, "Second card"), time.Date(2026, 4, 11, 0, 0, 0, 0, time.UTC); !second.UpdatedAt.Equal(want) {
		t.Errorf("second card updated = %v, want %v", second.UpdatedAt, want)
	}
	same(t, "second card's tags", cardTitled(t, r, "Second card").Tags, "blue")

	// Checklists in the order Trello shows them, items too.
	checklists := blocksOfType(card, core.BlockChecklist)
	if len(checklists) != 2 || checklists[0].Label != "Subtasks" || checklists[1].Label != fallbackChecklist {
		t.Fatalf("checklists = %+v", checklists)
	}
	items := []string{}
	ids := map[string]bool{}
	for _, raw := range checklists[0].Value.([]any) {
		item := raw.(map[string]any)
		ids[item["id"].(string)] = true
		line := item["text"].(string)
		if item["done"].(bool) {
			line += " (done)"
		}
		items = append(items, line)
	}
	same(t, "items", items, "Sketch it (done)", "Build it")
	if len(ids) != 2 || ids[""] {
		t.Errorf("items need an id each, got %v", ids)
	}

	// A link stays a link, a picture a picture; with no key and token the
	// upload is a link too, and nothing was asked of Trello.
	links := blocksOfType(card, core.BlockURL)
	if len(links) != 2 || links[0].Label != "Spec" || links[0].Value != "https://example.com/spec.pdf" || links[1].Label != "diagram" {
		t.Errorf("links = %+v", links)
	}
	pictures := blocksOfType(card, core.BlockMedia)
	if len(pictures) != 1 || pictures[0].Value.([]any)[0].(map[string]any)["url"] != "https://example.com/sketch.png" {
		t.Errorf("pictures = %+v", pictures)
	}
	if len(card.FileAttachments) != 0 || result.Attachments != 0 || result.LinkedAttachments != 1 {
		t.Errorf("attachments = %d on the card, %d downloaded, %d linked", len(card.FileAttachments), result.Attachments, result.LinkedAttachments)
	}

	// Comments oldest first, signed by name, else username; a blank one
	// is not a comment.
	file, err := r.GetCardComments(card.ID)
	if err != nil {
		t.Fatal(err)
	}
	said := []string{}
	for _, comment := range file.Comments {
		said = append(said, comment.Author+": "+comment.Text+" @"+comment.CreatedAt.UTC().Format(time.DateOnly))
	}
	same(t, "comments", said, "sam: The earlier comment. @2026-04-09", "Harvey: The later comment. @2026-04-10")
	if result.Comments != 2 {
		t.Errorf("comments = %d, want 2", result.Comments)
	}
}

func TestABoardWithNothingToShowStillHasACategory(t *testing.T) {
	r := newVault(t)
	board := mustParseBoard(t, `{"name": "✅", "lists": [{"id": "l", "name": "Gone", "closed": true}], "cards": []}`)
	result, err := ImportBoard(r, testBrand, testStream, board, BoardOptions{Archive: ArchiveSkip, FirstCategory: "Inbox"})
	if err != nil {
		t.Fatal(err)
	}
	// A name no folder can be made of is still the project's name.
	if result.Project.Name != "✅" || result.Project.Slug == "" {
		t.Errorf("project = %q in folder %q", result.Project.Name, result.Project.Slug)
	}
	same(t, "layout", layout(t, r, result.Project.Slug), "Inbox:")
}

func TestAFailedBoardImportLeavesNothing(t *testing.T) {
	r := newVault(t)
	in := &boardImport{
		r: r, brand: testBrand, stream: testStream, board: mustParseBoard(t, fixtureBoard),
		opts:     BoardOptions{Archive: ArchiveInline},
		result:   &BoardResult{CategoryIDs: []string{}},
		category: map[string]string{}, archived: map[string]bool{}, tagID: map[string]string{}, tagName: map[string]string{},
	}
	if err := in.run(); err != nil {
		t.Fatal(err)
	}
	in.undo()
	if projects, err := r.ListProjects(testBrand, testStream); err != nil || len(projects) != 0 {
		t.Errorf("projects left = %d, %v", len(projects), err)
	}
	if cards, err := r.ListCards(); err != nil || len(cards) != 0 {
		t.Errorf("cards left = %d, %v", len(cards), err)
	}

	// A stream that isn't there: nothing is made at all.
	if _, err := ImportBoard(r, testBrand, "nowhere", mustParseBoard(t, fixtureBoard), BoardOptions{}); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("import into a missing stream gave %v, want not found", err)
	}
}

// boardWithUpload is a board of one card with one attachment.
func boardWithUpload(url string) string {
	return `{"name": "Files", "lists": [{"id": "l", "name": "List"}], "cards": [
	  {"id": "507f1f77bcf86cd799439011", "name": "Card", "idList": "l", "attachments": [
	    {"id": "att-1", "name": "photo", "url": "` + url + `", "isUpload": true}]}]}`
}

func TestDownloadingUploads(t *testing.T) {
	const onTrello = "https://trello.com/1/cards/507f1f77bcf86cd799439011/attachments/att-1/download/photo.jpg"
	tooBig := strings.Repeat("x", MaxAttachmentBytes+1)
	cases := []struct {
		name   string
		url    string
		trello *fakeTrello
		noKey  bool
		// asked is what Trello was asked for; none means nothing was sent.
		asked    []string
		attached bool
		mime     string
	}{
		{
			name: "downloaded from Trello's API", url: onTrello, trello: answering(http.StatusOK, "image/jpeg; charset=binary", "bytes"),
			asked:    []string{"https://api.trello.com/1/cards/507f1f77bcf86cd799439011/attachments/att-1/download/photo.jpg"},
			attached: true, mime: "image/jpeg",
		},
		{
			name: "an old link into Trello's bucket is asked of the API", url: "https://trello-attachments.s3.amazonaws.com/a/b/photo.jpg", trello: answering(http.StatusOK, "", "bytes"),
			asked:    []string{"https://api.trello.com/1/cards/507f1f77bcf86cd799439011/attachments/att-1/download/photo"},
			attached: true, mime: "image/jpeg", // from the URL's ending
		},
		{
			name: "Trello says no", url: onTrello, trello: answering(http.StatusUnauthorized, "", "unauthorized"),
			asked: []string{"https://api.trello.com/1/cards/507f1f77bcf86cd799439011/attachments/att-1/download/photo.jpg"},
		},
		{
			name: "too large", url: onTrello, trello: answering(http.StatusOK, "image/jpeg", tooBig),
			asked: []string{"https://api.trello.com/1/cards/507f1f77bcf86cd799439011/attachments/att-1/download/photo.jpg"},
		},
		{name: "a host that isn't Trello is never asked", url: "https://evil.example.com/1/cards/c/attachments/a/download/photo.jpg", trello: answering(http.StatusOK, "", "bytes")},
		{name: "a look-alike host is never asked", url: "https://api.trello.com.evil.example/1/cards/c/attachments/a/download/photo.jpg", trello: answering(http.StatusOK, "", "bytes")},
		{name: "somewhere else on Trello is never asked", url: "https://trello.com/b/board/secrets", trello: answering(http.StatusOK, "", "bytes")},
		{name: "no key and token, nothing is asked", url: onTrello, trello: answering(http.StatusOK, "", "bytes"), noKey: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newVault(t)
			access := signedIn(c.trello)
			if c.noKey {
				access.APIKey, access.APIToken = "", ""
			}
			result, err := ImportBoard(r, testBrand, testStream, mustParseBoard(t, boardWithUpload(c.url)), BoardOptions{Access: access})
			if err != nil {
				t.Fatal(err)
			}
			same(t, "asked", c.trello.asked(), c.asked...)
			for _, req := range c.trello.requests {
				if got := req.Header.Get("Authorization"); got != `OAuth oauth_consumer_key="key", oauth_token="token"` {
					t.Errorf("Authorization = %q", got)
				}
			}
			card := cardTitled(t, r, "Card")
			links := blocksOfType(card, core.BlockURL)
			if !c.attached {
				// Kept as a link to where it was, and nothing half-written.
				if len(card.FileAttachments) != 0 || len(links) != 1 || links[0].Value != c.url || result.LinkedAttachments != 1 || result.Attachments != 0 {
					t.Fatalf("attachments = %+v, links = %+v, result = %+v", card.FileAttachments, links, result)
				}
				return
			}
			if len(card.FileAttachments) != 1 || len(links) != 0 || result.Attachments != 1 || result.LinkedAttachments != 0 {
				t.Fatalf("attachments = %+v, links = %+v, result = %+v", card.FileAttachments, links, result)
			}
			att := card.FileAttachments[0]
			if att.Name != "photo" || att.Size != int64(len("bytes")) || att.Mime != c.mime {
				t.Errorf("attachment = %+v, want photo, 5 bytes, %s", att, c.mime)
			}
		})
	}
}

func TestRedirectsStayOnHTTPS(t *testing.T) {
	request := func(url string) *http.Request {
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			t.Fatal(err)
		}
		return req
	}
	if err := httpsOnly(request("https://files.example.com/signed"), nil); err != nil {
		t.Errorf("an https redirect was refused: %v", err)
	}
	if err := httpsOnly(request("http://files.example.com/signed"), nil); err == nil {
		t.Error("a redirect to http was followed")
	}
	if err := httpsOnly(request("https://files.example.com/signed"), make([]*http.Request, 5)); err == nil {
		t.Error("a sixth redirect was followed")
	}
	if NewClient().CheckRedirect == nil {
		t.Error("the client follows any redirect")
	}
}

func TestCreatedAt(t *testing.T) {
	if got, want := createdAt("507f1f77bcf86cd799439011"), time.Date(2012, 10, 17, 21, 13, 27, 0, time.UTC); !got.Equal(want) {
		t.Errorf("createdAt = %v, want %v", got, want)
	}
	for _, id := range []string{"", "card-1", "zzzzzzzzbcf86cd799439011"} {
		if got := createdAt(id); time.Since(got) > time.Minute {
			t.Errorf("createdAt(%q) = %v, want now", id, got)
		}
	}
}

func TestImportCardFromItsHistory(t *testing.T) {
	r := newVault(t)
	project, categoryID := newCategory(t, r)
	// A card already there: the import goes after it.
	first, err := r.CreateCard("", "Already here")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.PinCard(first.ID, categoryID); err != nil {
		t.Fatal(err)
	}
	// A tag the vault has coloured keeps its colour.
	if _, err := r.SetTagColor("green", "#123456"); err != nil {
		t.Fatal(err)
	}

	result, err := ImportCard(r, categoryID, mustParseCard(t, fixtureCard), Access{})
	if err != nil {
		t.Fatal(err)
	}
	same(t, "layout", layout(t, r, project), "Trips: Already here, Trip Planning")

	card := result.Card
	if card.Type != "" || card.Description != "Pack light." {
		t.Errorf("card = %q, %q", card.Type, card.Description)
	}
	same(t, "tags", card.Tags, "Type: Trip", "green")
	colors, err := r.GetTagColors()
	if err != nil || colors["Type: Trip"] != "#c377e0" || colors["green"] != "#123456" {
		t.Errorf("colours = %v, %v", colors, err)
	}

	checklists := blocksOfType(card, core.BlockChecklist)
	if len(checklists) != 2 || checklists[0].Label != "Before leaving" || checklists[1].Label != "Packing" {
		t.Fatalf("checklists = %+v", checklists)
	}
	packing := checklists[1].Value.([]any)
	if packing[0].(map[string]any)["text"] != "Passport" || packing[1].(map[string]any)["text"] != "Pens" {
		t.Errorf("packing = %v", packing)
	}

	// The attachment added and deleted again is gone; the other, which
	// can't be downloaded without a key and token, is a link.
	links := blocksOfType(card, core.BlockURL)
	if len(links) != 1 || links[0].Label != "booking.pdf" {
		t.Errorf("links = %+v", links)
	}
	same(t, "linked", result.LinkedAttachments, "booking.pdf")
	if result.Attachments != 0 || len(card.FileAttachments) != 0 {
		t.Errorf("attachments = %d, %+v", result.Attachments, card.FileAttachments)
	}

	if want := time.Date(2026, 3, 30, 5, 18, 30, 919_000_000, time.UTC); !card.UpdatedAt.Equal(want) {
		t.Errorf("updated = %v, want %v", card.UpdatedAt, want)
	}
	file, err := r.GetCardComments(card.ID)
	if err != nil || len(file.Comments) != 1 || file.Comments[0].Author != "Harv" || file.Comments[0].Text != "Flight moved." || result.Comments != 1 {
		t.Errorf("comments = %+v, %v", file.Comments, err)
	}
}

func TestImportCardAsksTrelloForItsAttachments(t *testing.T) {
	r := newVault(t)
	_, categoryID := newCategory(t, r)
	trello := &fakeTrello{answer: func(req *http.Request) *http.Response {
		if strings.HasSuffix(req.URL.Path, "/attachments") {
			return response(http.StatusOK, "application/json", `[
			  {"id": "att-cover", "name": "cover.png", "url": "https://trello.com/1/cards/69b1160f42548362c382874c/attachments/att-cover/download/cover.png", "mimeType": "image/png", "isUpload": true},
			  {"id": "att-map", "name": "Map", "url": "https://maps.example.com/pp", "isUpload": false}
			]`)
		}
		return response(http.StatusOK, "image/png", "png bytes")
	}}
	result, err := ImportCard(r, categoryID, mustParseCard(t, fixtureCard), signedIn(trello))
	if err != nil {
		t.Fatal(err)
	}
	same(t, "asked", trello.asked(),
		"https://api.trello.com/1/cards/69b1160f42548362c382874c/attachments?fields=id,name,url,mimeType,isUpload",
		"https://api.trello.com/1/cards/69b1160f42548362c382874c/attachments/att-cover/download/cover.png",
	)
	// Trello's list, not the export's history: the cover is in no action.
	card := result.Card
	if len(card.FileAttachments) != 1 || card.FileAttachments[0].Name != "cover.png" || card.FileAttachments[0].Mime != "image/png" {
		t.Errorf("attachments = %+v", card.FileAttachments)
	}
	if links := blocksOfType(card, core.BlockURL); len(links) != 1 || links[0].Label != "Map" {
		t.Errorf("links = %+v", links)
	}
	if result.Attachments != 1 || len(result.LinkedAttachments) != 0 {
		t.Errorf("result = %+v", result)
	}

	// A list Trello won't give falls back on the export's history.
	refused, err := ImportCard(r, categoryID, mustParseCard(t, fixtureCard), signedIn(answering(http.StatusUnauthorized, "", "")))
	if err != nil {
		t.Fatal(err)
	}
	same(t, "linked", refused.LinkedAttachments, "booking.pdf")
}

func TestACardThatCannotBeFiledIsNotKept(t *testing.T) {
	r := newVault(t)
	_, categoryID := newCategory(t, r)
	// A file where the vault keeps what is filed where: nothing can be.
	pins := filepath.Join(r.Root, "pins")
	if err := os.RemoveAll(pins); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pins, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ImportCard(r, categoryID, mustParseCard(t, fixtureCard), Access{}); err == nil {
		t.Fatal("the import went through")
	}
	if cards, err := r.ListCards(); err != nil || len(cards) != 0 {
		t.Errorf("cards left = %d, %v", len(cards), err)
	}
}
