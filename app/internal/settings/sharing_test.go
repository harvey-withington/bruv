package settings

import (
	"os"
	"testing"

	"github.com/harvey-withington/bruv/app/internal/core"
	"github.com/harvey-withington/bruv/app/internal/datadir"
)

func openSharing(t *testing.T) (*SharingStore, datadir.Dir) {
	t.Helper()
	data := datadir.At(t.TempDir())
	store, err := OpenSharing(data)
	if err != nil {
		t.Fatal(err)
	}
	return store, data
}

func TestSharingStartsOffAndAwakeOnlyWhenPluggedIn(t *testing.T) {
	store, _ := openSharing(t)
	got, err := store.Get()
	if err != nil || got != (Sharing{KeepAwake: AwakePluggedIn}) {
		t.Fatalf("Get = %+v, %v", got, err)
	}
}

func TestSharingChangesOnlyWhatTheEditNames(t *testing.T) {
	store, _ := openSharing(t)
	on := true
	if _, err := store.Update(SharingEdit{Enabled: &on}); err != nil {
		t.Fatal(err)
	}
	always := AwakeAlways
	got, err := store.Update(SharingEdit{KeepAwake: &always})
	if err != nil || got != (Sharing{Enabled: true, KeepAwake: AwakeAlways}) {
		t.Fatalf("Update = %+v, %v", got, err)
	}
}

func TestSharingRefusesAnUnknownWayToStayAwake(t *testing.T) {
	store, _ := openSharing(t)
	odd := "sometimes"
	if _, err := store.Update(SharingEdit{KeepAwake: &odd}); core.CodeOf(err) != core.ErrInvalid {
		t.Fatalf("Update = %v, want invalid", err)
	}
}

func TestAHandEditedWayToStayAwakeIsRepaired(t *testing.T) {
	store, data := openSharing(t)
	path, err := data.Client("sharing.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"enabled":true,"keep_awake":"forever"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := store.Get()
	if err != nil || got != (Sharing{Enabled: true, KeepAwake: AwakePluggedIn}) {
		t.Fatalf("Get = %+v, %v", got, err)
	}
}
