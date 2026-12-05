//go:build windows

package update

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// TaskName is the scheduled task the installer registers. BRUV 2 installs
// beside BRUV 1.0, so its name says which.
const TaskName = "BRUV 2 update"

// taskAccess lets administrators and SYSTEM do anything with the task,
// and any signed-in user read and start it, never change it.
const taskAccess = "D:(A;;FA;;;BA)(A;;FA;;;SY)(A;;GRGX;;;AU)"

// registerScript registers the task through the Task Scheduler's own
// API, since schtasks.exe can't give a task access of its own. What it
// needs comes in the environment, so no path is quoted into a script.
const registerScript = `$ErrorActionPreference = 'Stop'
$s = New-Object -ComObject Schedule.Service
$s.Connect()
$d = $s.NewTask(0)
$d.RegistrationInfo.Description = 'Installs BRUV 2 updates from its releases on GitHub, checked against their SHA-256. Any user may start it; only an administrator may change it.'
$d.Principal.RunLevel = 1
$d.Settings.MultipleInstances = 2
$d.Settings.DisallowStartIfOnBatteries = $false
$d.Settings.StopIfGoingOnBatteries = $false
$d.Settings.ExecutionTimeLimit = 'PT30M'
$a = $d.Actions.Create(0)
$a.Path = $env:BRUV_UPDATE_PROGRAM
$a.Arguments = 'update apply'
$a.WorkingDirectory = Split-Path $env:BRUV_UPDATE_PROGRAM
$s.GetFolder('\').RegisterTaskDefinition($env:BRUV_UPDATE_TASK, $d, 6, 'SYSTEM', $null, 5, $env:BRUV_UPDATE_ACCESS) | Out-Null
`

func hidden(c *exec.Cmd) *exec.Cmd {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	return c
}

// Supported is nil: Windows has the updater.
func Supported() error { return nil }

// RegisterTask registers (or replaces) the task that runs program's
// updater. It needs an administrator: the installer runs it.
func RegisterTask(program string) error {
	c := hidden(exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", registerScript))
	c.Env = append(os.Environ(), "BRUV_UPDATE_PROGRAM="+program, "BRUV_UPDATE_TASK="+TaskName, "BRUV_UPDATE_ACCESS="+taskAccess)
	if out, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("couldn't register the %q task: %v: %s", TaskName, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// UnregisterTask removes the task; with none there, it does nothing.
func UnregisterTask() error {
	if !TaskInstalled() {
		return nil
	}
	if out, err := hidden(exec.Command("schtasks.exe", "/Delete", "/TN", TaskName, "/F")).CombinedOutput(); err != nil {
		return fmt.Errorf("couldn't remove the %q task: %v: %s", TaskName, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// TaskInstalled is whether the task is there for this user to start.
func TaskInstalled() bool {
	return hidden(exec.Command("schtasks.exe", "/Query", "/TN", TaskName)).Run() == nil
}

// StartTask starts the updater. It returns once the task has started.
func StartTask() error {
	if out, err := hidden(exec.Command("schtasks.exe", "/Run", "/TN", TaskName)).CombinedOutput(); err != nil {
		return fmt.Errorf("couldn't start the %q task: %v: %s", TaskName, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// spawn starts program with args outside this process, and outside the
// task's job where Windows allows it, and does not wait for it.
func spawn(program string, args []string) error {
	start := func(flags uint32) error {
		c := exec.Command(program, args...)
		c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: flags}
		if err := c.Start(); err != nil {
			return err
		}
		return c.Process.Release()
	}
	base := uint32(windows.CREATE_NO_WINDOW | windows.CREATE_NEW_PROCESS_GROUP)
	if err := start(base | windows.CREATE_BREAKAWAY_FROM_JOB); err == nil {
		return nil
	}
	return start(base)
}

// runInstaller runs a downloaded installer silently and waits for it.
func runInstaller(ctx context.Context, installer string) error {
	return hidden(exec.CommandContext(ctx, installer, "/S")).Run()
}

// desktopSessions are the sessions program is running in as the desktop
// app: the service runs in session 0 and is the installer's to restart.
func desktopSessions(program string) []uint32 {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snap)
	var sessions []uint32
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snap, &entry); err == nil; err = windows.Process32Next(snap, &entry) {
		if !strings.EqualFold(windows.UTF16ToString(entry.ExeFile[:]), filepath.Base(program)) {
			continue
		}
		if path, ok := imagePath(entry.ProcessID); !ok || !strings.EqualFold(path, program) {
			continue
		}
		var session uint32
		if windows.ProcessIdToSessionId(entry.ProcessID, &session) != nil || session == 0 {
			continue
		}
		if !contains(sessions, session) {
			sessions = append(sessions, session)
		}
	}
	return sessions
}

func contains(list []uint32, v uint32) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func imagePath(pid uint32) (string, bool) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", false
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
		return "", false
	}
	return windows.UTF16ToString(buf[:n]), true
}

// relaunchIn starts program's desktop app, in the tray, as the user
// signed in to session. Only SYSTEM may do this.
func relaunchIn(program string, session uint32) error {
	var token windows.Token
	if err := windows.WTSQueryUserToken(session, &token); err != nil {
		return err
	}
	defer token.Close()
	var env *uint16
	if err := windows.CreateEnvironmentBlock(&env, token, false); err != nil {
		return err
	}
	defer windows.DestroyEnvironmentBlock(env)
	line, err := windows.UTF16PtrFromString(windows.EscapeArg(program) + " " + TrayFlag)
	if err != nil {
		return err
	}
	dir, err := windows.UTF16PtrFromString(filepath.Dir(program))
	if err != nil {
		return err
	}
	desktop, err := windows.UTF16PtrFromString(`winsta0\default`)
	if err != nil {
		return err
	}
	start := func(flags uint32) error {
		si := windows.StartupInfo{Cb: uint32(unsafe.Sizeof(windows.StartupInfo{})), Desktop: desktop}
		var pi windows.ProcessInformation
		if err := windows.CreateProcessAsUser(token, nil, line, nil, nil, false, flags, env, dir, &si, &pi); err != nil {
			return err
		}
		windows.CloseHandle(pi.Thread)
		windows.CloseHandle(pi.Process)
		return nil
	}
	err = start(windows.CREATE_UNICODE_ENVIRONMENT | windows.CREATE_BREAKAWAY_FROM_JOB)
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		err = start(windows.CREATE_UNICODE_ENVIRONMENT)
	}
	return err
}
