import { expect, it } from 'vitest'
import { normalizeHex } from './color'
import { DEFAULT_PICK, PALETTE } from './palette'

const swatches = PALETTE.flatMap((row) => row.shades)

it('is twelve rows of eight shades, greys first', () => {
  expect(PALETTE.map((row) => row.id)).toEqual(['grey', 'red', 'orange', 'amber', 'lime', 'green', 'teal', 'cyan', 'blue', 'indigo', 'purple', 'pink'])
  expect(PALETTE.map((row) => row.shades.length)).toEqual(Array(12).fill(8))
})

it('holds only canonical colours, each once, black and white among them', () => {
  expect(swatches.filter((color) => normalizeHex(color) !== color)).toEqual([])
  expect(new Set(swatches).size).toBe(96)
  expect(swatches).toContain('#000000')
  expect(swatches).toContain('#ffffff')
})

it('starts the picker on one of its own swatches', () => {
  expect(swatches).toContain(DEFAULT_PICK)
})
