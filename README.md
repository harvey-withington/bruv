# BRUV

Your most organised best bud.

<!-- Two or three sentences on what it does and who it's for. Then a screenshot:
![BRUV](website/images/screenshot.png) -->

## Install

Download the latest release from
[GitHub Releases](https://github.com/harvey-withington/bruv/releases/latest).

- `bruv-amd64-installer.exe` installs the desktop app and, if you tick
  it, BRUV Server as a service started with the computer (it asks for
  the folder of the server's first vault, and says where the connection
  token for the first device is). Running a newer installer updates what
  is there. Uninstalling leaves your data and your vaults alone.
- `bruv.exe` is the same program on its own: run it from anywhere.
- Builds are not signed yet, so Windows SmartScreen warns the first time:
  More info, then Run anyway.
- BRUV 2.0 installs beside BRUV 1.0 rather than over it: its own folder
  (`BRUV 2`), shortcuts, service (`BRUV-Server-2`) and data folder
  (`bruv-2`). Both servers default to port 9870, so run one at a time.

## Use

<!-- The two or three things people do first. -->

## The desktop app

Closing the window on Windows hides BRUV to the system tray, so agents
and the clipper's connection keep running: click the icon to bring it
back, and use Quit in its menu to stop it. Starting BRUV again brings the
same window forward. Its log (a file a day, kept a week) and a report of
anything that crashed it are in `logs\` and `crashes\` in its data
folder, which About (the version at the foot of the sidebar) opens.

BRUV updates itself. Every few hours it looks for a new release, and by
default installs it once nobody has used it for 10 minutes and no agent
or chat is busy; BRUV then restarts on it, in the tray. Settings, General,
Updates turns that into a notice only, or off; About checks now, and a
paired phone can start the update too. The installer sets this up (a
scheduled task, "BRUV 2 update", that installs as SYSTEM without asking);
its log is `update\update.log` in BRUV's install folder.

## Running a server

The program that is the desktop app is also BRUV Server: the same vaults,
served to the browsers, phones and desktop apps you pair with it.

```powershell
bruv.exe --server                      # in a terminal, on 127.0.0.1:9870
bruv.exe --server -addr 0.0.0.0:9870   # reachable from other devices
bruv.exe service install -repo D:\Vaults\Home   # as a service, started with the computer
bruv.exe service status | start | stop | restart | uninstall
bruv.exe repo list | add <folder> | enable | disable | rename | remove
bruv.exe pair                          # pair a new device, on the server's computer
bruv.exe version
```

- It speaks plain HTTP. Put it on a network you trust (a tailnet), or
  keep it on loopback behind something that adds HTTPS. A phone can only
  be sent notifications with BRUV closed (Settings, Notifications, On
  this device) when it reaches the server over HTTPS: browsers allow
  that nowhere else. The same goes for opening BRUV with the server out
  of reach, on the cards a device keeps (a card's Keep on this device).
- A device is let in by something already trusted: a paired device, or
  something on the server's own computer. To pair the first one, run
  `bruv.exe pair` on that computer (or open BRUV in a browser there). It
  shows a code as a link, the code itself and a QR code; the new device
  opens the link or types the code, and `pair` asks "Allow <name>?".
  After that, devices are paired from one that is already in (Settings,
  Devices), the same way. A code alone never lets a device in.
- The link is built on the server's "Address devices use" setting: the
  address a new device opens, such as `http://192.168.1.20:9870` or an
  HTTPS one in front of BRUV. Until it is set, `pair` lists the addresses
  it can see (the computer's name and network addresses, with the port)
  and asks which, offering to save it; `pair --address <address> --save`
  sets it without asking. `pair --url` says where the server is when it
  isn't the installed service.
- `pair` talks to the server as this computer's console, a paired device
  that pairs itself over loopback the first time and keeps its token in
  the user's own data folder (`clientdata\console.json`).
- The connection token in `bootstrap-token.txt` in the server's data
  folder still pairs a device, for whoever can read that file.
- An installed service keeps its data in `%PROGRAMDATA%\bruv-2` on Windows
  (`-data` changes it) and its log in `logs\` there, a file a day, kept a
  week. `service install` again after replacing the program or to change
  its settings: the account it logs on as is kept, and so are its
  `-addr` and `-data` unless given again (an update keeps a server put
  on another port there). On Windows the account that installs may start,
  stop and restart the service from then on without being an
  administrator; `-grant DOMAIN\user` lets another account do the same.
- `repo` works on the data folder directly (`repo -data <folder> list`
  for a service's); a running server has to be restarted to see a change.
- `bruv.exe` is a windowed program, so a terminal does not wait for its
  command lines: use `start /wait bruv.exe repo list`, or pipe the output.
  `pair` asks questions, so it opens a console window of its own unless
  its input is redirected.

## Building

Requirements: Node 24 and whatever the app's stack needs (for Go + Wails:
Go 1.26 and the [Wails CLI](https://wails.io) v2.10).

```powershell
npm run dev        # run the app with hot reload
npm run build      # build it
npm run check      # type checks and linters
npm test           # tests
npm run website    # landing page on http://localhost:5180
npm run release    # bruv.exe and its installer, into dist/ (needs NSIS)
```

A release is a `v*` tag: the Release workflow runs `npm run release` with
the tag's version and publishes `dist/` as a draft release.
`scripts/deploy-server.ps1 -RemoteHost <host>` builds and updates the
BRUV Server service on another Windows machine over SSH, keeping the
previous program to go back to.

The npm scripts are the only entry points; VS Code tasks and CI call the
same ones. See the `//` note in `package.json` for wiring them to a stack.

| Folder | What |
|---|---|
| `app/` | The main app |
| `clipper/` | The browser extension that captures posts into cards and slide decks (see its README) |
| `website/` | The landing page, published to GitHub Pages by `.github/workflows/deploy-pages.yml` |
| `docs/` | UI conventions and decision records |
| `scripts/` | Build and dev helpers |

## Licence

MIT
