package app

import (
	"os"
	"testing"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
	"github.com/harvey-withington/bruv-2.0/app/internal/mcpclient"
)

// Every vault a test opens gets a due-date scanner. Left to itself it
// would scan a few seconds in, and a slow test with a card due would
// find a notification on its feed that it never asked for. Tests scan
// when they mean to (vault.due.Scan).
//
// No test may read or write the keychain of the machine it runs on: API
// keys go to one that lasts as long as the service.
func TestMain(m *testing.M) {
	dueFirstScan = time.Hour
	// Agents are looked at when a test means to (agents.sched.Tick).
	agentPollInterval = time.Hour
	newSecretStore = func() llm.SecretStore { return llm.NewMemorySecrets() }
	// Nor may one start a program: a vault's MCP servers are stood in for.
	newMCPRegistry = func(string, mcpclient.SecretResolver) mcpRegistry { return &fakeMCPRegistry{} }
	os.Exit(m.Run())
}
