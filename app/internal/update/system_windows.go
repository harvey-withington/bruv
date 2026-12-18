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

// runningSessions are the sessions the programs in program's folder (the
// desktop app's and BRUV Server's) are running in for a user (the
// service runs in session 0 and is the installer's to restart), and the
// argument each is to be started again with: TrayFlag for the desktop
// app, in its tray, or trayArg where all it ran was BRUV Server's tray.
func runningSessions(program string) ([]uint32, map[uint32]string) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, nil
	}
	defer windows.CloseHandle(snap)
	var sessions []uint32
	again := map[uint32]string{}
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	folder := filepath.Dir(program)
	for err = windows.Process32First(snap, &entry); err == nil; err = windows.Process32Next(snap, &entry) {
		name := windows.UTF16ToString(entry.ExeFile[:])
		if !strings.EqualFold(name, DesktopProgram) && !strings.EqualFold(name, ServerProgram) {
			continue
		}
		path, tray, ok := describeProcess(entry.ProcessID)
		if !ok || !strings.EqualFold(filepath.Dir(path), folder) {
			continue
		}
		var session uint32
		if windows.ProcessIdToSessionId(entry.ProcessID, &session) != nil || session == 0 {
			continue
		}
		if !contains(sessions, session) {
			sessions = append(sessions, session)
			again[session] = trayArg
		}
		if !tray {
			again[session] = TrayFlag // the desktop app carries the server's items too
		}
	}
	return sessions, again
}

func contains(list []uint32, v uint32) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// describeProcess is a process's program, and whether it is BRUV
// Server's tray (its first argument is trayArg).
func describeProcess(pid uint32) (path string, tray bool, ok bool) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", false, false
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
		return "", false, false
	}
	args, err := windows.DecomposeCommandLine(commandLine(h))
	return windows.UTF16ToString(buf[:n]), err == nil && len(args) > 1 && args[1] == trayArg, true
}

// commandLine is the command line a process was started with, "" when
// it can't be read.
func commandLine(h windows.Handle) string {
	size := uint32(4096)
	for range 3 {
		buf := make([]byte, size)
		var needed uint32
		err := windows.NtQueryInformationProcess(h, windows.ProcessCommandLineInformation, unsafe.Pointer(&buf[0]), size, &needed)
		if err == nil {
			return (*windows.NTUnicodeString)(unsafe.Pointer(&buf[0])).String()
		}
		if needed <= size {
			return ""
		}
		size = needed
	}
	return ""
}

// relaunchIn starts the program in program's folder that arg asks for
// (TrayFlag: the desktop app, in the tray; trayArg: BRUV Server's tray)
// as the user signed in to session. Only SYSTEM may do this.
func relaunchIn(program string, session uint32, arg string) error {
	if arg == "" {
		arg = TrayFlag
	}
	program = relaunchProgram(filepath.Dir(program), arg, fileExists)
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
	line, err := windows.UTF16PtrFromString(windows.EscapeArg(program) + " " + arg)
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

// ownSession is this process's session, where sessions has it: the only
// one a per-user updater, running as its user, starts the app again in.
func ownSession(sessions []uint32) []uint32 {
	var own uint32
	if windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &own) != nil || !contains(sessions, own) {
		return nil
	}
	return []uint32{own}
}

// relaunchHere starts the desktop app beside program again, in the tray,
// as this process's user: how a per-user install comes back from its
// update.
func relaunchHere(program string) error {
	app, dir := filepath.Join(filepath.Dir(program), DesktopProgram), filepath.Dir(program)
	start := func(flags uint32) error {
		c := exec.Command(app, TrayFlag)
		c.Dir = dir
		c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags}
		if err := c.Start(); err != nil {
			return err
		}
		return c.Process.Release()
	}
	if err := start(windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_BREAKAWAY_FROM_JOB); err == nil {
		return nil
	}
	return start(windows.CREATE_NEW_PROCESS_GROUP)
}
