package launch

import (
	"reflect"
	"testing"
)

func TestChoose(t *testing.T) {
	type want struct {
		mode mode
		rest []string
	}
	for name, c := range map[string]struct {
		args    []string
		env     string
		managed bool
		want    want
	}{
		"a double click":                          {nil, "", false, want{desktop, nil}},
		"--server":                                {[]string{"--server", "-addr", "0.0.0.0:9870"}, "", false, want{server, []string{"-addr", "0.0.0.0:9870"}}},
		"-server, anywhere in the line":           {[]string{"-addr", ":1", "-server"}, "", false, want{server, []string{"-addr", ":1"}}},
		"the environment":                         {[]string{"-addr", ":1"}, "server", false, want{server, []string{"-addr", ":1"}}},
		"another mode in the environment is none": {nil, "desktop", false, want{desktop, nil}},
		"service":                                 {[]string{"service", "install", "-repo", "D:/v"}, "", false, want{serviceCommand, []string{"install", "-repo", "D:/v"}}},
		"repo":                                    {[]string{"repo", "list"}, "", false, want{repoCommand, []string{"list"}}},
		"repo, though the environment asks for the server": {[]string{"repo", "list"}, "server", false, want{repoCommand, []string{"list"}}},
		"pair":                     {[]string{"pair", "--address", "https://bruv.example"}, "", false, want{pairCommand, []string{"--address", "https://bruv.example"}}},
		"tray":                     {[]string{"tray"}, "", false, want{trayCommand, []string{}}},
		"tray pair":                {[]string{"tray", "pair"}, "", false, want{trayCommand, []string{"pair"}}},
		"link-local-server":        {[]string{"link-local-server"}, "", false, want{linkCommand, []string{}}},
		"--version starts nothing": {[]string{"--version"}, "", false, want{versionCommand, nil}},
		"version":                  {[]string{"version"}, "server", false, want{versionCommand, nil}},
		"-v":                       {[]string{"-v"}, "", false, want{versionCommand, nil}},
		// Started by the service manager, it is the server whatever the line says.
		"started by the system":                {[]string{"--server", "-addr", ":1", "-data", "D:/d"}, "", true, want{managedServer, []string{"-addr", ":1", "-data", "D:/d"}}},
		"started by the system, with no flags": {nil, "", true, want{managedServer, []string{}}},
	} {
		getenv := func(string) string { return c.env }
		gotMode, gotRest := choose(c.args, getenv, c.managed, true)
		if gotMode != c.want.mode || (len(gotRest)+len(c.want.rest) > 0 && !reflect.DeepEqual(gotRest, c.want.rest)) {
			t.Errorf("%s: %v %v, want %v %v", name, gotMode, gotRest, c.want.mode, c.want.rest)
		}
	}
}

func TestChooseLeavesItsArgumentsAsTheyWere(t *testing.T) {
	args := []string{"--server", "-addr", ":1"}
	choose(args, func(string) string { return "" }, false, true)
	if !reflect.DeepEqual(args, []string{"--server", "-addr", ":1"}) {
		t.Errorf("args = %v", args)
	}
}

func TestBRUVServersProgramIsTheServerWhereTheDesktopAppWouldBe(t *testing.T) {
	none := func(string) string { return "" }
	if got, rest := choose([]string{"-addr", "127.0.0.1:9891"}, none, false, false); got != server || !reflect.DeepEqual(rest, []string{"-addr", "127.0.0.1:9891"}) {
		t.Errorf("with flags: %v %v", got, rest)
	}
	if got, _ := choose(nil, none, false, false); got != server {
		t.Errorf("a double click: %v", got)
	}
	if got, _ := choose([]string{"tray", "pair"}, none, false, false); got != trayCommand {
		t.Errorf("tray pair: %v", got)
	}
}
