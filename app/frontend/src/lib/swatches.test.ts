import { expect, it } from 'vitest'
import { parseHex } from './color'
import { DEFAULT_TYPE_COLOR, TYPE_COLORS } from './swatches'

it('offers a dozen distinct, well-formed colours', () => {
  expect(TYPE_COLORS).toHaveLength(12)
  expect(new Set(TYPE_COLORS).size).toBe(12)
  expect(TYPE_COLORS.filter((color) => parseHex(color) === null)).toEqual([])
  expect(TYPE_COLORS).toContain(DEFAULT_TYPE_COLOR)
})
