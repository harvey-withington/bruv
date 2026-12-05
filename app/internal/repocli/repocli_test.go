package repocli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
)

// cli runs `repo` commands against one data folder.
type cli struct {
	t    *testing.T
	data string
}

func newCLI(t *testing.T) *cli {
	return &cli{t: t, data: t.TempDir()}
}

// run answers the exit code and what was printed, out then err.
func (c *cli) run(args ...string) (int, string, string) {
	c.t.Helper()
	var out, errs bytes.Buffer
	code := Run(append([]string{"-data", c.data}, args...), &out, &errs)
	return code, out.String(), errs.String()
}

// ok runs a command that must succeed and answers what it printed.
func (c *cli) ok(args ...string) string {
	c.t.Helper()
	code, out, errs := c.run(args...)
	if code != 0 {
		c.t.Fatalf("repo %s = %d: %s", strings.Join(args, " "), code, errs)
	}
	return out
}

// repos is the list as a server started on the folder would read it.
func (c *cli) repos() []app.RepoInfo {
	c.t.Helper()
	svc, err := app.New(app.Options{Data: datadir.At(c.data)})
	if err != nil {
		c.t.Fatal(err)
	}
	defer svc.Close()
	return svc.Server().ListRepos()
}

func (c *cli) folder(name string) string {
	return filepath.Join(c.t.TempDir(), name)
}

func TestListWithNoVaultsSaysHowToAddOne(t *testing.T) {
	c := newCLI(t)
	if out := c.ok("list"); !strings.Contains(out, "repo add <folder>") {
		t.Errorf("list = %q", out)
	}
}

func TestAddMakesAVaultNamedAfterItsFolderOrAsTold(t *testing.T) {
	c := newCLI(t)
	home := c.folder("Home")
	out := c.ok("add", home)
	if !strings.Contains(out, "Added Home") || !strings.Contains(out, "restarted") {
		t.Errorf("add = %q", out)
	}
	c.ok("add", "-name", "Work things", c.folder("work"))
	c.ok("add", c.folder("side"), "-name", "Side") // the flag after the folder

	repos := c.repos()
	if len(repos) != 3 || repos[0].Name != "Home" || repos[0].Path != home || repos[1].Name != "Work things" || repos[2].Name != "Side" {
		t.Fatalf("repos = %+v", repos)
	}
	if _, err := os.Stat(filepath.Join(home, "manifest.json")); err != nil {
		t.Errorf("no vault was made in the folder: %v", err)
	}

	list := c.ok("list")
	for _, want := range []string{"ID", "FOLDER", repos[0].ID, "Work things", home, "on"} {
		if !strings.Contains(list, want) {
			t.Errorf("list lacks %q:\n%s", want, list)
		}
	}
}

func TestAddTakesTheVaultAlreadyInAFolderAndRefusesItTwice(t *testing.T) {
	first := newCLI(t)
	folder := first.folder("shared")
	first.ok("add", "-name", "Shared", folder)

	second := newCLI(t) // another server's data folder
	second.ok("add", "-name", "Ignored", folder)
	if repos := second.repos(); len(repos) != 1 || repos[0].Name != "Shared" || repos[0].ID != first.repos()[0].ID {
		t.Errorf("repos = %+v", repos)
	}
	if code, _, errs := second.run("add", folder); code != 1 || !strings.Contains(errs, "already here") {
		t.Errorf("a second add = %d %q", code, errs)
	}
}

func TestDisableEnableRenameAndRemoveByIdPrefixOrName(t *testing.T) {
	c := newCLI(t)
	folder := c.folder("Home")
	c.ok("add", folder)
	id := c.repos()[0].ID

	c.ok("disable", "Home")
	if !c.repos()[0].Disabled {
		t.Error("not off")
	}
	if list := c.ok("list"); !strings.Contains(list, "off") {
		t.Errorf("list = %q", list)
	}
	c.ok("enable", id[:6])
	if c.repos()[0].Disabled {
		t.Error("not back on")
	}

	if out := c.ok("rename", id, "Home", "base"); !strings.Contains(out, "Home is now Home base.") {
		t.Errorf("rename = %q", out)
	}
	if got := c.repos()[0].Name; got != "Home base" {
		t.Errorf("name = %q", got)
	}

	if out := c.ok("remove", "Home base"); !strings.Contains(out, folder) {
		t.Errorf("remove = %q", out)
	}
	if len(c.repos()) != 0 {
		t.Error("still listed")
	}
	if _, err := os.Stat(filepath.Join(folder, "manifest.json")); err != nil {
		t.Errorf("removing touched the folder: %v", err)
	}
}

func TestAWordThatFitsNoVaultOrSeveralNamesNone(t *testing.T) {
	c := newCLI(t)
	c.ok("add", "-name", "Twin", c.folder("a"))
	c.ok("add", "-name", "Twin", c.folder("b"))

	code, _, errs := c.run("disable", "Twin")
	if code != 1 || !strings.Contains(errs, "could be any of") || !strings.Contains(errs, c.repos()[1].ID) {
		t.Errorf("an ambiguous name = %d %q", code, errs)
	}
	code, _, errs = c.run("disable", "nobody")
	if code != 1 || !strings.Contains(errs, `no vault is "nobody"`) {
		t.Errorf("an unknown name = %d %q", code, errs)
	}
	// Three characters of an id are too few to stand for it.
	if code, _, _ = c.run("disable", c.repos()[0].ID[:3]); code != 1 {
		t.Errorf("a short prefix = %d", code)
	}
	for _, repo := range c.repos() {
		if repo.Disabled {
			t.Errorf("%s was turned off", repo.ID)
		}
	}
}

func TestMisuseSaysHowAndExitsTwo(t *testing.T) {
	c := newCLI(t)
	for name, args := range map[string][]string{
		"no command":            {},
		"an unknown command":    {"destroy"},
		"add with no folder":    {"add"},
		"add with two folders":  {"add", "a", "b"},
		"enable with no vault":  {"enable"},
		"rename with no name":   {"rename", "x"},
		"remove with two words": {"remove", "a", "b"},
		"list with a word":      {"list", "all"},
		"an unknown flag":       {"-nope", "list"},
	} {
		code, out, errs := c.run(args...)
		if code != 2 || out != "" || !strings.Contains(strings.ToLower(errs), "usage") {
			t.Errorf("%s: %d, out %q, err %q", name, code, out, errs)
		}
	}
	if out := c.ok("help"); !strings.Contains(out, "Commands:") {
		t.Errorf("help = %q", out)
	}
}
