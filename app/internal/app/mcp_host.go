package app

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/chat"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
	"github.com/harvey-withington/bruv-2.0/app/internal/mcpclient"
)

// A vault's MCP servers: programs on this machine whose tools its agents
// may be given. The vault says which there are (mcp_servers.json, which
// travels with it); this machine says which of them it has approved and
// holds their secrets. Only a server that is switched on in the vault
// and approved here is ever started.

// TopicMCPServersChanged: the vault's MCP servers were changed, or one
// of them started, stopped or failed.
const TopicMCPServersChanged = "mcpservers.changed"

// MCPServersChanged is TopicMCPServersChanged's payload.
type MCPServersChanged struct{}

const (
	// externalCallTimeout is how long one call to a server's tool may
	// take.
	externalCallTimeout = 60 * time.Second
	// externalOutputLimit is how much of a tool's answer a model is
	// given.
	externalOutputLimit = 8 * 1024
)

// ExternalToolGroup begins the group of an MCP server's tools among
// those an agent may be given; the server's name follows it.
const ExternalToolGroup = "mcp:"

// ExternalTool is a tool one of the vault's MCP servers offers.
type ExternalTool struct {
	// ID is the name an agent is given it by: "<server>__<tool>".
	ID          string
	Server      string
	Name        string
	Description string
	Parameters  map[string]any
}

// ExternalTools is the tools of a vault's MCP servers that are running.
type ExternalTools interface {
	// Tools lists them, by server and then by name.
	Tools() []ExternalTool
	// Owns reports whether a tool is one of them.
	Owns(id string) bool
	// Call runs one. A failure is an answer for the model to read.
	Call(ctx context.Context, id string, arguments map[string]any) chat.ToolResult
}

// mcpRegistry is the part of a registry a host uses; a test stands in
// for it.
type mcpRegistry interface {
	LoadAndStart(ctx context.Context, specs []mcpclient.ServerSpec, approved mcpclient.ApprovalFunc) map[string]error
	Shutdown()
	Tools() []mcpclient.NamespacedTool
	ToolsByServer() map[string][]mcpclient.Tool
	OwnsTool(id string) bool
	CallTool(ctx context.Context, id string, arguments map[string]any) (*mcpclient.CallToolResult, error)
	Health() []mcpclient.ServerHealth
}

// newMCPRegistry makes the registry of a vault's servers. The package's
// tests replace it, so that none of them starts a program.
var newMCPRegistry = func(repoID string, secrets mcpclient.SecretResolver) mcpRegistry {
	return mcpclient.NewRegistry(repoID, secrets)
}

// mcpHost is one vault's MCP servers on this machine.
type mcpHost struct {
	svc      *Service
	v        *vault
	registry mcpRegistry

	// edits serialises changes to the vault's list of servers.
	edits sync.Mutex
	// loads serialises reloads: each reads the vault's file afresh, so
	// the last one to run leaves the servers as the file then says.
	loads sync.Mutex
	wg    sync.WaitGroup

	mu       sync.Mutex
	starting int
	closed   bool
}

// watchMCP starts the vault's approved servers, in the background: a
// server may take a minute to come up, and the vault is usable
// meanwhile.
func (s *Service) watchMCP(v *vault) {
	h := &mcpHost{svc: s, v: v}
	h.registry = newMCPRegistry(v.repo.Manifest.ID, mcpSecrets{store: s.secrets})
	v.mcp = h
	// A vault with no servers has nothing to start, and nothing to say.
	if store, err := v.repo.GetMCPServerStore(); err != nil || len(store.Servers) > 0 {
		h.reload()
	}
}

// close stops every server and waits for a reload under way to end.
func (h *mcpHost) close() {
	if h == nil {
		return
	}
	h.mu.Lock()
	h.closed = true
	h.mu.Unlock()
	h.registry.Shutdown()
	h.wg.Wait()
}

// reload brings the running servers in line with the vault's file and
// this machine's approvals, without waiting for them to start.
func (h *mcpHost) reload() {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.starting++
	h.wg.Add(1)
	h.mu.Unlock()
	h.changed()
	go func() {
		defer h.wg.Done()
		h.load()
		h.mu.Lock()
		h.starting--
		h.mu.Unlock()
		h.changed()
	}()
}

func (h *mcpHost) load() {
	h.loads.Lock()
	defer h.loads.Unlock()
	store, err := h.v.repo.GetMCPServerStore()
	if err != nil {
		slog.Warn("mcp: the vault's servers can't be read", "vault", h.v.repo.Manifest.ID, "err", err)
		return
	}
	approved := h.svc.mcpApprovals.For(h.v.repo.Manifest.ID)
	for name, err := range h.registry.LoadAndStart(context.Background(), store.Servers, approved) {
		slog.Warn("mcp: a server did not start", "vault", h.v.repo.Manifest.ID, "server", name, "err", err)
	}
}

func (h *mcpHost) changed() {
	h.v.hub.Publish(TopicMCPServersChanged, MCPServersChanged{})
}

// isStarting reports whether servers are being started or restarted.
func (h *mcpHost) isStarting() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.starting > 0
}

// Tools is the tools of the servers that are ready.
func (h *mcpHost) Tools() []ExternalTool {
	var out []ExternalTool
	for _, tool := range h.registry.Tools() {
		out = append(out, ExternalTool{
			ID: tool.NamespaceID, Server: tool.ServerName, Name: tool.Tool.Name,
			Description: tool.Tool.Description, Parameters: tool.Tool.InputSchema,
		})
	}
	slices.SortFunc(out, func(a, b ExternalTool) int { return strings.Compare(a.ID, b.ID) })
	return out
}

func (h *mcpHost) Owns(id string) bool { return h.registry.OwnsTool(id) }

// Call runs a server's tool for a model. What comes back is text: other
// content is described, and a long answer is cut short.
func (h *mcpHost) Call(ctx context.Context, id string, arguments map[string]any) chat.ToolResult {
	server, tool := mcpclient.SplitNamespacedTool(id)
	ctx, cancel := context.WithTimeout(ctx, externalCallTimeout)
	defer cancel()
	result, err := h.registry.CallTool(ctx, id, arguments)
	if err != nil {
		slog.Warn("mcp: a tool call failed", "server", server, "tool", tool, "err", err)
		return chat.ToolResult{Text: fmt.Sprintf("MCP tool %q failed: %v", id, err), IsError: true}
	}
	text, cut := cutShort(mcpclient.FlattenContent(result.Content), externalOutputLimit)
	slog.Info("mcp: tool call", "server", server, "tool", tool, "arguments", len(arguments), "bytes", len(text), "cut", cut, "is_error", result.IsError)
	if result.IsError {
		if text == "" {
			text = "tool returned an error without a message"
		}
		return chat.ToolResult{Text: "Error: " + text, IsError: true}
	}
	if text == "" {
		text = "(tool returned no content)"
	}
	return chat.ToolResult{Text: text, Summary: fmt.Sprintf("Used %s from %s", tool, server)}
}

// cutShort keeps the first limit bytes of text, on a character's
// boundary, and says so when there was more.
func cutShort(text string, limit int) (string, bool) {
	if len(text) <= limit {
		return text, false
	}
	cut := limit
	for cut > 0 && !isRuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + fmt.Sprintf("\n\n[cut short: %d of %d bytes shown]", cut, len(text)), true
}

func isRuneStart(b byte) bool { return b&0xC0 != 0x80 }

// mcpSecrets reads a server's secrets from where the service keeps
// them, under the names BRUV 1.0 used so the ones it stored are found.
type mcpSecrets struct {
	store llm.SecretStore
}

// mcpSecretName is the name one of a server's secrets is kept under.
func mcpSecretName(repoID, server, variable string) string {
	clean := strings.NewReplacer(":", "_", "\\", "_", "/", "_", "\n", "_", "\r", "_").Replace
	return fmt.Sprintf("mcp:%s:%s:%s", clean(repoID), clean(server), clean(variable))
}

func (m mcpSecrets) Lookup(repoID, server, variable string) (string, bool) {
	if m.store == nil || !m.store.Available() {
		return "", false
	}
	secret, err := m.store.Get(mcpSecretName(repoID, server, variable))
	return secret, err == nil && secret != ""
}
