package importer

import (
	"cmp"
	"log/slog"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/harvey-withington/bruv/app/internal/blockvalue"
	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/repo"
)

const (
	// untitled is the title of a Trello card that has none.
	untitled = "(untitled)"
	// fallbackChecklist labels a checklist that has no name.
	fallbackChecklist = "Checklist"
	// fallbackAttachment names an attachment that has no name.
	fallbackAttachment = "Attachment"
	// fallbackAuthor signs a comment whose author the export doesn't name.
	fallbackAuthor = "Trello"
	// maxAttachmentName caps an attachment's name, in characters.
	maxAttachmentName = 255
)

// clean is one line of an export's text as the vault stores it.
func clean(text string) string {
	return strings.TrimSpace(repo.SanitizeText(text))
}

// CardResult says what importing one card did.
type CardResult struct {
	// Card is the card as it was written.
	Card *core.Card
	// Comments is how many comments it was given.
	Comments int
	// Attachments is how many uploads were downloaded and attached.
	Attachments int
	// LinkedAttachments names the uploads that couldn't be downloaded
	// and were kept as links instead.
	LinkedAttachments []string
}

// ImportCard writes a Trello card export as a new, untyped card at the
// end of a category, or writes nothing. The card's tags are given their
// Trello colours across the vault, where they have none; making them
// tags of the project is the caller's.
func ImportCard(r *repo.Repository, categoryID string, single *SingleCard, access Access) (*CardResult, error) {
	card := single.Card
	card.Attachments = single.attachments(access)

	tags := []string{}
	for _, label := range single.Labels {
		if name := tagName(label); name != "" && !slices.Contains(tags, name) {
			tags = append(tags, name)
		}
	}
	carryTagColors(r, single.Labels)

	// Every action of a card export is the card's own.
	history := newHistory(single.Actions, card.ID)
	return writeCard(r, cardWrite{
		card:       card,
		checklists: single.Checklists,
		history:    history,
		tags:       tags,
		categoryID: categoryID,
		position:   atTheEnd,
	}, access)
}

// attachments is the fullest list of the card's attachments there is:
// Trello's own when it can be asked, else the export's, else the one its
// history tells.
func (s *SingleCard) attachments(access Access) []Attachment {
	if access.authorised() {
		list, err := access.listAttachments(s.Card.ID)
		if err == nil {
			return list
		}
		slog.Warn("couldn't list a Trello card's attachments; using the export's", "err", err)
	}
	if s.Card.Attachments != nil {
		return s.Card.Attachments
	}
	return attachmentsFromActions(s.Actions)
}

// attachmentsFromActions rebuilds a card's attachments from what was
// added and deleted, oldest first. Trello lists actions newest first.
func attachmentsFromActions(actions []Action) []Attachment {
	var list []Attachment
	for _, action := range slices.Backward(actions) {
		added := action.Data.Attachment
		if added.ID == "" {
			continue
		}
		switch action.Type {
		case actionAttachmentAdd:
			if added.URL != "" {
				list = append(list, Attachment{ID: added.ID, Name: added.Name, URL: added.URL, IsUpload: isUploadURL(added.URL)})
			}
		case actionAttachmentDelete:
			list = slices.DeleteFunc(list, func(att Attachment) bool { return att.ID == added.ID })
		}
	}
	return list
}

// carryTagColors gives each label's tag its Trello colour across the
// vault, unless the tag has a colour already. It is a nicety: a colour
// that can't be saved is no reason to refuse the import.
func carryTagColors(r *repo.Repository, labels []Label) {
	colors, err := r.GetTagColors()
	if err != nil {
		slog.Warn("couldn't read the tag colours during a Trello import", "err", err)
		return
	}
	for _, label := range labels {
		name := tagName(label)
		if name == "" || colors[name] != "" {
			continue
		}
		if colors, err = r.SetTagColor(name, tagColor(label.Color)); err != nil {
			slog.Warn("couldn't save a tag colour during a Trello import", "tag", name, "err", err)
			return
		}
	}
}

// ---- a card's history -----------------------------------------------------------

// history is what an export's actions say of each card: its comments,
// oldest first, and when it was last touched.
type history struct {
	comments map[string][]Action
	latest   map[string]time.Time
}

// newHistory reads the actions by the card they name. A card export's
// actions are all its card's: naming it in onlyCard files every one
// under it.
func newHistory(actions []Action, onlyCard string) history {
	h := history{comments: map[string][]Action{}, latest: map[string]time.Time{}}
	for _, action := range actions {
		cardID := action.Data.Card.ID
		if onlyCard != "" {
			cardID = onlyCard
		}
		if action.Date.After(h.latest[cardID]) {
			h.latest[cardID] = action.Date
		}
		if action.Type == actionComment && clean(action.Data.Text) != "" {
			h.comments[cardID] = append(h.comments[cardID], action)
		}
	}
	// Trello lists actions newest first; a card's comments read oldest first.
	for _, comments := range h.comments {
		slices.SortStableFunc(comments, func(a, b Action) int { return a.Date.Compare(b.Date) })
	}
	return h
}

// createdAt is when a Trello object was made: the first eight hex digits
// of its id are the second it was. An id of another shape says nothing,
// and the answer is now.
func createdAt(trelloID string) time.Time {
	if len(trelloID) == 24 {
		if seconds, err := strconv.ParseInt(trelloID[:8], 16, 64); err == nil {
			return time.Unix(seconds, 0).UTC()
		}
	}
	return time.Now().UTC()
}

// updatedAt is when a card was last touched: the latest of when it was
// made, what the card says and what its history says.
func (h history) updatedAt(card Card, created time.Time) time.Time {
	latest := created
	if card.DateLastActivity != nil && card.DateLastActivity.After(latest) {
		latest = card.DateLastActivity.UTC()
	}
	if at := h.latest[card.ID]; at.After(latest) {
		latest = at.UTC()
	}
	return latest
}

// ---- writing a card -------------------------------------------------------------

// atTheEnd is the position of a card that goes after the cards already
// in its category.
const atTheEnd = -1

// cardWrite is one Trello card, and what was worked out around it.
type cardWrite struct {
	card       Card
	checklists map[string]Checklist
	history    history
	// tags are the card's tags by name; tagIDs, the project's tags among
	// them.
	tags       []string
	tagIDs     []string
	categoryID string
	// position is the card's place in the category, or atTheEnd.
	position int
}

// writeCard makes one card of a Trello card and files it, or leaves
// nothing behind. It is filed as soon as it exists, so a category that
// won't take it costs nothing. An upload that can't be downloaded is
// kept as a link rather than lost.
func writeCard(r *repo.Repository, w cardWrite, access Access) (*CardResult, error) {
	title := clean(w.card.Name)
	if title == "" {
		title = untitled
	}
	// No type: Trello has none, and guessing one would misfile every card.
	card, err := r.CreateCard("", title)
	if err != nil {
		return nil, err
	}
	result, err := fillCard(r, card.ID, w, access)
	if err != nil {
		_ = r.DeleteCard(card.ID)
		return nil, err
	}
	return result, nil
}

// fillCard files a card just made and gives it the Trello card's content.
func fillCard(r *repo.Repository, cardID string, w cardWrite, access Access) (*CardResult, error) {
	var err error
	if w.position == atTheEnd {
		err = r.PinCard(cardID, w.categoryID)
	} else {
		err = r.PinCardAt(cardID, w.categoryID, w.position)
	}
	if err != nil {
		return nil, err
	}

	result := &CardResult{LinkedAttachments: []string{}}
	mimes := map[string]string{} // by the id of the attachment made
	var linked []Attachment
	for _, att := range w.card.Attachments {
		if att.URL == "" || !att.IsUpload {
			continue
		}
		id, mime, err := attach(r, cardID, w.card.ID, att, access)
		if err != nil {
			slog.Warn("couldn't download a Trello attachment; kept as a link", "name", att.Name, "err", err)
			linked = append(linked, att)
			result.LinkedAttachments = append(result.LinkedAttachments, attachmentName(att))
			continue
		}
		mimes[id] = mime
		result.Attachments++
	}

	// Read again: each attachment was a write of the card.
	card, err := r.GetCard(cardID)
	if err != nil {
		return nil, err
	}
	for i, att := range card.FileAttachments {
		if mime := mimes[att.ID]; mime != "" {
			card.FileAttachments[i].Mime = mime
		}
	}
	card.Description = strings.TrimSpace(repo.SanitizeText(w.card.Desc))
	card.Blocks = append(blocksOf(w.card, w.checklists), linkBlocks(linked)...)
	if w.card.Due != nil && !w.card.Due.IsZero() {
		due := w.card.Due.UTC()
		card.DueDate = &due
	}
	card.Tags = w.tags
	card.ProjectTagIDs = w.tagIDs
	card.Members = w.card.IDMembers
	card.CreatedAt = createdAt(w.card.ID)
	card.UpdatedAt = w.history.updatedAt(w.card, card.CreatedAt)
	// Written whole, not through MutateCard, which would stamp the card
	// as updated now.
	if err := r.UpdateCardDirect(cardID, card); err != nil {
		return nil, err
	}

	for _, comment := range w.history.comments[w.card.ID] {
		if _, err := r.CreateCardComment(cardID, author(comment), clean(comment.Data.Text), comment.Date.UTC()); err != nil {
			return nil, err
		}
		result.Comments++
	}

	// As it is on disk, the shape every other reader of the card sees.
	if result.Card, err = r.GetCard(cardID); err != nil {
		return nil, err
	}
	return result, nil
}

// attach downloads an upload and attaches it to the card, returning the
// attachment's id and the type to file it under ("" for the one its name
// gives).
func attach(r *repo.Repository, cardID, trelloCardID string, att Attachment, access Access) (id, mime string, err error) {
	file, err := access.download(att, trelloCardID)
	if err != nil {
		return "", "", err
	}
	card, err := r.CreateCardAttachment(cardID, attachmentName(att), file.data)
	if err != nil {
		return "", "", err
	}
	made := card.FileAttachments[len(card.FileAttachments)-1]
	return made.ID, attachmentMime(att, file.mime, made.Mime), nil
}

// attachmentMime is the type to file an attachment under when its name
// doesn't say: what Trello's list calls it, else what Trello served it
// as, else what the name its URL ends in says. "" keeps the name's.
func attachmentMime(att Attachment, served, fromName string) string {
	const unknown = "application/octet-stream"
	if fromName != unknown {
		return ""
	}
	for _, mime := range []string{strings.TrimSpace(att.MimeType), served, repo.DetectMime(att.URL)} {
		if mime != "" && mime != unknown {
			return mime
		}
	}
	return ""
}

// attachmentName is the name an attachment goes by: the last part of the
// one Trello gives, without control characters, or a stand-in.
func attachmentName(att Attachment) string {
	name := att.Name
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == utf8.RuneError {
			return -1
		}
		return r
	}, name))
	if name == "" || name == "." || name == ".." {
		return fallbackAttachment
	}
	if runes := []rune(name); len(runes) > maxAttachmentName {
		name = string(runes[:maxAttachmentName])
	}
	return name
}

func author(comment Action) string {
	for _, name := range []string{clean(comment.MemberCreator.FullName), clean(comment.MemberCreator.Username)} {
		if name != "" {
			return name
		}
	}
	return fallbackAuthor
}

// ---- blocks -----------------------------------------------------------------------

func newBlockID() string { return "blk-" + uuid.NewString()[:8] }

// blocksOf is a Trello card's checklists and links as blocks. The
// description is not among them: it is the card's own.
func blocksOf(card Card, checklists map[string]Checklist) []core.Block {
	blocks := []core.Block{}
	// In the order Trello shows them: idChecklists is the order they were
	// made in.
	var own []Checklist
	for _, id := range card.IDChecklists {
		if checklist, ok := checklists[id]; ok {
			own = append(own, checklist)
		}
	}
	slices.SortStableFunc(own, func(a, b Checklist) int { return cmp.Compare(a.Pos, b.Pos) })
	for _, checklist := range own {
		blocks = append(blocks, checklistBlock(checklist))
	}
	for _, att := range card.Attachments {
		if att.URL == "" || att.IsUpload {
			continue // an upload is attached, or linked once it can't be
		}
		if isImage(att) {
			id := newBlockID()
			picture := map[string]any{"id": "med-" + id, "url": att.URL}
			if caption := clean(att.Name); caption != "" {
				picture["caption"] = caption
			}
			blocks = append(blocks, core.Block{ID: id, Type: core.BlockMedia, Label: attachmentName(att), Value: []any{picture}})
			continue
		}
		blocks = append(blocks, linkBlock(att))
	}
	return blocks
}

func checklistBlock(checklist Checklist) core.Block {
	items := slices.Clone(checklist.CheckItems)
	slices.SortStableFunc(items, func(a, b CheckItem) int { return cmp.Compare(a.Pos, b.Pos) })
	value := make([]any, 0, len(items))
	for _, item := range items {
		value = append(value, map[string]any{"text": clean(item.Name), "done": strings.EqualFold(item.State, "complete")})
	}
	label := clean(checklist.Name)
	if label == "" {
		label = fallbackChecklist
	}
	return core.Block{
		ID:    newBlockID(),
		Type:  core.BlockChecklist,
		Label: label,
		// Shaped as every checklist is: each item under an id of its own.
		Value: blockvalue.Coerce(core.BlockChecklist, value),
	}
}

// linkBlock keeps an attachment as a link to where it is.
func linkBlock(att Attachment) core.Block {
	return core.Block{ID: newBlockID(), Type: core.BlockURL, Label: attachmentName(att), Value: att.URL}
}

func linkBlocks(atts []Attachment) []core.Block {
	blocks := make([]core.Block, 0, len(atts))
	for _, att := range atts {
		blocks = append(blocks, linkBlock(att))
	}
	return blocks
}

// imageExtensions are the endings a link is shown as a picture for.
var imageExtensions = []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".svg"}

func isImage(att Attachment) bool {
	if strings.HasPrefix(strings.ToLower(att.MimeType), "image/") {
		return true
	}
	return slices.Contains(imageExtensions, strings.ToLower(path.Ext(att.URL))) ||
		slices.Contains(imageExtensions, strings.ToLower(path.Ext(att.Name)))
}
