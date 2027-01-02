# 0013. Assistants sign in with OAuth, approved like a new device

Status: accepted
Date: 2026-12-22

## Context

An MCP client outside BRUV, such as Claude Code or Antigravity, reaches a vault's board tools at `/repos/<vault>/mcp`. Until now it needed a paired device's token in its config file, or in an environment variable the config reads. That token opens everything on the server, never expires, and sits in plain text wherever the config is kept or copied.

The MCP authorization spec has clients sign in with OAuth 2.1 instead. The server says where to sign in, the client opens a browser and takes its tokens from the redirect, and nothing goes in its config but the address. Claude Code does this, and Antigravity looks able to.

BRUV already has a way to let a new device in that nobody has to copy a secret for: a paired device shows a code, the new one gives it, and someone at the paired device chooses Allow (decision 0006). An OAuth sign-in needs the same: a person saying yes, at a device that is already trusted (decision 0008).

## Decision

- BRUV is its own OAuth 2.1 authorization server (`internal/oauth`, served by `internal/remote/oauth.go`), as the MCP spec has it:
  - A call to a vault's tools without a token is answered 401, with `WWW-Authenticate: Bearer resource_metadata=...` (RFC 9728).
  - The metadata is at `/.well-known/oauth-protected-resource/repos/<vault>/mcp` and `/.well-known/oauth-authorization-server` (RFC 8414).
  - Clients register themselves at `/oauth/register` (RFC 7591).
- Every client is public: PKCE with S256 is required, and nothing else is accepted. A redirect must be https, http on a loopback address (any port, RFC 8252), or an app's own scheme.
- A client's id is what it registered with, signed with a key in the server zone (`oauth-key.txt`). Nothing about clients is stored, and registrations survive restarts.
- `/oauth/authorize` checks the client, the redirect, the PKCE challenge and the `resource` (RFC 8707). The resource has to be a vault on this server that is turned on. Then it sends the browser to BRUV's approval page (`#/authorize/<id>`), which names the assistant, the vault and where the tab goes after.
  - A browser that is already a paired device approves with Allow, using its own token.
  - Any other browser gives a pairing code from a paired device. The paired device then asks "Allow this assistant?", naming the vault (`devices.Pairer.RequestGrant`). The browser is never paired and never sees a token.
- A client or redirect that doesn't check out is shown in the browser and never redirected to. Anything else wrong is sent back to the client as an OAuth error.
- An approval gives a code that works once, for five minutes, bound to the client, the redirect, the challenge and the vault. (A minute at first. A browser on another device than the assistant can't reach a loopback redirect, so the address it ends up on is pasted into the assistant by hand, and a minute was too short for that: Harvey's tablet, 2027-01-02.) `/oauth/token` exchanges it for a grant (`devices.Registry.Grant`):
  - A device of its own kind, listed in Settings, Devices as the board tools of its vault, renamed and revoked like any other.
  - Its access token lasts an hour and opens that vault's `/repos/<vault>/mcp` and nothing else: not the API, events, chats' tools or git.
  - Its refresh token gets the next pair and is spent doing so.
  - Both are kept only as hashes. Revoking the grant ends both.
- A paired device's token in the Authorization header still opens every vault's tools, as before. The connection token takes no part.

## Consequences

- An assistant's config holds BRUV's address and nothing secret. What it is given lives in the client's own credential store, opens one vault's tools only, and expires within the hour unless it is refreshed.
- Signing in an assistant is the same act as pairing a phone: a code, then Allow on a paired device. In a paired browser it is a single press.
- Grants share the device list, its events and its Revoke. Nothing new has to be kept in step.
- The server now trusts the Host header, and `X-Forwarded-Proto` for https behind Tailscale Serve, to build its metadata addresses. They only tell a client where to go next, and no token is bound to them; a grant is bound to its vault id.
- Clients that don't send `resource` are refused: BRUV can't tell which vault they want. If Antigravity turns out to be one of them, the approval page could ask instead.
- A lost token reply means signing in again: a spent code or refresh token is never accepted twice.
