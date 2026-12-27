package app

import (
	"testing"
	"time"

	"github.com/harvey-withington/bruv/app/internal/chat"
	"github.com/harvey-withington/bruv/app/internal/uncliengine"
)

func TestDeletingUpwardsSaysWhichProjectsChatsWent(t *testing.T) {
	for name, remove := range map[string]func(*fixture) error{
		"project": func(f *fixture) error { return f.api.DeleteProject(f.project) },
		"stream":  func(f *fixture) error { return f.api.DeleteStream(f.stream) },
		"brand":   func(f *fixture) error { return f.api.DeleteBrand(f.brand) },
	} {
		f := newFixture(t)
		f.drain()
		ok(t, remove(f))
		var told []chat.ChatRef
		for _, ev := range f.drain() {
			if gone, is := ev.Payload.(ChatsDeleted); is {
				told = append(told, gone.Chats...)
			}
		}
		if len(told) != 1 || told[0] != (chat.ChatRef{Kind: chat.KindProject, ID: f.project}) {
			t.Errorf("%s: told of %+v", name, told)
		}
	}
}

func TestADeletedCardsChatLeavesTheServersUncli(t *testing.T) {
	svc := withUncli(t)
	shareUncli(t, svc)
	gone := uncliengine.ChatMeta{Repo: "r1", Kind: uncliengine.KindCard, ID: "c1"}
	kept := uncliengine.ChatMeta{Repo: "r1", Kind: uncliengine.KindCard, ID: "c2"}
	ok(t, svc.Server().UpdateUncliChat(gone.String(), "s1"))
	ok(t, svc.Server().UpdateUncliChat(kept.String(), "s2"))

	svc.deleteUncliChat(gone)
	for deadline := time.Now().Add(5 * time.Second); svc.UncliOwns("s1"); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the deleted card's chat is still recorded")
		}
	}
	if !svc.UncliOwns("s2") {
		t.Error("another card's chat went too")
	}
}
