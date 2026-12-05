package device

import (
	"errors"
	"reflect"
	"testing"
)

func TestOpenUsesEachSystemsOwnOpener(t *testing.T) {
	path := `C:\notes\it's (draft).md`
	for goos, want := range map[string]Command{
		"windows": {Name: "rundll32", Args: []string{"url.dll,FileProtocolHandler", path}},
		"darwin":  {Name: "open", Args: []string{path}},
		"linux":   {Name: "xdg-open", Args: []string{path}},
	} {
		if got := Open(goos, path); !reflect.DeepEqual(got, want) {
			t.Errorf("Open(%s) = %+v, want %+v", goos, got, want)
		}
	}
}

func TestRevealSelectsTheFileWhereTheSystemCan(t *testing.T) {
	for goos, want := range map[string]Command{
		"windows": {Name: "explorer", Args: []string{"/select,", "/w/a/b.md"}},
		"darwin":  {Name: "open", Args: []string{"-R", "/w/a/b.md"}},
		"linux":   {Name: "xdg-open", Args: []string{"/w/a"}}, // its folder is the best it can do
	} {
		if got := Reveal(goos, "/w/a/b.md", "/w/a"); !reflect.DeepEqual(got, want) {
			t.Errorf("Reveal(%s) = %+v, want %+v", goos, got, want)
		}
	}
}

func TestLaunchRunsACommandLineInTheWorkspaceFolder(t *testing.T) {
	got, err := Launch("windows", `C:\work`, "  code .  ")
	if err != nil || !reflect.DeepEqual(got, Command{Name: "cmd", Args: []string{"/C", "code ."}, Dir: `C:\work`, Hidden: true}) {
		t.Errorf("windows: %+v, %v", got, err)
	}
	got, err = Launch("linux", "/work", "code .")
	if err != nil || !reflect.DeepEqual(got, Command{Name: "sh", Args: []string{"-c", "code ."}, Dir: "/work"}) {
		t.Errorf("linux: %+v, %v", got, err)
	}
}

func TestLaunchHandsAnAddressToTheSystem(t *testing.T) {
	got, err := Launch("windows", `C:\work`, "obsidian://open?vault=notes")
	if err != nil || !reflect.DeepEqual(got, Command{Name: "rundll32", Args: []string{"url.dll,FileProtocolHandler", "obsidian://open?vault=notes"}}) {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestLaunchNeedsACommand(t *testing.T) {
	if _, err := Launch("linux", "/work", "   "); !errors.Is(err, ErrNoLaunchCommand) {
		t.Errorf("err = %v", err)
	}
}

func TestIsURL(t *testing.T) {
	for command, want := range map[string]bool{
		"obsidian://open?vault=notes": true,
		"vscode://file/c:/work":       true,
		"x-my.app+v2://go":            true,
		"code .":                      false,
		"start https://example.com":   false, // a command line that happens to hold an address
		"://nothing":                  false,
		"2fast://go":                  false, // a scheme starts with a letter
		"":                            false,
	} {
		if got := IsURL(command); got != want {
			t.Errorf("IsURL(%q) = %v", command, got)
		}
	}
}
