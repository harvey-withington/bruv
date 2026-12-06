//go:build !windows

package daemon

// updateInstalled has nothing to keep outside Windows: an install there
// rewrites the service's own file, so every install is a fresh one.
func updateInstalled([]string) (account string, existed bool, err error) {
	return "", false, nil
}

// installedArgs has nothing to read outside Windows: every install there
// is a fresh one, given what it is to use.
func installedArgs() ([]string, error) {
	return nil, nil
}

// grantServiceControl has nothing to do outside Windows: launchd and
// systemd give no one account the right to start one service.
func grantServiceControl([]string) ([]string, error) {
	return nil, nil
}
