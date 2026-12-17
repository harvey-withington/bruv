// The settings dialog's working copy, as 1.0's: nothing is saved until
// Save. The settings come in sections, each read and saved by itself: the
// server's preferences, how it sends notifications, how the AI behaves,
// the AI's providers, models and routers, (in the desktop app) this
// device's own and how it shares its server, and the open vault's
// capture and slide template preferences.
//
// A section that could not be read is never saved, so defaults can never
// overwrite real settings; and a save sends only what was changed, so two
// devices editing different settings do not undo each other.
import type { CapturePrefs, LLMConfig, NotifyConfig, Preferences, ServerApi, SettingsKind, Sharing, ShellApi, TemplatePrefs, UIPreferences } from './api/contract.gen'
import { devicePreferences } from './devicePreferences.svelte'
import { tidyConfigEdit } from './llm/account'
import { LLMSettings } from './llm/settings.svelte'
import { sidebarLayout } from './sidebarLayout.svelte'
import { theme } from './theme.svelte'
import { errorMessage } from './toast.svelte'
import type { VaultStore } from './vault.svelte'

export type SectionId = 'preferences' | 'ui' | 'sharing' | 'notify' | 'llm' | 'ai' | 'capture' | 'slideTemplates'
/** `absent` is a section there is nothing to keep it in here (no desktop shell, no open vault). */
export type SectionState = 'loading' | 'ready' | 'error' | 'absent'

export const same = (a: unknown, b: unknown): boolean => JSON.stringify(a) === JSON.stringify(b)

/** The fields of `draft` that differ from `loaded`. */
export function changedFields<T extends object>(loaded: T, draft: T): Partial<T> {
  const changes: Partial<T> = {}
  for (const key of Object.keys(draft) as (keyof T)[]) {
    if (!same(loaded[key], draft[key])) changes[key] = draft[key]
  }
  return changes
}

/** What every section is, whatever it holds. */
export interface Section {
  /** The string that names the section in a failure. */
  readonly nameKey: string
  readonly state: SectionState
  readonly error: string
  readonly dirty: boolean
  load(): Promise<void>
  /** Saves what was changed; rejects with why it couldn't. */
  save(): Promise<object | null>
}

export interface SaveFailure {
  nameKey: string
  error: string
}

interface Source<T> {
  read: () => Promise<T>
  /** Saves the changed fields; `whole` is the draft they come from, for a store that takes the whole of it. */
  write: (edit: Partial<T>, whole: T) => Promise<T>
}

export class SettingsSection<T extends object> implements Section {
  state = $state<SectionState>('loading')
  error = $state('')
  /** What the section holds as last read or saved. */
  loaded = $state<T | null>(null)
  /** What the dialog's fields edit; null until the section has been read. */
  draft = $state<T | null>(null)
  readonly #source: Source<T> | null

  constructor(
    readonly nameKey: string,
    source: Source<T> | null,
  ) {
    this.#source = source
    if (!source) this.state = 'absent'
  }

  get dirty(): boolean {
    return this.loaded !== null && this.draft !== null && !same(this.loaded, this.draft)
  }

  async load(): Promise<void> {
    if (!this.#source) return
    this.state = 'loading'
    try {
      this.#take(await this.#source.read())
      this.state = 'ready'
    } catch (error) {
      this.error = errorMessage(error)
      this.state = 'error'
    }
  }

  /** Saves what was changed. Resolves the settings as saved, or null when there was nothing to save; rejects when the save failed. */
  async save(): Promise<T | null> {
    if (!this.#source || this.state !== 'ready' || !this.loaded || !this.draft || !this.dirty) return null
    const whole = $state.snapshot(this.draft) as T
    const saved = await this.#source.write(changedFields($state.snapshot(this.loaded) as T, whole), whole)
    this.#take(saved)
    return saved
  }

  #take(value: T): void {
    this.loaded = value
    this.draft = structuredClone(value)
  }
}

/** Reads a vault store's preferences, as a plain copy; rejects with why they couldn't be read. */
async function readFrom<T>(load: () => Promise<void>, current: () => { value: T | null; error: string }): Promise<T> {
  await load()
  const { value, error } = current()
  if (value === null) throw new Error(error)
  return $state.snapshot(value) as T
}

export class SettingsForm {
  readonly preferences: SettingsSection<Preferences>
  readonly ui: SettingsSection<UIPreferences>
  /** The desktop shell, which lists this computer's CLIs; null in a browser. */
  readonly shell: ShellApi | null
  /** The server, which says how its own UNCLI stands. */
  readonly server: ServerApi
  /** How the desktop app shares its server with this user's other devices: the computer's, so absent in a browser. */
  readonly sharing: SettingsSection<Sharing>
  readonly notify: SettingsSection<NotifyConfig>
  /** How the AI behaves. */
  readonly llm: SettingsSection<LLMConfig>
  /** The AI's providers, models and routers. */
  readonly ai: LLMSettings
  /** The open vault's: every device that captures into it agrees. */
  readonly capture: SettingsSection<CapturePrefs>
  /** The open vault's: how a slide left on Auto picks its template. */
  readonly slideTemplates: SettingsSection<TemplatePrefs>
  /** The sidebar's width as the dialog has it; it takes effect on Save. Every device keeps its own. */
  sidebarWidth = $state(sidebarLayout.width)
  saving = $state(false)

  constructor(server: ServerApi, shell: ShellApi | null, vault: VaultStore | null = null) {
    this.preferences = new SettingsSection('settings.section.preferences', { read: () => server.getPreferences(), write: (edit) => server.updatePreferences(edit) })
    this.notify = new SettingsSection('settings.section.notify', { read: () => server.getNotifyConfig(), write: (edit) => server.updateNotifyConfig(edit) })
    this.llm = new SettingsSection('settings.section.llm', { read: () => server.getLLMConfig(), write: (edit) => server.updateLLMConfig(tidyConfigEdit(edit)) })
    this.ai = new LLMSettings(server)
    this.shell = shell
    this.server = server
    this.ui = new SettingsSection('settings.section.ui', shell && { read: () => shell.getUIPreferences(), write: (edit) => shell.updateUIPreferences(edit) })
    this.sharing = new SettingsSection('settings.section.sharing', shell && { read: () => shell.getSharing(), write: (edit) => shell.updateSharing(edit) })
    const captures = vault?.captures
    this.capture = new SettingsSection(
      'settings.section.capture',
      captures
        ? {
            read: () => readFrom(() => captures.loadPrefs(), () => ({ value: captures.prefsState === 'ready' ? captures.prefs : null, error: captures.prefsError })),
            // What another device changed since, in fields not changed here, is kept.
            write: async (edit, whole) => {
              await captures.savePrefs({ ...whole, ...(captures.prefs ? $state.snapshot(captures.prefs) : {}), ...edit })
              return $state.snapshot(captures.prefs ?? whole) as CapturePrefs
            },
          }
        : null,
    )
    const stage = vault?.stage
    this.slideTemplates = new SettingsSection(
      'settings.section.slide_templates',
      stage
        ? {
            read: () => readFrom(() => stage.loadTemplatePrefs(), () => ({ value: stage.prefsState === 'ready' ? stage.templatePrefs : null, error: stage.prefsError })),
            write: async (edit) => {
              await stage.saveTemplatePrefs({ ...($state.snapshot(stage.templatePrefs) as TemplatePrefs), ...edit })
              return $state.snapshot(stage.templatePrefs) as TemplatePrefs
            },
          }
        : null,
    )
  }

  section(id: SectionId): Section {
    return this[id]
  }

  get sections(): Section[] {
    return [this.preferences, this.ui, this.sharing, this.notify, this.llm, this.ai, this.capture, this.slideTemplates]
  }

  get loading(): boolean {
    return this.sections.some((section) => section.state === 'loading')
  }

  /** Something here is waiting to be saved. */
  get dirty(): boolean {
    return this.sidebarWidth !== sidebarLayout.width || this.sections.some((section) => section.dirty)
  }

  load(): Promise<void[]> {
    return Promise.all(this.sections.map((section) => section.load()))
  }

  /** Another device changed some settings: take them, unless that section is being edited here. */
  changedElsewhere(kind: SettingsKind): void {
    if (kind === 'llm_accounts' || kind === 'llm_routing') return this.ai.changedElsewhere(kind)
    const section = this.#sectionOf(kind)
    if (section && section.state === 'ready' && !section.dirty && !this.saving) void section.load()
  }

  // The section a kind of change belongs to; none for what isn't edited here.
  #sectionOf(kind: SettingsKind): Section | null {
    if (kind === 'notify_config') return this.notify
    if (kind === 'llm_config') return this.llm
    if (kind === 'preferences') return this.preferences
    return null
  }

  /**
   * Saves every section that was read and changed, and applies what this
   * device keeps for itself. Resolves the sections that could not be saved, each
   * with why: none means everything was.
   */
  async save(): Promise<SaveFailure[]> {
    this.saving = true
    sidebarLayout.resize(this.sidebarWidth)
    sidebarLayout.keep()
    if (this.ui.draft) {
      this.ui.draft.sidebar_width = sidebarLayout.width
      this.ui.draft.theme = theme.choice
    }
    const failed: SaveFailure[] = []
    await Promise.all(
      this.sections.map(async (section) => {
        try {
          const saved = await section.save()
          if (saved && section === this.ui) devicePreferences.value = this.ui.loaded
        } catch (error) {
          failed.push({ nameKey: section.nameKey, error: errorMessage(error) })
        }
      }),
    )
    this.saving = false
    return failed
  }
}
