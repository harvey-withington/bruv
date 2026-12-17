package bridge

import (
	"path/filepath"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/uncliengine"
)

func TestTheWindowReachesTheAppsOwnUncliWhicheverServerItShows(t *testing.T) {
	s := &Shell{local: localServer{URL: "http://127.0.0.1:9871", Token: "own"}}
	got, err := s.GetLocalUncli()
	if err != nil {
		t.Fatal(err)
	}
	if got.URL != "http://127.0.0.1:9871/uncli" || got.Token != "own" {
		t.Errorf("reaches %q with %q, want the app's own server's /uncli with its own token", got.URL, got.Token)
	}
	// One that isn't running says why, for the chat to say so.
	if got.Ready || got.Reason != uncliengine.ReasonFailed {
		t.Errorf("no engine: %+v", got)
	}
}

func TestAChatsSessionIsKeptOnThisComputer(t *testing.T) {
	s := serverShell(t)
	s.uncliChats = uncliengine.OpenChats(filepath.Join(t.TempDir(), "uncli_chats.json"))
	if err := s.UpdateLocalUncliChat("bruv/r/card/c1", "s1"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.GetLocalUncliChat("bruv/r/card/c1"); err != nil || got != "s1" {
		t.Errorf("got %q, %v", got, err)
	}
	// With UNCLI not running there are no CLIs to choose from, and no failure.
	if got, err := s.ListLocalUncliProviders(); err != nil || len(got) != 0 {
		t.Errorf("providers: %v, %v", got, err)
	}
}
