# 0003. Every UI is an HTTP client of the same server

Status: accepted
Date: 2026-12-04

## Context

BRUV runs as a desktop app and as a headless server that phones and other PCs connect to, and the desktop app can itself connect to a remote server. 1.0 settled on the desktop window calling its own backend over loopback HTTP, exactly as a remote device does, and that part of its design held up.

## Decision

Keep it. `internal/remote` serves JSON-RPC for every API scope; the desktop app starts it on loopback and hands its window the address and a token through `bridge.Shell`. Wails binds only `Shell`, for what needs the device itself.

## Consequences

One transport to build, test and secure, and switching the desktop to a remote server is a change of address. The cost is an HTTP hop on the desktop and a CORS allowance for the webview's origin.
