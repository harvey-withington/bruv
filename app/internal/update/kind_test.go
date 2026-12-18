package update

import (
	"path/filepath"
	"testing"
)

func TestAnInstallsKindIsWhereItsProgramIs(t *testing.T) {
	local := filepath.FromSlash("C:/Users/harvey/AppData/Local")
	for _, c := range []struct {
		program string
		want    Kind
	}{
		{"C:/Users/harvey/AppData/Local/Programs/BRUV 2/bruv.exe", PerUser},
		// A server from before BRUV Server had a program of its own runs bruv.exe.
		{"C:/Program Files/Good Egg Software/BRUV 2/bruv.exe", Machine},
		{"C:/Program Files/Good Egg Software/BRUV 2/bruv-server.exe", Machine},
		{"C:/Users/harvey/AppData/LocalLow/bruv.exe", Machine},
		{"C:/Users/harvey/AppData/Local", Machine},
	} {
		if got := KindOf(filepath.FromSlash(c.program), local); got != c.want {
			t.Errorf("KindOf(%s) = %v, want %v", c.program, got, c.want)
		}
	}
	if KindOf(filepath.FromSlash("C:/Users/harvey/AppData/Local/Programs/BRUV 2/bruv.exe"), "") != Machine {
		t.Error("with no local folder known, an install is taken as machine-wide")
	}
}

func TestEachKindUpdatesFromItsOwnInstaller(t *testing.T) {
	if PerUser.Setup() != DesktopSetup || Machine.Setup() != ServerSetup {
		t.Errorf("PerUser %s, Machine %s", PerUser.Setup(), Machine.Setup())
	}
}
