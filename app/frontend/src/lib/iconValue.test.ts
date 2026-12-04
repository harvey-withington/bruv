import { describe, expect, it } from 'vitest'
import { ICON_CATEGORIES, ICON_MAP } from './icons'
import { isImageIcon, parseIconValue, withIconColor } from './iconValue'

describe('parseIconValue', () => {
  it('reads a plain name', () => {
    expect(parseIconValue('rocket')).toEqual({ color: null, inner: 'rocket' })
  })
  it('reads a coloured name', () => {
    expect(parseIconValue('c:#ff0000:rocket')).toEqual({ color: '#ff0000', inner: 'rocket' })
  })
  it('reads a coloured image, whose data: URL holds colons of its own', () => {
    expect(parseIconValue('c:#00ff00:data:image/png;base64,AAA')).toEqual({ color: '#00ff00', inner: 'data:image/png;base64,AAA' })
  })
  it('treats a malformed colour prefix as the icon itself', () => {
    expect(parseIconValue('c:')).toEqual({ color: null, inner: 'c:' })
  })
})

describe('withIconColor', () => {
  it('round-trips through parseIconValue', () => {
    expect(parseIconValue(withIconColor('star', '#123456'))).toEqual({ color: '#123456', inner: 'star' })
    expect(withIconColor('star', null)).toBe('star')
    expect(withIconColor('', '#123456')).toBe('')
  })
})

describe('isImageIcon', () => {
  it('tells an uploaded image from a name', () => {
    expect(isImageIcon('data:image/png;base64,AAA')).toBe(true)
    expect(isImageIcon('rocket')).toBe(false)
  })
})

describe('the icon registry', () => {
  it('lists only icons that exist in its categories', () => {
    const unknown = Object.values(ICON_CATEGORIES).flat().filter((name) => !(name in ICON_MAP))
    expect(unknown).toEqual([])
  })
})
