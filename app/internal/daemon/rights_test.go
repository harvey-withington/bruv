package daemon

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// What a fresh Windows service's descriptor looks like (sc sdshow).
const freshService = "D:(A;;CCLCSWRPWPDTLOCRRC;;;SY)(A;;CCDCLCSWRPWPDTLOCRSDRCWDWO;;;BA)(A;;CCLCSWLOCRRC;;;IU)(A;;CCLCSWLOCRRC;;;SU)S:(AU;FA;CCDCLCSWRPWPDTLOCRSDRCWDWO;;;WD)"

const harvey = "S-1-5-21-1004336348-1177238915-682003330-1001"

func TestGrantControlAddsOneACEToTheDACLAndKeepsTheRest(t *testing.T) {
	got, err := grantControl(freshService, harvey)
	if err != nil {
		t.Fatal(err)
	}
	want := "D:(A;;CCLCSWRPWPDTLOCRRC;;;SY)(A;;CCDCLCSWRPWPDTLOCRSDRCWDWO;;;BA)(A;;CCLCSWLOCRRC;;;IU)(A;;CCLCSWLOCRRC;;;SU)" +
		"(A;;CCLCRPWPLORC;;;" + harvey + ")" +
		"S:(AU;FA;CCDCLCSWRPWPDTLOCRSDRCWDWO;;;WD)"
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	// Installing again (every update does) adds nothing more.
	again, err := grantControl(got, harvey)
	if err != nil || again != got {
		t.Errorf("granting twice changed it: %s, %v", again, err)
	}
}

func TestGrantControlFindsTheDACLWhereverItIs(t *testing.T) {
	for name, c := range map[string]struct{ in, want string }{
		"DACL only":           {"D:(A;;GA;;;SY)", "D:(A;;GA;;;SY)(A;;CCLCRPWPLORC;;;" + harvey + ")"},
		"owner and group":     {"O:SYG:SYD:(A;;GA;;;SY)", "O:SYG:SYD:(A;;GA;;;SY)(A;;CCLCRPWPLORC;;;" + harvey + ")"},
		"DACL flags":          {"D:P(A;;GA;;;SY)S:(AU;FA;GA;;;WD)", "D:P(A;;GA;;;SY)(A;;CCLCRPWPLORC;;;" + harvey + ")S:(AU;FA;GA;;;WD)"},
		"an empty DACL":       {"D:", "D:(A;;CCLCRPWPLORC;;;" + harvey + ")"},
		"a group named after": {"G:DUD:(A;;GA;;;SY)", "G:DUD:(A;;GA;;;SY)(A;;CCLCRPWPLORC;;;" + harvey + ")"},
	} {
		got, err := grantControl(c.in, harvey)
		if err != nil || got != c.want {
			t.Errorf("%s: %s, %v\nwant %s", name, got, err, c.want)
		}
	}
}

func TestGrantControlAddsWhatAnExistingACELacks(t *testing.T) {
	// The account may already query the service, but not start it.
	in := "D:(A;;CCLCRC;;;" + harvey + ")"
	got, err := grantControl(in, harvey)
	if err != nil || got != in+"(A;;CCLCRPWPLORC;;;"+harvey+")" {
		t.Errorf("got %s, %v", got, err)
	}
	// A deny for the account is not an allow.
	in = "D:(D;;CCLCRPWPLORC;;;" + harvey + ")"
	if got, _ := grantControl(in, harvey); got == in {
		t.Error("a deny ACE was taken for the rights")
	}
}

func TestGrantControlRefusesWhatItCannotUse(t *testing.T) {
	if _, err := grantControl(freshService, "harvey"); err == nil {
		t.Error("a name was taken for a SID")
	}
	if _, err := grantControl("O:SYG:SY", harvey); err == nil {
		t.Error("a descriptor without a DACL was changed")
	}
}

func TestInstallLetsTheInstallerAndOthersControlTheService(t *testing.T) {
	r := newRig(t, "windows", map[string]string{"PROGRAMDATA": t.TempDir()})
	if code := r.Run([]string{"install", "-grant", `RIPPED\kid`, "-grant", "S-1-5-32-545"}); code != 0 {
		t.Fatalf("install = %d: %s", code, r.errs.String())
	}
	if want := [][]string{{`RIPPED\kid`, "S-1-5-32-545"}}; !reflect.DeepEqual(r.granted, want) {
		t.Errorf("granted %v, want %v", r.granted, want)
	}
	if !strings.Contains(r.out.String(), `RIPPED\kid`) {
		t.Errorf("the report = %q", r.out.String())
	}

	// Updating in place grants again, so a new -grant is added too.
	r.existing = true
	if code := r.Run([]string{"install"}); code != 0 {
		t.Fatalf("install = %d: %s", code, r.errs.String())
	}
	if len(r.granted) != 2 || len(r.granted[1]) != 0 {
		t.Errorf("granted %v", r.granted)
	}
}

func TestGrantSignedInAddsWhoeverIsAtTheScreen(t *testing.T) {
	r := newRig(t, "windows", map[string]string{"PROGRAMDATA": t.TempDir()})
	r.signedIn = func() (string, error) { return `DEVIANT\kid`, nil }
	if code := r.Run([]string{"install", "-grant-signed-in"}); code != 0 {
		t.Fatalf("install = %d: %s", code, r.errs.String())
	}
	// No one at the screen (the updater, as SYSTEM): no one added.
	r.signedIn = func() (string, error) { return "", nil }
	if code := r.Run([]string{"install", "-grant-signed-in"}); code != 0 {
		t.Fatalf("install = %d: %s", code, r.errs.String())
	}
	if want := [][]string{{`DEVIANT\kid`}, nil}; !reflect.DeepEqual(r.granted, want) {
		t.Errorf("granted %v, want %v", r.granted, want)
	}
}

func TestAnInstallThatCannotGrantControlStillInstallsAndSaysSo(t *testing.T) {
	r := newRig(t, "windows", map[string]string{"PROGRAMDATA": t.TempDir()})
	r.grantErr = errors.New("access denied")
	if code := r.Run([]string{"install"}); code != 0 {
		t.Fatalf("install = %d: %s", code, r.errs.String())
	}
	if !strings.Contains(r.errs.String(), "will need an administrator: access denied") || !strings.Contains(r.out.String(), "installed and running") {
		t.Errorf("out %q, err %q", r.out.String(), r.errs.String())
	}
	if code := r.Run([]string{"install", "-grant", ""}); code != 2 {
		t.Errorf("an empty -grant = %d", code)
	}
}

func TestAddrOf(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--server", "-addr", "0.0.0.0:9871", "-data", "D:/d"}, "0.0.0.0:9871"},
		{[]string{"--server", "--addr=127.0.0.1:9000"}, "127.0.0.1:9000"},
		{[]string{"--server"}, "127.0.0.1:9870"},
	} {
		if got := addrOf(c.args); got != c.want {
			t.Errorf("addrOf(%v) = %q, want %q", c.args, got, c.want)
		}
	}
}
