// Filtering the board on show by what is typed in the top bar. The text
// is matched against the fields switched on: a card's title, its type and
// its tags. Nothing is kept between sessions.
import type { CardSummary, CardTypeInfo, ProjectTag } from './api/contract.gen'

export const FILTER_FIELDS = ['title', 'type', 'tags'] as const
export type FilterField = (typeof FILTER_FIELDS)[number]

/** What a card is matched against, besides itself. */
export interface FilterContext {
  cardTypes: readonly CardTypeInfo[]
  /** The project's own tags, which cards carry by id. */
  tags: readonly ProjectTag[]
}

/** True when the card has the words in one of the fields. Case is ignored; no words matches everything. */
export function matchesCard(card: CardSummary, query: string, fields: ReadonlySet<FilterField>, context: FilterContext): boolean {
  const words = query.trim().toLowerCase()
  if (!words) return true
  const has = (text: string | undefined) => text?.toLowerCase().includes(words) ?? false
  if (fields.has('title') && has(card.title)) return true
  if (fields.has('type') && (has(card.type) || has(context.cardTypes.find((type) => type.id === card.type)?.label))) return true
  if (!fields.has('tags')) return false
  const projectTags = card.project_tag_ids.map((id) => context.tags.find((tag) => tag.id === id)?.name)
  return [...card.tags, ...projectTags].some(has)
}

class BoardFilter {
  query = $state('')
  #fields = $state<ReadonlySet<FilterField>>(new Set(FILTER_FIELDS))

  get fields(): ReadonlySet<FilterField> {
    return this.#fields
  }

  /** True while there is something to filter by. */
  get active(): boolean {
    return this.query.trim() !== ''
  }

  toggle(field: FilterField): void {
    const next = new Set(this.#fields)
    if (!next.delete(field)) next.add(field)
    this.#fields = next
  }

  clear(): void {
    this.query = ''
  }

  /** Back to how a session starts. */
  reset(): void {
    this.query = ''
    this.#fields = new Set(FILTER_FIELDS)
  }

  matches(card: CardSummary, context: FilterContext): boolean {
    return matchesCard(card, this.query, this.#fields, context)
  }
}

export const boardFilter = new BoardFilter()
