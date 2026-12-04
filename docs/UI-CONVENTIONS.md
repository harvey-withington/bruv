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

All in `app/frontend/src/app.css`: dark in `:root`, light under
`[data-theme="light"]`. `lib/theme.svelte` sets the attribute (system by
default; the choice is kept per device).

| Token | Use |
|---|---|
| `--bg-base` | Window background, and the inside of a field |
| `--bg-surface` | Panels: sidebar, columns, dialogs |
| `--bg-elevated` | What sits on a panel: tiles, buttons |
| `--bg-overlay` | The scrim behind a dialog or drawer |
| `--bg-subtle` / `--bg-subtle-hover` / `--bg-hover` | Quiet fills: chips, counts, hovered rows |
| `--border` / `--border-muted` / `--border-hover` | Outlines and dividers |
| `--text-primary` / `-strong` / `-body` / `-secondary` / `-muted` / `-faint` | Text, most to least prominent |
| `--accent`, `--accent-glow-1..3` | Primary actions, focus, selection |
| `--success` / `--warning` / `--danger` / `--info`, each with `-bg` `-border` `-text` | States; the triplet is for a filled notice |
| `--on-color` | Text on an accent, danger or tag fill |
| `--shadow` / `--shadow-lg` | Shadow colours for raised and floating layers |
| `--space-1` … `--space-6` | Spacing: 4, 8, 12, 16, 24, 32 px |
| `--radius` / `--radius-sm` | Corner radii |
| `--hit` | Smallest pointer target: 32 px, 44 px for touch |
| `--sidebar-width` / `--column-width` / `--topbar-height` | Layout sizes |
| `--text-sm` / `--text-md` / `--text-lg` | Type sizes |
| `--duration-fast` / `--duration-normal` | Transitions |

A colour that comes from data (a tag's, an icon's) is set with `style:`;
everything else is a token.

## Shared classes

Also in `app.css`, so every button and field looks the same and a component
adds only layout.

| Class | Use |
|---|---|
| `.btn`, with `.primary` or `.danger` | A text button |
| `.icon-btn`, with `.danger` | An icon-only button; always give it `title` and `aria-label` |
| `.field` | A text input, textarea or select |
| `.visually-hidden` | A label for assistive tech only |

## Components

| Component | Props | Notes |
|---|---|---|
| `Toasts` | none; driven by `showToast(message, kind)` from `lib/toast.svelte` | Kinds `info`, `success`, `error`. Errors stay until dismissed; the rest go after 4 s |
| `LoadError` | `message`, `onretry` | A view that couldn't load, with Try again. Never show a failed load as an empty view |
| `Dialog` | `title`, `onclose`, `children`, `heading?`, `footer?`, `onenter?`, `size`, `role` | Modal: focus trap, scrim, Escape closes. Full-screen on a phone. `heading` replaces the visible title (which stays the accessible name) |
| `ConfirmDialog` | none; driven by `askConfirm({title, message?, confirmLabel, danger?})` from `lib/confirm.svelte` | Mounted once in `App`. Resolves true or false |
| `Icon` | `value`, `size` | An entity's icon: a Lucide name, an image, either tinted. An unknown name shows a "?" |
| `InlineEdit` | `value`, `label`, `oncommit`, `oncancel`, `multiline?`, `placeholder?`, `selectAll?` | The one edit-in-place field; owns the keyboard contract below |
| `DropLine` | `zone`, `before`, `axis` | Where a dragged item would land; takes no room |
| `Breadcrumb` | `path` | Brand › Stream › Project |
| `TreeRow` | `name`, `depth`, `drag`, `expanded?`, `selected?`, `editing?`, handlers | One sidebar row; rename and delete show on hover, focus, and always on touch |
| `VaultTree` | `vault`, `selected`, `onselect` | Brands, streams and projects |
| `Sidebar` | `selected`, `onselect` | Vault picker, tree, theme and version |
| `AddVaultDialog` | `local`, `oncreate`, `onclose` | Folder and name |
| `ProjectBoard` | `vault`, `onopencard` | The project on show: loading, none, failed, or its categories |
| `CategoryColumn` | `category`, `tags`, `renaming?`, `folded?`, `importing?`, `accepts`, handlers | A category and its cards. `onimport` is its header's import button; `importing` shows it busy |
| `CardTile` | `card`, `categoryId`, `tags`, `onopen` | Always three rows, one line each: a tile never grows |
| `CardDialog` | `vault`, `onclose` | The open card |
| `CardShareMenu` | `vault` | The open card's Share button and menu; see Card files below |
| `ImportConfirmDialog` | `typeName`, `categoryName`, `reason`, `choices`, `onanswer` | Asked before a card file is imported whose type cannot be used; see Card files below |
| `Spinner` | `size` | The turning circle a button shows in place of its icon while its work runs. Decoration: the button's tooltip says what is under way |
| `IconPicker` | `value`, `onapply`, `onclose` | Choosing an entity's icon; see below |
| `ColorPicker` | `value`, `onapply`, `onclose` | Choosing any colour; see below |

### IconPicker

The one way to choose an icon for a brand, stream, project, category, tag
or card type. Nothing changes until Apply.

| Prop | Type | |
|---|---|---|
| `value` | `string` | The icon now, in the format of `lib/iconValue.ts`; `''` for none |
| `onapply` | `(value: string) => void` | The chosen icon value; `''` means remove the icon. `onclose` is called straight after |
| `onclose` | `() => void` | Cancel, Escape, the scrim, or after `onapply` |

- Two tabs, opening on the one the value belongs to. Built-in icon
  (`IconGrid`): the icons of `lib/icons.ts` under the headings of
  `lib/iconCategories.ts` (strings `icon.category.<id>`), narrowed by a
  search on the icon's name or the heading. A click selects, a double click
  applies. Custom image (`ImageIconEditor`): drop, paste or browse for a
  PNG, JPEG, WebP, GIF or SVG up to 1 MB, then move and scale it in a
  180 px frame; Apply bakes the frame to a 64 px PNG data: URL
  (`lib/imageIcon.ts`), which is the stored value.
- The colour applies to either kind and is part of the value; the swatch
  opens `ColorPicker`, the X beside it goes back to the default colour.
- Remove icon is disabled, with a tooltip, when there is no icon to remove.

| Keys | Where | Does |
|---|---|---|
| Ctrl+Enter | Anywhere in the picker | Applies |
| Enter | The search field | Applies the selected icon |
| Enter | An icon, a tab, any button | Presses it (an icon is selected, not applied) |
| ArrowDown | The search field | Into the grid, on its first icon |
| Arrows | An icon | To the icon that way on screen, across categories. Up from the top row goes back to the search; down from the last row goes to the last icon |
| Arrows | The image frame | Move the image 1 px; 10 px with Shift |
| Escape | Anywhere in the picker | Closes it, or only the colour picker while that is open |

The grid has one tab stop (the selected icon, else the first shown).

### ColorPicker

Choosing a colour for something that takes any colour. A fixed set of
choices (a tag's or card type's swatches) is not this.

| Prop | Type | |
|---|---|---|
| `value` | `string` | The colour to start on, `#rrggbb` |
| `onapply` | `(color: string) => void` | The chosen colour, `#rrggbb` in lower case. `onclose` is called straight after |
| `onclose` | `() => void` | Close, Escape, the scrim, or after `onapply` |

- A hex field (six digits, with or without `#`; anything else is ignored),
  the colours applied lately (`lib/colorRecents.ts`, ten, kept per device)
  and the palette of `lib/palette.ts`. A click previews, a double click
  applies.
- `lib/palette.ts` may hold colour literals outside `app.css`
  (`rules.test.ts` names it): they are data a user picks from, not theme
  colours.

| Keys | Where | Does |
|---|---|---|
| Enter | The hex field | Applies |
| Ctrl+Enter | Anywhere in the picker | Applies |
| Enter | A swatch | Previews it |
| Arrows | A swatch | To the swatch that way; each row of swatches has one tab stop |
| Escape | Anywhere in the picker | Closes it, and nothing under it |

### Grids of cells

`use:gridKeys={{ onabove }}` (`lib/actions.ts`) on the container moves focus
between its `[data-cell]` descendants with the arrow keys, by where the
cells are on screen (`lib/gridNav`), so it works for wrapping rows and for
cells in several groups. Give one cell `tabindex="0"` and the rest `-1`.

## State

Components do not keep their own copy of server data. `lib/session.svelte`
holds the connection and the open vault; `lib/vault.svelte` (`VaultStore`)
holds that vault's tree, the project on show and the open card, and keeps
them current from the vault's event feed. A change goes through
`vault.attempt(failKey, api => ...)`, which shows a failure as a toast and
reloads what is on show. `lib/route.svelte` keeps the project and card in
the URL hash, so Back closes a card and a link opens one.

## Patterns

- Create, then name: a new brand, stream, project, category or card is
  created with a placeholder name and opens straight into rename. Escape
  there throws it away.
- Delete buttons always confirm, even for something empty. Removing a row
  inside something being edited (a checklist item, a tag chip) never does.
- A feature with nothing to act on stays visible, disabled, with a line
  saying what is missing (the vault picker with no vaults).
- Action labels are short verbs ("Delete"); the tooltip says the rest.

## Card files

A card leaves and enters a vault as a file, through `lib/transfer`.

- Share, in the open card's footer, is a menu of four: Copy as Markdown,
  Save as Markdown file…, Save as BRUV card (JSON)…, Merge a BRUV card
  into this one…. While a card file is written or merged the button is
  disabled, shows a `Spinner`, and its tooltip says so.
- Markdown (`cardMarkdown.ts`) is for reading and is one way. The card
  file (`cardJson.ts`, `*.bruv-card.json`) is the way back in: the format
  every version of BRUV writes, with attachments embedded and comments.
- Merging (`cardMerge.ts`) never removes or overwrites: lists gain the
  items they lack, a differing value is kept as a block named
  "… (Merged)", and merging the same file twice changes nothing.
- Importing is the upload button in a category's header
  (`importFlow.svelte.ts`). Nothing is made until the file has been read
  and, where the card's type cannot be used in that category,
  `ImportConfirmDialog` has been answered. The card it makes opens.
- A file that cannot be used is refused with a toast that says why
  (`transfer.error.*`), a Trello card included.

## Layouts

One app serves every device (decision 0001). `lib/viewport.svelte` picks the
layout from the window's width alone: `phone` up to 640 px, `wide` past it.
`Workspace` puts the same content in `mobile/MobileShell` (top bar, sidebar
as a drawer) or `desktop/DesktopShell` (sidebar alongside). Components in
`components/` must work in both: no hover-only controls, hit targets sized
with `--hit`, no floating action buttons. On a phone the board's categories
stack and fold.

## Drag and drop

`lib/dnd.svelte` is the one implementation, on pointer events so it works
with mouse, touch and pen. Nothing has a drag handle.

- `use:draggable={{ kind, id, zone }}` on the item; `use:dropZone={{ id,
  accepts, axis, ondrop }}` on the list; a `DropLine` before each item and
  one at the end.
- A mouse drag starts after 5 px; a touch drag after a 350 ms hold, so a
  swipe still scrolls. Escape cancels. Ctrl (or Cmd) held at the drop
  copies.
- The list reorders at once (`lib/reorder`), then the server is told; a
  failure toasts and reloads.

## Keyboard

One stack of layers (`lib/layers`): a dialog, a drawer, an edit in progress
and a drag each push one, and Escape and Enter go to the top one only.

| Keys | Where | Does |
|---|---|---|
| Escape | Anywhere | Ends the topmost thing only: cancels the edit, else closes the dialog |
| Enter | An edit | Commits it. Shift+Enter is a newline in a multiline edit |
| Enter | A multiline edit on a phone | A newline; Done or tapping away commits |
| Ctrl+Enter | An edit inside a card | Commits; again closes the card |
| Enter | A confirm dialog | Activates the focused button, else confirms |
| Tab | A dialog or drawer | Cycles within it |

Leaving an edit-in-place field commits it. Back on a phone is Escape: it
closes the open card.
