package push

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
)

// sent is one message a test's push service was handed.
type sent struct {
	endpoint string
	message  Message
	keys     keyPair
}

// fake is a Push whose push services are a function: status answers for
// an endpoint (200 when it has nothing to say).
type fake struct {
	*Push
	data   datadir.Dir
	posts  []sent
	status map[string]int
	fail   map[string]error
}

func newFake(t *testing.T) *fake {
	t.Helper()
	f := &fake{data: datadir.At(t.TempDir()), status: map[string]int{}, fail: map[string]error{}}
	f.open(t)
	return f
}

// open opens the push files again, as a restart would.
func (f *fake) open(t *testing.T) {
	t.Helper()
	p, err := Open(f.data)
	if err != nil {
		t.Fatal(err)
	}
	p.post = func(_ context.Context, payload []byte, sub subscription, keys keyPair) (int, error) {
		var m Message
		if err := json.Unmarshal(payload, &m); err != nil {
			t.Errorf("payload %q: %v", payload, err)
		}
		f.posts = append(f.posts, sent{endpoint: sub.Endpoint, message: m, keys: keys})
		if err := f.fail[sub.Endpoint]; err != nil {
			return 0, err
		}
		if status := f.status[sub.Endpoint]; status != 0 {
			return status, nil
		}
		return 201, nil
	}
	f.Push = p
}

func draft(endpoint string) PushSubscriptionDraft {
	return PushSubscriptionDraft{Endpoint: endpoint, P256dh: "key", Auth: "auth"}
}

func TestTheServersKeysAreMadeOnceAndKept(t *testing.T) {
	f := newFake(t)
	first, err := f.Status("d1")
	if err != nil || first.PublicKey == "" || first.Subscribed {
		t.Fatalf("status = %+v, %v", first, err)
	}
	f.open(t)
	again, err := f.Status("d1")
	if err != nil || again.PublicKey != first.PublicKey {
		t.Errorf("after a restart the key is %q, was %q (%v)", again.PublicKey, first.PublicKey, err)
	}
	path, _ := f.data.Server(keysFile)
	raw, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(raw), `"private_key"`) {
		t.Errorf("keys file: %q, %v", raw, err)
	}
}

func TestKeysThatCannotBeReadAreSaidSo(t *testing.T) {
	f := newFake(t)
	path, _ := f.data.Server(keysFile)
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Status("d1"); core.CodeOf(err) != core.ErrInternal {
		t.Errorf("status: %v", err)
	}
}

func TestADeviceSubscribesAndUnsubscribes(t *testing.T) {
	f := newFake(t)
	if f.Any() {
		t.Error("subscribed before anyone asked")
	}
	if err := f.Subscribe("d1", draft("https://push.example/one")); err != nil {
		t.Fatal(err)
	}
	if status, _ := f.Status("d1"); !status.Subscribed {
		t.Error("d1 is not subscribed")
	}
	if status, _ := f.Status("d2"); status.Subscribed {
		t.Error("d2 is subscribed by d1's subscription")
	}
	// It is kept across a restart.
	f.open(t)
	if !f.Any() {
		t.Error("the subscription was not kept")
	}
	if err := f.Unsubscribe("d1"); err != nil {
		t.Fatal(err)
	}
	if err := f.Unsubscribe("d1"); err != nil {
		t.Errorf("unsubscribing twice: %v", err)
	}
	if f.Any() {
		t.Error("still subscribed")
	}
}

func TestOnlyARealSubscriptionIsTaken(t *testing.T) {
	f := newFake(t)
	for name, bad := range map[string]PushSubscriptionDraft{
		"plain http":       draft("http://192.168.1.1/admin"),
		"no address":       draft(""),
		"not an address":   draft("push.example/one"),
		"no key":           {Endpoint: "https://push.example/one", Auth: "auth"},
		"no shared secret": {Endpoint: "https://push.example/one", P256dh: "key"},
	} {
		if err := f.Subscribe("d1", bad); core.CodeOf(err) != core.ErrInvalid {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := f.Subscribe("", draft("https://push.example/one")); core.CodeOf(err) != core.ErrInvalid {
		t.Errorf("with no device: %v", err)
	}
	if f.Any() {
		t.Error("something was filed")
	}
}

func TestSendReachesEveryDeviceSignedAsThisServer(t *testing.T) {
	f := newFake(t)
	_ = f.Subscribe("d1", draft("https://push.example/one"))
	_ = f.Subscribe("d2", draft("https://push.example/two"))
	// Subscribing again replaces: one message a device.
	_ = f.Subscribe("d2", draft("https://push.example/two-new"))

	n, err := f.Send(context.Background(), Message{Title: "Due today", Body: "Plan the launch", URL: "/#/c/c1", Tag: "n1"})
	if err != nil || n != 2 {
		t.Fatalf("sent %d, %v", n, err)
	}
	if len(f.posts) != 2 || f.posts[0].endpoint != "https://push.example/one" || f.posts[1].endpoint != "https://push.example/two-new" {
		t.Fatalf("posts = %+v", f.posts)
	}
	status, _ := f.Status("d1")
	if got := f.posts[0]; got.message != (Message{Title: "Due today", Body: "Plan the launch", URL: "/#/c/c1", Tag: "n1"}) || got.keys.PublicKey != status.PublicKey || got.keys.PrivateKey == "" {
		t.Errorf("post = %+v", got)
	}
}

func TestALongBodyIsCutToWhatAPushCarries(t *testing.T) {
	f := newFake(t)
	_ = f.Subscribe("d1", draft("https://push.example/one"))
	if _, err := f.Send(context.Background(), Message{Title: "T", Body: strings.Repeat("é", 1000)}); err != nil {
		t.Fatal(err)
	}
	body := []rune(f.posts[0].message.Body)
	if len(body) != maxBody || body[len(body)-1] != '…' {
		t.Errorf("body is %d runes, ending %q", len(body), body[len(body)-1])
	}
}

func TestASubscriptionThePushServiceSaysIsGoneIsDropped(t *testing.T) {
	f := newFake(t)
	_ = f.Subscribe("d1", draft("https://push.example/gone"))
	_ = f.Subscribe("d2", draft("https://push.example/two"))
	f.status["https://push.example/gone"] = 410

	n, err := f.Send(context.Background(), Message{Title: "T"})
	if err != nil || n != 1 {
		t.Fatalf("sent %d, %v", n, err)
	}
	if status, _ := f.Status("d1"); status.Subscribed {
		t.Error("the gone subscription was kept")
	}
	if status, _ := f.Status("d2"); !status.Subscribed {
		t.Error("the live subscription was dropped")
	}
}

func TestAFailureIsReportedAndTheOthersStillGetTheirs(t *testing.T) {
	f := newFake(t)
	_ = f.Subscribe("d1", draft("https://push.example/down"))
	_ = f.Subscribe("d2", draft("https://push.example/busy"))
	_ = f.Subscribe("d3", draft("https://push.example/three"))
	f.fail["https://push.example/down"] = errors.New("no route to host")
	f.status["https://push.example/busy"] = 503

	n, err := f.Send(context.Background(), Message{Title: "T"})
	if n != 1 || err == nil || !strings.Contains(err.Error(), "no route to host") {
		t.Errorf("sent %d, %v", n, err)
	}
	// A failure that may pass keeps its subscription.
	for _, id := range []string{"d1", "d2", "d3"} {
		if status, _ := f.Status(id); !status.Subscribed {
			t.Errorf("%s lost its subscription", id)
		}
	}
}

func TestSendingWithNobodySubscribedSendsNothing(t *testing.T) {
	f := newFake(t)
	if n, err := f.Send(context.Background(), Message{Title: "T"}); n != 0 || err != nil || len(f.posts) != 0 {
		t.Errorf("sent %d, %v, posts %+v", n, err, f.posts)
	}
}
