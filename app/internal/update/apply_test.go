package update

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// applier is an Applier over a fake GitHub that records what it did.
type applied struct {
	installed  []string
	relaunched []uint32
}

func newApplier(t *testing.T, current string, installErr error) (*Applier, *applied) {
	t.Helper()
	srv := fakeGitHub(t, []byte("installer"), func(base string) []ghRelease { return []ghRelease{rel(base, "2.0.1", false, true)} })
	got := &applied{}
	return &Applier{
		Folder:  t.TempDir(),
		Current: current,
		Client:  srv.Client(),
		URL:     srv.URL + "/releases",
		Setup:   DesktopSetup,
		Install: func(_ context.Context, installer string) error {
			got.installed = append(got.installed, installer)
			return installErr
		},
		Sessions: func() []uint32 { return []uint32{2, 5} },
		Relaunch: func(s uint32) error { got.relaunched = append(got.relaunched, s); return nil },
		Now:      func() time.Time { return time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC) },
	}, got
}

func TestApplyInstallsANewerReleaseAndRelaunches(t *testing.T) {
	a, got := newApplier(t, "2.0.0", nil)
	if err := a.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(got.installed) != 1 || !slices.Equal(got.relaunched, []uint32{2, 5}) {
		t.Errorf("installed %v, relaunched %v", got.installed, got.relaunched)
	}
	p, ok := ReadProgress(a.Folder)
	if !ok || p.State != ProgressDone || p.Version != "2.0.1" || p.At != "2026-12-05T09:00:00Z" {
		t.Errorf("progress = %+v, %v", p, ok)
	}
}

func TestApplyLeavesTheNewestAlone(t *testing.T) {
	for _, current := range []string{"2.0.1", "2.0.2", "2.0.1+dev.3", "dev"} {
		a, got := newApplier(t, current, nil)
		if err := a.Run(context.Background()); err != nil {
			t.Fatal(err)
		}
		if p, _ := ReadProgress(a.Folder); len(got.installed) != 0 || p.State != ProgressCurrent {
			t.Errorf("%s: installed %v, progress %+v", current, got.installed, p)
		}
	}
}

// A failed install still brings the app back where it was.
func TestApplySaysWhenTheInstallFails(t *testing.T) {
	a, got := newApplier(t, "2.0.0", errors.New("exit status 2"))
	if err := a.Run(context.Background()); err == nil {
		t.Fatal("no error")
	}
	p, _ := ReadProgress(a.Folder)
	if p.State != ProgressFailed || p.Error == "" || len(got.relaunched) != 2 {
		t.Errorf("progress %+v, relaunched %v", p, got.relaunched)
	}
}

func TestReadProgressWithNothingWritten(t *testing.T) {
	if _, ok := ReadProgress(t.TempDir()); ok {
		t.Error("read progress that was never written")
	}
}

func TestTheProgramStartedAgain(t *testing.T) {
	folder := filepath.Join("C:", "Program Files", "BRUV 2")
	both := func(string) bool { return true }
	desktopOnly := func(path string) bool { return filepath.Base(path) == DesktopProgram }
	for _, c := range []struct {
		arg    string
		exists func(string) bool
		want   string
	}{
		{TrayFlag, both, DesktopProgram},
		{trayArg, both, ServerProgram},
		// An install from before BRUV Server had a program of its own.
		{trayArg, desktopOnly, DesktopProgram},
	} {
		if got := relaunchProgram(folder, c.arg, c.exists); got != filepath.Join(folder, c.want) {
			t.Errorf("%s: %s, want %s", c.arg, got, c.want)
		}
	}
}
