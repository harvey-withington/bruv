# 0012. The desktop app installs per user; BRUV Server has an installer of its own

Status: accepted
Date: 2026-12-18

## Context

Until now one installer put the desktop app, and optionally BRUV Server as a service, in Program Files for every user. So it asked for an administrator every time, even to install or update the desktop app alone. Decision 0007 then needed a scheduled task, running as SYSTEM, so that updates could install without asking. That task is the most sensitive part of an install: anyone signed in may start it, and it runs installers as SYSTEM.

Only the server needs any of that. A Windows service, its machine-wide data folder and a firewall rule for its port are the computer's, and only an administrator may set them up. The desktop app is one person's: its data folder is in their profile already, and it runs as them.

A standard user's program can always connect out. Only incoming connections need an administrator. Windows asks the first time a program listens on the network, and only an administrator can allow it.

## Decision

- Two installers, built by `npm run release`. `bruv-amd64-installer.exe` (`project.nsi`) installs the desktop app. `bruv-server-amd64-installer.exe` (`server.nsi`) installs BRUV Server. They share their names and macros (`common.nsh`).
- The desktop app installs for the user running the installer, in `%LOCALAPPDATA%\Programs\BRUV 2`, and never asks for an administrator. Its entry in Add/Remove Programs, its shortcuts and its sign-in entry are in the user's own registry and folders. It ships `bruv.exe` alone and adds no firewall rule: "Let other devices connect" meets Windows' own prompt instead.
- The desktop app installs its own updates. It runs a copy of itself (`bruv-updater.exe`, as 0007's updater does), which downloads the desktop installer, checks it against `SHA256SUMS.txt`, runs it silently as the user, then starts the app again in the tray. There is no task.
- BRUV Server installs for every user, as an administrator. Everything in Program Files is the server's: its program, the service, its firewall rule, its tray icon, the first-vault page and Pair a device. Its updates go through 0007's SYSTEM task, which now downloads BRUV Server's installer.
- The updater tells the two apart by where the program is: inside the user's own `%LOCALAPPDATA%` means per user. It doesn't go by the program's name, because a server installed before BRUV Server had its own program runs `bruv.exe`. Each kind looks for its own installer in a release (`update.Kind`).
- Installs from the combined installer:
  - BRUV Server's installer takes over that folder, so the program the service runs stays where it was. It removes the desktop app, its shortcuts and its firewall rule, and replaces the old Add/Remove Programs entry.
  - The desktop installer offers to remove an all-users copy of the app, with Windows asking for an administrator. Where that copy also carries the server, the desktop installer leaves it and points to the server's installer instead.
  - Run as SYSTEM, which is how an old install's task would run it, the desktop installer refuses.
- A desktop app on a computer with BRUV Server installed links with it at its first start, as the combined installer's marker used to ask (`internal/locallink`). The installed service is now the signal. The app only switches to that server when it has no vaults of its own and uses no other server; otherwise the server is just saved in its list.

## Consequences

- Installing or updating the desktop app never asks for an administrator. Standard users can install it, and test builds install without one.
- Desktop updates no longer depend on a SYSTEM task.
- A standard user can't let other devices reach their desktop app directly, because Windows won't let them allow it through the firewall. Phones reach BRUV through a server instead, whose installer an administrator ran.
- Two copies of the desktop app can exist on one computer, one per user. Each has its own data folder, as it always did.
- Old updater tasks (from 2.0.0-alpha.1) download the desktop installer, which refuses to run as SYSTEM. So such an install says its update failed and offers the download. The move to two installers is made by hand, once.
- A release carries both installers. One missing would leave its kind of install unable to update from that release.
- Both installers end the running programs before replacing them, but not the updater, which a per-user app starts itself and which is running the installer. An installer that can't replace its program exits with 4, so the updater says the update failed. Up to 2.0.0-alpha.4 the running app was never found (the installer is 32-bit, the app 64-bit), so an update reported success and changed nothing.
