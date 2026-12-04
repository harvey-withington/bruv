import { describe, expect, it } from 'vitest'
import { asChecklist, asList, asMedia, asNumber, asStrings, asSurvey, asText, asUrlValue, maxStars, metaFlag, metaNumber, metaOptions, metaOrientation, metaText, newId, urlValue } from './values'

describe('readers take whatever is in the vault', () => {
  it('reads a checklist, giving an item without an id one that holds still', () => {
    expect(asChecklist([{ id: 'ck-a', text: 'a', done: true }, { text: 'b' }, 'junk', null])).toEqual([
      { id: 'ck-a', text: 'a', done: true },
      { id: 'ck-1', text: 'b', done: false },
    ])
    expect(asChecklist('nope')).toEqual([])
  })

  it('reads a list and drops what is not an item', () => {
    expect(asList([{ id: 'li-1', text: 'a' }, 7])).toEqual([{ id: 'li-1', text: 'a' }])
  })

  it('reads media, leaving out items with no address', () => {
    expect(asMedia([{ id: 'm1', url: 'https://a/b.png', caption: '', mime: 'image' }, { id: 'm2' }])).toEqual([{ id: 'm1', url: 'https://a/b.png', caption: undefined, mime: 'image' }])
  })

  it('reads a link as an object or as the bare string older versions wrote', () => {
    expect(asUrlValue('https://a')).toEqual({ url: 'https://a' })
    expect(asUrlValue({ url: 'https://a', caption: 'A' })).toEqual({ url: 'https://a', caption: 'A' })
    expect(asUrlValue({ caption: 3 })).toEqual({ url: '', caption: undefined })
    expect(asUrlValue(null)).toEqual({ url: '' })
  })

  it('stores a link without an empty caption', () => {
    expect(urlValue('https://a')).toEqual({ url: 'https://a' })
    expect(urlValue('https://a', 'A')).toEqual({ url: 'https://a', caption: 'A' })
  })

  it('reads text, numbers and string lists', () => {
    expect([asText('a'), asText(4), asText(null)]).toEqual(['a', '4', ''])
    expect([asNumber(3), asNumber('4.5'), asNumber('x'), asNumber(null)]).toEqual([3, 4.5, 0, 0])
    expect([asStrings(['a', 1, 'b']), asStrings('a'), asStrings(''), asStrings(null)]).toEqual([['a', 'b'], ['a'], [], []])
  })

  it('reads survey questions, defaulting an unknown kind to text', () => {
    expect(asSurvey([{ id: 'sq-1', prompt: 'How?', type: 'choice', options: ['a', 'b'], multi: true, answer: ['a'] }, { id: 'sq-2', type: 'odd', answer: {} }])).toEqual([
      { id: 'sq-1', prompt: 'How?', type: 'choice', options: ['a', 'b'], multi: true, answer: ['a'] },
      { id: 'sq-2', prompt: '', type: 'text' },
    ])
  })
})

describe('settings', () => {
  const meta = { options: ['a', 'b'], suffix: 'kg', max: 7, multi: true, orientation: 'horizontal' }

  it('reads each kind of setting', () => {
    expect(metaOptions(meta)).toEqual(['a', 'b'])
    expect(metaText(meta, 'suffix')).toBe('kg')
    expect(metaNumber(meta, 'max')).toBe(7)
    expect(metaFlag(meta, 'multi')).toBe(true)
    expect(metaOrientation(meta)).toBe('horizontal')
  })

  it('falls back when a setting is missing', () => {
    expect([metaOptions(undefined), metaText({}, 'suffix'), metaNumber({}, 'max'), metaFlag({}, 'multi'), metaOrientation({})]).toEqual([[], '', undefined, false, 'vertical'])
  })

  it('keeps a rating between one and ten stars', () => {
    expect([maxStars(undefined), maxStars(0), maxStars(3), maxStars(40)]).toEqual([5, 1, 3, 10])
  })
})

it('makes ids of a prefix and eight hex digits', () => {
  expect(newId('blk')).toMatch(/^blk-[0-9a-f]{8}$/)
  expect(newId('blk')).not.toBe(newId('blk'))
})
