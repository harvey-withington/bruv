// What each block type keeps in `value` and `meta`, and readers that
// narrow the `unknown` on the wire to it. A vault is written by many
// hands (older versions, agents, imports, the clipper), so a reader takes
// whatever is there and returns something an editor can show: it never
// throws, and what it cannot read it leaves out.

export interface ChecklistItem {
  id: string
  text: string
  done: boolean
}

export interface ListItem {
  id: string
  text: string
}

export interface MediaItem {
  id: string
  url: string
  caption?: string
  mime?: string
}

/** A link or an image: where it points, and what to call it. */
export interface UrlValue {
  url: string
  caption?: string
}

export const SURVEY_KINDS = ['text', 'rating', 'choice'] as const
export type SurveyKind = (typeof SURVEY_KINDS)[number]
export type SurveyAnswer = string | number | string[]

export interface SurveyQuestion {
  id: string
  prompt: string
  type: SurveyKind
  options?: string[]
  multi?: boolean
  max?: number
  answer?: SurveyAnswer
}

export type Orientation = 'vertical' | 'horizontal'
export type Meta = Record<string, unknown> | undefined

export const DEFAULT_MAX_STARS = 5

/** A new id for an item: `<prefix>-<8 hex>`. */
export function newId(prefix: string): string {
  return `${prefix}-${crypto.randomUUID().slice(0, 8)}`
}

type Row = Record<string, unknown>

function rows(value: unknown): Row[] {
  if (!Array.isArray(value)) return []
  return value.filter((item): item is Row => typeof item === 'object' && item !== null)
}

function text(value: unknown): string {
  return typeof value === 'string' ? value : ''
}

function optional(value: unknown): string | undefined {
  return typeof value === 'string' && value !== '' ? value : undefined
}

/** An item's own id, or one made from where it sits (stable while nothing moves). */
function idOf(row: Row, prefix: string, index: number): string {
  return text(row.id) || `${prefix}-${index}`
}

export function asText(value: unknown): string {
  if (typeof value === 'string') return value
  return typeof value === 'number' ? String(value) : ''
}

export function asNumber(value: unknown): number {
  const number = typeof value === 'string' ? Number(value) : value
  return typeof number === 'number' && Number.isFinite(number) ? number : 0
}

export function asStrings(value: unknown): string[] {
  if (typeof value === 'string') return value ? [value] : []
  return Array.isArray(value) ? value.filter((item): item is string => typeof item === 'string') : []
}

export function asChecklist(value: unknown): ChecklistItem[] {
  return rows(value).map((row, index) => ({ id: idOf(row, 'ck', index), text: text(row.text), done: row.done === true }))
}

export function asList(value: unknown): ListItem[] {
  return rows(value).map((row, index) => ({ id: idOf(row, 'li', index), text: text(row.text) }))
}

export function asMedia(value: unknown): MediaItem[] {
  return rows(value)
    .filter((row) => text(row.url) !== '')
    .map((row, index) => ({ id: idOf(row, 'med', index), url: text(row.url), caption: optional(row.caption), mime: optional(row.mime) }))
}

/** Reads `{ url, caption? }`, or the bare string older versions wrote. */
export function asUrlValue(value: unknown): UrlValue {
  if (typeof value === 'string') return { url: value }
  if (typeof value !== 'object' || value === null) return { url: '' }
  const row = value as Row
  return { url: text(row.url), caption: optional(row.caption) }
}

/** The value to store for a link or image; an empty caption is left out. */
export function urlValue(url: string, caption?: string): UrlValue {
  return caption ? { url, caption } : { url }
}

function asKind(value: unknown): SurveyKind {
  return SURVEY_KINDS.find((kind) => kind === value) ?? 'text'
}

function asAnswer(value: unknown): SurveyAnswer | undefined {
  if (typeof value === 'string' || typeof value === 'number') return value
  return Array.isArray(value) ? asStrings(value) : undefined
}

export function asSurvey(value: unknown): SurveyQuestion[] {
  return rows(value).map((row, index) => {
    const question: SurveyQuestion = { id: idOf(row, 'sq', index), prompt: text(row.prompt), type: asKind(row.type) }
    if (Array.isArray(row.options)) question.options = asStrings(row.options)
    if (row.multi === true) question.multi = true
    if (typeof row.max === 'number') question.max = row.max
    const answer = asAnswer(row.answer)
    if (answer !== undefined) question.answer = answer
    return question
  })
}

// ---- meta --------------------------------------------------------------------

export function metaOptions(meta: Meta): string[] {
  return asStrings(meta?.options)
}

export function metaText(meta: Meta, key: string): string {
  return text(meta?.[key])
}

export function metaNumber(meta: Meta, key: string): number | undefined {
  const value = meta?.[key]
  return typeof value === 'number' && Number.isFinite(value) ? value : undefined
}

export function metaFlag(meta: Meta, key: string): boolean {
  return meta?.[key] === true
}

export function metaOrientation(meta: Meta): Orientation {
  return meta?.orientation === 'horizontal' ? 'horizontal' : 'vertical'
}

/** How many stars a rating runs to: 1 to 10, five unless the block says. */
export function maxStars(max: number | undefined): number {
  return Math.min(10, Math.max(1, Math.round(max ?? DEFAULT_MAX_STARS)))
}
