package bridge

import (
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
