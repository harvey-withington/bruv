import { describe, expect, it } from 'vitest'
import { collectAttachmentRefs, formatAttachmentRef, parseAttachmentRef, rehomeAttachmentRefs } from './attachmentRefs'

describe('parseAttachmentRef', () => {
  it('reads a reference and writes it back', () => {
    const ref = parseAttachmentRef('attachment:c1/att-1')
    expect(ref).toEqual({ cardId: 'c1', attachmentId: 'att-1' })
    expect(formatAttachmentRef(ref!)).toBe('attachment:c1/att-1')
  })

  it('is null for anything that is not one', () => {
    expect(['https://a.example/x.png', 'att-1', '', null, undefined, 'attachment:c1', 'attachment:/att-1', 'attachment:c1/'].map(parseAttachmentRef)).toEqual(Array(8).fill(null))
  })
})

describe('collectAttachmentRefs', () => {
  it('finds references however deep, and on each line of a joined string', () => {
    const blocks = [
      { id: 'b1', type: 'media', value: [{ id: 'm1', url: 'attachment:c1/a' }, { id: 'm2', url: 'https://a.example' }] },
      { id: 'b2', type: 'slide_deck', value: { slides: [{ values: { images: 'attachment:c1/b\nattachment:c2/c' } }] } },
    ]
    expect(collectAttachmentRefs(blocks).map((ref) => ref.attachmentId)).toEqual(['a', 'b', 'c'])
  })
})

describe('rehomeAttachmentRefs', () => {
  const copies = new Map([['a', 'a2'], ['b', 'b2']])

  it('points copied attachments at the new card and leaves the rest alone', () => {
    const value = [{ url: 'attachment:c1/a' }, { url: 'attachment:c1/gone' }, { url: 'https://a.example' }, 'attachment:c1/b\nattachment:c9/x', 7, null]
    expect(rehomeAttachmentRefs(value, copies, 'new')).toEqual([{ url: 'attachment:new/a2' }, { url: 'attachment:c1/gone' }, { url: 'https://a.example' }, 'attachment:new/b2\nattachment:c9/x', 7, null])
  })

  it('moves a slide linked to the source card, and no other card', () => {
    const value = { slides: [{ cardId: 'c1', values: { image: 'attachment:c1/a' } }, { cardId: 'other', values: {} }] }
    expect(rehomeAttachmentRefs(value, copies, 'new')).toEqual({ slides: [{ cardId: 'new', values: { image: 'attachment:new/a2' } }, { cardId: 'other', values: {} }] })
  })

  it('returns the very value when nothing was copied, and never changes its input', () => {
    const value = [{ url: 'attachment:c1/a' }]
    expect(rehomeAttachmentRefs(value, new Map(), 'new')).toBe(value)
    rehomeAttachmentRefs(value, copies, 'new')
    expect(value).toEqual([{ url: 'attachment:c1/a' }])
  })
})
