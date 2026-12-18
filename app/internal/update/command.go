package update

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/harvey-withington/bruv/app/internal/fsutil"
)

// TrayFlag starts the desktop app in the tray, with no window: how the
// updater brings it back.
const TrayFlag = "--tray"

// The programs in an install's folder: the desktop app, and BRUV Server's
// own, which the service, its tray and the updater's task run.
const (
	DesktopProgram = "bruv.exe"
	ServerProgram  = "bruv-server.exe"
)

// trayArg is the argument that starts BRUV Server's tray (servertray)
// rather than the desktop app.
const trayArg = "tray"

// relaunchProgram is the program in folder that is started again with
// arg: the desktop app for TrayFlag, BRUV Server's program for its tray
// (the desktop app's, in an install from before there were two).
func relaunchProgram(folder, arg string, exists func(string) bool) string {
	if arg != TrayFlag {
		if server := filepath.Join(folder, ServerProgram); exists(server) {
			return server
		}
	}
	return filepath.Join(folder, DesktopProgram)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// runFlag marks the updater's own copy, started by `update apply`.
const runFlag = "--run"

// updaterName is the copy of the program the updater runs as. The
// installer ends every process running the installed program, so the
// updater can't be one of them.
const updaterName = "bruv-updater.exe"

const commandUsage = `usage: bruv update <command>

  register     register the scheduled task that installs BRUV Server's updates (administrator)
  unregister   remove it (administrator)
  apply        install the newest release, if it is newer (what the task, or the
               desktop app installed per user, runs)
`

// Command runs "bruv update ...": version is this build's. It returns the
// exit code.
func Command(args []string, version string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, commandUsage)
		return 2
	}
	program, err := os.Executable()
	if err == nil {
		program, err = filepath.EvalSymlinks(program)
	}
	if err != nil {
		fmt.Fprintf(stderr, "bruv update: %v\n", err)
		return 1
	}
	switch {
	case args[0] == "register":
		err = RegisterTask(program)
	case args[0] == "unregister":
		err = UnregisterTask()
	case args[0] == "apply" && len(args) == 3 && args[1] == runFlag:
		err = apply(args[2], version)
	case args[0] == "apply" && len(args) == 1:
		err = handOver(program)
	default:
		fmt.Fprint(stderr, commandUsage)
		return 2
	}
	if err != nil {
		fmt.Fprintf(stderr, "bruv update %s: %v\n", args[0], err)
		return 1
	}
	if args[0] != "apply" {
		fmt.Fprintf(stdout, "bruv update %s: done\n", args[0])
	}
	return 0
}

// handOver copies the program into its update folder and starts the copy
// to install the update, then returns: the installer would end this
// process, and the copy with it were it this one's child.
func handOver(program string) error {
	folder := Folder(program)
	updater := filepath.Join(folder, updaterName)
	if err := copyFile(program, updater); err != nil {
		// The copy in use is an updater already at work.
		release, lockErr := fsutil.TryLock(filepath.Join(folder, lockName), "updater")
		if errors.Is(lockErr, fsutil.ErrLocked) {
			return nil
		}
		if lockErr == nil {
			release()
		}
		return err
	}
	return spawn(updater, []string{"update", "apply", runFlag, program})
}

const lockName = "updater.lock"

// apply is the updater's copy at work on program.
func apply(program, version string) error {
	folder := Folder(program)
	release, err := fsutil.TryLock(filepath.Join(folder, lockName), "updater")
	if err != nil {
		return err
	}
	defer release()
	logFile, err := os.OpenFile(filepath.Join(folder, "update.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer logFile.Close()
	log := func(format string, args ...any) {
		fmt.Fprintf(logFile, "%s  %s\r\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, args...))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Minute)
	defer cancel()
	kind := KindOf(program, os.Getenv("LOCALAPPDATA"))
	// How each session's program is started again: the desktop app, or
	// BRUV Server's tray where that was all it ran. Installed per user,
	// the updater runs as that user, and starts the app again only in its
	// own session; as SYSTEM, in every session it was running in.
	var again map[uint32]string
	a := &Applier{
		Folder:  folder,
		Current: version,
		Client:  &http.Client{Timeout: 10 * time.Minute},
		URL:     ReleasesURL,
		Setup:   kind.Setup(),
		Install: runInstaller,
		Sessions: func() []uint32 {
			var sessions []uint32
			sessions, again = runningSessions(program)
			if kind == PerUser {
				sessions = ownSession(sessions)
			}
			return sessions
		},
		Relaunch: func(session uint32) error {
			if kind == PerUser {
				return relaunchHere(program)
			}
			return relaunchIn(program, session, again[session])
		},
		Now: time.Now,
		Log: log,
	}
	return a.Run(ctx)
}

func copyFile(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close())
}
