// Package windows is what the programs carry for Windows: the icon the
// desktop app and BRUV Server show in the tray.
package windows

import _ "embed"

// Icon is BRUV's icon, icon.ico.
//
//go:embed icon.ico
var Icon []byte
