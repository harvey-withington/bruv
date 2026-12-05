//go:build !windows

package bridge

import "context"

// startTray has no tray to offer outside Windows yet, so closing the
// window there closes the app.
func startTray(context.Context, []byte, trayActions) bool { return false }
