package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/harvey-withington/bruv/app/internal/fsutil"
)

// How BRUV updates itself (decision 0007). BRUV is installed for every
// user, in Program Files, so installing a release needs an administrator.
// The installer, which runs as one, registers a scheduled task (TaskName)
// that runs as SYSTEM and that any signed-in user may start but not
// change. The app only starts it: the task itself finds the newest
// release, downloads its installer, checks it against the release's
// SHA256SUMS.txt and installs it silently, so nothing a user could put
// in its way is ever run as SYSTEM. It works in the update folder beside
// the program (in Program Files, so only an administrator can write
// there), where it leaves Progress for the app to read, and afterwards
// starts the desktop app again in each session it was running in.

// The updater's states, as Progress gives them.
const (
	ProgressChecking    = "checking"
	ProgressDownloading = "downloading"
	ProgressInstalling  = "installing"
	ProgressDone        = "done"    // installed: the new version is running
	ProgressCurrent     = "current" // nothing newer to install
	ProgressFailed      = "error"
)

// Progress is what the updater says it is doing: progress.json in the
// update folder.
type Progress struct {
	State   string `json:"state"`
	Version string `json:"version,omitempty"` // the release being installed
	Percent int    `json:"percent,omitempty"`
	Error   string `json:"error,omitempty"`
	At      string `json:"at"` // when it was written (RFC 3339)
}

const progressFile = "progress.json"

// Folder is the update folder beside a program: where the updater runs
// from, downloads to, and says how it is getting on.
func Folder(program string) string { return filepath.Join(filepath.Dir(program), "update") }

// ReadProgress is what the updater last wrote in folder; false when it
// has written nothing yet.
func ReadProgress(folder string) (Progress, bool) {
	raw, err := os.ReadFile(filepath.Join(folder, progressFile))
	if err != nil {
		return Progress{}, false
	}
	var p Progress
	if json.Unmarshal(raw, &p) != nil || p.State == "" {
		return Progress{}, false
	}
	return p, true
}

// Applier installs the newest release over the program it was started
// for. What reaches outside (GitHub, the installer, the sessions) is in
// fields, so tests stand in for it.
type Applier struct {
	// Folder is the update folder.
	Folder string
	// Current is the installed program's version.
	Current string
	Client  *http.Client
	URL     string
	// Setup is the installer it installs (Kind.Setup).
	Setup string
	// Install runs the installer silently and waits for it.
	Install func(ctx context.Context, installer string) error
	// Sessions are those the desktop app is running in now.
	Sessions func() []uint32
	// Relaunch starts the desktop app again in a session.
	Relaunch func(session uint32) error
	Now      func() time.Time
	// Log is told what happens.
	Log func(format string, args ...any)
}

// Run installs the newest release, if it is newer than Current, and says
// how it went in Progress as it goes.
func (a *Applier) Run(ctx context.Context) error {
	a.say(Progress{State: ProgressChecking})
	rel, err := Latest(ctx, a.Client, a.URL, a.Setup)
	if err != nil {
		return a.fail("", err)
	}
	if !Valid(a.Current) || Compare(rel.Version, a.Current) <= 0 {
		a.log("%s is the newest release; %s is installed: nothing to do", rel.Version, a.Current)
		a.say(Progress{State: ProgressCurrent, Version: rel.Version})
		return nil
	}
	a.log("installing %s over %s", rel.Version, a.Current)
	a.say(Progress{State: ProgressDownloading, Version: rel.Version})
	installer, err := Download(ctx, a.Client, rel, filepath.Join(a.Folder, "download"), func(p int) {
		a.say(Progress{State: ProgressDownloading, Version: rel.Version, Percent: p})
	})
	if err != nil {
		return a.fail(rel.Version, err)
	}
	a.say(Progress{State: ProgressInstalling, Version: rel.Version})
	// The installer ends the desktop app: it is started again afterwards
	// wherever it was running, whether or not the install worked.
	sessions := a.Sessions()
	installErr := a.Install(ctx, installer)
	for _, session := range sessions {
		if err := a.Relaunch(session); err != nil {
			a.log("couldn't start BRUV again in session %d: %v", session, err)
		}
	}
	if installErr != nil {
		return a.fail(rel.Version, fmt.Errorf("the installer didn't finish: %w", installErr))
	}
	_ = os.Remove(installer)
	a.log("installed %s", rel.Version)
	a.say(Progress{State: ProgressDone, Version: rel.Version})
	return nil
}

func (a *Applier) fail(version string, err error) error {
	a.log("failed: %v", err)
	a.say(Progress{State: ProgressFailed, Version: version, Error: err.Error()})
	return err
}

func (a *Applier) say(p Progress) {
	p.At = a.Now().UTC().Format(time.RFC3339)
	raw, err := json.Marshal(p)
	if err == nil {
		err = fsutil.WriteFileAtomic(filepath.Join(a.Folder, progressFile), raw, 0o644)
	}
	if err != nil {
		a.log("couldn't say how the update is going: %v", err)
	}
}

func (a *Applier) log(format string, args ...any) {
	if a.Log != nil {
		a.Log(format, args...)
	}
}

// ErrUnsupported is why BRUV can't install an update itself here: only
// the Windows build has the updater.
var ErrUnsupported = errors.New("BRUV installs its own updates only on Windows")
