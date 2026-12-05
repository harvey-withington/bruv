package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/mcpclient"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
)

// fakeMCPRegistry stands in for a vault's MCP servers: it starts no
// program. A server that would run is "ready" and offers one tool,
// "echo", which answers with what it was sent; a command of "broken"
// fails to start.
type fakeMCPRegistry struct {
	mu      sync.Mutex
	loads   int
	health  []mcpclient.ServerHealth
	stopped bool
}

func (r *fakeMCPRegistry) LoadAndStart(_ context.Context, specs []mcpclient.ServerSpec, approved mcpclient.ApprovalFunc) map[string]error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.loads++
	r.health = nil
	errs := map[string]error{}
	for _, spec := range specs {
		health := mcpclient.ServerHealth{Name: spec.Name, Status: mcpclient.HealthReady, ToolCount: 1}
		switch {
		case !spec.Enabled:
			health = mcpclient.ServerHealth{Name: spec.Name, Status: mcpclient.HealthDisabled}
		case !approved(spec):
			health = mcpclient.ServerHealth{Name: spec.Name, Status: mcpclient.HealthUnapproved}
		case spec.Command == "broken":
			health = mcpclient.ServerHealth{Name: spec.Name, Status: mcpclient.HealthFailed, LastError: "exec: not found"}
			errs[spec.Name] = errors.New("exec: not found")
		}
		r.health = append(r.health, health)
	}
	return errs
}

func (r *fakeMCPRegistry) Shutdown() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stopped = true
}

func (r *fakeMCPRegistry) ready() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var names []string
	for _, health := range r.health {
		if health.Status == mcpclient.HealthReady {
			names = append(names, health.Name)
		}
	}
	return names
}

func (r *fakeMCPRegistry) Tools() []mcpclient.NamespacedTool {
	var out []mcpclient.NamespacedTool
	for _, name := range r.ready() {
		out = append(out, mcpclient.NamespacedTool{ServerName: name, NamespaceID: mcpclient.NamespaceTool(name, "echo"), Tool: echoTool})
	}
	return out
}

var echoTool = mcpclient.Tool{Name: "echo", Description: "Says it back.", InputSchema: map[string]any{"type": "object"}}

func (r *fakeMCPRegistry) ToolsByServer() map[string][]mcpclient.Tool {
	out := map[string][]mcpclient.Tool{}
	for _, name := range r.ready() {
		out[name] = []mcpclient.Tool{echoTool}
	}
	return out
}

func (r *fakeMCPRegistry) OwnsTool(id string) bool {
	server, tool := mcpclient.SplitNamespacedTool(id)
	for _, name := range r.ready() {
		if name == server && tool == "echo" {
			return true
		}
	}
	return false
}

func (r *fakeMCPRegistry) CallTool(_ context.Context, id string, arguments map[string]any) (*mcpclient.CallToolResult, error) {
	if !r.OwnsTool(id) {
		return nil, errors.New("no such tool")
	}
	text, _ := arguments["text"].(string)
	return &mcpclient.CallToolResult{Content: []mcpclient.Content{{Type: "text", Text: text}}, IsError: text == "fail"}, nil
}

func (r *fakeMCPRegistry) Health() []mcpclient.ServerHealth {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]mcpclient.ServerHealth{}, r.health...)
}

// settled waits for the vault's servers to finish starting and returns
// them.
func (f *fixture) mcpServers(t *testing.T) map[string]MCPServerView {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		listed := must(f.api.ListMCPServers())(t)
		if !listed.Starting {
			out := map[string]MCPServerView{}
			for _, server := range listed.Servers {
				out[server.Spec.Name] = server
			}
			return out
		}
		if time.Now().After(deadline) {
			t.Fatal("the servers never finished starting")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func files() core.MCPServerSpec {
	return core.MCPServerSpec{Name: "files", Command: "npx", Args: []string{"-y", "server-files"}, EnvNames: []string{"TOKEN"}, Enabled: true}
}

func TestAServerAddedHereIsApprovedAndStarted(t *testing.T) {
	f := newFixture(t)
	if listed := must(f.api.ListMCPServers())(t); len(listed.Servers) != 0 || listed.Starting || !listed.SecretsAvailable {
		t.Fatalf("a vault with no servers lists %+v", listed)
	}
	f.drain()

	ok(t, f.api.CreateMCPServer(files()))
	server := f.mcpServers(t)["files"]
	if server.Health.Status != mcpclient.HealthReady || server.Fingerprint != mcpclient.Fingerprint(files()) {
		t.Errorf("the new server is %+v", server)
	}
	if len(server.Tools) != 1 || server.Tools[0].ID != "files__echo" || server.Tools[0].Name != "echo" {
		t.Errorf("its tools are %+v", server.Tools)
	}
	if set, listed := server.Secrets["TOKEN"]; set || !listed {
		t.Errorf("its secrets are %v", server.Secrets)
	}
	if topics := f.topics(); len(topics) == 0 || topics[0] != TopicMCPServersChanged {
		t.Errorf("the feed said %v", topics)
	}
	// The file is the vault's: what travels with it is the command, not
	// the approval.
	if store := must(f.api.v.repo.GetMCPServerStore())(t); len(store.Servers) != 1 || store.Servers[0].Command != "npx" {
		t.Errorf("the vault holds %+v", store)
	}

	for _, bad := range []struct {
		spec core.MCPServerSpec
		want string
	}{
		{files(), "already exists"},
		{core.MCPServerSpec{Name: " ", Command: "npx"}, "needs a name"},
		{core.MCPServerSpec{Name: "a__b", Command: "npx"}, "can't contain"},
		{core.MCPServerSpec{Name: "other", Command: " "}, "needs a command"},
		{core.MCPServerSpec{Name: "other", Command: "npx", EnvNames: []string{"A", "A"}}, "named twice"},
		{core.MCPServerSpec{Name: "other", Command: "npx", EnvNames: []string{""}}, "needs a name"},
	} {
		if err := f.api.CreateMCPServer(bad.spec); err == nil || !strings.Contains(err.Error(), bad.want) {
			t.Errorf("adding %+v: %v, want it to say %q", bad.spec, err, bad.want)
		}
	}
}

func TestAServerThatCameWithTheVaultRunsOnlyOnceItsCommandIsApproved(t *testing.T) {
	f := newFixture(t)
	// As a shared vault arrives: switched on, by somebody else.
	ok(t, f.api.v.repo.SaveMCPServerStore(mustStore(files())))
	ok(t, f.api.ApplyMCPServerRestart())
	server := f.mcpServers(t)["files"]
	if server.Health.Status != mcpclient.HealthUnapproved || len(server.Tools) != 0 {
		t.Fatalf("a server nobody here approved is %+v", server)
	}

	if err := f.api.ApplyMCPServerApproval("files", "not-what-was-shown"); core.CodeOf(err) != core.ErrConflict {
		t.Errorf("approving a command that was not the one shown: %v", err)
	}
	if err := f.api.ApplyMCPServerApproval("nope", server.Fingerprint); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("approving a server that isn't there: %v", err)
	}
	ok(t, f.api.ApplyMCPServerApproval("files", server.Fingerprint))
	if got := f.mcpServers(t)["files"].Health.Status; got != mcpclient.HealthReady {
		t.Errorf("once approved the server is %q", got)
	}

	// The command changes under the approval, as an edit on another
	// machine would change it: it is asked about again.
	changed := files()
	changed.Args = []string{"-y", "something-else"}
	ok(t, f.api.v.repo.SaveMCPServerStore(mustStore(changed)))
	ok(t, f.api.ApplyMCPServerRestart())
	if got := f.mcpServers(t)["files"].Health.Status; got != mcpclient.HealthUnapproved {
		t.Errorf("after its command changed the server is %q", got)
	}
}

func mustStore(servers ...core.MCPServerSpec) repo.MCPServerStore {
	return repo.MCPServerStore{Servers: servers}
}

func TestUpdatingSwitchingOffAndDeletingAServer(t *testing.T) {
	f := newFixture(t)
	ok(t, f.api.CreateMCPServer(files()))
	broken := core.MCPServerSpec{Name: "broken", Command: "broken", Enabled: true}
	ok(t, f.api.CreateMCPServer(broken))
	servers := f.mcpServers(t)
	if got := servers["broken"].Health; got.Status != mcpclient.HealthFailed || got.LastError == "" {
		t.Errorf("a server that can't start is %+v", got)
	}

	off := files()
	off.Enabled = false
	ok(t, f.api.UpdateMCPServer(off))
	if got := f.mcpServers(t)["files"]; got.Health.Status != mcpclient.HealthDisabled || len(got.Tools) != 0 {
		t.Errorf("switched off, the server is %+v", got)
	}
	if err := f.api.UpdateMCPServer(core.MCPServerSpec{Name: "nope", Command: "npx"}); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("updating a server that isn't there: %v", err)
	}

	ok(t, f.api.UpdateMCPServerSecret("files", "TOKEN", "s3cret"))
	ok(t, f.api.DeleteMCPServer("files"))
	if _, there := f.mcpServers(t)["files"]; there {
		t.Error("the deleted server is still listed")
	}
	if secret, _ := f.svc.secrets.Get(mcpSecretName(f.repoID, "files", "TOKEN")); secret != "" {
		t.Error("the deleted server's secret was kept")
	}
	// Added again under the same name with another command, it is not
	// covered by the approval the first had.
	if f.svc.mcpApprovals.For(f.repoID)(files()) {
		t.Error("the deleted server's approval was kept")
	}
	if err := f.api.DeleteMCPServer("files"); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("deleting a server that isn't there: %v", err)
	}
}

func TestAServersSecretsStayOnThisMachine(t *testing.T) {
	f := newFixture(t)
	ok(t, f.api.CreateMCPServer(files()))
	ok(t, f.api.UpdateMCPServerSecret("files", "TOKEN", "s3cret"))
	if !f.mcpServers(t)["files"].Secrets["TOKEN"] {
		t.Error("the secret is not reported as set")
	}
	if value, found := (mcpSecrets{store: f.svc.secrets}).Lookup(f.repoID, "files", "TOKEN"); !found || value != "s3cret" {
		t.Errorf("a server starting would be given %q", value)
	}
	if data := must(os.ReadFile(filepath.Join(f.api.v.repo.Root, "mcp_servers.json")))(t); strings.Contains(string(data), "s3cret") {
		t.Error("the secret is in the vault's file")
	}

	ok(t, f.api.UpdateMCPServerSecret("files", "TOKEN", ""))
	if f.mcpServers(t)["files"].Secrets["TOKEN"] {
		t.Error("an emptied secret is still reported as set")
	}
	if err := f.api.UpdateMCPServerSecret("files", "OTHER", "x"); core.CodeOf(err) != core.ErrInvalid {
		t.Errorf("a secret for a variable the server doesn't name: %v", err)
	}
	if err := f.api.UpdateMCPServerSecret("nope", "TOKEN", "x"); core.CodeOf(err) != core.ErrNotFound {
		t.Errorf("a secret for a server that isn't there: %v", err)
	}
}

func TestARunningServersToolsAreOfferedToAgentsAndCalled(t *testing.T) {
	f := newFixture(t)
	ok(t, f.api.CreateMCPServer(files()))
	f.mcpServers(t)
	host := f.api.v.mcp

	tools := host.Tools()
	if len(tools) != 1 || tools[0].ID != "files__echo" || tools[0].Server != "files" || tools[0].Description == "" {
		t.Fatalf("the tools on offer are %+v", tools)
	}
	if !host.Owns("files__echo") || host.Owns("files__other") || host.Owns("get_card") {
		t.Error("the host owns the wrong tools")
	}

	if result := host.Call(context.Background(), "files__echo", map[string]any{"text": "hello"}); result.IsError || result.Text != "hello" || result.Summary != "Used echo from files" {
		t.Errorf("a call answered %+v", result)
	}
	if result := host.Call(context.Background(), "files__echo", map[string]any{"text": ""}); result.Text != "(tool returned no content)" {
		t.Errorf("a call with nothing to say answered %+v", result)
	}
	if result := host.Call(context.Background(), "files__echo", map[string]any{"text": "fail"}); !result.IsError || result.Text != "Error: fail" {
		t.Errorf("a tool's own failure answered %+v", result)
	}
	if result := host.Call(context.Background(), "files__gone", nil); !result.IsError || !strings.Contains(result.Text, `MCP tool "files__gone" failed`) {
		t.Errorf("a call that couldn't be made answered %+v", result)
	}
	long := strings.Repeat("é", externalOutputLimit)
	if result := host.Call(context.Background(), "files__echo", map[string]any{"text": long}); len(result.Text) > externalOutputLimit+80 || !strings.Contains(result.Text, "[cut short: ") || !strings.HasPrefix(result.Text, "é") {
		t.Errorf("a long answer came back %d bytes long", len(result.Text))
	}
}

func TestClosingAVaultStopsItsServers(t *testing.T) {
	f := newFixture(t)
	ok(t, f.api.CreateMCPServer(files()))
	f.mcpServers(t)
	registry := f.api.v.mcp.registry.(*fakeMCPRegistry)
	f.svc.Close()
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if !registry.stopped {
		t.Error("the servers were left running")
	}
}

func TestAnAgentMayBeGivenARunningServersTools(t *testing.T) {
	f := newFixture(t)
	f.withAgents()
	ok(t, f.api.CreateMCPServer(files()))
	f.mcpServers(t)

	var found *AgentTool
	for _, tool := range must(f.api.GetAgentOptions())(t).Tools {
		if tool.ID == "files__echo" {
			found = &tool
		}
	}
	if found == nil || found.Group != "mcp:files" || found.Description != "Says it back." || !found.Writes {
		t.Fatalf("the server's tool is offered as %+v", found)
	}

	// Switched off, its tools are no longer on offer; an agent that
	// holds one keeps it in its settings all the same.
	off := files()
	off.Enabled = false
	ok(t, f.api.UpdateMCPServer(off))
	f.mcpServers(t)
	for _, tool := range must(f.api.GetAgentOptions())(t).Tools {
		if tool.ID == "files__echo" {
			t.Error("a stopped server's tool is still on offer")
		}
	}
	id := f.card(t, "Fares", f.todo)
	saved := must(f.api.UpdateCardAgent(id, core.AgentConfig{Goal: "Check.", AllowedTools: []string{"files__echo"}}))(t)
	if len(saved.Config.AllowedTools) != 1 || saved.Config.AllowedTools[0] != "files__echo" {
		t.Errorf("an agent holding a stopped server's tool was saved with %v", saved.Config.AllowedTools)
	}
}
