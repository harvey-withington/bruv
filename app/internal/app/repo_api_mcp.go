package app

import (
	"log/slog"
	"slices"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/mcpclient"
)

// MCPServers is the vault's MCP servers as this machine sees them.
type MCPServers struct {
	Servers []MCPServerView `json:"servers"`
	// Starting is true while servers are being started or restarted;
	// the feed says when that ends.
	Starting bool `json:"starting"`
	// SecretsAvailable is false on a machine with no keychain: a
	// server's secrets can't be kept there.
	SecretsAvailable bool `json:"secrets_available"`
}

// MCPServerView is one server: what the vault says of it, how it is
// doing here, and the tools it offers.
type MCPServerView struct {
	Spec   core.MCPServerSpec     `json:"spec"`
	Health mcpclient.ServerHealth `json:"health"`
	Tools  []MCPServerTool        `json:"tools"`
	// Fingerprint identifies the command exactly as it is shown.
	// Approving takes it back, so an approval only ever covers what was
	// read.
	Fingerprint string `json:"fingerprint"`
	// Secrets says, for each variable the server names, whether this
	// machine holds a value for it. The values are never sent.
	Secrets map[string]bool `json:"secrets"`
}

// MCPServerTool is a tool a server offers.
type MCPServerTool struct {
	// Name is the tool's name as the server gives it.
	Name string `json:"name"`
	// ID is the name an agent is given it by: "<server>__<tool>".
	ID          string `json:"id"`
	Description string `json:"description"`
}

// mcp is the vault's MCP host. A vault opened without a service has
// none.
func (a *RepoAPI) mcp() (*mcpHost, error) {
	if a.v.mcp == nil {
		return nil, core.Errorf(core.ErrUnavailable, "MCP servers aren't running for this vault")
	}
	return a.v.mcp, nil
}

// ListMCPServers returns the vault's MCP servers, switched off and failed ones included, each with how it is doing on this machine and the tools it offers.
func (a *RepoAPI) ListMCPServers() (MCPServers, error) {
	h, err := a.mcp()
	if err != nil {
		return MCPServers{}, err
	}
	store, err := a.v.repo.GetMCPServerStore()
	if err != nil {
		return MCPServers{}, err
	}
	health := map[string]mcpclient.ServerHealth{}
	for _, each := range h.registry.Health() {
		health[each.Name] = each
	}
	tools := h.registry.ToolsByServer()
	secrets := mcpSecrets{store: h.svc.secrets}
	out := MCPServers{Servers: []MCPServerView{}, Starting: h.isStarting(), SecretsAvailable: h.svc.secrets != nil && h.svc.secrets.Available()}
	for _, spec := range store.Servers {
		spec.Args = slices.Clip(append([]string{}, spec.Args...))
		spec.EnvNames = slices.Clip(append([]string{}, spec.EnvNames...))
		view := MCPServerView{Spec: spec, Fingerprint: mcpclient.Fingerprint(spec), Tools: []MCPServerTool{}, Secrets: map[string]bool{}}
		view.Health = mcpclient.ServerHealth{Name: spec.Name, Status: mcpclient.HealthDisabled}
		if known, ok := health[spec.Name]; ok {
			view.Health = known
		}
		for _, tool := range tools[spec.Name] {
			view.Tools = append(view.Tools, MCPServerTool{Name: tool.Name, ID: mcpclient.NamespaceTool(spec.Name, tool.Name), Description: tool.Description})
		}
		for _, variable := range spec.EnvNames {
			_, view.Secrets[variable] = secrets.Lookup(a.v.repo.Manifest.ID, spec.Name, variable)
		}
		out.Servers = append(out.Servers, view)
	}
	return out, nil
}

// CreateMCPServer adds a server to the vault. Whoever adds it wrote its command, so it is approved on this machine as saved, and started if it is switched on.
func (a *RepoAPI) CreateMCPServer(spec core.MCPServerSpec) error {
	return a.saveMCPServer(spec, func(servers []core.MCPServerSpec) ([]core.MCPServerSpec, error) {
		if slices.ContainsFunc(servers, func(each core.MCPServerSpec) bool { return strings.EqualFold(each.Name, spec.Name) }) {
			return nil, core.Errorf(core.ErrConflict, "a server named %q already exists", spec.Name)
		}
		return append(servers, spec), nil
	})
}

// UpdateMCPServer replaces a server's settings; its name can't change. Saving approves the command as saved on this machine.
func (a *RepoAPI) UpdateMCPServer(spec core.MCPServerSpec) error {
	return a.saveMCPServer(spec, func(servers []core.MCPServerSpec) ([]core.MCPServerSpec, error) {
		at := slices.IndexFunc(servers, func(each core.MCPServerSpec) bool { return each.Name == spec.Name })
		if at < 0 {
			return nil, core.Errorf(core.ErrNotFound, "no server named %q", spec.Name)
		}
		servers[at] = spec
		return servers, nil
	})
}

// saveMCPServer writes a change to the vault's servers, approves the
// server as saved, and brings the running servers in line.
func (a *RepoAPI) saveMCPServer(spec core.MCPServerSpec, change func([]core.MCPServerSpec) ([]core.MCPServerSpec, error)) error {
	h, err := a.mcp()
	if err != nil {
		return err
	}
	spec.Name = strings.TrimSpace(spec.Name)
	if err := validateMCPServer(spec); err != nil {
		return err
	}
	h.edits.Lock()
	store, err := a.v.repo.GetMCPServerStore()
	if err == nil {
		if store.Servers, err = change(store.Servers); err == nil {
			err = a.v.repo.SaveMCPServerStore(store)
		}
	}
	h.edits.Unlock()
	if err != nil {
		return err
	}
	err = h.svc.mcpApprovals.Approve(a.v.repo.Manifest.ID, spec.Name, mcpclient.Fingerprint(spec))
	h.reload()
	if err != nil {
		return core.Errorf(core.ErrInternal, "the server was saved, but approving it failed: %v", err)
	}
	return nil
}

// validateMCPServer checks what every saved server must have.
func validateMCPServer(spec core.MCPServerSpec) error {
	switch {
	case spec.Name == "":
		return core.Errorf(core.ErrInvalid, "a server needs a name")
	case strings.Contains(spec.Name, mcpclient.NamespaceSeparator):
		return core.Errorf(core.ErrInvalid, "a server's name can't contain %q: it separates the server from its tools", mcpclient.NamespaceSeparator)
	case strings.TrimSpace(spec.Command) == "":
		return core.Errorf(core.ErrInvalid, "a server needs a command")
	}
	seen := map[string]bool{}
	for _, variable := range spec.EnvNames {
		switch {
		case strings.TrimSpace(variable) == "":
			return core.Errorf(core.ErrInvalid, "an environment variable needs a name")
		case seen[variable]:
			return core.Errorf(core.ErrInvalid, "the environment variable %q is named twice", variable)
		}
		seen[variable] = true
	}
	return nil
}

// ApplyMCPServerApproval approves a server's command on this machine, so that it may run here. The fingerprint must be the one the server was shown with: if its command changed since, the approval is refused.
func (a *RepoAPI) ApplyMCPServerApproval(name, fingerprint string) error {
	h, err := a.mcp()
	if err != nil {
		return err
	}
	store, err := a.v.repo.GetMCPServerStore()
	if err != nil {
		return err
	}
	at := slices.IndexFunc(store.Servers, func(each core.MCPServerSpec) bool { return each.Name == name })
	if at < 0 {
		return core.Errorf(core.ErrNotFound, "no server named %q", name)
	}
	if mcpclient.Fingerprint(store.Servers[at]) != fingerprint {
		return core.Errorf(core.ErrConflict, "the server %q changed since it was shown; read its command again", name)
	}
	err = h.svc.mcpApprovals.Approve(a.v.repo.Manifest.ID, name, fingerprint)
	h.reload()
	return err
}

// ApplyMCPServerRestart stops the vault's servers and starts them again.
func (a *RepoAPI) ApplyMCPServerRestart() error {
	h, err := a.mcp()
	if err != nil {
		return err
	}
	h.reload()
	return nil
}

// DeleteMCPServer removes a server from the vault, with this machine's approval of it and the secrets kept for it.
func (a *RepoAPI) DeleteMCPServer(name string) error {
	h, err := a.mcp()
	if err != nil {
		return err
	}
	h.edits.Lock()
	store, err := a.v.repo.GetMCPServerStore()
	var gone core.MCPServerSpec
	if err == nil {
		at := slices.IndexFunc(store.Servers, func(each core.MCPServerSpec) bool { return each.Name == name })
		if at < 0 {
			err = core.Errorf(core.ErrNotFound, "no server named %q", name)
		} else {
			gone = store.Servers[at]
			store.Servers = slices.Delete(store.Servers, at, at+1)
			err = a.v.repo.SaveMCPServerStore(store)
		}
	}
	h.edits.Unlock()
	if err != nil {
		return err
	}
	// What is left behind is harmless: a secret nobody reads, an
	// approval that only fits the same command.
	repoID := a.v.repo.Manifest.ID
	if secrets := h.svc.secrets; secrets != nil && secrets.Available() {
		for _, variable := range gone.EnvNames {
			if err := secrets.Delete(mcpSecretName(repoID, name, variable)); err != nil {
				slog.Warn("mcp: a deleted server's secret was left behind", "server", name, "variable", variable, "err", err)
			}
		}
	}
	if err := h.svc.mcpApprovals.Revoke(repoID, name); err != nil {
		slog.Warn("mcp: a deleted server's approval was left behind", "server", name, "err", err)
	}
	h.reload()
	return nil
}

// UpdateMCPServerSecret keeps the value of one of a server's environment variables on this machine, in its keychain; an empty value forgets it. The server reads it the next time it starts.
func (a *RepoAPI) UpdateMCPServerSecret(server, variable, value string) error {
	h, err := a.mcp()
	if err != nil {
		return err
	}
	store, err := a.v.repo.GetMCPServerStore()
	if err != nil {
		return err
	}
	at := slices.IndexFunc(store.Servers, func(each core.MCPServerSpec) bool { return each.Name == server })
	switch {
	case at < 0:
		return core.Errorf(core.ErrNotFound, "no server named %q", server)
	case !slices.Contains(store.Servers[at].EnvNames, variable):
		return core.Errorf(core.ErrInvalid, "the server %q names no environment variable %q", server, variable)
	}
	secrets := h.svc.secrets
	if secrets == nil || !secrets.Available() {
		return core.Errorf(core.ErrUnavailable, "this machine has no keychain to keep secrets in")
	}
	name := mcpSecretName(a.v.repo.Manifest.ID, server, variable)
	if value == "" {
		err = secrets.Delete(name)
	} else {
		err = secrets.Set(name, value)
	}
	if err != nil {
		return err
	}
	h.changed()
	return nil
}
