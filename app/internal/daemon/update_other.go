//go:build !windows

package daemon

// updateInstalled has nothing to keep outside Windows: an install there
// rewrites the service's own file, so every install is a fresh one.
func updateInstalled([]string) (account string, existed bool, err error) {
	return "", false, nil
}
