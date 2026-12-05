package logging

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
)

const (
	crashFolder = "crashes"
	crashPrefix = "crash-"
	// keepCrashes is how many crash reports are kept; the oldest go first.
	keepCrashes = 20
)

// CrashDir is the folder crash reports are in. They are apart from the
// log so a week's pruning doesn't take them: the bug that shows once a
// month is the one its report is wanted for.
func CrashDir(data datadir.Dir) string {
	return filepath.Join(data.Root(), crashFolder)
}

// KeepCrashes has whatever kills the process (a panic nobody recovered, a
// fatal error of the runtime) written, with every goroutine's stack, to a
// file of its own in the data folder's crashes/. A windowed program and a
// service have no console for it to be read from. The file is named for
// when the process started and the version it was; the result, called on
// a clean stop, removes it again while it is empty.
func KeepCrashes(data datadir.Dir, version string, now time.Time) (stop func(), err error) {
	name := crashPrefix + now.Format("2006-01-02_15-04-05") + "-" + safe(version) + suffix
	path, err := data.Server(crashFolder, name)
	if err != nil {
		return func() {}, fmt.Errorf("making the crashes folder: %w", err)
	}
	tidyCrashes(filepath.Dir(path))
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return func() {}, fmt.Errorf("opening the crash report: %w", err)
	}
	if err := debug.SetCrashOutput(file, debug.CrashOptions{}); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return func() {}, fmt.Errorf("pointing crashes at the report: %w", err)
	}
	// The runtime keeps its own handle on the file.
	_ = file.Close()
	return func() {
		_ = debug.SetCrashOutput(nil, debug.CrashOptions{})
		removeIfEmpty(path)
	}, nil
}

// tidyCrashes removes the empty reports of runs that were killed before
// they could (nothing crashed in them), and all but the newest reports.
func tidyCrashes(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var reports []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasPrefix(name, crashPrefix) || !strings.HasSuffix(name, suffix) {
			continue
		}
		if !removeIfEmpty(filepath.Join(dir, name)) {
			reports = append(reports, name)
		}
	}
	// Named for when they started, so by name is by age.
	slices.Sort(reports)
	for len(reports) >= keepCrashes {
		_ = os.Remove(filepath.Join(dir, reports[0]))
		reports = reports[1:]
	}
}

// removeIfEmpty removes a report nothing was written to, and says whether
// it is gone. One still held open by a process that is running can't be
// removed on Windows, and stays for that process to remove.
func removeIfEmpty(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.Size() > 0 {
		return err != nil
	}
	return os.Remove(path) == nil
}

// safe is text as part of a file name: letters, digits, dots and dashes.
func safe(text string) string {
	out := []byte(text)
	for i, c := range out {
		letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
		if !letter && c != '.' && c != '-' {
			out[i] = '_'
		}
	}
	return string(out)
}

// Begin starts the log file and the crash reports for a process, and
// returns what to call when it stops. Neither failing stops the process:
// it says so in whatever log there is.
func Begin(data datadir.Dir, version string) (stop func()) {
	now := time.Now()
	stopLog, err := Start(data, os.Stderr, now)
	if err != nil {
		slog.Warn("the log is not being kept in a file", "error", err)
	}
	stopCrashes, err := KeepCrashes(data, version, now)
	if err != nil {
		slog.Warn("a crash would leave no report", "error", err)
	}
	return func() {
		stopCrashes()
		stopLog()
	}
}
