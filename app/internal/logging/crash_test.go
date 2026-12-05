package logging

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/datadir"
)

// crashEnv names the data folder for TestMain's stand-in process, which
// keeps crash reports there and then dies of a panic in a goroutine.
const crashEnv = "BRUV_TEST_CRASH_IN"

func TestMain(m *testing.M) {
	if root := os.Getenv(crashEnv); root != "" {
		if _, err := KeepCrashes(datadir.At(root), "2.0.0", day); err != nil {
			fmt.Println("KeepCrashes:", err)
			os.Exit(3)
		}
		go func() { panic("the scheduler fell over") }()
		time.Sleep(10 * time.Second)
		os.Exit(4) // the panic should have ended the process first
	}
	os.Exit(m.Run())
}

func crashFiles(t *testing.T, data datadir.Dir) []string {
	t.Helper()
	entries, err := os.ReadDir(CrashDir(data))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestACrashLeavesAReportWithEveryStack(t *testing.T) {
	root := t.TempDir()
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), crashEnv+"="+root)
	if err := cmd.Run(); err == nil {
		t.Fatal("the stand-in process didn't crash")
	}
	names := crashFiles(t, datadir.At(root))
	if len(names) != 1 || names[0] != "crash-2027-03-14_09-00-00-2.0.0.log" {
		t.Fatalf("reports = %v", names)
	}
	raw, err := os.ReadFile(filepath.Join(root, "crashes", names[0]))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"panic: the scheduler fell over", "goroutine "} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("the report lacks %q:\n%s", want, raw)
		}
	}
}

func TestACleanStopLeavesNoReport(t *testing.T) {
	data := datadir.At(t.TempDir())
	stop, err := KeepCrashes(data, "dev build/1", day)
	if err != nil {
		t.Fatal(err)
	}
	if names := crashFiles(t, data); len(names) != 1 || names[0] != "crash-2027-03-14_09-00-00-dev_build_1.log" {
		t.Errorf("while running: %v", names)
	}
	stop()
	if names := crashFiles(t, data); len(names) != 0 {
		t.Errorf("after a clean stop: %v", names)
	}
}

func TestStartingTidiesEmptyReportsAndKeepsTheNewest(t *testing.T) {
	data := datadir.At(t.TempDir())
	dir := CrashDir(data)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("crash-2027-01-01_00-00-00-2.0.0.log", "") // a run that was killed: nothing crashed
	write("notes.txt", "")                           // not a report: left alone
	for i := range 25 {
		write(fmt.Sprintf("crash-2027-02-%02d_00-00-00-2.0.0.log", i+1), "panic: x")
	}
	stop, err := KeepCrashes(data, "2.0.0", day)
	if err != nil {
		t.Fatal(err)
	}
	stop()

	names := crashFiles(t, data)
	// notes.txt and the 19 newest: room was left for this run's own.
	if len(names) != 20 {
		t.Fatalf("%d files: %v", len(names), names)
	}
	joined := strings.Join(names, " ")
	if strings.Contains(joined, "2027-01-01") || strings.Contains(joined, "2027-02-06") || !strings.Contains(joined, "2027-02-07") || !strings.Contains(joined, "notes.txt") {
		t.Errorf("kept %v", names)
	}
}

func TestBeginStartsBothAndStopsThem(t *testing.T) {
	restore(t)
	data := datadir.At(t.TempDir())
	stop := Begin(data, "2.0.0")
	if len(crashFiles(t, data)) != 1 {
		t.Error("no crash report is open")
	}
	stop()
	if len(crashFiles(t, data)) != 0 {
		t.Error("the empty crash report was left")
	}
	logs, _ := os.ReadDir(Dir(data))
	if len(logs) != 1 {
		t.Errorf("logs = %v", logs)
	}
}
