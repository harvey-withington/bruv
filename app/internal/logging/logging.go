// Package logging sends BRUV's log to a file a day in the data folder's
// logs/, and to the console when there is one. A service has no console,
// so the file is where its log is.
package logging

import (
	"fmt"
	"io"
	stdlog "log"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
)

const (
	folder = "logs"
	// keepDays is how long a day's file is kept.
	keepDays = 7
	prefix   = "bruv-"
	suffix   = ".log"
)

// Dir is the folder the log files are in.
func Dir(data datadir.Dir) string {
	return filepath.Join(data.Root(), folder)
}

// Start makes the process log to today's file and to console, and
// deletes the files older than a week. The result closes the file. When
// the file can't be opened the log goes to console alone and the error
// says why.
func Start(data datadir.Dir, console io.Writer, now time.Time) (stop func(), err error) {
	path, err := data.Server(folder, prefix+now.Format("2006-01-02")+suffix)
	if err != nil {
		use(console)
		return func() {}, fmt.Errorf("making the logs folder: %w", err)
	}
	prune(filepath.Dir(path), now.AddDate(0, 0, -keepDays))
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		use(console)
		return func() {}, fmt.Errorf("opening the log file: %w", err)
	}
	// The file first: it is the one that must not miss a line.
	use(each{file, console})
	return func() {
		use(console)
		_ = file.Sync()
		_ = file.Close()
	}, nil
}

// use points slog and the standard log at w.
func use(w io.Writer) {
	slog.SetDefault(slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: slog.LevelInfo})))
	stdlog.SetOutput(w)
}

// each writes to every writer, and fails only when all of them do.
// io.MultiWriter stops at the first failure, and under the Windows
// service manager the console's handle is invalid: with the console in
// the list, nothing would reach the file.
type each []io.Writer

func (ws each) Write(p []byte) (int, error) {
	var last error
	written := false
	for _, w := range ws {
		if _, err := w.Write(p); err != nil {
			last = err
			continue
		}
		written = true
	}
	if written {
		return len(p), nil
	}
	return 0, last
}

// prune deletes the log files last written before cutoff. What it can't
// delete stays: housekeeping never stops the server starting.
func prune(dir string, cutoff time.Time) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
			continue
		}
		if info, err := entry.Info(); err == nil && info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(dir, name))
		}
	}
}
