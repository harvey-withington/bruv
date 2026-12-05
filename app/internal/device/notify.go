package device

import "github.com/gen2brain/beeep"

func init() {
	// What the operating system says the notification is from.
	beeep.AppName = "BRUV"
}

// Notify shows a notification through this computer's own notifications:
// a toast on Windows, the notification centre on macOS, the desktop's
// notification service on Linux. Whether it is shown is the operating
// system's to say (its own settings can silence an app).
func Notify(title, body string) error {
	return beeep.Notify(title, body, "")
}
