import { describe, expect, it } from 'vitest'
import { DROP_END } from '../reorder'
import { blockValueFor, canBind } from './bindings'
import { addSlide, asDeck, attachmentRef, duplicateSlide, embedUrl, joinMedia, moveSlide, newSlide, parseAttachmentRef, removeSlide, replaceSlide, slideLabel, splitMedia, storedSlide } from './deck'
import { POST_CARD, postSlide, slide } from './fixtures'
import { fieldValue, pictureCount, platformGlyph, postParts, slideItems, slideTemplate } from './resolve'

const block = (id: string) => POST_CARD.blocks.find((each) => each.id === id)!
const ids = (deck: { slides: { id: string }[] }) => deck.slides.map((each) => each.id)

describe('asDeck', () => {
  it('reads whatever was stored, keeping only what a slide has', () => {
    const deck = asDeck({ slides: [{ id: 'a', contentTypeId: 'quote', values: { quote: 'Hi', n: 3 }, overflow: 'scroll', durationSec: 5 }, 'junk', { values: {} }], theme: { accentColor: 'teal' }, currentIndex: 4 })
    expect(deck.slides).toEqual([
      { id: 'a', contentTypeId: 'quote', values: { quote: 'Hi' }, overflow: 'scroll', durationSec: 5 },
      { id: 'sld-1', contentTypeId: 'title', values: {} },
    ])
    expect(deck.theme).toEqual({ accentColor: 'teal' })
    expect(asDeck(null)).toEqual({ slides: [] })
    expect(asDeck({ slides: 'none' })).toEqual({ slides: [] })
  })
})

describe('changes to a deck', () => {
  const deck = { slides: [slide('a'), slide('b'), slide('c')], theme: { accentColor: 'teal' } }

  it('add, replace and remove slides by id, keeping the theme', () => {
    expect(ids(addSlide(deck, slide('d')))).toEqual(['a', 'b', 'c', 'd'])
    expect(replaceSlide(deck, slide('b', { title: 'New' })).slides[1]?.title).toBe('New')
    expect(ids(removeSlide(deck, 'b'))).toEqual(['a', 'c'])
    expect(removeSlide(deck, 'b').theme).toEqual({ accentColor: 'teal' })
  })

  it('put a copy of a slide right after it, under a new id', () => {
    const next = duplicateSlide(deck, 'a')
    expect(next.slides).toHaveLength(4)
    expect(next.slides[1]).toMatchObject({ values: { title: 'Slide a' } })
    expect(next.slides[1]?.id).not.toBe('a')
    expect(duplicateSlide(deck, 'gone')).toBe(deck)
  })

  it('move a slide to where it was dropped', () => {
    expect(ids(moveSlide(deck, 'c', 'a'))).toEqual(['c', 'a', 'b'])
    expect(ids(moveSlide(deck, 'a', DROP_END))).toEqual(['b', 'c', 'a'])
  })

  it('start a new slide as an empty title', () => {
    expect(newSlide()).toMatchObject({ contentTypeId: 'title', values: {} })
    expect(newSlide().id).toMatch(/^sld-/)
  })
})

describe('storedSlide', () => {
  it('writes nothing empty, and only the fields the kind of slide has', () => {
    expect(storedSlide(slide('a', { values: { title: '  Hello ', subtitle: ' ', quote: 'left over' }, title: ' ', notes: '', durationSec: 0, bindings: { title: 'b1' } }))).toEqual({ id: 'a', contentTypeId: 'title', values: { title: 'Hello' } })
  })

  it('keeps bindings only with the card they read from, and everything that was set', () => {
    const full = postSlide('p', { title: ' Launch ', notes: ' Wave ', durationSec: 12.7, overflow: 'scroll', thumbnail: 'data:x' })
    expect(storedSlide(full)).toEqual({ id: 'p', contentTypeId: 'post', templateId: 'auto', cardId: 'c2', values: { platform: 'twitter' }, bindings: { text: 'b-text', author: 'b-author', url: 'b-url', media: 'b-media' }, title: 'Launch', notes: 'Wave', durationSec: 12, overflow: 'scroll', thumbnail: 'data:x' })
    expect(storedSlide({ ...full, contentTypeId: 'hologram', values: { beam: 'on' } }).values).toEqual({ beam: 'on' })
  })
})

describe('slideLabel', () => {
  it('prefers the name typed, then the card’s title now, then the first thing on the slide', () => {
    expect(slideLabel(postSlide('p', { title: ' Mine ' }), 'Card')).toBe('Mine')
    expect(slideLabel(postSlide(), 'Egg on launch day')).toBe('Egg on launch day')
    expect(slideLabel(slide('a', { values: { subtitle: 'Second\nline' } }))).toBe('Second')
    // Where a post came from is never its name.
    expect(slideLabel(postSlide('p', { cardId: undefined }))).toBeNull()
    expect(slideLabel(slide('a', { contentTypeId: 'hologram' }))).toBeNull()
  })
})

describe('media values', () => {
  it('are lists, one item to a line', () => {
    expect(splitMedia(' a.jpg \r\n\n b.jpg ')).toEqual(['a.jpg', 'b.jpg'])
    expect(joinMedia(['a.jpg', ' ', 'b.jpg\nc.jpg'])).toBe('a.jpg\nb.jpg\nc.jpg')
  })

  it('name attachments, and embedded players by an allowed platform', () => {
    expect(parseAttachmentRef(attachmentRef('c1', 'a1'))).toEqual({ cardId: 'c1', attachmentId: 'a1' })
    expect(parseAttachmentRef('https://img.test/a.jpg')).toBeNull()
    expect(parseAttachmentRef('attachment:c1')).toBeNull()
    expect(embedUrl('embed://youtube/dQw4w9WgXcQ')).toBe('https://www.youtube.com/embed/dQw4w9WgXcQ?rel=0&enablejsapi=1')
    expect(embedUrl('embed://elsewhere/abc')).toBeUndefined()
    expect(embedUrl('https://youtube.com/watch?v=abc')).toBeUndefined()
  })
})

describe('bindings', () => {
  it('offer a field only the blocks that can fill it', () => {
    expect([canBind(block('b-media'), 'image'), canBind(block('b-media'), 'video'), canBind(block('b-media'), 'text')]).toEqual([true, true, false])
    expect([canBind(block('b-text'), 'longtext'), canBind(block('b-text'), 'image')]).toEqual([true, false])
  })

  it('read a block as the field shows it', () => {
    expect(blockValueFor(block('b-media'), 'image')).toBe('https://img.test/a.jpg\nhttps://img.test/b.jpg')
    expect(blockValueFor(block('b-media'), 'video')).toBe('https://img.test/a.jpg')
    expect(blockValueFor(block('b-url'), 'text')).toBe('https://x.com/egg/status/1')
    expect(blockValueFor({ id: 'n', type: 'number', label: '', value: 7 }, 'text')).toBe('7')
    expect(blockValueFor({ id: 'l', type: 'checklist', label: '', value: [{ id: '1', text: 'One', done: true }, { id: '2', text: 'Two' }] }, 'longtext')).toBe('One\nTwo')
    expect(blockValueFor({ id: 'e', type: 'text', label: '', value: null }, 'text')).toBe('')
  })
})

describe('what a slide shows', () => {
  it('takes a bound field from the card, and falls back to its own', () => {
    expect(fieldValue(postSlide(), 'text', POST_CARD)).toBe('We are live.')
    expect(fieldValue(postSlide('p', { values: { text: 'Mine' } }), 'text', undefined)).toBe('Mine')
    expect(fieldValue(postSlide('p', { bindings: { text: 'gone' }, values: { text: 'Mine' } }), 'text', POST_CARD)).toBe('Mine')
    expect(fieldValue(postSlide(), 'platform', POST_CARD)).toBe('twitter')
  })

  it('picks the template from the bound address, and lays the post out', () => {
    const shown = slideTemplate(postSlide(), POST_CARD)
    expect(shown.id).toBe('x-post')
    expect(slideTemplate(postSlide(), undefined).id).toBe('social-post')
    const parts = postParts(slideItems(postSlide('p', { values: { platform: 'twitter', handle: '@egg', date: '1 Jan' } }), shown, POST_CARD))
    expect(parts.name?.value).toBe('Good Egg')
    expect(parts.handle?.value).toBe('@egg')
    expect(parts.body.map((item) => item.value)).toEqual(['We are live.'])
    expect(parts.media.map((item) => item.type)).toEqual(['image'])
    expect(parts.footer.map((item) => item.value)).toEqual(['1 Jan'])
    expect(parts.avatar).toBeUndefined()
  })

  it('counts a gallery where the pictures are, and knows the platforms’ marks', () => {
    expect(pictureCount(postSlide(), POST_CARD)).toBe(2)
    expect(pictureCount(postSlide(), undefined)).toBe(0)
    expect(pictureCount(slide('i', { contentTypeId: 'image', values: { image: 'a.jpg\nb.jpg\nc.jpg' } }), undefined)).toBe(3)
    expect(pictureCount(undefined, undefined)).toBe(0)
    expect(platformGlyph('reddit')).toMatch(/^M12 0/)
    expect(platformGlyph('mastodon')).toBeNull()
  })
})
