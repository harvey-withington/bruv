// Package repocli is the `repo` command: the list of vaults a BRUV Server
// serves, kept from a terminal on the server's own machine. It works on
// the data folder directly, with no server running and no device token:
// being able to write that folder is the permission.
//
// A running server reads the list when it starts, so it has to be
// restarted to see a change made here.
package repocli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/harvey-withington/bruv-2.0/app/internal/app"
	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
)

const usage = `Usage: repo [-data <folder>] <command>

Commands:
  list                      List the vaults
  add <folder> [-name N]    Add the vault in a folder, or make a new one there
  enable <vault>            Turn a vault back on
  disable <vault>           Turn a vault off without forgetting it
  remove <vault>            Forget a vault (its folder is left alone)
  rename <vault> <name>     Change a vault's name

<vault> is its id, the start of its id (4 characters or more), or its name.
-data is the server's data folder (default the user's, or $` + datadir.EnvOverride + `).
A running BRUV Server has to be restarted to see a change.
`

const restartNote = "A running BRUV Server has to be restarted to see this."

// Run does what a `repo` command line asks and returns the exit code.
// args are what follows "repo".
func Run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("repo", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprint(stderr, usage) }
	dataDir := flags.String("data", "", "")
	flags.StringVar(dataDir, "config", "", "")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	rest := flags.Args()
	if len(rest) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	command, ok := commands[rest[0]]
	if !ok {
		if rest[0] == "help" {
			fmt.Fprint(stdout, usage)
			return 0
		}
		fmt.Fprintf(stderr, "repo: there is no %q command\n\n%s", rest[0], usage)
		return 2
	}

	data := datadir.At(*dataDir)
	if *dataDir == "" {
		var err error
		if data, err = datadir.Default(); err != nil {
			fmt.Fprintln(stderr, "repo:", err)
			return 1
		}
	}
	svc, err := app.New(app.Options{Data: data})
	if err != nil {
		fmt.Fprintln(stderr, "repo:", err)
		return 1
	}
	defer svc.Close()

	err = command(svc.Server(), rest[1:], stdout)
	var misuse usageError
	if errors.As(err, &misuse) {
		fmt.Fprintln(stderr, "usage: repo", string(misuse))
		return 2
	}
	if err != nil {
		fmt.Fprintf(stderr, "repo %s: %v\n", rest[0], err)
		return 1
	}
	return 0
}

// usageError is a command given the wrong arguments; its text is how the
// command is written.
type usageError string

func (e usageError) Error() string { return string(e) }

type command func(server *app.ServerAPI, args []string, out io.Writer) error

var commands = map[string]command{
	"list":    list,
	"ls":      list,
	"add":     add,
	"enable":  func(s *app.ServerAPI, args []string, out io.Writer) error { return setDisabled(s, args, out, false) },
	"disable": func(s *app.ServerAPI, args []string, out io.Writer) error { return setDisabled(s, args, out, true) },
	"remove":  remove,
	"rm":      remove,
	"rename":  rename,
}

func list(server *app.ServerAPI, args []string, out io.Writer) error {
	if len(args) != 0 {
		return usageError("list")
	}
	repos := server.ListRepos()
	if len(repos) == 0 {
		fmt.Fprintln(out, "No vaults yet. Add one with: repo add <folder>")
		return nil
	}
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "ID\tNAME\tSTATUS\tFOLDER")
	for _, repo := range repos {
		fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", repo.ID, repo.Name, status(repo.Disabled), repo.Path)
	}
	return table.Flush()
}

func add(server *app.ServerAPI, args []string, out io.Writer) error {
	const how = "add <folder> [-name N]"
	flags := flag.NewFlagSet("repo add", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	name := flags.String("name", "", "")
	// The folder may come before the flag or after it.
	var folders []string
	for len(args) > 0 {
		if err := flags.Parse(args); err != nil {
			return usageError(how)
		}
		if args = flags.Args(); len(args) > 0 {
			folders = append(folders, args[0])
			args = args[1:]
		}
	}
	if len(folders) != 1 {
		return usageError(how)
	}
	draft := app.RepoDraft{Path: folders[0], Name: *name}
	if draft.Name == "" {
		// A new vault needs a name; one already in the folder keeps its own.
		if abs, err := filepath.Abs(draft.Path); err == nil {
			draft.Name = filepath.Base(abs)
		}
	}
	repo, err := server.CreateRepo(draft)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Added %s\n  ID:     %s\n  Folder: %s\n%s\n", repo.Name, repo.ID, repo.Path, restartNote)
	return nil
}

func setDisabled(server *app.ServerAPI, args []string, out io.Writer, disabled bool) error {
	verb := "enable"
	if disabled {
		verb = "disable"
	}
	if len(args) != 1 {
		return usageError(verb + " <vault>")
	}
	repo, err := find(server, args[0])
	if err != nil {
		return err
	}
	if _, err := server.UpdateRepo(repo.ID, app.RepoEdit{Disabled: &disabled}); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s is %s.\n%s\n", repo.Name, status(disabled), restartNote)
	return nil
}

func remove(server *app.ServerAPI, args []string, out io.Writer) error {
	if len(args) != 1 {
		return usageError("remove <vault>")
	}
	repo, err := find(server, args[0])
	if err != nil {
		return err
	}
	if err := server.DeleteRepo(repo.ID); err != nil {
		return err
	}
	fmt.Fprintf(out, "Forgot %s. Its folder was left alone: %s\n%s\n", repo.Name, repo.Path, restartNote)
	return nil
}

func rename(server *app.ServerAPI, args []string, out io.Writer) error {
	if len(args) < 2 {
		return usageError("rename <vault> <name>")
	}
	repo, err := find(server, args[0])
	if err != nil {
		return err
	}
	name := strings.Join(args[1:], " ")
	renamed, err := server.UpdateRepo(repo.ID, app.RepoEdit{Name: &name})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s is now %s.\n%s\n", repo.Name, renamed.Name, restartNote)
	return nil
}

// minPrefix is how much of an id has to be typed for it to stand for the
// whole.
const minPrefix = 4

// find is the vault a word names: its id, the start of its id, or its
// name. A word that fits more than one vault names none of them.
func find(server *app.ServerAPI, word string) (app.RepoInfo, error) {
	repos := server.ListRepos()
	var matches []app.RepoInfo
	for _, repo := range repos {
		if repo.ID == word {
			return repo, nil
		}
		if (len(word) >= minPrefix && strings.HasPrefix(repo.ID, word)) || repo.Name == word {
			matches = append(matches, repo)
		}
	}
	switch len(matches) {
	case 0:
		return app.RepoInfo{}, fmt.Errorf("no vault is %q (repo list shows them)", word)
	case 1:
		return matches[0], nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%q could be any of:", word)
	for _, match := range matches {
		fmt.Fprintf(&b, "\n  %s  %s", match.ID, match.Name)
	}
	return app.RepoInfo{}, errors.New(b.String())
}

func status(disabled bool) string {
	if disabled {
		return "off"
	}
	return "on"
}
