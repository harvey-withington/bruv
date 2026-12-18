//go:build windows

package signin

import (
	"errors"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows/registry"

	"github.com/harvey-withington/bruv/app/internal/signedin"
)

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

// Register has program start, with args, when the user signed in at this
// screen next signs in, under name in their Run key: the one an installer
// is for, even when it runs elevated as another administrator (whose own
// Run key would be the wrong one). Registering again replaces it.
func Register(name, program string, args ...string) error {
	key, err := userRunKey()
	if err != nil {
		return err
	}
	defer key.Close()
	words := []string{syscall.EscapeArg(program)}
	for _, arg := range args {
		words = append(words, syscall.EscapeArg(arg))
	}
	return key.SetStringValue(name, strings.Join(words, " "))
}

// UnregisterFrom undoes Register only where name starts a program in
// folder: another install's entry of the same name is left alone.
func UnregisterFrom(name, folder string) error {
	key, err := userRunKey()
	if err != nil {
		return err
	}
	defer key.Close()
	line, _, err := key.GetStringValue(name)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !strings.EqualFold(filepath.Dir(programOf(line)), filepath.Clean(folder)) {
		return nil
	}
	if err := key.DeleteValue(name); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

// Unregister undoes Register; with nothing there it does nothing.
func Unregister(name string) error {
	key, err := userRunKey()
	if err != nil {
		return err
	}
	defer key.Close()
	if err := key.DeleteValue(name); err != nil && !errors.Is(err, registry.ErrNotExist) {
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
