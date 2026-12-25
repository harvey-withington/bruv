# 0007. BRUV updates itself from its releases, unattended

Status: accepted; how the desktop app installs its updates, superseded by 0012 (it installs per user and needs no task)
Date: 2026-12-05

## Context

Fixes have to reach every install without anyone sitting at it: the home server is reached from a phone, and a desktop app may sit in the tray for weeks. 1.0 only had "Check for updates" in About, and BRUV was then installed by hand. UNCLI (decision 0025 there) checks GitHub for releases, downloads the installer and checks it against the release's `SHA256SUMS.txt`, then asks before installing. It installs per user, so its updater needs no administrator.

BRUV 2 installs for every user, in Program Files, because the optional BRUV Server is a Windows service. Installing an update therefore needs an administrator, and asking for one (UAC) at every release would defeat "unattended".

## Decision

- A release build (stamped with a semantic version) looks at the GitHub releases of `harvey-withington/bruv` 30 seconds after it starts and every 6 hours after. The newest valid version that carries both `bruv-amd64-installer.exe` and `SHA256SUMS.txt` counts. Pre-releases count; drafts don't. A test build (`npm run release` with no version, a deploy) is stamped with the release it was built after, `2.0.0-alpha.3+dev.5.f0b11f1`, and does the same: a server can run one for a while, then be updated to the next release from any device. A build with no release to go by (`dev-<commit>`, `wails dev`) never looks.
- What BRUV does about a newer release is a server preference (`updates`). `auto`, the default, installs it by itself once BRUV is idle: no agent running, no chat answering, and no call from any device for 10 minutes. `notify` only says it's there; `off` doesn't look.
- The installer, which runs as an administrator once, registers the scheduled task "BRUV 2 update". The task runs `bruv-server.exe update apply` as SYSTEM (BRUV Server's program, which every install has; before it existed, `bruv.exe`), and its access list lets any signed-in user start it but only an administrator change it. Starting it is all the app does.
- The task decides everything itself. It finds the newest release, downloads the installer into `update\` beside the program (in Program Files, so only an administrator can write there) and checks its SHA-256. It installs only if the release is newer than the installed program. Nothing a user could put in its way is ever run as SYSTEM.
- The installer ends every process running the installed programs. So the task runs a copy of the program from `update\` and lets it work there, outside the task's own process.
- The installer runs silently (`/S`), reinstalling what was there before and restarting the service. The updater then starts the desktop app again, in the tray, in every session it was running in.
- The updater writes `progress.json` in `update\`. The app reads it to show downloading, installing, or why it failed.
- Every device sees the status (`update.status` on the server's feed) and can check now or start the install (`GetUpdateStatus`, `ApplyUpdateCheck`, `ApplyUpdateInstall`). A browser that reconnects to a server running another build than the one its page was loaded from offers Reload.

## Consequences

- After the first install, a fix ships by tagging a release; every BRUV on Windows picks it up within 6 hours plus its idle wait.
- The trust is GitHub over HTTPS plus the checksum file in the same release. Signed builds would strengthen this; they would not change the design.
- An install that predates the task, or a copy run from elsewhere, can't update itself. It says so and offers the download.
- Other systems only report a newer release; nothing installs there.
- If the desktop app and the service run on one machine, both look and either may start the task. The task allows one run at a time, and a second run finds nothing newer.
- This can't be fully tested before the first real release from the 2.0 code in the bruv repository. It is verified there, with "Verify 9e for real".
