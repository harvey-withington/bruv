# 0011. Chats drive a CLI through UNCLI, where the user is

Status: accepted
Date: 2026-12-17

## Context

BRUV's built-in chat engine needs an API key and pays per token. Most of its users already have an AI coding CLI (Claude Code and the like) signed in to a subscription, or pointed at a local model. UNCLI runs those CLIs behind a chat, and is published for other programs to embed: the `<uncli-chat>` element on npm, and its core as a Go package (`github.com/harvey-withington/uncli/app/uncli`), versioned together. BRUV 1.0's `feat/uncli-chat` branch embedded it from a local checkout.

A CLI runs tools as the account that starts it, on that machine, with that machine's sign-in. So where UNCLI runs decides whose CLI it is. A server's UNCLI has one sign-in, shared by every device that reaches it; BRUV has devices, not users, so there is no per-person sign-in to give it. A desktop app's UNCLI is its user's own. A phone runs no CLI at all.

Providers' terms differ on this, and change. When this was written, Anthropic's terms didn't allow Claude plans to be used by other products or shared.

## Decision

- **BRUV runs its own UNCLI** (`internal/uncliengine`, the only package that imports UNCLI), with everything it keeps, the CLIs' sign-in included, in BRUV's data folder's `uncli`. Its handler is served at `/uncli/` behind a paired device's token, except UNCLI's preflights and signed links, which it guards itself. A page reaches it only from an origin UNCLI admits: the desktop window's, or one the server served itself. A paired device gets in only when the CLIs are its own (the desktop window, `UncliOwner`) or the server's AI settings share them; another device paired with a desktop doesn't get that computer's CLIs by being paired.
- **Where the user is, both ways.** The desktop app's server runs one, for its window's chats on any server's cards: the window reaches it at the app's own server (`GetLocalUncli`), whichever server it shows. A server runs one too, so a phone can chat (`bruv-server`, and the desktop's own server for the devices it shares with): offered only when its AI settings say (`LLMConfig.chat_engine`, off by default), said plainly to be one shared sign-in, and only where it runs as a person's account (UNCLI refuses Windows' service accounts). A browser asks the server (`GetUncli`) and reaches it at the server's own `/uncli` with its own token.
- **The chat element talks to UNCLI itself**, not through `src/lib/api`: an exception to that rule, because the engine is on the user's own machine and the element is UNCLI's, not ours. It gets its sign-in from the page (`host.headers`), like any other call.
- **The built-in engine stays**, selectable everywhere, as the way that needs no CLI.
- **The engine is each device's choice** (`UIPreferences.chat_engine`, Settings → AI), since UNCLI and its CLIs' sign-in are the device's. A device that chose UNCLI but can't run it now keeps the built-in engine and says why. The server's own `chat_engine` (1.0's, in `llm_config.json`, Settings → AI, Chats on phones and browsers) is what devices with no UNCLI of their own chat on.
- **BRUV keeps which session is each chat's**, on the computer whose UNCLI has the sessions (`uncli_chats.json`, by the chat's meta `bruv/<vault>/<card|project>/<id>`), because UNCLI keeps a session's meta only while it runs. A server keeps those of the devices that chat through it in its own zone (`GetUncliChat`). New chats open on the CLI and model the device chose; the element's own header changes the model after.
- **A CLI chat has BRUV's own chat tools, from the server its card is on.** Each server serves a chat's tools at `/repos/{repo}/mcp/chat/{card|project}/{id}`: the built-in chat's toolset, held to the chat's project, with the built-in chat's prompt as the server's instructions. The desktop's UNCLI gives a session that server (`MCPServers`), with this device's token for the server the chat was recorded on. A server's UNCLI gives its sessions its own tools over loopback, with a device of its own ("CLI chats", enrolled the first time and listed with the others), and decides their calls in process.
- **The mode is applied call by call, by the server.** The tools are offered as in Edit mode, so changing mode needs no restart of the CLI. Before each of them runs, UNCLI asks BRUV (`HostToolPolicy`), and BRUV asks the server (`bruv/decide`). Reading runs. Chat mode refuses a change and tells the model why. Suggest asks the user on UNCLI's approval card, in the words the built-in chat stages a change with. Edit runs it. A call the server can't be asked about doesn't run, and the server refuses one Chat mode forbids even if asked directly.
- **A chat waiting on the user is told through the OS**, in the desktop app's notifications, when the user isn't in its window (the window reports its focus, `UpdateWindowFocus`). A waiting chat in front of them shows itself. One on a server's UNCLI is an in-app notification, which reaches phones by push.
- **Agents stay on API keys by default.** A setting runs them through a CLI instead, with a warning that unattended use through a subscription may break its provider's terms. A provider's own line is dated to the release it was checked for, never stated as lasting.

## Consequences

Chats use what the user already pays for, on their own machine, with no key to copy into BRUV. The desktop app carries UNCLI's core (a database, the CLIs it downloads) and its chat element. UNCLI is Windows only, so elsewhere the engine says it can't run and chats keep the built-in one. UNCLI's Go module and npm packages must be upgraded together. A server's UNCLI is one person's sign-in, which is why it is off by default.
