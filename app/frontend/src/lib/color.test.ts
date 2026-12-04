import { expect, it } from 'vitest'
import { isLight, normalizeHex, parseHex } from './color'

const hex = (r: string, g: string, b: string) => `#${r}${g}${b}`

it('reads short and long hex colours, and nothing else', () => {
  expect(parseHex(hex('f', '0', '8'))).toEqual([255, 0, 136])
  expect(parseHex(hex('10', '20', '30'))).toEqual([16, 32, 48])
  expect(parseHex('tomato')).toBeNull()
  expect(parseHex('#12')).toBeNull()
})

it('calls yellow and white light, and blue, red and black dark', () => {
  expect([hex('ff', 'd6', '00'), hex('ff', 'ff', 'ff'), hex('a3', 'e6', '35')].map(isLight)).toEqual([true, true, true])
  expect([hex('25', '63', 'eb'), hex('dc', '26', '26'), hex('00', '00', '00')].map(isLight)).toEqual([false, false, false])
})

it('treats a missing or unreadable colour as dark', () => {
  expect([isLight(undefined), isLight(''), isLight('tomato')]).toEqual([false, false, false])
})

it('normalizes six hex digits, with or without the hash, and nothing else', () => {
  expect(normalizeHex('3B82F6')).toBe('#3b82f6')
  expect(normalizeHex(' #3b82F6 ')).toBe('#3b82f6')
  expect([normalizeHex('#fff'), normalizeHex('#3b82f6ff'), normalizeHex('tomato'), normalizeHex('')]).toEqual([null, null, null, null])
})
