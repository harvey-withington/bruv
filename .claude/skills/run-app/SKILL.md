---
name: run-app
description: Run BRUV or its landing page and screenshot it in headless Edge, to see a UI change rendered. Use when asked to run, preview or screenshot the app or website, or to confirm a UI change works for real.
---

# Run and screenshot BRUV

A visual check means: serve the page, point headless Edge at it, then Read
the PNG and actually look at it. No app window needed.

## The app

Build the frontend and serve it from the headless server on a spare port
(9870 may be the user's own BRUV; never kill a process you did not start):

```bash
(cd app/frontend && npx vite build)
(cd app && go build -o "$SCRATCHPAD/bruv-server.exe" ./cmd/bruv-server)
BRUV_TOKEN=devtoken "$SCRATCHPAD/bruv-server.exe" -addr 127.0.0.1:9891 -frontend app/frontend/dist &
for i in $(seq 1 30); do curl -sf http://127.0.0.1:9891/ >/dev/null && break; sleep 1; done
```

Run the server with `BRUV_DATA_DIR` pointing at a scratch folder, so it
never touches real data, and serve a scratch copy of `dist`.

A browser with no device token shows the "isn't paired" state; the token
lives in `localStorage` under `bruv-device-token`. To get past it, add a
page to the scratch `dist` that sets the token (and `bruv-theme` if
wanted) and then holds an iframe of `/#/p/<project id>`, and screenshot
that page. Make the iframe 390 px wide for the phone layout.

Seed data over the API, the way a client would:

```bash
curl -s -X POST http://127.0.0.1:9891/server/rpc -H "Authorization: Bearer devtoken" \
  -d '{"jsonrpc":"2.0","id":1,"method":"CreateRepo","params":[{"path":"C:\\scratch\\vault","name":"Home"}]}'
# then /repos/<id>/rpc: CreateBrand, CreateStream, CreateProject, CreateCategory, CreateCard
```

## The desktop window

To check the real Wails window (start-up on a fresh data folder, anything
the browser build can't show), build it and capture only its own window:

```bash
(cd app && wails build)                     # app/build/bin/bruv.exe
BRUV_DATA_DIR="C:\scratch\desktop-data" app/build/bin/bruv.exe &
```

Capture with `PrintWindow` on the process's `MainWindowHandle` (flag 2),
from PowerShell, so nothing else on the screen is in the picture; then stop
the process you started by its PID. While other work is under way in the
tree, build from a `git worktree` of the last commit instead (junction
`app/frontend/node_modules` to the real one to skip the install).

## The website

```bash
node scripts/serve-website.mjs 5181     # background; 5180 may be the user's own
for i in $(seq 1 30); do curl -sf http://localhost:5181/ >/dev/null && break; sleep 1; done
```

## Screenshot with headless Edge

```bash
S="$SCRATCHPAD"    # any writable dir; use the session scratchpad
"/c/Program Files (x86)/Microsoft/Edge/Application/msedge.exe" \
  --headless=new --disable-gpu --no-first-run --no-default-browser-check \
  --user-data-dir="$S\\edge-profile-$RANDOM" \
  --window-size=1440,900 --hide-scrollbars --timeout=8000 \
  --screenshot="$S\\page.png" \
  "http://localhost:5181/"
```

Gotchas:

- Pass Windows-style paths (`C:\...`) to `--screenshot` and `--user-data-dir`;
  a `/c/...` path exits 0 and writes nothing.
- Use a fresh `--user-data-dir` every run. A lingering headless instance on a
  reused profile absorbs the launch: exit 0, no file.
- Use `--timeout` (wall-clock ms before the capture), not
  `--virtual-time-budget`: the app holds an event stream open, and virtual
  time never settles while it is. For the website either works.
- Do not send Edge's output to `/dev/null`; pipe it to `tail -1` and read
  the "bytes written" line.
- The capture follows the system theme; tokens must cover light and dark.
- If the capture shows the app stuck on "Loading…" although the server
  answers, `--screenshot` has frozen the page before it rendered. Start
  Edge with `--remote-debugging-port=<port> --remote-allow-origins=*`
  instead and capture over the DevTools protocol (`Page.navigate`, wait,
  `Emulation.setDeviceMetricsOverride`, `Page.captureScreenshot`); stop
  that Edge by its scratch `--user-data-dir` when done.
- Headless Edge will not go narrower than about 500 CSS px. For a phone
  layout, screenshot a wrapper page holding a 390px-wide iframe.

## Stop what you started

Kill by port, and only your own ports:

```bash
pid=$(netstat -ano | grep LISTENING | grep ":5181 " | awk '{print $NF}' | head -1)
[ -n "$pid" ] && taskkill //PID $pid //T //F
```
