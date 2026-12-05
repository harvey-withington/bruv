// What the offline tests share: a card, blocks to put on it, and a vault
// that keeps revisions the way the server does.
import { ApiError, type Call } from '../api/client'
import type { AttachmentDraft, Block, Card, CardDetail, CardDraft, CardEdit } from '../api/contract.gen'
import { fileFromBase64 } from '../files'
import { withEdit } from '../vault.svelte'

export function card(over: Partial<Card> = {}): Card {
  return { id: 'c1', title: 'Post', description: '', type: 'blog', tags: [], due_date: null, created_at: '2026-10-01T00:00:00Z', updated_at: '2026-10-01T00:00:00Z', context_level: 'project', blocks: [], file_attachments: [], rev: 3, ...over }
}

export const text = (id: string, value: string, label = id): Block => ({ id, type: 'text', label, key: '', value })

export const checklist = (id: string, items: [id: string, text: string, done: boolean][]): Block => ({
  id,
  type: 'checklist',
  label: id,
  key: '',
  value: items.map(([itemId, itemText, done]) => ({ id: itemId, text: itemText, done })),
})

const down = () => new ApiError("Can't reach the server.", 'unavailable')

/** A vault that keeps revisions, as the server does. */
export class FakeServer {
  cards = new Map<string, Card>()
  filed = new Map<string, string[]>()
  files = new Map<string, Blob>()
  down = false
  calls: string[] = []

  add(made: Card, files: Record<string, string> = {}): void {
    this.cards.set(made.id, made)
    for (const [id, content] of Object.entries(files)) this.files.set(`/files/${made.id}/${id}`, new Blob([content], { type: 'text/plain' }))
  }

  #save(id: string, change: (current: Card) => Card): Card {
    const current = this.cards.get(id)
    if (!current) throw new ApiError('no such card', 'not_found')
    const next = { ...structuredClone(change(structuredClone(current))), rev: (current.rev ?? 0) + 1 }
    this.cards.set(id, next)
    return structuredClone(next)
  }

  /** An edit made at home while the device was away. */
  homeEdit(id: string, edit: CardEdit): void {
    this.#save(id, (current) => withEdit(current, edit))
  }

  send: Call = async (method, params) => {
    this.calls.push(method)
    if (this.down) throw down()
    const id = params[0] as string
    switch (method) {
      case 'GetCard': {
        const found = this.cards.get(id)
        if (!found) throw new ApiError('no such card', 'not_found')
        return { card: structuredClone(found), category_ids: this.filed.get(id) ?? [] } satisfies CardDetail
      }
      case 'CreateCard': {
        const draft = params[0] as CardDraft
        if (!draft.id) throw new Error('a card made offline brings its id')
        if (this.cards.has(draft.id)) throw new ApiError('a card with that id already exists', 'conflict')
        // A card of a type gets the type's fields at home.
        this.cards.set(draft.id, card({ id: draft.id, title: draft.title, type: draft.type ?? '', rev: 1, blocks: draft.type ? [text('type-field', '')] : [] }))
        return structuredClone(this.cards.get(draft.id))
      }
      case 'UpdateCard': {
        const edit = params[1] as CardEdit
        const current = this.cards.get(id)
        if (typeof edit.expected_rev === 'number' && current && (current.rev ?? 0) !== edit.expected_rev) throw new ApiError('the card has changed since it was read', 'conflict')
        return this.#save(id, (was) => withEdit(was, edit))
      }
      case 'CreateCardAttachment': {
        const draft = params[1] as AttachmentDraft
        const attachmentId = `att-${draft.name}`
        const file = fileFromBase64(draft.data, draft.name, 'text/plain')
        this.files.set(`/files/${id}/${attachmentId}`, file)
        return this.#save(id, (was) => ({ ...was, file_attachments: [...(was.file_attachments ?? []), { id: attachmentId, name: draft.name, mime: 'text/plain', size: file.size, added_at: '' }] }))
      }
      case 'GetCardAttachmentURL':
        return `/files/${id}/${String(params[1])}`
      case 'ListCardComments':
        return [{ id: 'k1', author: 'Harvey', created_at: '', updated_at: '', text: 'Looks good' }]
      case 'ListCardTypes':
        return [{ id: 'blog', name: 'Blog article' }]
      case 'ListCardTemplates':
      case 'GetTagColors':
        return []
      case 'GetTree':
        return { brands: [] }
      case 'PinCard':
        return null
    }
    throw new Error(`unexpected ${method}`)
  }

  fetchFile = async (path: string): Promise<Blob> => {
    if (this.down) throw new TypeError('Failed to fetch')
    const file = this.files.get(path)
    if (!file) throw new Error('404')
    return file
  }
}

/** A card with a description, a tag, a field and an attachment. */
export function post(): Card {
  return card({ id: 'post', title: 'Plane post', description: 'intro\nbody\noutro', tags: ['blog'], rev: 4, blocks: [text('notes', 'n')], file_attachments: [{ id: 'a1', name: 'ticket.txt', mime: 'text/plain', size: 6, added_at: '' }] })
}
