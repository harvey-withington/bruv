# 0005. Events are numbered, kept, and resumable

Status: accepted
Date: 2026-12-05

## Context

Clients learn of changes from a stream of events. 1.0's bus dropped events for a slow subscriber without telling it, and a client that reconnected had no way to know what it had missed, so screens went quietly stale.

## Decision

Each vault has a hub (`internal/events`) that numbers its events and keeps the most recent. The stream (`GET /repos/{id}/events`, server-sent events) gives each a cursor; a client that reconnects sends the last one as `Last-Event-ID` and is sent everything since. When the hub cannot do that (the cursor is too old, or from before a restart) it says `reset`, and the client reloads what it shows. A subscriber that falls behind is disconnected, and resumes the same way. Topics and their payload types are declared once in Go and generated into the TypeScript contract.

## Consequences

Nothing is missed silently: a client is either caught up or told to reload. Events are coarse where a reload is cheap (`tree.changed`, `project.changed`) and carry the data where it is not (`card.updated`). The hub is in memory, so a server restart resets every client once.
