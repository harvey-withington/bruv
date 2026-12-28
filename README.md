# BRUV

Your most organised best bud.

<!-- Two or three sentences on what it does and who it's for. Then a screenshot:
![BRUV](website/images/screenshot.png) -->

## Install

Download the latest release from
[GitHub Releases](https://github.com/harvey-withington/bruv/releases/latest).

- `bruv-amd64-installer.exe` installs the desktop app, for you alone,
  in your own folder (`%LOCALAPPDATA%\Programs\BRUV 2`): it never asks
  for an administrator.
- `bruv-server-amd64-installer.exe` installs BRUV Server for every user
  of the computer, as a service started with it, which needs an
  administrator. It asks for the folder of the server's first vault, and
  its last page offers to pair a device there and then. Only BRUV
  Server's own program is installed (no desktop app, no WebView2), and
  its icon is in the tray. A desktop app on the same computer uses the
  server from its first start.
- Running a newer installer updates what is there. Uninstalling leaves
  your data and your vaults alone.
- An earlier installer put both in Program Files, for every user. The
  desktop app's installer offers to remove such a copy; where it carries
  BRUV Server, BRUV Server's installer takes it over, keeps the server,
  and removes the desktop app from it.
- `bruv.exe` is the desktop app on its own, and `bruv-server.exe` BRUV
  Server on its own: run either from anywhere.
- Builds are not signed yet, so Windows SmartScreen warns the first time:
  More info, then Run anyway.
- BRUV 2.0 installs beside BRUV 1.0 rather than over it: its own folders
  (`BRUV 2`), shortcuts, service (`BRUV-Server-2`) and data folder
  (`bruv-2`). Both servers default to port 9870, so run one at a time.
  Moving over is done by hand: see below.

BRUV is alpha software: a release may change how things are stored or
work without a way back, so keep a copy of your vaults.

## Moving from BRUV 1.0

Nothing moves by itself, and 1.0 is left as it was, to go back to.
Vaults open in 2.0 as they are, but once 2.0 has saved a card, 1.0 may
not read it back, so copy each vault folder somewhere safe first.

1. Quit BRUV 1.0 (Quit in its tray menu). If it was installed as a
   server, stop its service and keep it from starting again, in an
   administrator's terminal: `sc.exe stop BRUV-Server` then
   `sc.exe config BRUV-Server start= disabled`.
2. Install 2.0 (see Install).
3. Add your vaults: Add vault in the vault picker, choosing each vault's
   folder. 1.0's list of them is `repos.json` in its data folder:
   `%APPDATA%\bruv` for the desktop app, `C:\ProgramData\BRUV` for its
   service. For 2.0's service, add them from a terminal instead:
   `bruv-server.exe repo -data C:\ProgramData\bruv-2 add <folder>`, then
   restart the service.
4. Bring your devices, or pair them again. 2.0 reads 1.0's
   `devices.json` as it is, so with nothing paired with 2.0 yet, copy it
   from 1.0's data folder into 2.0's (`%APPDATA%\bruv-2`, or
   `C:\ProgramData\bruv-2` for the service) with 2.0 stopped. Phones,
   browsers and the clipper paired with 1.0 then stay paired, as long as
   they reach 2.0 at the same address. Otherwise pair each one again.
5. Set up again what doesn't move: AI accounts and model routing,
   notification settings and each device's push notifications, MCP
   servers.
6. Once you're happy, uninstall 1.0 (Settings, Apps). Your vaults and
   1.0's data folder are left where they are.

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
paired phone can start the update too. The app runs the new release's
installer itself, as you, since it is installed in your own folder. BRUV
Server, installed for every user, updates the same way through a
scheduled task its installer sets up ("BRUV 2 update", which installs as
SYSTEM without asking). The log is `update\update.log` in the install
folder.

Your other devices can use the app's own vaults while it runs, with no
BRUV Server to install: Settings, Devices, This computer, Let other devices
connect. The app's server then listens on the network too, on its own
port (9870 unless that was taken), and devices are paired as with BRUV
Server. The first time, Windows asks whether to let BRUV through its
firewall, which an administrator can allow. The
same section keeps the computer awake meanwhile (while plugged in, by
default), starts BRUV in the tray when you sign in, and, where Tailscale
is installed and signed in, sets up an https address for phones with
Tailscale Serve. While sharing is off, a request that reaches the app
through a proxy (Tailscale Serve included) is refused.

With BRUV Server installed on the same computer, the tray's menu carries
the server too: whether it is running, Start, Stop and Restart, Pair a
phone…, and Allow or Deny for each device waiting to pair. The app uses
that server from its first start with it there, paired with no code: it
is in Settings, Servers as "BRUV Server on this computer" (an app that
already had vaults of its own, or used another server, saves it there and
goes on as it was). `bruv.exe link-local-server` does the same by hand.

## Chatting through a CLI

Card and project chats can drive a CLI instead of an API key: Claude
Code, say, signed in with its own plan, through UNCLI, which BRUV carries
(Windows only). In the desktop app it is each computer's choice: its
own CLIs, or the server's, as a phone's (Settings, AI, CLI providers,
under the API providers, where each CLI is set up, installed and signed
in, too). Phones and browsers have no CLI, so they chat through the
server's when its AI settings say (the same section's Chats on the
server, by its name), and set up the server's CLIs from there: every device that
chats through them then shares the CLI sign-in of
the server's computer, and an installed service has to log on as a
person's account for it (UNCLI won't run as Windows' service accounts).
Each chat gets BRUV's board tools for its card or project. A BRUV
server you added to the CLI yourself, for the same vault, is left out of
BRUV's chats (its MCP list says why), so the tools aren't there twice;
your CLI keeps it everywhere else.
A CLI's plan is usually one person's, so check its terms before anyone
else chats through it. Agents run on API keys unless the server's AI
settings let them use its CLIs (Settings, AI, Agents); then each agent can
be set to one on its card, and runs there once, unattended, with its
own tools. One given no web tool can't use the CLI's own web access or
shell either. Check the CLI's terms first: when this version was released
(checked December 2026), Anthropic's terms didn't allow Claude plans to be
used unattended from another program, while Google's let another program
run the official Antigravity CLI.

## Board tools for other assistants

Any MCP client (Claude Code, Antigravity, and others) can use a vault's
board tools at `<server address>/repos/<vault id>/mcp`. Give it only the
address: it signs in with OAuth (decision 0013). The first time, it opens
a browser on BRUV, which names the assistant and the vault. A browser
already paired with the server just chooses Allow; any other enters a
pairing code from a paired device, and that device then asks Allow this
assistant?. The assistant can then use that vault's board tools and
nothing else, and is listed in Settings, Devices, where Unpair signs it
out. For Claude Code:

```
claude mcp add --transport http bruv http://<server>:9870/repos/<vault id>/mcp
```

and for Antigravity, in its `mcp_config.json`:

```json
{ "mcpServers": { "bruv": { "serverUrl": "http://<server>:9870/repos/<vault id>/mcp" } } }
```

A paired device's token in an `Authorization: Bearer` header still works
too, for a client that can't sign in.

## Running a server

BRUV Server is `bruv-server.exe`: the same vaults, served to the
browsers, phones and desktop apps you pair with it. The desktop app,
`bruv.exe`, does everything below too (`bruv.exe --server` for the
server in a terminal); the service the installer sets up runs
`bruv-server.exe`.

```powershell
bruv-server.exe                               # in a terminal, on 127.0.0.1:9870
bruv-server.exe -addr 0.0.0.0:9870            # reachable from other devices
bruv-server.exe service install -repo D:\Vaults\Home   # as a service, started with the computer
bruv-server.exe service status | start | stop | restart | uninstall
bruv-server.exe repo list | add <folder> | enable | disable | rename | remove
bruv-server.exe pair                          # pair a new device, from a terminal on the server's computer
bruv-server.exe tray                          # the server's icon in the tray (Windows)
bruv-server.exe version
```

- It speaks plain HTTP. Put it on a network you trust (a tailnet), or
  keep it on loopback behind something that adds HTTPS. A phone can only
  be sent notifications with BRUV closed (Settings, Notifications, On
  this device) when it reaches the server over HTTPS: browsers allow
  that nowhere else. The same goes for opening BRUV with the server out
  of reach, on the cards a device keeps (a card's Keep on this device).
- A device is let in by something already trusted: a paired device, or
  something on the server's own computer. To pair the first one, use
  Pair a phone… on BRUV Server's icon in the tray (a window of its own,
  described below), run `bruv-server.exe pair` on that computer, or open
  BRUV in a browser there. `pair`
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
- On Windows, `bruv-server.exe tray` shows the server in the tray, as
  the same console: its status, Start / Stop / Restart (with the rights
  the install gave, no administrator), Open BRUV (the server's own page
  in your browser), Pair a phone…, a notification and Allow / Deny items
  for each device waiting, and the server's logs and data folders. The
  installer starts it at sign-in, unless you untick it (`tray register`
  and `tray unregister` add and remove that, for the user signed in),
  and puts it in the Start menu as "BRUV Server 2". With the desktop app
  on the same computer it isn't needed: the app's icon does the same.
- Pair a phone… opens a pairing window, with no browser: the address
  the new device opens (those BRUV can see, or one typed; Remember saves
  it as "Address devices use"), then the code, its link and a QR code,
  and Allow or Turn away for the device that uses it. `tray pair` opens
  just that window (the installer's last page does), waiting a minute
  for a server that has just been started. In a browser,
  `#/settings/devices/pair` opens Settings, Devices with a code.
- The connection token in `bootstrap-token.txt` in the server's data
  folder still pairs a device, for whoever can read that file.
- An installed service keeps its data in `%PROGRAMDATA%\bruv-2` on Windows
  (`-data` changes it) and its log in `logs\` there, a file a day, kept a
  week. `service install` again after replacing the program or to change
  its settings: the account it logs on as is kept, and so are its
  `-addr` and `-data` unless given again (an update keeps a server put
  on another port there). On Windows the account that installs may start,
  stop and restart the service from then on without being an
  administrator; `-grant DOMAIN\user` lets another account do the same,
  and `-grant-signed-in` the user signed in at the screen (the installer
  gives it, for when it was elevated with another administrator's
  password).
- `repo` works on the data folder directly (`repo -data <folder> list`
  for a service's); a running server has to be restarted to see a change.
- Both programs are windowed, so a terminal does not wait for their
  command lines: use `start /wait bruv-server.exe repo list`, or pipe the
  output.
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
npm run release    # bruv.exe, bruv-server.exe and their installers, into dist/ (needs NSIS)
```

A release is a `v*` tag: the Release workflow runs `npm run release` with
the tag's version and publishes `dist/` as a draft release.
`scripts/deploy-server.ps1 -RemoteHost <host>` builds and updates the
BRUV Server service on another Windows machine over SSH, keeping the
previous programs to go back to. What it builds is a test build, named
after the last release (`2.0.0-alpha.3+dev.5.f0b11f1`): try it for a
while, then update to the next release from any device, in About.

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
