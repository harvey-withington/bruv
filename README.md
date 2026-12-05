# BRUV

Your most organised best bud.

<!-- Two or three sentences on what it does and who it's for. Then a screenshot:
![BRUV](website/images/screenshot.png) -->

## Install

Download the latest release from
[GitHub Releases](https://github.com/harvey-withington/bruv-2.0/releases/latest).

<!-- Installer vs portable, first-run warnings (e.g. SmartScreen on unsigned builds), where settings live. -->

## Use

<!-- The two or three things people do first. -->

## The desktop app

Closing the window on Windows hides BRUV to the system tray, so agents
and the clipper's connection keep running: click the icon to bring it
back, and use Quit in its menu to stop it. Starting BRUV again brings the
same window forward. Its log (a file a day, kept a week) and a report of
anything that crashed it are in `logs\` and `crashes\` in its data
folder, which About (the version at the foot of the sidebar) opens.

## Running a server

The program that is the desktop app is also BRUV Server: the same vaults,
served to the browsers, phones and desktop apps you pair with it.

```powershell
bruv.exe --server                      # in a terminal, on 127.0.0.1:9870
bruv.exe --server -addr 0.0.0.0:9870   # reachable from other devices
bruv.exe service install -repo D:\Vaults\Home   # as a service, started with the computer
bruv.exe service status | start | stop | restart | uninstall
bruv.exe repo list | add <folder> | enable | disable | rename | remove
```

- It speaks plain HTTP. Put it on a network you trust (a tailnet), or
  keep it on loopback behind something that adds HTTPS.
- The first device connects with the connection token in
  `bootstrap-token.txt` in the server's data folder; after that, devices
  are paired from one that is already in.
- An installed service keeps its data in `%PROGRAMDATA%\bruv-2` on Windows
  (`-data` changes it) and its log in `logs\` there, a file a day, kept a
  week. `service install` again after replacing the program or to change
  its settings: the account it logs on as is kept.
- `repo` works on the data folder directly (`repo -data <folder> list`
  for a service's); a running server has to be restarted to see a change.
- `bruv.exe` is a windowed program, so a terminal does not wait for its
  command lines: use `start /wait bruv.exe repo list`, or pipe the output.

## Building

Requirements: Node 24 and whatever the app's stack needs (for Go + Wails:
Go 1.26 and the [Wails CLI](https://wails.io) v2.10).

```powershell
npm run dev        # run the app with hot reload
npm run build      # build it
npm run check      # type checks and linters
npm test           # tests
npm run website    # landing page on http://localhost:5180
```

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
