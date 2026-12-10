package core

import (
	"reflect"
	"testing"
)

func TestUpgradeBlocksMakesAnImageAMediaBlockOfItsPicture(t *testing.T) {
	blocks := []Block{
		{ID: "b1", Type: BlockImage, Label: "Cover", Key: "cover", Value: map[string]any{"url": " https://a.example/c.png ", "caption": "A cat"}},
		{ID: "b2", Type: BlockImage, Value: "att-9"},
		{ID: "b3", Type: BlockImage, Value: nil},
		{ID: "b4", Type: BlockImage, Value: map[string]any{"url": ""}},
		{ID: "b5", Type: BlockImage, Value: []any{map[string]any{"id": "m", "url": "x.png"}}},
		{ID: "b6", Type: BlockText, Value: "left alone"},
	}
	if !UpgradeBlocks("card-1", blocks) {
		t.Fatal("reported no change")
	}
	want := [][]any{
		{map[string]any{"id": "med-b1", "url": "https://a.example/c.png", "caption": "A cat"}},
		{map[string]any{"id": "med-b2", "url": "attachment:card-1/att-9"}},
		{},
		{},
		{map[string]any{"id": "m", "url": "x.png"}},
	}
	for i, value := range want {
		if blocks[i].Type != BlockMedia || !reflect.DeepEqual(blocks[i].Value, value) {
			t.Errorf("block %d = %s %#v, want media %#v", i, blocks[i].Type, blocks[i].Value, value)
		}
	}
	if blocks[0].Label != "Cover" || blocks[0].Key != "cover" {
		t.Errorf("label and key = %q %q, want them kept", blocks[0].Label, blocks[0].Key)
	}
	if blocks[5].Type != BlockText || blocks[5].Value != "left alone" {
		t.Errorf("text block = %+v", blocks[5])
	}
	if UpgradeBlocks("card-1", blocks) {
		t.Error("a second pass reported a change")
	}
}

func TestUpgradeBlocksLeavesABareAttachmentIdInATemplate(t *testing.T) {
	blocks := []Block{{ID: "b", Type: BlockImage, Value: "att-1"}}
	UpgradeBlocks("", blocks)
	if got := blocks[0].Value.([]any)[0].(map[string]any)["url"]; got != "att-1" {
		t.Errorf("url = %v", got)
	}
}
