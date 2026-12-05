package mcp

// unported are the tools BRUV 1.0's MCP server offers that this one does
// not yet, each with the part of BRUV 2.0 it waits on. They are not in
// the registry, not listed to clients and not named in the instructions:
// a client that calls one is told "unknown tool". There are none now;
// the tests still hold the registry to 1.0's list through this map.
var unported = map[string]string{}
