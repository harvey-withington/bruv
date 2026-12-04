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

Screenshot `http://127.0.0.1:9891/`. A browser with no device token shows
the "isn't paired" state; the token lives in `localStorage` under
`bruv-device-token`. For the phone layout, screenshot a page holding a
390px-wide iframe of `/`.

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
  --window-size=1440,900 --hide-scrollbars --virtual-time-budget=5000 \
  --screenshot="$S\\page.png" \
  "http://localhost:5181/"
```

Gotchas:

- Pass Windows-style paths (`C:\...`) to `--screenshot` and `--user-data-dir`;
  a `/c/...` path exits 0 and writes nothing.
- Use a fresh `--user-data-dir` every run. A lingering headless instance on a
  reused profile absorbs the launch: exit 0, no file.
- `--virtual-time-budget` lets fonts, fetches and sockets settle first.
- The capture follows the system theme; tokens must cover light and dark.
- Headless Edge will not go narrower than about 500 CSS px. For a phone
  layout, screenshot a wrapper page holding a 390px-wide iframe.

## Stop what you started

Kill by port, and only your own ports:

```bash
pid=$(netstat -ano | grep LISTENING | grep ":5181 " | awk '{print $NF}' | head -1)
[ -n "$pid" ] && taskkill //PID $pid //T //F
```
