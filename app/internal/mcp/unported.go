package mcp

// unported are the tools BRUV 1.0's MCP server offers that this one does
// not yet, each with the part of BRUV 2.0 it waits on. They are not in
// the registry, not listed to clients and not named in the instructions:
// a client that calls one is told "unknown tool".
//
// To bring one over once its part exists: write its handler, add it to
// registry (registry.go) with its effect, add its definition to
// Definitions (the wording is 1.0's core/boardtools/tools.go and
// tools_workspace.go), give it its line in the instructions' index
// (instructions.go; 1.0's lines are quoted below) and delete it here.
// The tests then hold all four in step.
//
// 1.0's index line, which goes back after "Attachments and comments":
//
//   - Agents: get_card_agent, configure_card_agent, run_card_agent.
//
// run_card_agent is the one tool whose effect is none of registry.go's:
// it starts a run that can reach outside the vault through the agent's
// own tools, so it is destructive, not idempotent, and open-world.
var unported = map[string]string{
	"get_card_agent":       "card agents",
	"configure_card_agent": "card agents",
	"run_card_agent":       "card agents",
}
