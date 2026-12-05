package mcpclient

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"

	"github.com/harvey-withington/bruv-2.0/app/internal/fsutil"
)

// Approvals is this machine's record of which MCP servers may run: for
// each vault, each approved server's name and the fingerprint of the
// command that was approved. It is kept in the machine's own data
// folder, never in a vault, in the file BRUV 1.0 wrote
// (mcp_approvals.json), so approvals given there still stand.
type Approvals struct {
	path string
	mu   sync.Mutex
}

// approvalsFile is the file as it is written.
type approvalsFile struct {
	Version int `json:"version"`
	// MigratedAt is when BRUV 1.0 first wrote the file; kept as found.
	MigratedAt string                       `json:"migrated_at,omitempty"`
	Repos      map[string]map[string]string `json:"repos"`
}

// OpenApprovals is the approvals kept at path. The file is made by the
// first approval.
func OpenApprovals(path string) *Approvals { return &Approvals{path: path} }

func (a *Approvals) load() (f approvalsFile, exists bool, err error) {
	data, err := os.ReadFile(a.path)
	if errors.Is(err, os.ErrNotExist) {
		return approvalsFile{Version: 1, Repos: map[string]map[string]string{}}, false, nil
	}
	if err != nil {
		return f, true, err
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return approvalsFile{}, true, fmt.Errorf("parse the MCP approvals: %w", err)
	}
	if f.Repos == nil {
		f.Repos = map[string]map[string]string{}
	}
	return f, true, nil
}

func (a *Approvals) save(f approvalsFile) error {
	if f.Version == 0 {
		f.Version = 1
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(a.path, data, 0o600)
}

// For is the check a vault's registry starts servers by: whether this
// machine approved exactly this command for this server. Approvals that
// can't be read approve nothing.
func (a *Approvals) For(repoID string) ApprovalFunc {
	a.mu.Lock()
	defer a.mu.Unlock()
	f, _, err := a.load()
	if err != nil {
		slog.Warn("mcp approvals unreadable; no servers approved", "err", err)
		return func(ServerSpec) bool { return false }
	}
	approved := f.Repos[repoID]
	return func(spec ServerSpec) bool {
		fingerprint, ok := approved[spec.Name]
		return ok && fingerprint == Fingerprint(spec)
	}
}

// Approve records that this machine approved a server's command.
func (a *Approvals) Approve(repoID, name, fingerprint string) error {
	if repoID == "" || name == "" || fingerprint == "" {
		return errors.New("a vault, a server name and a fingerprint are required")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	f, _, err := a.load()
	if err != nil {
		return err // never overwrite a file that couldn't be read
	}
	if f.Repos[repoID] == nil {
		f.Repos[repoID] = map[string]string{}
	}
	f.Repos[repoID][name] = fingerprint
	return a.save(f)
}

// Revoke forgets a server's approval, so one added later under the same
// name is asked about afresh. Nothing to forget is not an error.
func (a *Approvals) Revoke(repoID, name string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	f, exists, err := a.load()
	if err != nil || !exists {
		return err
	}
	if _, ok := f.Repos[repoID][name]; !ok {
		return nil
	}
	delete(f.Repos[repoID], name)
	if len(f.Repos[repoID]) == 0 {
		delete(f.Repos, repoID)
	}
	return a.save(f)
}
