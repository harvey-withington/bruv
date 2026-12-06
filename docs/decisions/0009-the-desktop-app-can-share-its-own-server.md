# 0009. The desktop app can share its own server; BRUV Server is a program of its own

Status: accepted
Date: 2026-12-06

## Context

The desktop app already runs the whole BRUV server, on loopback, for its own window. Someone with one computer who wants their phone on the same vaults (lock the PC, carry on from the phone) had to install BRUV Server as a Windows service as well: two servers, a service to manage, and a second program running the same code. A server that must stay up with nobody signed in (a home server, relied on from abroad for bookings and documents) still needs the service.

The server install was also the whole desktop program, Wails and all, and its tray paired devices by opening the server's page in a browser.

## Decision

- The desktop app can share its own server: Settings, Devices, This computer, Let other devices connect. The app's server then listens on the network too, beside its loopback listener, on the same port. Sharing is the app's while it runs; BRUV Server stays the way to serve with nobody signed in. The setting is kept per computer (`clientdata/sharing.json`), not on any server.
- Around it: keep the computer awake while sharing (never, while plugged in, or always; while plugged in by default), and start the app in the tray at sign-in. The installer lets the app in through Windows Firewall on private networks only.
- While sharing is off, a request that reaches the app through a proxy (forwarding headers, or a Host that isn't loopback) is refused, so the setting is true whatever sits in front of the port.
- Trust is unchanged (0008): every device is paired and allowed. Where Tailscale is installed and signed in, Settings offers to set up an https address with Tailscale Serve and saves it as "Address devices use". This is a helper the user starts, and nothing is trusted for coming over Tailscale. It refines 0008's "probes for nothing product-specific": BRUV looks for Tailscale only to offer that button, and still decides nothing by the network.
- BRUV Server is a program of its own, `bruv-server.exe`: everything but the desktop app, so no Wails or WebView2. A server install carries it alone; the service, its tray, its command lines and the updater's task run it. `bruv.exe` still does all of it too.
- BRUV Server's tray pairs in a window of its own (`internal/pairwin`): the address, the code, its link and QR code, and Allow, with no browser.

## Consequences

One computer serves a phone with a tick box, and the service is for those who need it. The app's port is now reachable from the network while sharing, so the proxy rule above and pairing are what keep it closed to everyone else. There are two programs to build, ship and update: the release builds `bruv-server.exe` before Wails, the installer carries both, and the updater restarts whichever was running. An earlier server-only install updated silently keeps a `bruv.exe` that is a copy of BRUV Server's program until the installer is run by hand.
