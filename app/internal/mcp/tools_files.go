package mcp

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/harvey-withington/bruv/app/internal/app"
)

// Tools for what hangs off a card: its attachments and its comments.

// maxAttachmentBytes caps a file sent through add_card_attachment. A
// POST holds at most maxBody, and base64 makes a file a third larger, so
// nothing bigger could arrive in one message anyway.
const maxAttachmentBytes = 3 << 20

// maxInlineBytes is the largest attachment get_card_attachment returns
// in its answer. A larger one comes back as a signed URL to fetch over
// plain HTTP, rather than megabytes of base64 in a model's context.
const maxInlineBytes = 4 << 20

// defaultCommentAuthor signs a comment whose call names no author. The
// server keeps nothing of a session, so it doesn't know the client's name.
const defaultCommentAuthor = "MCP"

func addCardAttachment(v *app.Tools, a args) (any, error) {
	cardID, name := a.str("card_id"), a.str("name")
	if cardID == "" || name == "" {
		return nil, errors.New("card_id and name are required")
	}
	if strings.ContainsAny(name, `/\`) {
		return nil, errors.New("name must be a bare file name, not a path")
	}
	text, hasText := a.text("text")
	encoded, hasEncoded := a.text("content_base64")
	switch {
	case hasText == hasEncoded:
		return nil, errors.New("pass exactly one of text (UTF-8 file content) or content_base64")
	case hasText:
		if len(text) > maxAttachmentBytes {
			return nil, fmt.Errorf("attachment exceeds %d bytes", maxAttachmentBytes)
		}
		encoded = base64.StdEncoding.EncodeToString([]byte(text))
	case base64.StdEncoding.DecodedLen(len(encoded)) > maxAttachmentBytes:
		return nil, fmt.Errorf("attachment exceeds %d bytes", maxAttachmentBytes)
	}
	card, err := v.CreateCardAttachment(cardID, app.AttachmentDraft{Name: name, Data: encoded})
	if err != nil {
		return nil, err
	}
	if len(card.FileAttachments) == 0 {
		return nil, errors.New("attachment was not recorded on the card")
	}
	att := card.FileAttachments[len(card.FileAttachments)-1]
	return map[string]any{"card_id": card.ID, "attachment_id": att.ID, "name": att.Name, "mime": att.Mime, "size": att.Size}, nil
}

// getCardAttachment answers with the file itself: a text file as text (a
// spec lands straight in the model's context), anything else as an
// embedded resource, and after either the attachment's details.
func getCardAttachment(v *app.Tools, a args) (any, error) {
	cardID, attachmentID, name := a.str("card_id"), a.str("attachment_id"), a.str("name")
	if cardID == "" || (attachmentID == "" && name == "") {
		return nil, errors.New("card_id plus attachment_id or name are required")
	}
	if attachmentID == "" {
		detail, err := v.GetCard(cardID)
		if err != nil {
			return nil, err
		}
		// The newest wins when a name was attached more than once.
		files := detail.Card.FileAttachments
		for i := len(files) - 1; i >= 0 && attachmentID == ""; i-- {
			if strings.EqualFold(files[i].Name, name) {
				attachmentID = files[i].ID
			}
		}
		if attachmentID == "" {
			return nil, fmt.Errorf("no attachment named %q on card %s", name, cardID)
		}
	}
	file, err := v.ReadAttachment(cardID, attachmentID)
	if err != nil {
		return nil, err
	}
	details := map[string]any{
		"card_id": cardID, "attachment_id": file.ID, "name": file.Name,
		"mime": file.ServedMime, "size": file.Size, "added_at": file.AddedAt,
		"inline": len(file.Data) <= maxInlineBytes,
	}
	if len(file.Data) > maxInlineBytes {
		if url, err := v.GetCardAttachmentURL(cardID, file.ID); err == nil {
			details["download_url"] = v.Origin + url
			details["download_url_note"] = "valid for 5 minutes, and needs no sign-in"
			if v.Origin == "" {
				details["download_url_note"] = "server-relative path, valid for 5 minutes; prepend the BRUV server's scheme://host"
			}
		}
		return details, nil
	}
	detailsText, err := prettyJSON(details)
	if err != nil {
		return nil, err
	}
	body := Content{Type: "text", Text: string(file.Data)}
	if !isText(file.ServedMime, file.Data) {
		body = Content{Type: "resource", Resource: &Resource{
			URI:      fmt.Sprintf("bruv://cards/%s/attachments/%s", cardID, file.ID),
			MimeType: file.ServedMime,
			Blob:     base64.StdEncoding.EncodeToString(file.Data),
		}}
	}
	return Result{Content: []Content{body, {Type: "text", Text: detailsText}}}, nil
}

// isText decides whether an attachment is answered as text. A type comes
// from the file's extension and is unknown for anything not listed, so
// the bytes have the last word: valid UTF-8 that isn't a known binary
// type is text.
func isText(mime string, data []byte) bool {
	switch {
	case strings.HasPrefix(mime, "image/"), strings.HasPrefix(mime, "video/"), strings.HasPrefix(mime, "audio/"),
		mime == "application/pdf", mime == "application/zip":
		return false
	}
	return utf8.Valid(data)
}

func addCardComment(v *app.Tools, a args) (any, error) {
	cardID, text := a.str("card_id"), a.str("text")
	if cardID == "" || text == "" {
		return nil, errors.New("card_id and text are required")
	}
	return v.CreateCardComment(cardID, app.CommentDraft{Author: firstNonEmpty(a.str("author"), defaultCommentAuthor), Text: text})
}

func listCardComments(v *app.Tools, a args) (any, error) {
	cardID := a.str("card_id")
	if cardID == "" {
		return nil, errors.New("card_id is required")
	}
	return v.ListCardComments(cardID)
}
