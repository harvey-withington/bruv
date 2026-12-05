package logging

import (
	"bytes"
	"errors"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
)

var day = time.Date(2027, 3, 14, 9, 0, 0, 0, time.UTC)

// restore puts the process's loggers back once the test is over.
func restore(t *testing.T) {
	t.Helper()
	before := slog.Default()
	t.Cleanup(func() {
		slog.SetDefault(before)
		log.SetOutput(os.Stderr)
	})
}

func TestStartLogsToTodaysFileAndTheConsole(t *testing.T) {
	restore(t)
	data := datadir.At(t.TempDir())
	var console bytes.Buffer
	stop, err := Start(data, &console, day)
	if err != nil {
		t.Fatal(err)
	}
	slog.Info("listening", "port", 9870)
	log.Print("an old-style line")
	stop()

	raw, err := os.ReadFile(filepath.Join(Dir(data), "bruv-2027-03-14.log"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"msg=listening", "port=9870", "an old-style line"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("the file lacks %q:\n%s", want, raw)
		}
		if !strings.Contains(console.String(), want) {
			t.Errorf("the console lacks %q:\n%s", want, console.String())
		}
	}

	// Stopped, the log goes on to the console alone.
	slog.Info("after the stop")
	if after, _ := os.ReadFile(filepath.Join(Dir(data), "bruv-2027-03-14.log")); len(after) != len(raw) {
		t.Error("the file was written after the stop")
	}
	if !strings.Contains(console.String(), "after the stop") {
		t.Error("the console was dropped with the file")
	}
}

type broken struct{}

func (broken) Write([]byte) (int, error) { return 0, errors.New("no console") }

func TestALogWithNoConsoleStillReachesTheFile(t *testing.T) {
	restore(t)
	data := datadir.At(t.TempDir())
	stop, err := Start(data, broken{}, day)
	if err != nil {
		t.Fatal(err)
	}
	slog.Info("from the service")
	stop()
	raw, _ := os.ReadFile(filepath.Join(Dir(data), "bruv-2027-03-14.log"))
	if !strings.Contains(string(raw), "from the service") {
		t.Errorf("the file = %q", raw)
	}
}

func TestStartDeletesLogsOlderThanAWeekAndNothingElse(t *testing.T) {
	restore(t)
	data := datadir.At(t.TempDir())
	dir := Dir(data)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]time.Duration{
		"bruv-2027-03-01.log": 13 * 24 * time.Hour, // old: goes
		"bruv-2027-03-10.log": 4 * 24 * time.Hour,  // recent: stays
		"notes.txt":           30 * 24 * time.Hour, // not a log: stays
	}
	for name, age := range files {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		when := day.Add(-age)
		if err := os.Chtimes(path, when, when); err != nil {
			t.Fatal(err)
		}
	}
	stop, err := Start(data, &bytes.Buffer{}, day)
	if err != nil {
		t.Fatal(err)
	}
	stop()
	for name, want := range map[string]bool{"bruv-2027-03-01.log": false, "bruv-2027-03-10.log": true, "notes.txt": true, "bruv-2027-03-14.log": true} {
		_, err := os.Stat(filepath.Join(dir, name))
		if (err == nil) != want {
			t.Errorf("%s: there = %v, want %v", name, err == nil, want)
		}
	}
}

func TestStartWithNoLogsFolderLogsToTheConsoleAndSaysWhy(t *testing.T) {
	restore(t)
	root := t.TempDir()
	// A file where the logs folder would be.
	if err := os.WriteFile(filepath.Join(root, "logs"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	var console bytes.Buffer
	stop, err := Start(datadir.At(root), &console, day)
	if err == nil {
		t.Fatal("no error")
	}
	slog.Info("still heard")
	stop()
	if !strings.Contains(console.String(), "still heard") {
		t.Errorf("the console = %q", console.String())
	}
}
