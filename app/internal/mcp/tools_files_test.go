package mcp

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/app"
)

func TestAttachments(t *testing.T) {
	f := newFixture(t)
	id := f.card("Spec")
	png := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0xff}

	note := f.object("add_card_attachment", map[string]any{"card_id": id, "name": "design.md", "text": "# Design\nBoxes & arrows"})
	if note["name"] != "design.md" || note["mime"] != "text/markdown" || note["size"] != 23.0 || note["attachment_id"] == "" {
		t.Errorf("add_card_attachment = %v", note)
	}
	image := f.object("add_card_attachment", map[string]any{"card_id": id, "name": "shot.png", "content_base64": base64.StdEncoding.EncodeToString(png)})

	// A text file comes back as text, then its details.
	got := Call(f.vault, "get_card_attachment", map[string]any{"card_id": id, "name": "DESIGN.MD"})
	if got.IsError || len(got.Content) != 2 || got.Content[0].Type != "text" || got.Content[0].Text != "# Design\nBoxes & arrows" {
		t.Fatalf("get_card_attachment by name = %+v", got)
	}
	var details map[string]any
	f.decode(got.Content[1].Text, &details)
	if details["attachment_id"] != note["attachment_id"] || details["inline"] != true || details["mime"] != "text/markdown" {
		t.Errorf("details = %v", details)
	}

	// Anything else comes back as an embedded resource.
	got = Call(f.vault, "get_card_attachment", map[string]any{"card_id": id, "attachment_id": image["attachment_id"]})
	if got.IsError || len(got.Content) != 2 || got.Content[0].Type != "resource" {
		t.Fatalf("get_card_attachment by id = %+v", got)
	}
	resource := got.Content[0].Resource
	if resource.MimeType != "image/png" || resource.Blob != base64.StdEncoding.EncodeToString(png) ||
		resource.URI != "bruv://cards/"+id+"/attachments/"+image["attachment_id"].(string) {
		t.Errorf("resource = %+v", resource)
	}

	// The newest wins when a name was attached twice.
	f.object("add_card_attachment", map[string]any{"card_id": id, "name": "design.md", "text": "v2"})
	if got = Call(f.vault, "get_card_attachment", map[string]any{"card_id": id, "name": "design.md"}); got.Content[0].Text != "v2" {
		t.Errorf("the newest design.md = %q", got.Content[0].Text)
	}
}

// A file too large to put in a model's context is answered with a signed
// URL the server's own attachment route takes.
func TestALargeAttachmentComesBackAsAURL(t *testing.T) {
	f := newFixture(t)
	id := f.card("Big")
	data := base64.StdEncoding.EncodeToString(make([]byte, maxInlineBytes+1))
	card := must(f.vault.CreateCardAttachment(id, app.AttachmentDraft{Name: "big.bin", Data: data}))(t)
	att := card.FileAttachments[0]

	got := f.object("get_card_attachment", map[string]any{"card_id": id, "attachment_id": att.ID})
	if got["inline"] != false || got["size"] != float64(maxInlineBytes+1) {
		t.Errorf("get_card_attachment = %v", got)
	}
	url, _ := got["download_url"].(string)
	if !strings.HasPrefix(url, "/repos/"+f.repoID+"/attachments/"+id+"/"+att.ID+"?exp=") {
		t.Fatalf("download_url = %q", url)
	}
	query := strings.NewReplacer("exp=", "", "sig=", "").Replace(url[strings.Index(url, "?")+1:])
	exp, sig, _ := strings.Cut(query, "&")
	if _, err := f.svc.Attachment(f.repoID, id, att.ID, exp, sig); err != nil {
		t.Errorf("the service refuses the URL: %v", err)
	}

	// Reached at an address, the URL is whole: a client needn't know where
	// the server is to fetch it.
	f.vault.Origin = "http://ripped.example:9870"
	got = f.object("get_card_attachment", map[string]any{"card_id": id, "attachment_id": att.ID})
	if url, _ := got["download_url"].(string); !strings.HasPrefix(url, "http://ripped.example:9870/repos/"+f.repoID+"/attachments/") || strings.Contains(got["download_url_note"].(string), "prepend") {
		t.Errorf("reached at an address: %v", got)
	}
}

func TestComments(t *testing.T) {
	f := newFixture(t)
	id := f.card("Talked about")
	if got := f.list("list_card_comments", map[string]any{"card_id": id}); len(got) != 0 {
		t.Errorf("a new card has comments: %v", got)
	}
	first := f.object("add_card_comment", map[string]any{"card_id": id, "text": " Shipped. "})
	if first["author"] != "MCP" || first["text"] != "Shipped." || first["id"] == "" {
		t.Errorf("add_card_comment = %v", first)
	}
	f.object("add_card_comment", map[string]any{"card_id": id, "text": "Reviewed", "author": "Claude"})

	got := f.list("list_card_comments", map[string]any{"card_id": id})
	if len(got) != 2 || got[0]["text"] != "Shipped." || got[1]["author"] != "Claude" {
		t.Errorf("list_card_comments = %v, want both, oldest first", got)
	}
}
