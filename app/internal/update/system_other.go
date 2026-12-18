//go:build !windows

package update

import "context"

// TaskName is the Windows updater's task; there is none elsewhere.
const TaskName = "BRUV 2 update"

// Supported is ErrUnsupported: only Windows has the updater.
func Supported() error { return ErrUnsupported }

// RegisterTask, UnregisterTask and StartTask exist only on Windows.
func RegisterTask(string) error { return ErrUnsupported }

// UnregisterTask does nothing: there is no task to remove.
func UnregisterTask() error { return nil }

// TaskInstalled is false: there is no updater here.
func TaskInstalled() bool { return false }

// StartTask can't: there is no updater here.
func StartTask() error { return ErrUnsupported }

func spawn(string, []string) error { return ErrUnsupported }

func runInstaller(context.Context, string) error { return ErrUnsupported }

func runningSessions(string) ([]uint32, map[uint32]string) { return nil, nil }

func relaunchIn(string, uint32, string) error { return ErrUnsupported }

func ownSession([]uint32) []uint32 { return nil }

func relaunchHere(string) error { return ErrUnsupported }
