//go:build windows

package servertray

import (
	"errors"
	"syscall"

	"golang.org/x/sys/windows/registry"

	"github.com/harvey-withington/bruv/app/internal/signedin"
)

// The tray starts when its user signs in: a value in their own Run key.
const (
	runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
	// runValue names BRUV 2's tray, beside anything of BRUV 1.0's.
	runValue = "BRUV Server 2 tray"
)

// startAtSignIn has the tray start when the user signed in at this
// screen next signs in: the one the installer is for, even when it runs
// elevated as another administrator (whose own Run key would be the
// wrong one). The program is started as `program tray`.
func startAtSignIn(program string) error {
	key, err := userRunKey()
	if err != nil {
		return err
	}
	defer key.Close()
	return key.SetStringValue(runValue, syscall.EscapeArg(program)+" tray")
}

// stopStartingAtSignIn undoes startAtSignIn; with nothing there it does
// nothing.
func stopStartingAtSignIn() error {
	key, err := userRunKey()
	if err != nil {
		return err
	}
	defer key.Close()
	if err := key.DeleteValue(runValue); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

// userRunKey is the signed-in user's Run key: under HKEY_USERS by their
// SID, which is their HKEY_CURRENT_USER whoever this process runs as.
// With no one signed in it is this process's own.
func userRunKey() (registry.Key, error) {
	access := uint32(registry.QUERY_VALUE | registry.SET_VALUE)
	account, ok, err := signedin.Current()
	if err != nil {
		return 0, err
	}
	if !ok {
		key, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, access)
		return key, err
	}
	key, _, err := registry.CreateKey(registry.USERS, account.SID+`\`+runKey, access)
	return key, err
}
