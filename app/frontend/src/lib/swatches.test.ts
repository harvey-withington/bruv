import { expect, it } from 'vitest'
import { parseHex } from './color'
import { DEFAULT_TYPE_COLOR, TAG_COLORS, TYPE_COLORS } from './swatches'

it.each([
  ['types', TYPE_COLORS],
  ['tags', TAG_COLORS],
])('offers a dozen distinct, well-formed colours for %s', (_what, colors) => {
  expect(colors).toHaveLength(12)
  expect(new Set(colors).size).toBe(12)
  expect(colors.filter((color) => parseHex(color) === null)).toEqual([])
})

it('starts a type on one of its colours', () => {
  expect(TYPE_COLORS).toContain(DEFAULT_TYPE_COLOR)
})
