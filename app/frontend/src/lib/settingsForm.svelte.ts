// The settings dialog's working copy. The settings come in sections, each
// read and saved by itself: the server's preferences, how it sends
// notifications, the profile, how the AI behaves, and (in the desktop
// app) this device's own.
//
// A section that could not be read is never saved, so defaults can never
// overwrite real settings; and a save sends only what was changed, so two
// devices editing different settings do not undo each other.
import type { LLMConfig, NotifyConfig, Preferences, Profile, ServerApi, SettingsKind, ShellApi, UIPreferences } from './api/contract.gen'
import { devicePreferences } from './devicePreferences.svelte'
import { tidyConfigEdit } from './llm/account'
import { sidebarLayout } from './sidebarLayout.svelte'
import { theme } from './theme.svelte'
import { errorMessage } from './toast.svelte'

export type SectionId = 'preferences' | 'ui' | 'notify' | 'profile' | 'llm'
/** `absent` is a section this device has no way to keep (no desktop shell). */
export type SectionState = 'loading' | 'ready' | 'error' | 'absent'

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b)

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
  save(): Promise<object | null>
}

export interface SaveFailure {
  nameKey: string
  error: string
}

interface Source<T> {
  read: () => Promise<T>
  write: (edit: Partial<T>) => Promise<T>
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
    const saved = await this.#source.write(changedFields($state.snapshot(this.loaded) as T, $state.snapshot(this.draft) as T))
    this.#take(saved)
    return saved
  }

  #take(value: T): void {
    this.loaded = value
    this.draft = structuredClone(value)
  }
}

export class SettingsForm {
  readonly preferences: SettingsSection<Preferences>
  readonly ui: SettingsSection<UIPreferences>
  readonly notify: SettingsSection<NotifyConfig>
  readonly profile: SettingsSection<Profile>
  /** How the AI behaves. Its providers, models and routers save for themselves (lib/llm/settings.svelte). */
  readonly llm: SettingsSection<LLMConfig>
  /** The sidebar's width as the dialog has it; it takes effect on Save. Every device keeps its own. */
  sidebarWidth = $state(sidebarLayout.width)
  saving = $state(false)

  constructor(server: ServerApi, shell: ShellApi | null) {
    this.preferences = new SettingsSection('settings.section.preferences', { read: () => server.getPreferences(), write: (edit) => server.updatePreferences(edit) })
    this.notify = new SettingsSection('settings.section.notify', { read: () => server.getNotifyConfig(), write: (edit) => server.updateNotifyConfig(edit) })
    this.profile = new SettingsSection('settings.section.profile', { read: () => server.getProfile(), write: (edit) => server.updateProfile(edit) })
    this.llm = new SettingsSection('settings.section.llm', { read: () => server.getLLMConfig(), write: (edit) => server.updateLLMConfig(tidyConfigEdit(edit)) })
    this.ui = new SettingsSection('settings.section.ui', shell && { read: () => shell.getUIPreferences(), write: (edit) => shell.updateUIPreferences(edit) })
  }

  section(id: SectionId): Section {
    return this[id]
  }

  get sections(): Section[] {
    return [this.preferences, this.ui, this.notify, this.profile, this.llm]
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
    const section = this.#sectionOf(kind)
    if (section && section.state === 'ready' && !section.dirty && !this.saving) void section.load()
  }

  // The section a kind of change belongs to; none for what a tab keeps for itself.
  #sectionOf(kind: SettingsKind): Section | null {
    if (kind === 'notify_config') return this.notify
    if (kind === 'llm_config') return this.llm
    if (kind === 'preferences' || kind === 'profile') return this[kind]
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
