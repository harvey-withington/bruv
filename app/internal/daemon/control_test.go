package daemon

import (
	"path/filepath"
	"testing"
)

func TestDataFolderOfTheInstalledService(t *testing.T) {
	env := map[string]string{"PROGRAMDATA": `C:\ProgramData`}
	getenv := func(name string) string { return env[name] }
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--server", "-addr", "0.0.0.0:9870", "-data", `D:\bruv`}, `D:\bruv`},
		{[]string{"--server", "--config=E:/old"}, "E:/old"},
		// Installed without one: the folder an install on Windows gives.
		{[]string{"--server"}, filepath.Join(`C:\ProgramData`, "bruv-2")},
	} {
		if got := dataFolderOf(c.args, getenv); got != c.want {
			t.Errorf("dataFolderOf(%v) = %q, want %q", c.args, got, c.want)
		}
	}
	if got := dataFolderOf([]string{"--server"}, func(string) string { return "" }); got != "" {
		t.Errorf("with no PROGRAMDATA = %q", got)
	}
}

func TestServiceStateWords(t *testing.T) {
	for state, want := range map[ServiceState]string{NotInstalled: "not installed", Stopped: "stopped", Starting: "starting", Stopping: "stopping", Running: "running"} {
		if got := state.String(); got != want {
			t.Errorf("%d = %q, want %q", state, got, want)
		}
	}
}
