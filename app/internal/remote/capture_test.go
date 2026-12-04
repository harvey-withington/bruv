package remote

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/capture"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/slides"
)

// send posts a body to the server as a client holding the token would.
func post(t *testing.T, address, token, contentType, body string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, address, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp, string(raw)
}

func TestTheClipperExtensionCapturesOverItsOwnRoute(t *testing.T) {
	s := newAttachmentServer(t)
	route := s.url + "/repos/" + s.repo + "/capture"
	picture := base64.StdEncoding.EncodeToString([]byte("picture"))
	clip := `"clip":{"platform":"reddit","canonicalUrl":"https://www.reddit.com/r/pics/comments/x/y/","author":"u/snapper","text":"A picture","media":[]},
		"media":[{"name":"one.png","base64":"` + picture + `","kind":"image"}]`

	resp, body := post(t, route, "secret", "application/json; charset=utf-8", `{`+clip+`,"options":{"title":"Mine"}}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d: %s", resp.StatusCode, body)
	}
	var result app.CaptureResult
	if err := json.Unmarshal([]byte(body), &result); err != nil || result.CardID == "" || result.Platform != "reddit" || result.Pending {
		t.Fatalf("result = %s (%v)", body, err)
	}
	detail, err := s.api.GetCard(result.CardID)
	if err != nil || detail.Card.Title != "Mine" || len(detail.Card.FileAttachments) != 1 || detail.Card.FileAttachments[0].Name != "one.png" {
		t.Fatalf("card = %+v (%v)", detail, err)
	}

	// With a card's id it completes that pending clip, and only that.
	pending, err := s.api.UpdateCard(s.card, core.CardEdit{Tags: &[]string{capture.PendingTag}})
	if err != nil {
		t.Fatal(err)
	}
	resp, body = post(t, route, "secret", "application/json", `{"cardId":"`+pending.ID+`",`+clip+`}`)
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, `"cardId":"`+pending.ID+`"`) {
		t.Fatalf("completing: status %d: %s", resp.StatusCode, body)
	}
	if done, _ := s.api.GetCard(pending.ID); capture.IsPending(&done.Card) || len(done.Card.FileAttachments) != 1 {
		t.Errorf("completed card = %+v", done.Card)
	}

	for name, c := range map[string]struct {
		route, token, contentType, body string
		status                          int
		code                            string
	}{
		"no token":         {route, "", "application/json", `{` + clip + `}`, http.StatusUnauthorized, ""},
		"a form":           {route, "secret", "application/x-www-form-urlencoded", `{` + clip + `}`, http.StatusUnsupportedMediaType, ""},
		"no content type":  {route, "secret", "", `{` + clip + `}`, http.StatusUnsupportedMediaType, ""},
		"not json":         {route, "secret", "application/json", `{"clip":`, http.StatusBadRequest, ""},
		"no platform":      {route, "secret", "application/json", `{"clip":{"text":"x"}}`, http.StatusBadRequest, "invalid"},
		"already complete": {route, "secret", "application/json", `{"cardId":"` + pending.ID + `",` + clip + `}`, http.StatusConflict, "conflict"},
		"no such clip":     {route, "secret", "application/json", `{"cardId":"nope",` + clip + `}`, http.StatusNotFound, "not_found"},
		"no such vault":    {s.url + "/repos/nope/capture", "secret", "application/json", `{` + clip + `}`, http.StatusNotFound, "not_found"},
	} {
		resp, body := post(t, c.route, c.token, c.contentType, c.body)
		if resp.StatusCode != c.status || !strings.Contains(body, `"error"`) || (c.code != "" && !strings.Contains(body, `"code":"`+c.code+`"`)) {
			t.Errorf("%s: status %d, want %d: %s", name, resp.StatusCode, c.status, body)
		}
	}
}

func TestTheOutputPageIsServedByItsSignedAddress(t *testing.T) {
	s := newAttachmentServer(t)
	if _, err := s.api.UpdateCard(s.card, core.CardEdit{Blocks: &[]core.Block{
		{ID: "deck", Type: core.BlockSlideDeck, Label: "Deck", Value: map[string]any{"slides": []any{}}},
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.api.CreateDeckSlide(s.card, "deck", slides.Slide{ContentTypeID: "title", Values: map[string]string{"title": "Welcome"}}); err != nil {
		t.Fatal(err)
	}
	link, err := s.api.GetPresentURL(s.card)
	if err != nil {
		t.Fatal(err)
	}

	// The page takes no token, says nothing, and names its origin to the
	// players it embeds.
	resp, page := do(t, "GET", s.url+link+"&bg=transparent", "", "", "")
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") ||
		resp.Header.Get("Referrer-Policy") != "strict-origin-when-cross-origin" || strings.Contains(page, "Welcome") || !strings.Contains(page, "present-data") {
		t.Fatalf("page: status %d, %d bytes, headers %v", resp.StatusCode, len(page), resp.Header)
	}

	data := s.url + strings.Replace(link, "/present/", "/present-data/", 1)
	resp, body := do(t, "GET", data, "", "", "")
	if resp.StatusCode != http.StatusOK || strings.TrimSpace(body) != `{"presenting":false}` {
		t.Fatalf("an output that is off: status %d: %s", resp.StatusCode, body)
	}
	if err := s.api.UpdatePresenting(s.card, true); err != nil {
		t.Fatal(err)
	}
	if err := s.api.UpdateDeckLiveState(s.card, "deck", slides.DeckLiveState{VideoSeq: 2, VideoAction: "play"}); err != nil {
		t.Fatal(err)
	}
	resp, body = do(t, "GET", data, "", "", "")
	var out app.PresentOutput
	if err := json.Unmarshal([]byte(body), &out); err != nil || resp.StatusCode != http.StatusOK || !out.Presenting || len(out.Blocks) != 1 {
		t.Fatalf("output: status %d: %s (%v)", resp.StatusCode, body, err)
	}
	deck := out.Blocks[0].Value
	if deck["videoAction"] != "play" || deck["videoSeq"] != float64(2) || !strings.Contains(body, `"title":"Welcome"`) {
		t.Errorf("deck = %v", deck)
	}

	// An address this server didn't sign shows nothing.
	for name, address := range map[string]string{
		"a changed signature": data[:len(data)-4] + "0000",
		"no signature":        strings.SplitN(data, "?", 2)[0],
		"another card":        strings.Replace(data, s.card, "another", 1),
	} {
		if resp, body := do(t, "GET", address, "", "", ""); resp.StatusCode != http.StatusUnauthorized || strings.Contains(body, "Welcome") {
			t.Errorf("%s: status %d: %s", name, resp.StatusCode, body)
		}
	}
}
