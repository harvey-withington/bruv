package core

import "time"

// MCPServerSpec describes one MCP server as stored in a repo's
// mcp_servers.json. EnvNames lists environment variable names only: the
// values live in the OS keychain and are fetched at spawn time, so they
// never touch the repo file and never leak when a repo is shared.
type MCPServerSpec struct {
	// Name is the user-chosen identifier (e.g. "filesystem", "github"),
	// unique within a repo. It prefixes the server's tool names and is
	// part of the keychain key for its secrets.
	Name string `json:"name"`

	// Description is an optional label shown in Settings.
	Description string `json:"description,omitempty"`

	// Command is the executable to run, e.g. "npx" or "python".
	Command string `json:"command"`

	// Args are the command-line arguments passed to Command.
	Args []string `json:"args,omitempty"`

	// EnvNames lists the environment variables this server requires.
	// Someone who receives a shared repo gets the server config but has
	// to supply their own credentials.
	EnvNames []string `json:"env_names,omitempty"`

	// Enabled is necessary but not sufficient for the server to run: the
	// file travels with the repo, so each machine must also approve the
	// server's command before it is spawned.
	Enabled bool `json:"enabled"`

	// InitTimeout bounds the initialize handshake; zero means the
	// default. The first launch of an npx-based server downloads its
	// package, which can take tens of seconds on a cold machine.
	InitTimeout time.Duration `json:"init_timeout,omitempty"`
}
