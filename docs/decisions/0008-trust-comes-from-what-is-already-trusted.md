# 0008. Trust comes from what is already trusted, not from the network

Status: accepted
Date: 2026-12-06

## Context

Pairing the first device of a headless server (0006) meant finding `bootstrap-token.txt` in a service's data folder, which a normal user may not even be able to read, and carrying the token to the device. Trusting the network instead (anything on a tailnet, say, or on the LAN) would remove that step, but would tie BRUV to one product's idea of identity and let in whatever else shares the network.

## Decision

BRUV knows nothing of the network it runs on. A device is let in when something already trusted allows it: a paired device, or something running on the server's own computer.

- The computer's own programs reach the server as its console (`internal/console`): it pairs itself once over loopback (`/auth/local-pair`, whose checks are unchanged) and keeps its token in the calling user's own client data, never the service's. `bruv pair` (`internal/paircli`) uses it to open a code and to answer "Allow <name>?" in the terminal; the tray (`internal/servertray`) does the same from its menu, and the desktop app installed beside the server pairs itself the same way, with a token of its own (`internal/locallink`).
- The Allow step stays everywhere: a code alone never lets a device in, whoever shows it.
- Where a new device is sent is a setting, "Address devices use" (`device_address`), that the operator chooses. BRUV offers the addresses it can see (the computer's name and network addresses with the server's port) and probes for nothing product-specific; an address in front of BRUV (HTTPS through a proxy or a VPN's name) is one the operator types.
- The connection token and `/auth/enrol` stay, as a fallback nobody is sent to.
- On Windows the account that installs the service, and the user signed in at the screen when the installer was elevated as another administrator (`-grant-signed-in`), may start, stop and restart it without being an administrator (an ACE in the service's own DACL), so the tray needs no prompt to control it.

## Consequences

The first device is paired from the server's computer, as every later one is from a paired device, and the server's log and install say so instead of naming a token file. A server that listens on another machine's behalf only (a specific LAN address, no loopback) can't be reached by its console; `--url` points it at loopback or the operator pairs from a browser there. Controlling the service is open to the installing account for good, until the service is removed.
