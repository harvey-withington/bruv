import { describe, expect, it } from 'vitest'
import type { Card, Comment } from '../api/contract.gen'
import { buildCardDocument, cardDocumentText, dueDateEdit, parseCardDocument, type CardFileError } from './cardJson'

const NOW = '2027-01-01T00:00:00Z'
const card: Card = {
  id: 'c1',
  type: 'task',
  title: 'Buy eggs',
  description: 'A dozen',
  created_at: NOW,
  updated_at: NOW,
  context_level: 'project',
  due_date: '2027-02-01T00:00:00Z',
  tags: ['food'],
  members: ['m1'],
  blocks: [{ id: 'blk-1', type: 'checklist', label: 'Shops', key: 'shops', value: [{ id: 'ck-1', text: 'Market', done: true }] }],
  file_attachments: [{ id: 'att-1', name: 'list.txt', mime: 'text/plain', size: 2, added_at: NOW }],
}
const comments: Comment[] = [{ id: 'cm-1', author: 'Harv', created_at: NOW, updated_at: NOW, text: 'Free range' }]
const attachments = [{ id: 'att-1', name: 'list.txt', mime: 'text/plain', size: 2, data: 'aGk=' }]

// What v1 writes for the same card, key for key.
const V1_TEXT = `{
  "format": "bruv-card",
  "version": 1,
  "exported_at": "2027-01-02T03:04:05.000Z",
  "card": {
    "title": "Buy eggs",
    "description": "A dozen",
    "type": "task",
    "tags": [
      "food"
    ],
    "due_date": "2027-02-01T00:00:00Z",
    "blocks": [
      {
        "id": "blk-1",
        "type": "checklist",
        "label": "Shops",
        "key": "shops",
        "value": [
          {
            "id": "ck-1",
            "text": "Market",
            "done": true
          }
        ]
      }
    ],
    "members": [
      "m1"
    ]
  },
  "attachments": [
    {
      "id": "att-1",
      "name": "list.txt",
      "mime": "text/plain",
      "size": 2,
      "data": "aGk="
    }
  ],
  "comments": [
    {
      "author": "Harv",
      "created_at": "2027-01-01T00:00:00Z",
      "updated_at": "2027-01-01T00:00:00Z",
      "text": "Free range"
    }
  ]
}`

const file = (patch: Record<string, unknown> = {}, cardPatch: Record<string, unknown> = {}) => JSON.stringify({ format: 'bruv-card', version: 1, card: { title: 'T', ...cardPatch }, ...patch })
const errorOf = (text: string): CardFileError | null => {
  const result = parseCardDocument(text)
  return result.ok ? null : result.error
}

describe('buildCardDocument', () => {
  it('writes the file v1 writes, byte for byte', () => {
    expect(cardDocumentText(buildCardDocument(card, attachments, comments, '2027-01-02T03:04:05.000Z'))).toBe(V1_TEXT)
  })

  it('leaves out the ids and whatever else is the vault\'s own', () => {
    const document = buildCardDocument({ ...card, description: undefined, members: undefined }, [], comments, NOW)
    expect(document.card).toEqual({ title: 'Buy eggs', description: '', type: 'task', tags: ['food'], due_date: '2027-02-01T00:00:00Z', blocks: card.blocks, members: undefined })
    expect(Object.keys(document.comments[0]!)).toEqual(['author', 'created_at', 'updated_at', 'text'])
  })
})

describe('parseCardDocument', () => {
  it('reads back what was written', () => {
    const result = parseCardDocument(V1_TEXT)
    expect(result.ok && result.document).toEqual(buildCardDocument(card, attachments, comments, '2027-01-02T03:04:05.000Z'))
  })

  it('fills in what is optional and missing', () => {
    const result = parseCardDocument(file())
    expect(result.ok && result.document).toEqual({ format: 'bruv-card', version: 1, exported_at: '', card: { title: 'T', description: '', type: '', tags: [], due_date: null, blocks: [], members: undefined }, attachments: [], comments: [] })
  })

  it('says why a file is not a card', () => {
    expect(errorOf('{nope')).toBe('not_json')
    expect(errorOf('[1]')).toBe('not_json')
    expect(errorOf('{"format":"bruv-card-types"}')).toBe('wrong_format')
    expect(errorOf(file({ version: 2 }))).toBe('unsupported_version')
    expect(errorOf(file({ version: 1.5 }))).toBe('unsupported_version')
    expect(errorOf(file({ version: '1' }))).toBe('unsupported_version')
    expect(errorOf(file({ card: 'x' }))).toBe('missing_card')
    expect(errorOf(file({}, { title: 7 }))).toBe('invalid_title')
  })

  it("knows Trello's own exports, a card or a board", () => {
    expect(errorOf(JSON.stringify({ id: 'a', idBoard: 'b', idList: 'c', name: 'Card' }))).toBe('trello')
    expect(errorOf(JSON.stringify({ id: 'a', name: 'Board', lists: [], cards: [] }))).toBe('trello')
    expect(errorOf(JSON.stringify({ id: 'a', idBoard: 'b', idList: 'c', cards: [] }))).toBe('wrong_format')
    expect(errorOf(JSON.stringify({ id: 'a', format: 'other', lists: [], cards: [] }))).toBe('wrong_format')
  })

  it('refuses blocks it cannot keep whole, rather than dropping them', () => {
    expect(errorOf(file({}, { blocks: 'x' }))).toBe('invalid_blocks')
    expect(errorOf(file({}, { blocks: [{ id: 'b', type: 'hologram', value: 1 }] }))).toBe('invalid_blocks')
    expect(errorOf(file({}, { blocks: [{ type: 'text', value: 'x' }] }))).toBe('invalid_blocks')
    expect(errorOf(file({}, { blocks: [{ id: 'b', type: 'text', key: 3 }] }))).toBe('invalid_blocks')
    expect(errorOf(file({}, { blocks: [{ id: 'b', type: 'text', meta: 'm' }] }))).toBe('invalid_blocks')
  })

  it('gives a block with no label an empty one', () => {
    const result = parseCardDocument(file({}, { blocks: [{ id: 'b', type: 'text', value: 'x', key: '', meta: null }] }))
    expect(result.ok && result.document.card.blocks).toEqual([{ id: 'b', type: 'text', label: '', value: 'x' }])
  })

  it('leaves out attachments, comments and tags that make no sense', () => {
    const result = parseCardDocument(
      file(
        { attachments: [{ name: 'a.txt', mime: 'text/plain', size: 1, data: 'YQ==' }, { name: 'b.txt' }, 'x'], comments: [{ author: 'A', created_at: NOW, text: 'hi' }, { text: 'no author' }] },
        { tags: ['a', 3, 'b'], members: ['m', null] },
      ),
    )
    expect(result.ok && result.document.attachments).toEqual([{ name: 'a.txt', mime: 'text/plain', size: 1, data: 'YQ==' }])
    expect(result.ok && result.document.comments).toEqual([{ author: 'A', created_at: NOW, text: 'hi' }])
    expect(result.ok && result.document.card.tags).toEqual(['a', 'b'])
    expect(result.ok && result.document.card.members).toEqual(['m'])
  })
})

describe('dueDateEdit', () => {
  it('makes a bare day that day\'s first moment, and keeps a timestamp', () => {
    expect(dueDateEdit('2027-02-01')).toBe('2027-02-01T00:00:00Z')
    expect(dueDateEdit('2027-02-01T09:30:00+02:00')).toBe('2027-02-01T09:30:00+02:00')
    expect(dueDateEdit('2027-02-01T09:30:00.000Z')).toBe('2027-02-01T09:30:00.000Z')
  })

  it('is null for what is not a date', () => {
    expect([null, '', 'soon', '2027-02-01T09:30', '2027-13-45T00:00:00Z'].map(dueDateEdit)).toEqual([null, null, null, null, null])
  })
})
