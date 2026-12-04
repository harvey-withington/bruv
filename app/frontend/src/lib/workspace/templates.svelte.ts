// Folder templates as the UI handles them: what a template asks the user
// for, what its form starts with, and a template's descriptor while it is
// being edited.
import type { FolderTemplate, FolderTemplateDescriptor, FolderTemplateParam, FolderTemplatePreview } from '../api/contract.gen'
import { newId } from '../blocks/values'
import { t } from '../i18n'
import { reorder, type DropTarget } from '../reorder'
import { errorMessage } from '../toast.svelte'

/** The parameters the user is asked for: those with a name and a prompt. The rest fill themselves in. */
export function visibleParams(params: readonly FolderTemplateParam[]): FolderTemplateParam[] {
  return params.filter((param) => param.name !== '' && Boolean(param.prompt))
}

/** What a template's form starts with: each default, and a card's title where the template asks for a title or a name. */
export function startingValues(params: readonly FolderTemplateParam[], cardTitle = ''): Record<string, string> {
  const values: Record<string, string> = {}
  for (const param of visibleParams(params)) {
    values[param.name] = cardTitle && /title|name/i.test(param.name) ? cardTitle : (param.default_value ?? '')
  }
  return values
}

/** Whether a template is the vault's to edit and delete; one kept in a workspace travels with the work. */
export function isVaultTemplate(template: FolderTemplate): boolean {
  return template.scope !== 'workspace'
}

/** Who a template is for: this workspace, one brand (by its name), or every brand. */
export function scopeLabel(template: FolderTemplate, brandName: (id: string) => string | undefined): string {
  if (template.scope === 'workspace') return t('foldertemplate.scope.workspace')
  if (template.scope === 'brand') return brandName(template.brand_id ?? '') ?? t('foldertemplate.scope.brand')
  return t('foldertemplate.scope.global')
}

/** A parameter being edited, with an id of its own so a drag or a removal never goes by position. */
export interface ParamDraft {
  id: string
  name: string
  prompt: string
  placeholder: string
  defaultValue: string
  match: string
  inNames: boolean
  inFiles: boolean
}

const orNull = (text: string): string | null => (text.trim() === '' ? null : text)

/** A template's descriptor while it is edited: nothing is saved until Save. */
export class TemplateDraft {
  name = $state('')
  description = $state('')
  defaultTargetPath = $state('')
  params = $state<readonly ParamDraft[]>([])

  constructor(descriptor: FolderTemplateDescriptor) {
    this.name = descriptor.name
    this.description = descriptor.description
    this.defaultTargetPath = descriptor.default_target_path
    this.params = descriptor.parameters.map((param) => ({
      id: newId('par'),
      name: param.name,
      prompt: param.prompt ?? '',
      placeholder: param.placeholder ?? '',
      defaultValue: param.default_value ?? '',
      match: param.match ?? '',
      inNames: param.replace_in_file_names,
      inFiles: param.replace_in_files,
    }))
  }

  get valid(): boolean {
    return this.name.trim() !== ''
  }

  /** Adds a parameter at the end, replacing in names and in files; resolves its id. */
  add(): string {
    const id = newId('par')
    this.params = [...this.params, { id, name: '', prompt: '', placeholder: '', defaultValue: '', match: '', inNames: true, inFiles: true }]
    return id
  }

  change(id: string, patch: Partial<Omit<ParamDraft, 'id'>>): void {
    this.params = this.params.map((param) => (param.id === id ? { ...param, ...patch } : param))
  }

  remove(id: string): void {
    this.params = this.params.filter((param) => param.id !== id)
  }

  /** The order is the order a form asks in. */
  move(id: string, before: DropTarget): void {
    this.params = reorder(this.params, id, before)
  }

  descriptor(): FolderTemplateDescriptor {
    return {
      name: this.name.trim(),
      description: this.description.trim(),
      default_target_path: this.defaultTargetPath.trim(),
      parameters: this.params.map((param) => ({
        name: param.name.trim(),
        type: 'text',
        prompt: orNull(param.prompt),
        placeholder: orNull(param.placeholder),
        default_value: orNull(param.defaultValue),
        match: orNull(param.match),
        replace_in_file_names: param.inNames,
        replace_in_files: param.inFiles,
      })),
    }
  }
}

/** Where a template's questions and its preview are read from: `Workspaces` is one. */
export interface TemplateReader {
  templateParams(ref: string): Promise<FolderTemplateParam[]>
  templatePreview(ref: string, values: Record<string, string>): Promise<FolderTemplatePreview>
}

export const PREVIEW_DELAY_MS = 300

/**
 * A template being filled in: what it asks, the answers so far, and what
 * it would make with them. The preview follows the answers once typing
 * has stopped for a moment; an answer that arrives out of turn is dropped.
 */
export class TemplateFill {
  loadState = $state<'loading' | 'ready' | 'error'>('loading')
  error = $state('')
  /** What the user is asked for, in the template's order. */
  params = $state<FolderTemplateParam[]>([])
  values = $state<Record<string, string>>({})
  preview = $state<FolderTemplatePreview | null>(null)
  previewError = $state('')

  readonly ref: string
  readonly #reader: TemplateReader
  readonly #cardTitle: string
  readonly #delayMs: number
  #timer: ReturnType<typeof setTimeout> | null = null
  #asked = 0

  constructor(reader: TemplateReader, ref: string, cardTitle = '', delayMs = PREVIEW_DELAY_MS) {
    this.#reader = reader
    this.ref = ref
    this.#cardTitle = cardTitle
    this.#delayMs = delayMs
  }

  async load(): Promise<void> {
    this.loadState = 'loading'
    try {
      const params = await this.#reader.templateParams(this.ref)
      this.params = visibleParams(params)
      this.values = startingValues(params, this.#cardTitle)
      this.loadState = 'ready'
      await this.#readPreview()
    } catch (error) {
      this.error = errorMessage(error)
      this.loadState = 'error'
    }
  }

  set(name: string, value: string): void {
    this.values = { ...this.values, [name]: value }
    if (this.#timer) clearTimeout(this.#timer)
    this.#timer = setTimeout(() => void this.#readPreview(), this.#delayMs)
  }

  async #readPreview(): Promise<void> {
    const asked = ++this.#asked
    try {
      const preview = await this.#reader.templatePreview(this.ref, { ...this.values })
      if (asked !== this.#asked) return
      this.preview = preview
      this.previewError = ''
    } catch (error) {
      if (asked === this.#asked) this.previewError = errorMessage(error)
    }
  }

  dispose(): void {
    if (this.#timer) clearTimeout(this.#timer)
    this.#asked++
  }
}
