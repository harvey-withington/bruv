# 0006. Devices are paired, and each holds its own token

Status: accepted
Date: 2026-12-05

## Context

Every surface is an HTTP client of the server (0003), so the server needs to know who is calling. 1.0 had one long-lived bootstrap token that was printed in the startup log, carried in the query string of a `/pair` link, and accepted as `?token=` on every route; its CORS echoed any origin, and auth was skipped for any path that merely contained `/attachments/`. A phone was added by copying that token to it.

## Decision

A device gets in by being paired, and what it holds afterwards is a token of its own (`internal/devices`): 32 random bytes, shown once, stored on the server only as a hash, sent only in `Authorization: Bearer`, and revocable on its own from any paired device.

There are four ways to be paired, and all end in the same reply (`device_token`, `device_id`, `device_name`):

- By code, the usual way. A paired device opens a code (shown as text, a link and a QR; five minutes, one use). The new device sends the code with its name and is given a claim secret; someone at a paired device is asked "Allow?"; the new device, waiting on its claim, then collects its token. Knowing the code is not enough without the Allow, and the Allow is not enough without the claim secret. The code travels in the link's fragment, so it never reaches a server log. The answer can be collected again for a minute, so a reply lost on the way does not strand the device.
- By the connection token (`bootstrap-token.txt` in the data folder), for the first device of a headless server. It opens `/auth/enrol` and nothing else.
- Locally, for a page or extension on the server's own machine, when the request provably comes from loopback and from an origin the server expects.
- The desktop window enrols itself in process.

Wrong codes and wrong connection tokens are rate-limited by the caller's address. CORS is an allowlist. The app's page may only be framed by its own origin.

## Consequences

Losing a phone means revoking one device, not rotating a secret every device shares. A token never appears in a URL, a log or a link. Pairing a second device needs a first one at hand to say Allow (or the connection token from the server's disk), which is one more step than pasting a token.

Given up, for now: there are no per-device permissions (any paired device can manage devices and answer pairing requests), and no TLS in process (a reverse proxy or a private network provides it, as in 1.0). 1.0's `?token=` links and Basic auth no longer work; `BRUV_TOKEN` is still accepted by `bruv-server` as a development aid, with a warning in the log.
