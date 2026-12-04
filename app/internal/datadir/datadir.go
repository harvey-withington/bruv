// Package datadir says where BRUV keeps what isn't in a vault: personal
// state, in the OS config folder. It has two zones. The server zone (the
// folder itself) holds what every device pointed at this server shares:
// the vault registry, chats, agent runs, AI accounts. The client zone
// (clientdata/ inside it) holds what belongs to this one device: its
// connections, window bounds, UI preferences.
package datadir

import (
	"os"
	"path/filepath"
)

// EnvOverride names the environment variable that moves the folder.
const EnvOverride = "BRUV_DATA_DIR"

// folderName keeps 2.0's state apart from an installed 1.0's while both
// exist on a machine.
const folderName = "bruv-2"

// Dir is BRUV's data folder.
type Dir struct {
	root string
}

// At is the data folder at root: what tests and the installed service use.
func At(root string) Dir { return Dir{root: root} }

// Default is the data folder for this user: $BRUV_DATA_DIR if set,
// otherwise a folder in the OS config directory.
func Default() (Dir, error) {
	if root := os.Getenv(EnvOverride); root != "" {
		return At(root), nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return Dir{}, err
	}
	return At(filepath.Join(base, folderName)), nil
}

// Root is the folder itself.
func (d Dir) Root() string { return d.root }

// Server is the path of a server-zone file or folder, creating the folder
// that holds it.
func (d Dir) Server(parts ...string) (string, error) {
	return ensureParent(filepath.Join(append([]string{d.root}, parts...)...))
}

// Client is the path of a client-zone file or folder, creating the folder
// that holds it.
func (d Dir) Client(parts ...string) (string, error) {
	return ensureParent(filepath.Join(append([]string{d.root, "clientdata"}, parts...)...))
}

func ensureParent(path string) (string, error) {
	return path, os.MkdirAll(filepath.Dir(path), 0o755)
}
