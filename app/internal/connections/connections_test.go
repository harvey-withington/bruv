package connections

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/datadir"
)

var added = time.Date(2027, 3, 14, 9, 0, 0, 0, time.UTC)

func open(t *testing.T) (*Store, string) {
	t.Helper()
	root := t.TempDir()
	store, err := Open(datadir.At(root))
	if err != nil {
		t.Fatal(err)
	}
	store.now = func() time.Time { return added }
	return store, filepath.Join(root, "clientdata", "connections.json")
}

func must[T any](value T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
}

func wantCode(t *testing.T, err error, code core.ErrorCode) {
	t.Helper()
	if err == nil || core.CodeOf(err) != code {
		t.Errorf("error = %v, want one of kind %s", err, code)
	}
}

func TestADeviceStartsKnowingNoServerButItsOwn(t *testing.T) {
	store, path := open(t)
	list := must(store.List())(t)
	if list.Active != "" || list.Connections == nil || len(list.Connections) != 0 {
		t.Errorf("list = %+v", list)
	}
	if active := must(store.Active())(t); active != nil {
		t.Errorf("active = %+v", active)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("reading wrote the file")
	}
}

func TestCreateKeepsAServerAndItsTokenOutOfTheList(t *testing.T) {
	store, path := open(t)
	made := must(store.Create(ConnectionDraft{Name: " Home server ", URL: " http://ripped:9870/ ", DeviceToken: " tok-1 "}))(t)
	if made.ID == "" || made.Name != "Home server" || made.URL != "http://ripped:9870" || !made.AddedAt.Equal(added) {
		t.Errorf("made = %+v", made)
	}
	list := must(store.List())(t)
	if len(list.Connections) != 1 || list.Connections[0] != made || list.Active != "" {
		t.Errorf("list = %+v", list)
	}

	// In the shape BRUV 1.0 kept, in this device's own zone.
	raw := string(must(os.ReadFile(path))(t))
	for _, want := range []string{`"active": ""`, `"connections"`, `"device_token": "tok-1"`, `"url": "http://ripped:9870"`, `"added_at"`} {
		if !strings.Contains(raw, want) {
			t.Errorf("the file lacks %s:\n%s", want, raw)
		}
	}
	if runtime.GOOS != "windows" {
		if mode := must(os.Stat(path))(t).Mode().Perm(); mode != 0o600 {
			t.Errorf("the file holding tokens is %v", mode)
		}
	}
}

func TestAServerIsCalledByItsOwnNameUntilTheUserNamesIt(t *testing.T) {
	store, _ := open(t)
	made := must(store.Create(ConnectionDraft{URL: "http://ripped.tail1234.ts.net:9870", DeviceToken: "t"}))(t)
	if got := must(store.LearnName(made.ID, "RIPPED"))(t); got.Name != "RIPPED" {
		t.Errorf("learnt = %+v", got)
	}
	// The server was renamed: so is the entry.
	if got := must(store.LearnName(made.ID, "Home"))(t); got.Name != "Home" {
		t.Errorf("learnt again = %+v", got)
	}
	if active := must(store.List())(t).Connections[0]; active.Name != "Home" {
		t.Errorf("listed = %+v", active)
	}
	must(store.Rename(made.ID, "My server"))(t)
	if got := must(store.LearnName(made.ID, "RIPPED"))(t); got.Name != "My server" {
		t.Errorf("the user's name was replaced: %+v", got)
	}
	_, err := store.LearnName("nobody", "x")
	wantCode(t, err, core.ErrNotFound)
}

func TestAServerWithNoNameIsCalledByItsHost(t *testing.T) {
	store, _ := open(t)
	if made := must(store.Create(ConnectionDraft{URL: "ripped.tail1234.ts.net:9870", DeviceToken: "t"}))(t); made.Name != "ripped.tail1234.ts.net" || made.URL != "http://ripped.tail1234.ts.net:9870" {
		t.Errorf("made = %+v", made)
	}
}

func TestPairingAgainWithAServerTakesTheNewTokenAndKeepsTheEntry(t *testing.T) {
	store, _ := open(t)
	first := must(store.Create(ConnectionDraft{Name: "Home", URL: "http://ripped:9870", DeviceToken: "old"}))(t)
	ok(t, store.SetActive(first.ID))
	again := must(store.Create(ConnectionDraft{URL: "http://ripped:9870/", DeviceToken: "new"}))(t)
	if again.ID != first.ID || again.Name != "Home" {
		t.Errorf("again = %+v, first = %+v", again, first)
	}
	if list := must(store.List())(t); len(list.Connections) != 1 || list.Active != first.ID {
		t.Errorf("list = %+v", list)
	}
	if active := must(store.Active())(t); active == nil || active.DeviceToken != "new" {
		t.Errorf("active = %+v", active)
	}
	renamed := must(store.Create(ConnectionDraft{Name: "Ripped", URL: "http://ripped:9870", DeviceToken: "new"}))(t)
	if renamed.Name != "Ripped" {
		t.Errorf("a name given the second time wasn't taken: %+v", renamed)
	}
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestSetActiveChoosesAServerOrTheAppsOwn(t *testing.T) {
	store, _ := open(t)
	home := must(store.Create(ConnectionDraft{Name: "Home", URL: "http://ripped:9870", DeviceToken: "tok"}))(t)
	ok(t, store.SetActive(home.ID))
	active := must(store.Active())(t)
	if active == nil || active.URL != "http://ripped:9870" || active.DeviceToken != "tok" {
		t.Errorf("active = %+v", active)
	}
	ok(t, store.SetActive(""))
	if active := must(store.Active())(t); active != nil {
		t.Errorf("active = %+v", active)
	}
	wantCode(t, store.SetActive("nobody"), core.ErrNotFound)
}

func TestRenameAndDelete(t *testing.T) {
	store, _ := open(t)
	home := must(store.Create(ConnectionDraft{Name: "Home", URL: "http://ripped:9870", DeviceToken: "tok"}))(t)
	work := must(store.Create(ConnectionDraft{Name: "Work", URL: "https://bruv.example", DeviceToken: "tok2"}))(t)

	if got := must(store.Rename(home.ID, "  Ripped "))(t); got.Name != "Ripped" || got.ID != home.ID {
		t.Errorf("renamed = %+v", got)
	}
	_, err := store.Rename(home.ID, "  ")
	wantCode(t, err, core.ErrInvalid)
	_, err = store.Rename("nobody", "x")
	wantCode(t, err, core.ErrNotFound)

	// Deleting the one in use falls back to the app's own server.
	ok(t, store.SetActive(home.ID))
	ok(t, store.Delete(home.ID))
	list := must(store.List())(t)
	if list.Active != "" || len(list.Connections) != 1 || list.Connections[0].ID != work.ID {
		t.Errorf("list = %+v", list)
	}
	wantCode(t, store.Delete(home.ID), core.ErrNotFound)

	// Deleting another leaves the one in use in use.
	ok(t, store.SetActive(work.ID))
	other := must(store.Create(ConnectionDraft{URL: "http://other:9870", DeviceToken: "t"}))(t)
	ok(t, store.Delete(other.ID))
	if list := must(store.List())(t); list.Active != work.ID {
		t.Errorf("active = %q", list.Active)
	}
}

func TestCreateRefusesWhatIsNotAServersAddressOrHasNoToken(t *testing.T) {
	store, _ := open(t)
	for name, draft := range map[string]ConnectionDraft{
		"no address":                 {DeviceToken: "t"},
		"no token":                   {URL: "http://ripped:9870"},
		"a file address":             {URL: "file:///c/x", DeviceToken: "t"},
		"an address with a path":     {URL: "http://ripped:9870/app", DeviceToken: "t"},
		"an address with a password": {URL: "http://me:pw@ripped:9870", DeviceToken: "t"},
		"an address with a query":    {URL: "http://ripped:9870?x=1", DeviceToken: "t"},
		"nonsense":                   {URL: "http://", DeviceToken: "t"},
	} {
		if _, err := store.Create(draft); core.CodeOf(err) != core.ErrInvalid {
			t.Errorf("%s: %v", name, err)
		}
	}
	if list := must(store.List())(t); len(list.Connections) != 0 {
		t.Errorf("list = %+v", list)
	}
}

func TestCleanURL(t *testing.T) {
	for raw, want := range map[string]string{
		"ripped:9870":             "http://ripped:9870",
		" https://bruv.example/ ": "https://bruv.example",
		"HTTP://Ripped:9870":      "http://Ripped:9870",
		"100.64.0.7:9870":         "http://100.64.0.7:9870",
	} {
		if got, err := CleanURL(raw); err != nil || got != want {
			t.Errorf("CleanURL(%q) = %q, %v", raw, got, err)
		}
	}
}

func TestAnActiveIdNothingAnswersToIsTheAppsOwnServer(t *testing.T) {
	store, path := open(t)
	ok(t, os.MkdirAll(filepath.Dir(path), 0o755))
	ok(t, os.WriteFile(path, []byte(`{"active":"gone","connections":[]}`), 0o600))
	if list := must(store.List())(t); list.Active != "" {
		t.Errorf("active = %q", list.Active)
	}
	if active := must(store.Active())(t); active != nil {
		t.Errorf("active = %+v", active)
	}
}

func TestAFileThatCannotBeReadIsAnErrorNotAnEmptyList(t *testing.T) {
	store, path := open(t)
	ok(t, os.MkdirAll(filepath.Dir(path), 0o755))
	ok(t, os.WriteFile(path, []byte(`{not json`), 0o600))
	if _, err := store.List(); err == nil {
		t.Error("a broken file was read as no servers: saving would then lose them")
	}
	if _, err := store.Create(ConnectionDraft{URL: "http://ripped:9870", DeviceToken: "t"}); err == nil {
		t.Error("a broken file was written over")
	}
}

func TestFindURLGivesTheSavedServerWithItsToken(t *testing.T) {
	store, _ := open(t)
	if _, ok, err := store.FindURL("http://127.0.0.1:9870"); ok || err != nil {
		t.Fatalf("an empty list found %v, %v", ok, err)
	}
	saved := must(store.Create(ConnectionDraft{URL: "http://127.0.0.1:9870/", DeviceToken: "tok"}))(t)
	found, ok, err := store.FindURL("127.0.0.1:9870")
	if !ok || err != nil || found.ID != saved.ID || found.DeviceToken != "tok" {
		t.Errorf("FindURL = %+v, %v, %v", found, ok, err)
	}
}
