---
name: conventions
description: BRUV's contributor conventions - architecture rules, frontend contract, tests and checks, and commit message format. Use before changing code in this repo or writing a commit message.
---

# BRUV conventions

Read this before changing code. The README says what the app is; this says
how changes are made so they fit. The general rules (strict types, no `any`,
localized strings, design tokens, no native `confirm()`/`alert()`, ID-keyed
state, ~300-line components) come from the global coding conventions and are
not repeated here; this file holds what is specific to BRUV.

## Architecture

The rules a change must not break. Tests hold the first five
(`internal/core/seams_test.go`, `internal/contract/contract_test.go`,
`frontend/src/rules.test.ts`); see `docs/decisions/` for the reasons.

- `internal/core` imports nothing from BRUV. Only `internal/bridge` imports
  Wails. `internal/app` (the service layer) imports no transport.
- The API is the exported methods of the API types in `internal/app`
  (`ServerAPI`, `RepoAPI`) and of `bridge.Shell`. Nothing else is exported on
  them. A method name starts with a verb from `contract.Verbs`; returns one
  value and an optional error; every struct field that crosses has a
  `json` tag. Failures meant for the user are `core.Errorf(kind, ...)`.
- The TypeScript contract is generated (decision 0002): after changing an
  API method or type, run `npm run generate`. Never edit
  `contract.gen.ts`, and never write a type by hand that Go already has.
- The frontend reaches the backend only through `src/lib/api`. Tests use
  `mockBackend`, stubbing the methods they need. The one exception is
  UNCLI's `<uncli-chat>` element, which talks to the UNCLI served at
  `/uncli/` itself (decision 0011).
- Only `internal/uncliengine` imports UNCLI (its Go module, versioned
  with the `@goodegg/uncli-*` npm packages: upgrade them together).
- One frontend (decision 0001): `src/components` are shared; `src/desktop`
  and `src/mobile` hold only what differs by layout (the shells). A
  feature is built once and must work in both before it is done.
- Every UI is an HTTP client of `internal/remote`, the desktop window
  included (decision 0003). `bridge.Shell` is only for what needs this
  device: native dialogs, the window, local files.
- Two programs, several ways to run them: `internal/launch` chooses between
  the desktop app (`internal/bridge`), the server in a terminal
  (`--server`, `internal/serve`), the server as a service the system
  started and the `service` commands that install it (`internal/daemon`,
  the only package that imports the service library), and the `repo`
  commands that keep a server's list of vaults (`internal/repocli`), and
  `pair`, which pairs a new device from the server's own computer
  (`internal/paircli`) as that computer's console (`internal/console`,
  the client a program there uses to call the running server), and
  `tray`, the server's icon in the Windows tray (`internal/servertray`,
  whose items the desktop app's own tray carries when a service is
  installed beside it), and `link-local-server`, which has the desktop
  app use that service (`internal/locallink`, also run at the app's first
  start after an installer that installed both).
  The desktop app's program is the root `main.go`; `cmd/bruv-server` is
  BRUV Server's, the same without the desktop app (it gives `launch` no
  `Desktop`, so it never links Wails), which the installer's service and
  tray run. Both embed `frontend` (the built `dist`) and `build/windows`
  (the icon); `-frontend` serves a folder instead, for development. Whatever runs starts `logging.Begin`: the log goes to a
  file a day in the data folder's `logs/`, and whatever kills the process
  leaves every goroutine's stack in `crashes/`. A goroutine is not given
  a `recover` to keep a broken app looking alive.
- The desktop window's own behaviour is in `internal/bridge`: its size
  and place are remembered (`window.go`), a second start brings the first
  window forward, and on Windows closing it hides it to the tray
  (`tray.go`), whose menu has the only Quit.
- The desktop app uses its own server or another it is paired with
  (`internal/connections`, kept in the data folder's
  `clientdata/connections.json`). The window asks the shell which
  (`GetActiveServer`) and names a saved one only by id: a saved server's
  token never crosses back to the window except as the one in use.
- A workspace on another server is cloned onto this computer and kept in
  step by `internal/checkout`, with the machine's own git, run by the
  shell: the server only speaks git, and no file passes through the API.
  The token goes with each command in a header, never into the copy's
  config. Where the copies are is the device's own
  (`clientdata/workspace-checkouts.json`).
- Everything in a vault is addressed by id (decision 0004); slugs and
  paths stay inside `internal/app` and `internal/repo`. A change to
  several fields is one `UpdateX(id, XEdit)` whose nil fields are left
  alone, never a setter per field.
- Whatever changes a vault publishes an event (decision 0005). A topic is
  a `Topic…` constant in `internal/app` with a payload type of the same
  name; the generator pairs them into `RepoEvents`. Clients reload from
  events, never by polling.
- Frontend state lives in the stores (`session`, `VaultStore`, `route`);
  components read them and call `vault.attempt(...)` to change things.
- Pure logic lives in Go packages and `src/lib`, with unit tests;
  components get plain values.
- Naming: Vault in the UI, `repo` in code. Tags, never labels. Project and
  category, never board and column.

## Frontend

`docs/UI-CONVENTIONS.md` is the contract: tokens, components, props and
keyboard behaviour. Update it in the same change as any shared component or
pattern.

## Tests and checks

Run before calling a change done:

```
npm run check
npm test
```

- A UI change is not done until it has been seen rendered: use the `run-app`
  skill and look at the screenshot.
- Pure logic gets a unit test. Every component has a test beside it
  (`Foo.svelte`, `Foo.test.ts`) that renders real data and asserts the text
  a user relies on.
- `src/rules.test.ts` holds the frontend rules as hard limits (300-line
  components, no `svelte-ignore`, no colour outside `app.css`, no
  `console`, no unused or missing string, one voice for failures). Fix the
  code, never the limit.
- The clipper extension (`clipper/`) is its own package: `npm install`
  there once, and the root `check` and `test` cover it. It reaches the
  server only through `src/lib/api.ts`, and names the server's calls only
  in `src/lib/bruv.ts` (`clipper/src/rules.test.ts` holds this, and that
  no string is missing or unused). It is plain TypeScript with no
  framework, so its strings are `_locales/en/messages.json`.

## Writing UI text

- A failure starts "Couldn't <verb> <thing>", with a straight apostrophe.
  Never "Failed to", "Could not", "Unable to", "Error:", or an exclamation
  mark.
- The cause goes in a `{error}` placeholder, never string concatenation.
- Say what to do next when there is something to do; an empty state gives a
  next step.

## Commit messages

One line: a conventional-commit prefix (`feat`, `fix`, `refactor`, `docs`,
`test`, `chore`, `ci`), then the changes as brief clauses separated by
` / `, no body.

```
feat: drag to reorder / empty state for the library
fix: settings no longer lost on a failed save
```

## Documentation

- `README.md` is for people who run or contribute to the app.
- `docs/decisions/` holds decision records; write one when a choice shapes
  the architecture or rules out an alternative for a reason a later reader
  would otherwise have to rediscover.
- Requirements and next steps live on the BRUV card. Planning notes and
  TODOs live in `plan/`, never in this repo.
