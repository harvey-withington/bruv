# BRUV UI conventions

This is a contract. Update it in the same change as any shared component,
token or pattern, and keep the prop tables and keyboard behaviour in step
with the code. Delete it if the project has no UI.

## Ground rules

- Svelte 5 runes, typed props via `interface Props`, strict TypeScript,
  never `any`.
- Every user-visible string goes through `t('key')`; keys live in
  `locales/en.json`.
- Colours and sizes are CSS custom properties in `app.css`, defined for
  light and dark. Components never hardcode a colour, and colour is never
  the only signal.
- No component over about 300 lines; extract a child when one grows.
- Errors the user should know about are shown (toast or inline), never only
  logged. No `alert()` or `confirm()`: destructive actions go through
  `ConfirmDialog`.
- Keyed `{#each}` blocks use stable ids, never the index.
- Shared DOM behaviours (click-outside, focus trap, drag) are actions in
  `lib/actions.ts`. Reordering is drag and drop, not up/down buttons.

## Tokens

| Token | Use |
|---|---|
| `--bg` | Window background |
| `--surface` / `--surface-raised` | Panels and cards / what floats over them |
| `--accent-text` / `--danger-text` | Text on an accent or danger fill |
| `--shadow` | Floating layers |
| `--space-1` … `--space-6` | Spacing: 4, 8, 12, 16, 24 px |
| `--radius` | Corner radius |
| `--hit` | Smallest pointer target |
| `--text-sm` / `--text-md` / `--text-lg` | Type sizes |
| `--text` / `--text-muted` | Body and secondary text |
| `--border` | Dividers and outlines |
| `--accent` | Primary actions, focus, selection |
| `--danger` | Destructive actions and errors |

## Components

| Component | Props | Notes |
|---|---|---|
| `Toasts` | none; driven by `showToast(message, kind)` from `lib/toast.svelte` | Kinds `info`, `success`, `error`. Errors stay until dismissed; the rest go after 4 s |
| `LoadError` | `message`, `onretry` | A whole view that couldn't load, with Try again |
| `ServerStatus` | `build` | Which BRUV the window is connected to |

`ConfirmDialog` arrives with the first destructive action; until then
nothing may delete.

## Layouts

One app serves every device (decision 0001). `lib/viewport.svelte` picks the
layout from the window's width alone: `phone` up to 640 px, `wide` past it.
`App` wraps the same content in `mobile/MobileShell` or
`desktop/DesktopShell`. Components in `components/` must work in both:
no hover-only controls, hit targets sized with `--hit` (36 px, 44 px for
touch), no floating action buttons.

## Keyboard

| Keys | Where | Does |
|---|---|---|
| Escape | Dialogs, popovers | Closes the topmost layer only |
