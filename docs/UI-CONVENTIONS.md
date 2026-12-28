# BRUV UI conventions

This is a contract. Update it in the same change as any shared component,
token or pattern, and keep the prop tables and keyboard behaviour in step
with the code. Delete it if the project has no UI.

**The look and wording are 1.0's.** BRUV 2.0 must look and read very
close to BRUV 1.0 (Harvey, 2026-12-05). A screen is ported from 1.0's own
components and strings and checked against a 1.0 screenshot at the same
size; a change of look or wording from 1.0 needs Harvey's ruling first,
recorded on the BRUV card. A card sits in a category by a *pin* (Pin to…,
Unpin, the Inbox for none); a repository is a *vault*.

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
| `.btn`, with `.primary`, `.danger` or `.subtle` | A text button, 1.0's size (a touch screen keeps the `--hit` height). A component adds only layout, never its own size |
| `.icon-btn`, with `.danger` | An icon-only button; always give it `title` and `aria-label` |
| `.field` | A text input, textarea or select |
| `.visually-hidden` | A label for assistive tech only |
| `.form`, `.form-label`, `.form-hint`, `.form-failure` | A dialog's form: labels over fields, a muted hint under one, a failure as an alert at the foot. Pair with `submitOnEnter(submit)` from `lib/forms.ts` as the dialog's `onenter` |
| `.form-warning` | Something to know before going on: not a failure, but not to be missed |
| `.menu-item`, with `.selected` | A choice in a menu or dropdown (inside a `Popover`) |
| `.empty-note` | A line saying there is nothing here yet |
| `.action-reveal`, with `--danger`, in an `.action-reveal-parent` | 1.0's row actions: a small bare icon button shown while its row is hovered or it has the keyboard's focus, always on touch. Give it `title` and `aria-label`. Comments and attachments use it |

## Components

| Component | Props | Notes |
|---|---|---|
| `Toasts` | none; driven by `showToast(message, kind)` from `lib/toast.svelte` | 1.0's toasts, bottom right, tinted by kind: `info`, `success`, `error`. Errors stay until dismissed; the rest go after 4 s |
| `LoadError` | `message`, `onretry`, `ways?` (`{label, run}`) | 1.0's load error: what couldn't load in red, a small Try again, and a button like it for each other way out. Never show a failed load as an empty view |
| `Dialog` | `title`, `onclose`, `children`, `heading?`, `footer?`, `onenter?`, `size`, `bare?`, `role` | Modal: focus trap, scrim, Escape closes. Fades in and out as 1.0's did, and moves when dragged by its title bar (`use:movable`). Full-screen on a phone. `heading` replaces the visible title (which stays the accessible name). `bare` leaves the whole layout, close button included, to the content. Size `card` (1.0's card: 85vh tall, near the top, as wide as its content); size `picker` (as wide as its content, 1.0's corners: `IconPicker`, `ColorPicker`) |
| `ConfirmDialog` | none; driven by `askConfirm({title?, message?, confirmLabel?, danger?})` from `lib/confirm.svelte` | Mounted once in `App`. 1.0's confirm: the question alone (title and message as paragraphs, no header), Cancel and Confirm (or `confirmLabel`). 1.0 asked with one message: pass `message` only for that. Resolves true or false |
| `Icon` | `value`, `size` | An entity's icon: a Lucide name, an image, either tinted. An unknown name shows a "?" |
| `InlineEdit` | `value`, `label`, `oncommit`, `oncancel(escaped)`, `multiline?`, `placeholder?`, `selectAll?` | The one edit-in-place field; owns the keyboard contract below. `oncancel` says whether it was Escape or only nothing changed: a new card is thrown away on the first, never on the second. Always a textarea that wraps and grows with its text (`autoGrow`, then scrolls), so all of a long name or item is in sight; a one-line edit takes no line break, typed or pasted |
| `DoneButton` | `ondone`, `onpress?(pressing)` | The tick that ends an edit on a phone (where Enter is a newline). Done on its click, never on the press: ending the edit on the press let the rest of the tap land on the text underneath and open the edit again. Pressing it keeps focus in the field; an edit skips its blur-commit while `onpress` says a press is under way |
| `DropLine` | `zone`, `before`, `axis` | Where a dragged item would land; takes no room |
| `Breadcrumb` | `path` | Brand › Stream › Project |
| `TreeRow` | `name`, `depth`, `drag`, `expanded?`, `selected?`, `editing?`, handlers | One sidebar row, 1.0's: full-width highlight, brand bold, stream muted. Icon, rename and delete sit over its right end on hover and focus (always on touch), the name fading under them |
| `VaultTree` | `vault`, `selected`, `onselect`, `onimport(streamId)` | Brands, streams and projects, with text-only `+ Add …` rows. Its fold controls (`FoldToolbar`) sit on the rule above it. `onimport` is the Trello button beside a stream's Add project, shown on hover |
| `Sidebar` | `selected`, `onselect`, `collapsed?`, `ontogglecollapse?` | 1.0's sidebar: logo, `VaultChip`, the vault's description, Inbox and Agents, the tree, `SidebarFooter`. Folded, a rail of icons |
| `VaultChip` | `compact?` | Server/vault chip and the back button; both open `VaultPicker` |
| `VaultPicker` | `onclose`, `start?` | 1.0's connection & repo picker: a `PickerServer` block per server, the one in use listing its vaults; Add a server (desktop only, else visible but off) |
| `PickerServer` | `name`, `local`, `active`, `count`, `children`, `onadd?`, `onuse?`, `switching?`, `onrename?`, `onremove?` | One server block: folds, In use or Use, add a vault, rename and forget a saved server |
| `PickerVaultRow` | `repo`, `onopened` | One vault: on/off dot, open, disable/enable, rename in place, remove from the list (confirmed; the folder stays) |
| `SidebarFooter` | `collapsed?` | User Profile (opens `ProfileDialog`); offline cards, theme, About, Settings. Profile carries a dot while the server's profile has no name to sign activity with (`lib/profile.svelte`, read again on `settings.changed` `profile`) |
| `AppScreens` | none; driven by `lib/appScreens.svelte` | Settings (on a tab), User Profile (`appScreens.profile`), MCP Servers (`appScreens.mcpServers`), Card types and About, opened from the top bar and the sidebar alike. Mounted once in `Workspace` |
| `FoldToolbar` | `plain?`, `label`, `expandLabel`, `collapseLabel`, `single`, `modeLabel`, `modeHint`, `onexpand`, `oncollapse`, `ontogglemode` | 1.0's small boxed group on a dividing line: expand all, collapse all, one open at a time or many. It sits on the top edge of its container (position: relative), at the right. `plain` makes it an unboxed row of its own above what it folds (`SettingsDialog`). Used by `VaultTree`, `BlockList`, `ProjectBoard` and `SettingsDialog`. See Folding below |
| `Splitter` | `label`, `value`, `min`, `max`, `step?`, `reversed?`, `at?`, `horizontal?`, `onresize(value)`, `ondrag(clientX or clientY)`, `onkeep()` | The edge between two panes, as a slider: dragged, or arrowed when focused. Nothing selects while it is dragged. `reversed` when it sizes the pane to its right; `horizontal` lies across the top of the pane below (dragging up grows it, `ondrag` gets clientY). Used by `DesktopShell`, `SidePanel`, `CardChat` and `AgentsPage` |
| `SlideOutPanel` | `width` (px, or null to fill), `children` | 1.0's card chat slide: grows out of the edge beside it on open, shrinks back on close (width and opacity, 240ms); its content keeps its final width. No slide when filling, or with reduced motion |
| `VaultWelcome` | none; reads `session` | What a first run shows with no vault open. It never makes a vault: it offers Add a vault… and Connect to a server… (off in a browser, saying why), each opening `VaultPicker` straight onto adding (`start`) |
| `AddVaultDialog` | `local`, `oncreate`, `onclose` | Folder and name |
| `ProjectBoard` | `vault`, `onopencard` | The project on show: loading, none, failed, or its categories |
| `CategoryColumn` | `category`, `tags`, `renaming?`, `folded?`, `importing?`, `accepts`, handlers | A category and its cards. `onimport` is its header's import button; `importing` shows it busy |
| `CategoryStrip` | `category`, `accepts`, `ondropcard`, `ontogglefold` | A folded category where the columns are side by side: a slim strip with its name on end and its count. Opens on a press; a card dropped on it goes to the category's end |
| `SettingsFold` | `id`, `title`, `summary?`, `startsOpen?`, `children` | One section of a settings tab, UNCLI's look: a bold heading, a line between sections; folded, its heading says how it is set, at the right (under it on a phone). See Folding below |
| `SettingsTabs` | `tabs`, `active`, `matching`, `onselect(id)` | The settings' tabs, down the left of the dialog and along its top on a phone. One tab stop: arrows, Home and End move between them. `matching` dims the tabs a search found nothing in |
| `CardTile` | `card`, `categoryId`, `tags`, `onopen` | 1.0's card: type badge and due date, the title on one line, then `✓ done/total` and tags |
| `CardDialog` | `vault`, `onclose`, `onpromoted` | The open card, laid out as 1.0's (see The open card below) |
| `CardHeader` | `vault`, `detail`, `renaming`, `onstartrename`, `onrename`, `oncancelrename`, `onclose` | The open card's top strip: `CardTypePicker`, the title, the chat toggle and close |
| `CardTypePicker` | `vault`, `detail` | 1.0's type badge button: opens the types to change to (those the opened-from category takes), re-applies the type from the button inside it |
| `PinPanel` | `vault`, `detail` | 1.0's pin strip under the card's title; see The open card below |
| `CardTabBar` | `tabs` (`id`, `label`, `icon`, `count?`, `dot?`), `active`, `label`, `onselect` | 1.0's card tabs: small uppercase labels with icons, accent underline. Details/Agent/Runs and Attachments/Comments |
| `CardDetails` | `vault`, `detail`, `freshBlockId`, `ondescribe` | The Details tab: due date and tags side by side, the description in full, the blocks |
| `CardMetaPanel` | `vault`, `detail`, `onaddblock` | The strip above the footer: Attachments and Comments tabs, folded on each open, and the green Add a block on its top edge |
| `CardFooter` | `vault`, `detail`, `onpromote`, `ondelete` | Created date; saving, Keep on this device, Promote, Share and Delete as 1.0's muted text buttons |
| `CardShareMenu` | `vault` | The open card's Share button and menu; see Card files below |
| `ImportConfirmDialog` | `typeName`, `categoryName`, `reason`, `choices`, `onanswer` | Asked before a card file is imported whose type cannot be used; see Card files below |
| `TrelloImportDialog` | `vault`, `server`, `streamId`, `onimported(result)`, `onclose` | Makes a project of a Trello board's export; see Trello and project files below |
| `ProjectExportButton` | `vault` | Project settings' Export project…: saves the project on show as `<slug>-export.json`; Loading… while it is read |
| `ScreenCard` | `children` | A screen shown in place of the app, its content on one card in the middle (the whole screen on a phone); styles its `h1` and paragraphs. `ConnectScreen` and `SignInScreen` are on one |
| `ConnectScreen` | `code?`, `onpaired` | What a browser that is not a paired device sees in place of the app; see Connecting below |
| `SignInScreen` | `id`, `flow?` | An assistant's sign-in to a vault's board tools, approved in place of the app (`#/authorize/<id>`); see Connecting below |
| `PairingCodeField` | `value` (bindable), `disabled?`, `hint` | The pairing code typed in, under Pairing code, with what it is for below. `ConnectForm` and `SignInScreen` |
| `WaitingForApproval` | `hint` | "Waiting for approval on a paired device", turning, with what to allow there. `ConnectForm` and `SignInScreen` |
| `ConnectForm` | `flow`, `oncancel?`, `children?` | The form that pairs with a server and the wait to be allowed: a pairing code first; the connection token only behind a quiet Other ways to connect… at the bottom. `children` is another way in shown between them (the connect screen's Pair this computer). `ConnectScreen` and `AddServerDialog` wrap it; `oncancel` adds Back |
| `ServerNameField` | `preferences` | Settings, General: what the server in use is called on every device, its computer's name as the placeholder. Off, saying why, with a server too old to have one. See Connecting below |
| `ServersPanel` | `visible?`; reads `session` | Settings, Servers: this computer's own server and the ones the desktop app is paired with. Use, rename, Forget, Add a server. See Connecting below |
| `AddServerDialog` | `servers`, `onadded`, `onclose` | Adds a server to a `ServerList`: its address, checked, then `ConnectForm` |
| `DevicesPanel` | `visible?`; reads `lib/access.svelte` | The paired devices: pair another, answer the ones waiting, rename, unpair. Self-contained, so it sits in any dialog or tab. Pair a device asks for the address first (`PairingAddress`) on the server's own computer with no Address devices use set |
| `PairingCode` | `pairing`, `onchange`, `oncancel`, `onexpire` | An open pairing code: the code, and the link and QR code when there is an address other devices can reach; "Devices open {address}" with Change (`onchange`) to choose another |
| `PairingAddress` | `initial`, `remember?`, `oncancel`, `onchoose(address, remember)` | Which address a new device opens, before its code is shown: a line saying why, `DeviceAddressPicker`, Remember this address (saves Address devices use), Cancel and Show the code |
| `DeviceAddressPicker` | `legend`, `addresses`, `value`, `onchange`, `empty?`, `disabled?` | The address a new device opens: the addresses found (`lib/deviceAddresses`), each saying what it is, and Another address… with a field to type one; `empty` adds a row for ''. Sits in a `.settings-field`. Used by `PairingAddress` and `SettingsDevicesTab` |
| `SettingsDevicesTab` | `form`, `visible?` | Settings, Devices: Address devices use (a server preference, saved with Save; empty is the address the page was opened on), then `DevicesPanel` |
| `PairingRequestInfo` | `request`, `onexpire?` | A device waiting to be allowed: its name, what it asks for when it is an assistant signing in, where it calls from, the time left |
| `PairingPrompt` | none; reads `lib/access.svelte` | Mounted once in `App`. Asks, on a paired device, whether a waiting device may come in, or an assistant may sign in (Allow this assistant?, naming the vault) |
| `ConnectionNotice` | none; reads `lib/access.svelte` | Mounted once in `App`. 1.0's overlay over the blurred app when the connection is lost (Try again, Work offline, and Use this computer in the desktop app on another server); 1.0's warning bottom left when the server speaks another protocol, or was updated since the page loaded (with Reload) |
| `Countdown` | `until`, `onexpire?` | The time left until a moment, as `m:ss`, ticking |
| `UpdateNotice` | `collapsed?` | A newer BRUV: Update now and What's new, then how the install is going, or why it can't. See Updates |
| `Spinner` | `size` | The turning circle a button shows in place of its icon while its work runs. Decoration: the button's tooltip says what is under way |
| `IconPicker` | `value`, `onapply`, `onclose` | Choosing an entity's icon; see below |
| `ColorPicker` | `value`, `onapply`, `onclose` | Choosing any colour; see below |
| `Popover` | `anchor`, `label`, `onclose`, `children`, `matchWidth?`, `role?`, `onenter?` | A menu, picker or dropdown beside the control that opened it: over everything, Escape or a press elsewhere closes it. Focus a field inside it after mount (it moves itself to `<body>`) |
| `Markdown` | `text`, `inline?`, `ontoggle?` | User text as sanitized Markdown. Card and project links open in the app; a card link shows the card's current title. `ontoggle` makes tasks tickable |
| `MarkdownField` | `value`, `label`, `placeholder`, `onsave`, `editing?`, `capped?` | Prose shown as Markdown and edited in place; `@` mentions on. A hover background says it can be edited. Capped (the default) holds long text to a few lines with Show it all; the card's description is uncapped |
| `DraftField` | `value`, `label`, `oncommit`, `placeholder?`, `multiline?`, `type?`, `min?`, `max?` | A field that is always there to type in (a caption, a number); same keyboard contract as `InlineEdit` |
| `AddRow` | `label`, `placeholder`, `onadd`, `singleLine?`, `action?`, `actionTitle?`, `mention?` | Adding one thing after another: Enter adds and leaves the field ready for the next. `actionTitle` is the button's tooltip (Post's "Ctrl+Enter to post") |
| `DescriptionField` | `value`, `label`, `placeholder`, `onsave`, `onediting?` | A line or two about something, clamped to two lines and edited in place; empty, it shows its placeholder |
| `NodeEditor` | `name`, `description`, `oncommit(change)`, `oncancel` | Name and description as one edit (tree rows). `oncommit` is called even with nothing changed; `oncancel` on Escape or an emptied name |
| `ColorSwatches` | `colors`, `value`, `label`, `onpick`, `shape?` | One colour out of a short fixed set (`lib/swatches.ts`: card types, project tags), as 1.0's 22 px swatches: `round` for a card type (the default), `square` for a tag; the chosen one ringed. Anything that takes any colour uses `ColorPicker` |
| `BoardSearch` | `disabled?` | The top bar's filter for the board on show, joined to its three field toggles (a green tick when on); state in `lib/boardFilter.svelte` |
| `MentionPicker` | `vault` | The one `@` picker, mounted once in `Workspace`; see Mentions below |
| `ProjectTagsDialog` | `vault`, `onclose` | The tags of the project on show: one field narrows and creates; each row (`ProjectTagRow`) renames, re-colours, sets an icon, deletes |
| `ProjectSettingsDialog` | `vault`, `onclose` | 1.0's Project Settings, from the top bar's sliders button (off, saying why, with no project on show): the project's name and description, its categories as an accordion, and Backup & portability (`ProjectExportButton`). Every field saves as it is left (`DraftField`: Enter, Escape puts it back); Ctrl+Enter saves and closes. An emptied name is not saved |
| `ProjectSettingsCategory` | `category`, `cardTypes`, `zone`, `expanded`, `ontoggle`, `onedit(edit)`, `onicon` | One accordion row: icon, name, "All types" or "N types", the Pick icon button (`IconPicker`); opened, its name, description and `CategoryTypeChecks`. Rows drag to reorder the categories, as the board's columns do |
| `CategoryTypeChecks` | `cardTypes`, `accepted`, `onchange` | 1.0's Accepted Card Types: a box per type with its colour, all ticked while the category takes any (`lib/acceptedTypes`); ticking all, or unticking the last, is any again. The board's column header has the same choice as a popover (`AcceptedTypes`) |
| `PromoteCardDialog` | `vault`, `card`, `onpromoted`, `onclose` | Makes a project of a card |
| `blocks/BlockList` | `blocks`, `onedit(change, failKey?)`, `freshBlockId?`, `onpromoteitem?` | Any list of blocks, edited as a whole: a card's (`CardBlocks`) or a template's. 1.0's rule runs above them, with a `FoldToolbar` on it once two blocks fold. Each block (`BlockShell`) is 1.0's: a small uppercase label row (fold chevron, name to rename, count, actions shown while the row is hovered) over its editor; the whole block drags, as do checklist rows and options. Options and settings dialogs open from each block's label row. A block just added (`freshBlockId`) opens and is scrolled into view (`use:revealWhen`): it lands at the end, below the fold of a long card |
| `blocks/MediaUpload` | `host?`, `onuploaded(uploads)` | The Media block's dashed "drop or click to upload" zone for pictures and videos (Media is the one picture block: the retired Image type is read as a Media block holding its picture, `core.UpgradeBlocks`): each file becomes one of the card's attachments (`vault.attachFiles`, which resolves their `attachment:<card>/<id>` references) and the block names it by that. In a template (no `host`) it shows disabled, saying uploads are added on a card |
| `TemplateBlockRow` | `block`, `zone`, `onchange(change)`, `onrename(label)`, `ondelete` | 1.0's block in `TemplateEditor`: one compact row (name to rename, type, Pre-populate, delete), the whole row dragged to reorder. Pre-populate is on the blocks 1.0 had it on (`lib/blocks/prepopulate.ts`); ticked, it shows under the row the block's editor (text, checklist, list) or a button to its options or settings dialog; unticked, it clears them |
| `blocks/BlockSettingsDialog` | `block`, `onsave(change)`, `onclose` | A number's limits and unit, a rating's stars (`lib/blocks/settings.ts`). A draft until Save |
| `Tabs` | `tabs` (`{id, label}`), `active`, `label`, `onselect` | A row of tabs; the caller renders what the active one shows |
| `InboxView` | `vault`, `onopencard`, `onshowproject` | The Inbox: unfiled cards, recently updated, activity; see Inbox below |
| `InboxColumn` | `title`, `tools?`, `failure`, `onretry`, `loading`, `empty`, `faint?`, `onclear?`, `children` | One Inbox column, as 1.0's: a sticky uppercase heading, then a failed load, loading, an empty line (with Clear search when `onclear` is given), or its content |
| `PlaceLink` | `place`, `onshow?` | Where a card is filed, 1.0's small "Brand / Stream / Project / Category" line; a link to the project when `onshow` is given |
| `NotificationBell` | `onopencard` | The top bar's bell with its unread count; opens `NotificationPanel` in a `Popover`, or a `Dialog` on a phone. State in `lib/notifications.svelte` |
| `FormDialog` | `title`, `onclose`, `children`, `actions?`, `tabs?`, `toolbar?`, `onsave?`, `saveDisabled?`, `onenter?`, `size?`, `compact?`, `bodyClass?`, `bodyRole?`, `bodyLabel?` | 1.0's app dialogs (Settings, User Profile, MCP Servers): a header with the title, `actions` beside it and the X; `tabs` down the left of the body (above it on a phone), which also makes the dialog one size (`Dialog`'s `tabbed`) whatever tab is on show; `toolbar` above the body, still there when it scrolls; the body; with `onsave`, a footer of Cancel (closes) and Save. `compact` is MCP Servers' slimmer header |
| `SettingsDialog` | `server`, `shell`, `onclose`, `initialTab?` | The settings, in tabs, with 1.0's search in the header (`SettingsSearchBox`); see Settings below |
| `ProfileDialog` | `server`, `onclose` | 1.0's User Profile, from the sidebar's footer: display name, role, bio, areas of expertise (Enter in that field adds one). A draft (`SettingsSection`) until Save, which sends what changed and closes; a failed save keeps it open with a toast |
| `SettingsSearchBox` | `value` (bindable) | The Settings dialog's search field, with an X to clear it. Enter in it neither saves nor closes |
| `SecretField` | `id`, `value` (bindable), `placeholder?` | A password or token: hidden, with a button to show it |
| `FolderField` | `id`, `value` (bindable), `label`, `placeholder?`, `disabled?`, `autofocus?`, `onkeydown?` | A folder's full path, with Browse opening the system's dialog in the desktop app; `label` is that dialog's title. See This computer below |
| `AboutDialog` | `build`, `onclose` | 1.0's About: logo, version and build date, a column of buttons (Check for updates, the website, the source, Open data folder), `AboutUpdate` (what a check found), credits; see This computer below |
| `KeyboardShortcuts` | `onclose` | 1.0's list of keyboard shortcuts, with a search. `AppScreens` opens it on `?` (`appScreens.shortcuts`) unless a field has the keyboard or a layer is open. List only keys BRUV answers to |
| `RadioRows` | `legend`, `rows` (`{value, label, hint?}`), `value`, `onchange`, `disabled?` | One choice out of a few, a row each with room to say what it means. The mark follows `value`: a choice the owner turns down stays unmarked |
| `agents/CardAgent` | `vault`, `editor`, `cardTitle`, `view` (`agent` or `runs`) | The open card's Agent and Runs tabs, as 1.0's AgentTab: header with Enable Agent, Run Now, Cancel and Save, three numbered steps, Export history and Remove; see Agents below |
| `agents/AgentsPage` | `vault`, `onopen(cardId)` | 1.0's Agents page in the board's place: stats bar, Overview (agent table over the analytics, the edge between them dragging) and Run History |
| `agents/AgentToolPicker` | `options`, `allowed`, `onchange(allowed)`, `failure?` | The tools an agent may use, ticked in groups |
| `mcp/MCPServersDialog` | `onclose` (reads `session.vault.mcp`) | 1.0's MCP Servers dialog, from the top bar's plug: the vault's servers, with Restart all and Add in the header. Each change is made as it is asked for; no Save |
| `mcp/MCPServerRow` | `server`, `busy?`, `onedit`, `ontoggle(enabled)`, `onapprove`, `ondelete` | One server: its command, how it is doing, its tools; Approve when it isn't approved |
| `mcp/MCPServerDialog` | `list`, `server?`, `onclose` | Adds a server or changes one; values of its environment variables are write-only |
| `agents/AgentRunRow` | `run`, `open`, `ontoggle` | One run on a card's Runs tab, 1.0's line until opened |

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
holds the connection and the open vault; `lib/access.svelte` holds who
may use the server and whether it can be heard (see Connecting); `lib/vault.svelte` (`VaultStore`)
holds that vault's tree, the project on show and the open card, and keeps
them current from the vault's event feed. A change goes through
`vault.attempt(failKey, api => ...)`, which shows a failure as a toast and
reloads what is on show. `lib/route.svelte` keeps the project and card in
the URL hash, so Back closes a card and a link opens one.

An `$effect` that asks a store to load something wraps the call in
`untrack`: the store reads its own state as it starts, and an effect that
tracked that would run again on every failure, asking a server that is
down over and over. Only what should start the load (an id, a prop) is
read outside it.

## Patterns

- Create, then name: a new brand, stream, project, category or card is
  created with a placeholder name and opens straight into rename. Escape
  there throws it away.
- Delete buttons always confirm, even for something empty. Removing a row
  inside something being edited (a checklist item, a tag chip) never does.
- A feature with nothing to act on stays visible, disabled, with a line
  saying what is missing (the vault picker with no vaults).
- Action labels are short verbs ("Delete"); the tooltip says the rest.
- A phone's keyboard shrinks the page rather than sliding it up
  (`interactive-widget=resizes-content` in `index.html`'s viewport), so
  `#app`'s `100dvh` ends at the keyboard and what is above a focused field
  (a chat's messages) stays in sight.

## Inbox

What shows when no project does. Three columns where there is room; on a
phone, or when the view is under 860 px wide, one at a time behind `Tabs`.

- Unfiled cards (`InboxUnfiled`, `vault.unfiled`), Recently updated
  (`InboxRecent`, `vault.recent`) and Activity (`InboxActivity`,
  `vault.activity`). Each list is a `LiveList` (`lib/liveList.svelte`): read
  when asked, read again on the feed's card, project, comment and tree
  events, overlapping reads folded into one.
- The two feeds are read only once the Inbox has been shown. How many
  entries they ask for is this device's (`lib/devicePreferences.svelte`:
  21 and 25 unless the desktop shell keeps other numbers).
- The top bar's search narrows all three. A place goes to its project, a
  card title opens the card; an activity entry whose card is gone is only
  words.
- Times are `relativeTime` (`lib/relativeTime.ts`): "just now", "5m ago",
  "2h ago", "3d ago", then the date; the full time is the tooltip.

## The open card

`CardDialog` is 1.0's card detail, top to bottom: `CardHeader` (type
badge, title, chat toggle, close), `PinPanel`, the Details / Agent / Runs
tabs (`CardTabBar`), the tab's body (it alone scrolls), `CardMetaPanel`
and `CardFooter`. The chat slides out to the right of it all, as in 1.0
(`CardChat` in a `SlideOutPanel`), and the dialog grows to hold it. The edge between them drags (a `Splitter`) to share the width, 1.0's 880 and 380 px to start, neither below 300; the widths are kept on the device (`lib/cardSplit.svelte`). There is only one close
button: the card header's, or with the chat open the chat's, at the far
right; either closes the card. On a phone the chat takes the card's place
and its close goes back to the card.

- The card is seen from a category, as in 1.0: the column it was opened
  from (`vault.openedFrom`, set by `ProjectBoard`), else its pin on the
  board on show; from the Inbox, none (`vault.cardCategoryId`).
- Seen from a category, `PinPanel` leads with a chip for it (accent while
  the card is pinned there; a click unpins after asking, or pins back),
  a move button, and "Other pins (n)" folding the rest away. From the
  Inbox it lists every pin, or offers "Pin to..." when there are none.
  Moving the pin it is seen from, or pinning a card seen from nowhere,
  takes the card (and the board) there.
- `CardTypePicker` offers the types every category the card is pinned in
  takes (one that names none takes any), and always the type it has.
- `CardComments` is 1.0's: each comment boxed with author, time and
  (edited), Edit and Delete as `.action-reveal` icons. Edit opens a box
  with Cancel and Save under it (Enter saves, Shift+Enter is a new line,
  Escape cancels; leaving the box keeps the draft). Under the list,
  1.0's one-line composer (`AddRow`) and Post; `@` mentions in both.
- `CardAttachments` is 1.0's: icon, name, size, then Preview (Edit, a
  pencil, for a text file), Download and Remove as 11 px
  `.action-reveal` icons, and a dashed "Drop files here or click to
  attach" zone (the whole list takes a drop). A text file opens in
  `AttachmentDocumentViewer`: `editor/DocumentEditor` on
  `vault.attachmentDocument(id)`, saving back to the attachment with the
  same hash check, with no ways out to a folder; Save as adds a copy to
  the card and carries on in it, as 1.0 did. Anything else opens in
  `AttachmentPreview`; one it can't show offers Download to View.
- Working offline the card is content only: no type, pins, tabs, chat,
  promote, share or delete (see Offline cards).

## Notifications

One history for the whole server (`lib/notifications.svelte`), read when
the session starts and each time the bell is opened, and kept current from
`notification.created` and `notifications.changed` on the server's own
feed, so with no vault open too. A new one is also a toast.

That feed (`ServerEvents`) carries what is about the server rather than a
vault: devices, pairing, notifications and `settings.changed`. `access`
holds its one subscription and hands the session what is not about
devices; a component that shows settings hears of a change through
`session.onSettingsChanged`. In a test, `backend.serverFeed.emit(…)`.

- A row marks itself read when pressed, and opens its card when the card
  is in the open vault; one from another vault says which.
- Mark read or unread and Delete on a row act at once (a row removal, so
  no confirm); Clear asks first. Mark all read and Clear stay visible,
  disabled, when there is nothing for them to do.
- With BRUV closed they reach a browser by Web Push: `lib/push.svelte`
  (`DevicePush`, given the browser as a `PushBrowser` so tests pass their
  own) and the worker `public/sw.js`, which only shows what is pushed and
  handles no requests. `DeviceNotifications` is the checkbox, in Settings,
  Notifications: always shown, disabled with the reason in the desktop
  app, on plain HTTP, in a browser without push, and where the site is
  blocked. A tapped notification asks the open page to go to its card
  (`followNotificationTaps`, started in `main.ts`).
- The System channel is the server's computer showing a notification of
  its own, so it is offered only where the server is the desktop app
  (`session.build.desktop`).

## Settings

`SettingsDialog`, opened from the gear in the sidebar's footer, laid out as
UNCLI's (`FormDialog`): the tabs down the left (`SettingsTabs`), the tab's
sections beside them under their fold controls, and one size whatever the
tab holds (the whole screen on a phone, the tabs along the top). From 1.0 it
keeps the search in the header, and Cancel and Save. Its tabs are the `settingsTabs` array in
`components/settingsTabs.ts`, 1.0's five first in 1.0's order (General, AI,
Notifications, Slide Templates, Capture), then 2.0's (Devices, Servers):
to add a tab, write its component (it is given `form` and `visible`), name
the form sections it edits in `needs`, and add one line there, and its
fields to `lib/settingsSearch.ts`. A tab whose work is actions rather than
settings (connecting to a server) is given as `panel`,
is handed only `visible`, and acts at once. The profile and the MCP
servers are not tabs: as in 1.0 they are dialogs of their own
(`ProfileDialog` from the sidebar's footer, `mcp/MCPServersDialog` from
the top bar). A tab whose settings belong to the open vault (Capture,
Slide Templates) says a vault must be open when none is.

- The fields are 1.0's `.settings-form` vocabulary, global in `app.css`:
  `.settings-field` (1.0's `.field`, renamed because `.field` is the shared
  input) or `.field-row` with `.field-label` and `.field-value`,
  `.field-hint`, `.field-subsection-label`, `.toggle`, `.checkbox-group`,
  `.range-row`, `.number-input`. Native inputs inside them take 1.0's look;
  don't put `.field` on them. A label with a hint under it is a
  `<label for>`, not a wrapper, so the hint isn't part of the field's name.
- The search is 1.0's: each searchable field has a key and words in
  `lib/settingsSearch.ts`; a tab hides the fields whose key `visible(key)`
  turns down, tabs with nothing found are dimmed, and the dialog moves to
  the first tab that has something.
- The working copy is a `SettingsForm` (`lib/settingsForm.svelte`), made
  afresh each time the dialog opens, in sections read and saved apart:
  `preferences`, `notify`, `llm` (how the AI behaves) and `ai` (the AI's
  providers, models and routers, `lib/llm/settings.svelte`), the server's;
  `ui` (the desktop shell's; `absent` in a browser); `capture` and
  `slideTemplates` (the open vault's; `absent` with none open).
- A tab shows once the sections it `needs` have loaded. One that couldn't
  be read is shown as a failure with Try again in place of the tab's
  fields, and is never saved.
- Every tab waits for Save, as in 1.0. Save sends only what changed, in
  every tab, and closes. If a section couldn't be saved the dialog stays
  open with the changes and a toast names it ("Couldn't save … : {error}.
  Everything else was saved."). Cancel, Escape and the X throw the changes
  away without asking, as 1.0's did.
- Enter in a one-line field saves (`submitOnEnter`); Ctrl+Enter saves from
  anywhere.
- The theme is the exception: it applies at once and Cancel does not put it
  back. The sidebar width applies on Save.
- A setting that doesn't apply yet stays visible, disabled, with a line
  saying what turns it on: the due-date thresholds and channels while
  reminders are off, the reply budget with No budget, Capture's budget
  unless Video is "Best that fits" and its conditions unless it asks "When
  it matters". So does a setting only the desktop app can keep, in a
  browser.

### AI

One tab, as in 1.0 (`SettingsAITab`), all of it saved with the dialog.

- The providers, models and routers (`components/ai/AIModelsPanel`, given
  the form's `ai`) are a working copy: provider accounts (`LLMProviders`,
  drag to order; `LLMProviderForm`), each provider's models
  (`LLMModelsList`, `LLMModelRow`, and `ModelDiscovery`, whose asking is
  also the test of the address and key), which model serves each kind of
  work (`LLMTaskTable`), and routers (`LLMRouters`, `RouterEditor`,
  `RoutingRuleRow`, `RouteTryIt`). `ModelChoiceSelect` is the one picker
  for "which model serves this"; `more` adds a group of the setting's own
  choices after the routing's (an agent's CLIs), and a choice that is in
  neither shows as missing.
- Save makes new providers first, then changes, deletes and orders them,
  then saves the routing (which names them) as one document. What each
  step saved is kept as saved, so a Save tried again after a failure picks
  up where it stopped and never makes a provider twice.
- Find models and Test are answered by the server from what it has, so, as
  in 1.0, they save the providers and models being edited first (their
  tooltips say so); a provider just added opens on Find models, which
  makes it. Cancel can't take back what they saved.
- Providers, Use For and Routers are for API keys and stay together. While
  any chats run on a CLI (`anyOnCli`), CLI providers come before them, by
  the saved settings so nothing moves mid-edit; Use For, Routers, the
  response budget and the conversation cache then say they don't apply to
  those chats, and where theirs are set (`cliChats`, in the words of
  `clisSummary`).
- CLI providers, through UNCLI, are the other way to give chats a model.
  Two parts:
  - Chats in this app (`components/ai/UncliChatSettings`), only in the
    desktop app: the form's `ui` section, what its chats run on (BRUV's
    own, a CLI on this PC, or one on the server in use, each by name), and
    with this PC's CLI chosen, its CLIs and which one and model new chats
    open on, read from its UNCLI only then. With the server's chosen, the
    server's part below sets its CLIs, and while the dialog's server
    setting doesn't share them a warning line says where to
    (`serverShares`).
  - Chats on RIPPED, for phones and browsers
    (`components/ai/ServerUncliSettings`, titled with the server's name),
    the `llm` section's `chat_engine`, `uncli_runs_on` and
    `uncli_project_runs_on`: BRUV's own
    engine, or the server's CLIs, with a warning that every paired device
    then shares its sign-in; once chosen, why its UNCLI can't run if it
    can't, else its CLIs and the CLI new chats open on. A phone or browser
    has only this part.
  - Both list CLIs with `UncliCliList`, which says whose they are
    (`computer`), as its `UncliSetupDialog` does: each ready, or why not, and Set up
    for each that isn't, which opens `UncliSetupDialog`: BRUV's own two
    steps, Install (with the download's progress) and Sign in, over UNCLI's
    client (`lib/chat/uncliSetup`). A CLI signs in its own way: by link (a
    page to open, then the code it shows pasted back), by device (a page to
    approve, with a code to enter there if it has one, followed until it
    is), or elsewhere (its own app or terminal on UNCLI's computer, which
    is said, with Check again). A CLI whose chats can't use BRUV's board tools says so
    (`board_tools`; in a chat, `lib/chat/boardTools`). Set up stays
    in sight, disabled with why, where UNCLI can't be reached (the server's
    lets a device in only once the choice is saved). `RunsOnSelect` is the
    one place to choose the CLI and model new chats open on, for card chats
    and for project chats, which are the same as card chats unless chosen
    (`runsOnFor`). A CLI that can't run now is listed, disabled, with why.
    Under them, whether chats a restart cut off carry on (`uncli_carry_on`),
    with what it costs.
- Agents (`components/ai/AgentEngineSettings`): what agents run on. API
  keys, for now the only choice; a CLI's subscription is listed, disabled,
  with the warning it will carry and each provider's line from
  `lib/llm/terms` (a locale key per UNCLI provider id, dated to the
  release it was checked for, never worded as lasting).
- AI Behavior, under them, is the form's `llm` section.
- An API key is write-only: a saved one is never shown, only said to be
  set (with its last characters); one is sent only when typed. Forget key
  forgets it on Save. Changing a provider's address without typing the
  key again forgets the key, and the form says so (`.form-warning`).

## Mentions

Typing `@` at the start of a field or after whitespace opens the one
`MentionPicker` under that field; the pick lands in the text as an ordinary
Markdown link, `[Title](bruv:card:<id>)` or
`[Brand › Stream › Project](bruv:project:<id>)`. Cards and projects only.

- A field opts in with `use:mentionable` (`lib/mentions.svelte`); `InlineEdit`
  and `AddRow` take a `mention` prop for it. Prose opts in (descriptions,
  comments, text blocks, list items); names do not.
- While the picker is open for a field, that field's blur is not the end of
  its edit: check `mentions.holds(field)` before committing on blur.
- Shown, a card link says what the card is called now (`vault.labels`, kept
  current from the feed), with where it is filed as its tooltip.

## Connecting

The desktop window is handed its server by its shell
(`shell.getActiveServer()`): its own, or another BRUV Server it is paired
with. A browser is a
paired device or it is not: `App` shows `ConnectScreen` in place of the app
when it has no device token, and again the moment the server stops knowing
the one it has (any call or feed answered 401 calls `session.signOut()`).

- The token is kept in `localStorage` (`bruv-device-token`) and sent only
  in the `Authorization` header. It is never put in an address or a log.
- Three ways in, all in `lib/api/pairing` and driven by
  `lib/connectFlow.svelte`: a pairing code, shown on a paired device or by
  `bruv pair` on the server's computer (then "Waiting for approval on a
  paired device" until someone allows it, turns it away, or time runs
  out); Pair this computer, enabled only when the page is on the server's
  own machine; and, as a fallback kept behind Other ways to connect… at
  the bottom, the server's connection token. A code alone never lets a
  device in: someone allows it.
- A pairing code's link and QR code are built on the address a new
  device opens: the page's own, or, on the server's own computer (where
  that is no use to another device), the server's Address devices use
  setting (`device_address`). With none set there, Pair a device asks
  for one first among those the server found (`listDeviceAddresses`) or
  one typed, Remember this address ticked; Change on the code chooses
  again anywhere. Settings, Devices edits the same setting.
- The desktop app's other servers are a `ServerList` (`lib/servers.svelte`),
  shown by `ServersPanel`. The shell keeps them and their tokens; the
  window only names one by id. Adding one saves it and switches nothing;
  Use switches, then `session.restart()` connects the window again.
  `session.local` says whether the server in use is the app's own,
  `session.serverUrl` where it is.
- A computer is always said by its server's name, never "the server",
  "this computer" or "here", which mean another one on each device. A
  server says its name (`GetServerIdentity`: the one set in Settings,
  General with `ServerNameField`, else its computer's), so every device
  calls it the same, unless the desktop app was given its own name for it.
  `session.serverPlace` is the server in use for a sentence ("RIPPED", or
  "DEVIANT (this PC)" for the desktop app's own), `session.serverLabel` the
  same unmarked, for a chip or a list, and `session.localPlace` the desktop
  app's own computer. Any string can say `{server}` and `{this_pc}`
  without being given them (`lib/i18n`). Tests name them with `usingServer`
  (`lib/session.fixtures`).
- The desktop app is never locked out by another server: when that one
  is out of reach, or has unpaired this device (said as such, not with
  the connect screen), `LoadError` offers Use this computer.
- A pairing link is `#/pair/<CODE>`. The code is read once at start and
  taken out of the address at once.
- An assistant (an MCP client) signs in to one vault's board tools with
  OAuth (decision 0013). The server sends its browser to
  `#/authorize/<id>`, where `App` shows `SignInScreen` and starts nothing
  else (`lib/signInFlow.svelte`, calls in `lib/api/signIn`). It names the
  assistant, the vault and where the tab goes after, and asks for a name
  for the devices list. A paired browser approves with Allow; any other
  gives a pairing code and waits, and the paired device's
  `PairingPrompt` asks Allow this assistant?. Deny is always there. The
  page then sends the browser back to the assistant, and says it can be
  closed. It never holds a token: the assistant collects its own.
- An assistant signed in is a device in `DevicesPanel`, saying it has
  the board tools of one vault only (`Device.vault`), renamed and
  unpaired like the others.
- `lib/access.svelte` is kept current by the server's own feed
  (`backend.subscribe`): who is waiting to be allowed, the paired devices
  once they have been asked for, whether the feed is live, and the
  server's protocol. `PairingPrompt` asks about one waiting device at a
  time; Enter there presses the focused button only, so a stray Enter
  never lets a device in, and closing it answers nothing (the request
  stays in `DevicesPanel`).
- A feed reconnects by itself, at once when the browser comes back online,
  and takes a line that has said nothing for a minute for dead. Down for
  more than two seconds, `ConnectionNotice` covers the app, as 1.0 did,
  until it is back, and offers Try again and Work offline. A call that
  fails says so as a toast.
- The desktop app cannot unpair itself: its Unpair is disabled and says
  why.

## Offline cards

A card can be kept on the device, to read and edit with the server out of
reach. It is for a server that can go out of reach: a browser's, or the
desktop app's when it uses another server. With the app's own server
(`session.local`) none of it is shown.

- `lib/offline/` is the engine, with no UI: `engine.svelte` (every call
  about a vault goes through `handle`; online it goes to the server and
  the kept copies are freshened from the answers, offline it is answered
  from the device), `merge` and `diff3` (the three-way merge), `storage`
  (IndexedDB; memory in tests), `records`, and `text` (what the screens
  say). `lib/offline.svelte` is the one engine the app uses (`offline`),
  how a vault's backend is wrapped (`withOffline`, called by the session)
  and the offline screen's state (`offlineView`).
- What goes offline is a card's content (title, description, due date,
  tags, blocks), attachments added to it, and new cards (filed nowhere).
  Its type, where it is filed, comments, chat and agents need the server:
  working offline, `CardDialog` leaves those out.
- Edits go home by themselves when the vault's feed is live again: saved
  against the revision they were made on (`CardEdit.expected_rev`), merged
  when the card changed meanwhile, and held as conflicts only where both
  sides changed the same thing. Nothing is ever written over.
- `OfflineToggle` (a card's footer) keeps a card; `OfflineKeepAll` (a
  category's header) keeps all of its cards. `OfflineMark` marks a kept
  card on its tile. `OfflineCardNotice` says, in the card, where its edits
  stand, and opens `OfflineConflictDialog` to choose between versions.
- `OfflineWorkspace` lists what is kept. It takes the place of the shell
  while working offline (from `ConnectionNotice` when the line drops, or
  Work offline on `LoadError` when the app starts with the server out of
  reach), and from the sidebar's Offline cards. After an outage, Back to
  projects starts the app afresh (`session.restart`).
- In a browser `public/sw.js` keeps the page and its built files, so the
  app opens at all without the server. It answers nothing else.
- Tests: `lib/offline/fixtures.ts` has a `FakeServer` that keeps
  revisions; `lib/offline.fixtures.ts` attaches the app's engine to one
  (`offlineVault`, `keptVault`, `goOffline`).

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
  (`transfer.error.*`).
- One of Trello's own exports picked there goes to the server as it
  stands (`vault.importTrelloCard`): a card's becomes an untyped card,
  with a toast counting the attachments that were kept as links; a
  board's is refused in the server's words, which point to the stream.
  Neither can be merged into a card.

## Trello and project files

- Import from Trello is the upload button beside each stream's Add
  project, and opens `TrelloImportDialog` for that stream. The board's
  JSON export is picked or dropped on the one zone (`pickFile` and
  `readTextFile` in `lib/download.ts`); archived cards and lists are kept
  apart (the default), left out, or imported as normal.
- The Trello API key and token are a `TrelloAccess`
  (`lib/trelloImport.svelte`): prefilled from the server's preferences,
  sent with the import and saved afterwards only where the user changed
  them. One left untouched is not sent, so the server uses the saved one;
  an emptied one means none. Preferences that couldn't be read never get
  a blank saved over them.
- While the import runs the dialog says so (a `Spinner` and a line, as a
  status), its fields and buttons are disabled and it cannot be closed.
  Then a toast counts what was made (`boardImportSummary`) and the new
  project is shown. A refusal is a toast, "Couldn't import that board:
  {error}", and the dialog stays open with the file still chosen.
- Export project…, in Project Settings (as in 1.0), saves the project on
  show as `<slug>-export.json` (`vault.exportProject`, pretty-printed);
  it reads Loading… while the project is read. Attachments
  are named in the file, their bytes left out.

## Workspaces

A project may be connected to a folder of real files: its workspace.
`lib/workspace` holds the state (`vault.workspaces`), `components/workspace`
the screens.

- `WorkspacePanel` is the Workspace tab of the side panel beside the
  board; the Workspace button in the header opens it there. Off a project
  the button stays visible, disabled, and its tooltip says to open one.
  Which sections are unfolded is kept on the device
  (`lib/workspace/panel.svelte.ts`).
- `SidePanel` (`tabs`: `{ id, label, icon }[]`; `children(activeTab)`) is
  1.0's one panel beside the board, with two tabs: Project Chat and
  Workspace. `Workspace` renders both tabs' content, keeping the one
  behind mounted but hidden so the chat keeps its draft and place. Along
  its foot is 1.0's tab bar (icon and label per tab, the one in front in
  the accent with an accent line above it) and Close at its end; the
  panes inside have no Close of their own. `sidePanel`
  (`lib/sidePanel.svelte.ts`) keeps whether it is open, the tab in front
  and its width on the device. The header's Chat and Workspace buttons
  and the keys P and W open it on their tab, or close it when that tab is
  already in front; a button is pressed while its tab is showing. It
  slides out of the board's edge as 1.0's did (`SlideOutPanel`). In the
  wide layout its left edge drags to resize it (or takes the arrow keys
  when focused); on a phone it is the whole screen, tab bar included, and
  Escape closes it.
- The panel is 1.0's: a header (Workspace, then Refresh index and Detach
  workspace), the Files heading (`WorkspaceToolbar`: the label,
  `WorkspaceStructureActions` as icons, and the boxed group that expands
  the folders already read, collapses all and switches single- or
  multi-expand), the tree in an elevated box, then two folds
  (`PanelSection`: chevron, optional icon, small uppercase title and a
  pill badge): On this device (badge Local or On {server};
  `WorkspaceSettings`, then `WorkspacePublishing` with this computer's
  copy) and Details (badge the adapter's id; `WorkspaceDetails`). Inside
  the panel buttons are 1.0's smaller ones.
- `WorkspaceStructureActions` (`onnew(action)`, `compact?`): New file, New
  folder, From template. Icons only in the Files heading, labelled in the
  file picker. `NewEntryDialog` and the picker are `CompactDialog`s,
  1.0's small workspace dialog (`size` `small`, `medium` or `fit`;
  `note?` beside the title).
- `WorkspaceFileTree` reads one folder at a time, the first time it is
  opened (`tree.svelte.ts`). A folder is loading, listed or failed, and a
  folder that couldn't be read is never shown as an empty one: it says so
  with Try again. Given `selected` and `ontoggle` it is a picker. Given
  `workspaceId`, a row drags out (`lib/workspace/drag.ts`) onto a card's
  Workspace Files block, which takes it as an entry.
- A text file opens in `WorkspaceFileViewer`: `editor/DocumentEditor` on
  `workspaces.document(file)`, with the ways out to this computer.
- `editor/DocumentEditor` is 1.0's document editor, the one editor for
  any text document, in a large bare `Dialog`. Props: `source`
  (`DocumentSource`, `lib/workspace/document.svelte.ts`), `path` (as the
  user knows it; its extension picks the format), `onclose`, and
  optionally `onsavedas(saved)`, `unreachable`, `onopenexternal`,
  `onreveal`. Inside: `FileEditorToolbar` (Outline toggle, path,
  `SaveIndicator`, Edit / Split / Preview, Print, Save as, Open in default
  app, Reveal in file manager, Close), `SaveAsBar` when open, then
  `DocumentOutline`, `EditorPane` (CodeMirror 6) and `PreviewPane`, and
  `FileEditorStatus` (format, words, Ln/Col, where the draft stands).
  - Formats (`lib/editor/formats`): Markdown (outline of headings; preview
    is the app's `Markdown`), Fountain (outline of sections and scenes
    with their synopses, the words a reader sees, a preview set as
    screenplay pages, Print) and plain text (no outline, the text as it
    is). CodeMirror's half is `lib/editor/languages.ts`; its colours are
    app.css tokens only (`lib/editor/theme.ts`), so light and dark follow
    the app.
  - Shown only where they apply: the Outline toggle for a format with an
    outline, Print for a printable one, Save as where the source has
    `saveAs` and `onsavedas` is given, the ways out where their handlers
    are given (disabled, with `unreachable` as the reason, when this
    computer can't take them).
  - Edit / Split / Preview is remembered for each format, and whether the
    outline is open (`lib/editor/documentPrefs.ts`: the shell's UI
    preferences in the desktop app, local storage in a browser). The
    editor stays mounted, hidden, in Preview.
  - Keys: Escape and Ctrl+Enter save and close; Ctrl+S saves now; Ctrl+F
    opens 1.0's find and replace bar (CodeMirror's, in 1.0's words),
    whose layer takes Escape first. In the Save as bar Enter saves and
    Escape puts the bar away.
  - It saves by itself a second after the typing stops and closing saves
    first; what couldn't be saved is only thrown away when the user says
    so. Every save carries the hash of the file as the editor last saw
    it; when another program has changed it under unsaved edits,
    `FileConflictDialog` asks which wins, and closing that any other way
    keeps both with saving stopped. Gone without being closed, it saves
    the draft, or says it couldn't.
  - Save as (`DocumentSession.saveAs`): the draft goes into the copy
    `source.saveAs(name, content)` makes, the original goes back to how
    it was opened, and `onsavedas` gets the copy's source and path for
    the host to show.
  - Print puts `printing-document` on `<body>`; app.css then prints only
    the preview, and the format's own print rules (Fountain's US Letter
    pages, `lib/editor/fountain.css`) apply.
  - Tests reach CodeMirror through `lib/editor/editor.fixtures.ts`
    (`editorView(name)`, `typeText`), since jsdom lays nothing out.
- Folder templates: `FolderTemplateList` (choose, edit, delete, import),
  `TemplateForm` for what a template asks, `GenerateTemplateDialog` to make
  a folder from one inside a workspace, and `AttachWorkspaceDialog` to
  connect an existing folder or a new one from a template. A template kept
  in the workspace keeps its Delete, disabled, with the reason.
- The Workspace Files block (`WorkspaceFilesBlock`) lists the files and
  folders a card is about, as a tree or a list (kept in the block's
  `display` setting). Add files opens `WorkspaceFilePickerDialog`, the tree
  with a box on every row, on the workspace the block already uses, else
  that of the first of the card's projects that has one; what is made
  there is ticked. A folder the card names opens onto what it holds now.
  An entry no longer in its workspace is greyed with "Missing" and Relink, never on a guess: a folder that couldn't
  be read leaves its entries as they are (`linked.svelte.ts`). Removing an
  entry never asks: the file stays.
- A block that needs more than its own value takes a `host` (`BlockHost`:
  the vault and the card). `CardBlocks` gives one; a template has none,
  and the block says what is done on a card instead.
- Opening a workspace's file in its own program, showing it in its
  folder and opening the workspace's folder go through a `DeviceFiles`
  (`lib/workspace/deviceFiles.svelte`): `reachable`, `why`, `open(path)`,
  `reveal(path)`. It uses the workspace's own folder in the desktop app
  on its own server, and this computer's copy of the workspace on another
  server; without either the buttons stay, disabled, and `why` is the
  line that says what is missing. Launch runs in the workspace's own
  folder, so it is only for the app's own server. See This computer
  below.
- The desktop app using another server keeps its own copy of a published
  workspace: `WorkspaceLocalCopy` (props `repoId`, `workspace`, `name`),
  under Publishing, over a `LocalCopy` (`lib/workspace/localCopy.svelte`;
  `localCopyOf` gives the one store of a workspace, so everything that
  shows the copy changes together).
  Clone to this device (into the usual folder, or one chosen), then Get
  changes, Send changes, Merge when both have changed, Open copy and
  Forget. How each ended is one sentence naming the server, never git's
  own words. A clone is the one thing polled (`FOLLOW_MS`). In a browser,
  with the app's own server, without git, or unpublished, Clone stays,
  disabled, with the line that says which.

## This computer

`thisComputer` (`lib/thisComputer.svelte`) is what the app can do on the
computer its user sits at, through the desktop shell: `open`, `reveal`,
`launch`, `openDataFolder`, `chooseFolder`. A failure
is a toast in the usual voice; no component calls the shell for these
itself.

- `thisComputer.available` is true only in the desktop app. In a browser
  whatever needs it stays on show, disabled, with a tooltip or a line
  saying it is only in the desktop app.
- `thisComputer.local` is true only while the desktop app uses its own
  server. What acts on a vault's files or folders (launch, Browse) asks
  for `local`, not `available`: on another server those are on that
  server's computer. A workspace's files are the exception, since this
  computer can have its own copy of them: ask a `DeviceFiles`. What is
  the app's own (the data folder, the saved servers)
  asks for `available`.
- A folder's path is always a `FolderField`: typed or pasted, with Browse
  beside it opening the system's own folder dialog.
- `AboutDialog` opens from the version at the foot of the sidebar: the
  version and when it was built, Check for updates (the server's, so in a
  browser too; with Update now when one is found, in 1.0's result box),
  the website and source links, and Open data folder.

## Updates

`updates` (`lib/updates.svelte`) is the server's update status (decision
0007), kept current by `update.status` on its feed; `check()` and
`install()` ask the server, and a failed install is a toast.

- `UpdateNotice` says a newer BRUV is out: above `SidebarFooter` on the
  desktop (the icon alone on the folded sidebar), under the top bar in
  `MobileShell` on a phone. Update now and What's new; then downloading
  and installing; why it failed, with Try again; or, where the server's
  computer can't install it (`blocked`), why, with Download.
- Settings, General: Updates (install automatically when idle, only say,
  or don't look), the server's preference.
- `ConnectionNotice` offers Reload in a browser once the server comes
  back on another build than the page was loaded from
  (`access.upgraded`).
- Tests build a status with `updateStatus(patch)` in
  `lib/updates.fixtures`.
- Tests get a desktop session from `desktopSession(shell, rest?)` in
  `lib/thisComputer.fixtures`; pass its `elsewhere` as `rest` for the
  desktop app using another server.

## Chat

A card and a project each have a chat with the AI. `lib/chat` holds the
state (`vault.chats.session(ref)`, one `ChatSession` per chat),
`components/chat` the screens, and `lib/llm/ai.svelte` what a chat needs
to know of the server's AI settings.

- `ChatPanel` serves both, ported from 1.0's `ChatSection`: it is given
  a `ChatRef`. A project's is the Project Chat tab of the `SidePanel`
  beside the board, opened by Chat in the header (disabled off a project,
  with a tooltip saying so) or P, and closed from the panel's tab bar; a
  card's sits beside the card inside its dialog, opened from the dialog's
  footer, and on a phone takes the card's place until closed. Whether a
  card shows its chat and a project chat's context are remembered on the
  device (`lib/chat/panel.svelte.ts`).
- `ChatHeader`: "Chat (n)" or "Project Chat (n)"; in a project's chat the
  Context segments (All, Titles, None); the chat's model as a chip, whose
  empty choice reads "Default · <the model it follows>"; and, in a card's
  chat only, the close button (an open card's chat closes the card). A
  project's chat has none: the side panel's tab bar closes it, as 1.0's.
- Sending returns once the message is saved. The answer comes over the
  vault's feed: `chat.progress` as it is written, `chat.changed` when it
  ends, at which the chat is read again. `ChatTurnStatus` is 1.0's bubble
  (dots, m:ss, ~tokens, Stop then Stopping…, the over-budget warning),
  with the answer so far above it.
- `ChatComposer`: the field, and beside it the AI's mode (Edit, Suggest,
  Chat; pressed, it moves to the next for every chat), Create with AI in
  a card's chat, and Send. What is typed is kept on the device per chat
  until it is sent, and given back when sending fails. Enter does what
  this device chose (Settings, General, Enter in the message box;
  `lib/chat/enterKey`, kept by the browser like the theme), the same in
  UNCLI's chats, which are given it as their host's `enter`: it sends,
  with Shift+Enter a new line, or it starts a new line, with Ctrl+Enter
  (⌘+Enter) or the button sending. Until chosen, it sends, except on a
  touch screen (`lib/touch`), where it is a new line. The placeholder
  says which, and the touch keyboard's Enter key is labelled
  to match (`enterkeyhint`). `ChatNav` floats over its top edge: previous and next
  question, previous and next bookmark (or first and last question),
  bookmark the question in view, and Clear when there is anything.
- With no model set up, or when the settings can't be read, a banner
  under the header says what is missing and where to fix it, and the
  field stays visible, disabled.
- `ChatMessageRow` is 1.0's bubble: the user's on the right in the accent
  colour, an answer on the left, a system message centred. Under an
  answer: what the AI did (`lib/chat/labels.ts` words each as 1.0 did;
  a card it made has Open card), the edits it suggests, where it would
  pin the card, then the time, the model (the reason in the tooltip) and
  what the turn cost. `ChatNotice` says why a turn ended unusually.
- `ChatEdits` is 1.0's Suggested edits box: each waiting edit ticked to
  start with, Select all, Apply (makes the ticked, drops the rest) and
  2.0's Reject all. A row shows its value cropped, the whole on hover; an
  edit the vault refused says why on hover, and a toast counts them.
- Create with AI, in a card's chat, sends what is typed as a fill-in
  turn: the AI's changes are made at once, whatever the mode.
- `ChatSurface` is what a card's and a project's chat mount: `ChatPanel`,
  or, where the device chose a CLI (Settings → AI, Chats in this app run on; decision
  0011), `UncliChat`, UNCLI's `<uncli-chat>` on this computer's UNCLI or,
  where the desktop chose the server's, the server's; in a browser, where
  the server offers its UNCLI, on the server's. A desktop that chose the
  server's when the server doesn't share it gets `ChatPanel` with a line
  saying where to turn it on; a browser, which chose nothing, gets no line.
  It is given the chat's name (a new session's title) and what it is
  about (`cardTurnContext`, `projectTurnContext`: model-facing, so not
  localized). Until the device's UNCLI is known it says Loading; one that
  can't run leaves `ChatPanel` with a line above it saying why.
- `UncliChat` loads the element when a chat first opens (it is large).
  UNCLI draws the chat, its header (New chat, delete, the model), its
  sign-in steps and approvals; BRUV gives it the window's token,
  @mentions of cards, `bruv:` links (`lib/bruvLinks`) and each turn's
  context (`lib/chat/uncli`), which in Chat mode says the board can't be
  changed (`turnContext`). It is given a place (`lib/chat/engine`'s
  `UncliPlace`): where UNCLI is, the token, and where a chat's session is
  kept, on this computer (`Shell.GetLocalUncliChat`, with the server in
  use, whose board tools its CLI then gets) or on the server
  (`GetUncliChat`). Its bar, on every CLI
  chat (with or without a close button), says which CLI answers and on
  which computer ("Antigravity CLI on RIPPED"), since UNCLI's setup steps
  don't say. A session that can't start is said above the element with Try
  again (`UncliSessionProblem`); where its CLI isn't ready (not installed,
  too old for this BRUV, signed out), it says that and where, with Set up
  right there, and the element, whose own setup steps may be another
  CLI's, is hidden until the session opens. When the shown session's CLI
  can't use the board tools (UNCLI gives them to Claude Code and
  Antigravity; `lib/chat/boardTools`, from the element's `uncli-runs-on`), a
  line above the element says so. The AI's mode (Chat, Suggest, Edit, for
  every chat) is a drop-down in the element's message box
  (`modeControl`); in Suggest mode a change waits on UNCLI's approval
  card, worded by BRUV. Where there is a close button,
  it sits in a slim bar above the element, which has no slot for one.
  Tests use the stand-in element in `lib/chat/uncli.fixtures`.

## Capture

A post on X, Reddit, Truth Social or YouTube becomes a card from its
address. `lib/capture` holds the rules and the state (`vault.captures`),
`components/capture` the screens. Capture never decides in silence: the
dialog starts from the vault's preferences and the user decides.

- `CaptureDialog` is mounted once in `Workspace` and opened through
  `captureDialog.open(request)` (`lib/capture/dialog.svelte.ts`): by
  Capture in the header, by a slide deck (which passes itself as `deck`),
  and by another app sharing to the installed one (`/share`, read by
  `sharedFromLocation`).
- The address is checked as it is typed (`Preflight`): a verdict is about
  one address, and a check that failed says so with Try again, which is
  not the same as an address BRUV can't capture.
- What a post has decides what is asked (`CaptureMediaOptions`): every
  video quality with its size, the biggest included, or a link, or
  nothing; a gallery whole, its first picture, links, or nothing. Only
  what was decided is sent (`captureOptions`); the rest falls back to the
  vault's preferences.
- An address no platform claims can be kept as a plain card holding the
  link (Save link). A post the platform refuses is kept as a pending
  clip: the dialog stays open and shows it in `PendingCaptures`, where
  each clip can be tried again or opened.
- A share is captured without asking when the vault's preferences say
  nothing needs deciding (`quick`); otherwise the dialog waits.
- After a capture, everything BRUV did other than what was asked is a
  toast (`captureWarnings`): a card not filed, media kept as a link, a
  slide not added.
- Away from a deck the "Add as a slide" box stays visible, disabled, with
  a line saying where to start from.
- Settings, Capture (`CaptureSettingsPanel`) edits the open vault's
  preferences, not the server's, in the form's `capture` section, saved
  with the dialog. Save sends the fields changed here over what the vault
  holds now, so a change another device made to the others (arriving over
  the feed, `repoprefs.changed`) is kept.

## Slides

A `slide_deck` block is a card's presentation: its slides, shown on the
signed output page (`internal/remote/present.html`) and driven from the
card. `lib/slides` holds the rules and the state (`vault.stage`),
`components/slides` the screens.

- The block's value is the deck (`asDeck`); every edit goes through the
  functions in `deck.ts` and is saved as a whole by the block's
  `onchange`. Where the presentation is (the slide that is up, a video
  playing) is live state, never written to the card: `console.ts` makes
  the next state, `stage.send` sends it, and every device follows over
  the feed (`deck.live`, `presenting.changed`).
- A slide is drawn by `SlideRenderer` on a fixed 1280 by 720 stage scaled
  to its frame (`scaleToFrame`), so a preview is the output in small.
  Text that will not fit shrinks, or scrolls when the slide says so
  (`fitContent`). Its colours are the `--slide-*` tokens; a template's
  own skin is data in `templates.ts`, the one slide file that may hold
  colours. The output page keeps its own copy of the kinds and
  templates: change both together.
- `SlideDeckBlock` is the list (`SlideList`, 1.0's bordered rows:
  thumbnail, name, kind badge, seconds; grip and edit, duplicate, delete
  on hover; delete confirmed; the number puts a slide up) over the
  console (`DeckConsole`), 1.0's toolbar: Add slide, Capture a post and
  Present on the left, `‹ n / total ›` in the middle, the slide's own
  controls and the output link buttons on the right. The console is
  always there: with no slides its controls are disabled and it says so.
  Presenting, Present wears the running-agent shimmer.
- `SlideEditorDialog` edits a draft (`SlideDraft`) beside its preview, as
  1.0's: small uppercase labels, italic hints, and segmented buttons for
  the content type, template (Auto only when the slide has a link) and
  overflow; nothing reaches the card until Save, and a new slide is
  added only then. A slide can show another card (`LinkedCardField`)
  and take a field from one of that card's blocks (`SlideFieldEditor`):
  once a card is linked, each field's link button lists the blocks that
  suit it, and a bound field shows the block's name with a ✕ to unbind.
  A media field (`SlideMediaField`) is a row per address, Add URL, and
  Pick an attachment…. Escape or a press elsewhere closes these lists,
  not the editor. Unlinking the card unbinds every field.
- A slide left on Auto takes the first template whose pattern matches its
  link (`resolveTemplate`). Settings, Slide templates
  (`SlideTemplateSettingsPanel`) sets the order by dragging and a pattern
  per template for the open vault, in the form's `slideTemplates` section,
  saved with the dialog.
- Capture a post opens the capture dialog with the deck as its target, so
  the post is added as a slide bound to its new card.

## Agents

A card can have an agent: a goal the AI works at on a schedule, with the
tools it is given. `lib/agents` holds the state (`vault.agents`: the
`AgentEditor` of the agent being edited, and the lists the overview
shows), `components/agents` the screens, and `lib/agents/dialog.svelte`
which of the two screens is open.

- The card's Agent tab (`CardAgent`) is 1.0's `AgentTab`: the header
  (`AgentStatusBar`), three numbered step pills (Setup: goal and model;
  Schedule: schedule with preset chips, dates, active window, run once,
  timezone; Permissions: Allowed Tools beside Safety & Limits, then
  Notifications), and Export history and Remove under them. Its Runs
  tab is the history. Each setting sits in a bordered `.config-card`
  with an uppercase `.config-label`, two to a `.config-row`, its inputs
  `.agent-input`; these are global under `.agent-form` (app.css) as the
  steps are child components. The card reads its agent as it opens, so
  the Agent tab carries a dot when there is one (pulsing while it runs).
  The agents overview opens a card on its Agent tab
  (`agentScreens.openCard`). The settings are a draft until Save, which
  shows in the header (with Revert) only while there are changes; the
  draft survives a look at Details, and closing the card with changes
  asks first. Ticking Enable Agent saves at once, as in 1.0. A card with
  no agent reads as one switched off with nothing set; saving makes it,
  Remove (confirmed) takes it away.
- Run Now and Cancel (`AgentStatusBar`) act on the agent as saved; the
  status badge is 1.0's coloured pill, the running one with the neon
  shimmer. Run Now is disabled, with a line saying what is missing,
  while the agent has no goal, is switched off, or has changes waiting.
- The server says when a run starts or ends (`agent.changed`); the
  editor reads the agent again and keeps what was typed
  (`lib/agents/config.ts` knows which settings are the user's and which
  are the server's facts).
- Schedule shows the next runs as the server works them out, a moment
  after typing rests, in the agent's own timezone; a schedule that can't
  be read says so under the field, the server's reason in its tooltip.
- Permissions (`AgentToolPicker`) lists the tools the server offers, in
  1.0's groups (`lib/agents/tools.ts`) and 1.0's names, each group's
  header a tick that gives or takes the lot. A tool the agent holds that
  is no longer on offer still shows, in a group of its own, so it can be
  taken away. None ticked is said plainly: the agent can then only reply
  in text.
- A limit left empty is its default, shown as the placeholder.
- `AgentsPage`, from Agents in the sidebar (disabled with no vault
  open), is 1.0's page in the board's place (`agentScreens.overview`;
  choosing a project or the Inbox leaves it, and the header says Agents
  with no search): `AgentsStats` along the top, then Overview
  (`AgentsOverview`, the agent table with Run Now / Cancel, over
  `AgentsAnalytics`, the height of which drags and is kept on the
  device) or Run History (`AgentsHistory`). A row opens its card on the
  Agent tab over the page. Each chart bar says its numbers in its tooltip.
- A card's Runs tab (`AgentRuns`) is 1.0's: a live line while the agent
  runs, the success / failure counts with Clear, and `AgentRunRow`s, one
  open at a time, showing summary, error, tokens, tools, model and cost.

## MCP servers

An MCP server is a program a vault runs for the tools it offers; agents
are given them as `server__tool`. `lib/mcp` holds the state (`vault.mcp`,
read when the MCP Servers dialog is opened and again on `mcpservers.changed`)
and `lib/mcp/spec.ts` what a server's settings amount to; the screens
are in `components/mcp`.

- The servers are 1.0's MCP Servers dialog (`MCPServersDialog`), opened
  from the top bar's plug, not a Settings tab. Each change (add, edit,
  enable, approve, delete, Restart all) is made as it is asked for, as
  1.0's were: there is no Save.
- A server's exact command is always on show (`commandLine`). Nothing
  that makes a command run goes ahead without showing it: Approve and
  switching a server on both ask with the command in the question, and
  the editor says, above Save, the command that saving approves.
- A server that isn't approved says so in its row, with the names of the
  environment variables it would be given, beside Approve. The approval
  is of the command as it was shown (its fingerprint): if the command
  changed since, the server refuses it.
- Values of environment variables are write-only, like an API key: the
  editor says whether one is kept, sends one only when it was typed, and
  Forget removes it. Where the computer BRUV runs on has no keychain,
  the panel and the editor say values can't be kept.
- A server's name can't change once it is made (agents hold its tools by
  it) and can't contain `__`.
- In an agent's Permissions, each server's tools are a group of their
  own, titled "MCP server: name", after BRUV's own groups
  (`lib/agents/tools.ts`).

## Layouts

One app serves every device (decision 0001). `lib/viewport.svelte` picks the
layout from the window's width alone: `phone` up to 640 px, `wide` past it.
`Workspace` puts the same content in `mobile/MobileShell` (top bar, sidebar
as a drawer) or `desktop/DesktopShell` (sidebar alongside). Components in
`components/` must work in both: no hover-only controls, hit targets sized
with `--hit`, no floating action buttons. On a phone the board's categories
stack, and a folded one is its header.

## Folding

What folds in a list does so the same way everywhere: `Accordion`
(`lib/accordion.svelte`) keeps what is open and whether opening one folds
the others, and `FoldToolbar` offers expand all, collapse all and one at a
time or many, once there are two to fold. Expand all also lets any number be
open from then on. The mode is a preference of the
device, one for each kind of list. (The vault's tree has levels, so its own
`lib/treeFolding`.)

- A card's blocks (`lib/blocks/folding`): one at a time unless changed;
  forgotten when the card closes.
- A project's categories (`ProjectBoard`): many at once unless changed.
  What is folded is kept on the device. A folded one is a `CategoryStrip`,
  or its header on a phone; either takes a dropped card, at its end. The
  board's search opens them all.
- The sections of a settings tab (`SettingsFold`, `lib/settingsFolds`): one
  at a time unless changed. A tab opens on its first section, the others
  folded to a line saying how they are set (`lib/settingsSummary`, from the
  working copy, in the fields' own words), so put first what a tab is opened
  for. A new section goes in a `SettingsFold` with a
  summary. Fields are made when the section first opens, and only hidden
  after that. The settings' search opens every section it leaves. Outside
  the dialog a section is simply open.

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
- Nothing is ever selected during a drag, a resize or a dialog's move: the
  drag clears what the press began to select, and `body[data-dragging]`,
  `[data-resizing]` and `[data-moving]` turn selection off (app.css).
- Files from outside the app (the desktop, a file manager) land through
  `use:fileDrop={{ onfiles, onover? }}` (`lib/actions`), which leaves a
  drag within the app alone: card attachments and `MediaUpload`. One
  dropped where nothing takes files is refused (`lib/strayDrops`, set up in
  `main.ts`), so the browser or web view doesn't open it; a target of its own
  prevents the event's default to be left alone.

## Keyboard

One stack of layers (`lib/layers`): a dialog, a drawer, an edit in progress
and a drag each push one, and Escape and Enter go to the top one only.

| Keys | Where | Does |
|---|---|---|
| Escape | Anywhere | Ends the topmost thing only: cancels the edit, else closes the dialog |
| Back (button, gesture) | Anything open | As Escape, and the page stays where it is (`lib/back`, decision 0010); with nothing open it goes back. Closing a card goes back rather than adding an entry |
| Enter | An edit | Commits it. Shift+Enter is a newline in a multiline edit |
| Enter | A multiline edit on a phone | A newline; Done or tapping away commits |
| Enter | A chat's message box | A newline, or sends where the device chose that (Shift+Enter is then a newline); the same in a CLI's chat |
| Ctrl+Enter | A chat's message box | Sends |
| Ctrl+Enter | An edit inside a card | Commits; again closes the card |
| Enter | A confirm dialog | Activates the focused button, else confirms |
| Tab | A dialog or drawer | Cycles within it |
| P, W | A project on show, no field focused, nothing open over it | Opens the side panel on Project Chat or Workspace; closes it when that tab is already in front (1.0's) |
| ? | No field focused, nothing open over it | Keyboard shortcuts |

Leaving an edit-in-place field commits it. Back on a phone is Escape: it
closes the open card.

"No field focused" is `typingIn` (`lib/keys`), which reads a key's own
target through shadow roots (`composedPath`). Keys pressed inside an
embedded app (UNCLI's `<uncli-chat>`) are the app's: single-key shortcuts
stand down there, and the layers leave its Escape and Enter to it
(`inEmbeddedApp`). It offers those to the host first, as `uncli-escape`
and `uncli-submit`.
