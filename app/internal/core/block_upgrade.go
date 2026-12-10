package core

import "strings"

// UpgradeBlocks brings blocks of a retired type up to the type that
// replaced it, in place, and reports whether any changed. It runs on every
// card and template read and on every edit, so an older vault, an older
// client or an import never leaves a retired type behind; the next save
// keeps the new shape. cardID is the card the blocks are on ("" for a
// template), for an address that names one of its attachments by id alone.
//
// Image became Media: the one picture, with its caption, as a media
// block's only item. The item's id comes from the block's, so reading the
// same old card twice gives the same item.
func UpgradeBlocks(cardID string, blocks []Block) bool {
	changed := false
	for i := range blocks {
		if blocks[i].Type == BlockImage {
			blocks[i].Type = BlockMedia
			blocks[i].Value = imageAsMedia(cardID, blocks[i].ID, blocks[i].Value)
			changed = true
		}
	}
	return changed
}

// imageAsMedia is an image block's value as a media block's: a bare
// address (what the earliest clients wrote), {url, caption}, or a list
// already in media's shape.
func imageAsMedia(cardID, blockID string, value any) []any {
	var url, caption string
	switch v := value.(type) {
	case []any:
		return v
	case string:
		url = v
	case map[string]any:
		url, _ = v["url"].(string)
		caption, _ = v["caption"].(string)
	}
	url = strings.TrimSpace(url)
	if url == "" {
		return []any{}
	}
	// A bare attachment id names one of this card's attachments.
	if strings.HasPrefix(url, "att-") && cardID != "" {
		url = "attachment:" + cardID + "/" + url
	}
	item := map[string]any{"id": "med-" + blockID, "url": url}
	if caption = strings.TrimSpace(caption); caption != "" {
		item["caption"] = caption
	}
	return []any{item}
}
