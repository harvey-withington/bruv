import { expect, it } from 'vitest'
import { isArrowKey, nextCell, type CellBox } from './gridNav'

const SIZE = 36
const cell = (column: number, top: number): CellBox => ({ left: column * 40, top, width: SIZE, height: SIZE })

// Two groups, as the icon picker lays them out: a full row of four and a
// short row of two, a heading's gap, then a row of three.
//
//   0 1 2 3
//   4 5
//
//   6 7 8
const boxes = [cell(0, 0), cell(1, 0), cell(2, 0), cell(3, 0), cell(0, 40), cell(1, 40), cell(0, 120), cell(1, 120), cell(2, 120)]

it('knows an arrow key', () => {
  expect(['ArrowUp', 'ArrowLeft', 'Enter', 'a'].map(isArrowKey)).toEqual([true, true, false, false])
})

it('steps left and right in reading order, across rows, stopping at the ends', () => {
  expect(nextCell(boxes, 1, 'ArrowRight')).toBe(2)
  expect(nextCell(boxes, 3, 'ArrowRight')).toBe(4)
  expect(nextCell(boxes, 6, 'ArrowLeft')).toBe(5)
  expect(nextCell(boxes, 0, 'ArrowLeft')).toBe(0)
  expect(nextCell(boxes, 8, 'ArrowRight')).toBe(8)
})

it('goes down to the cell below, across a group boundary', () => {
  expect(nextCell(boxes, 1, 'ArrowDown')).toBe(5)
  expect(nextCell(boxes, 5, 'ArrowDown')).toBe(7)
})

it('goes to the nearest cell when the row that way is shorter', () => {
  expect(nextCell(boxes, 3, 'ArrowDown')).toBe(5)
  expect(nextCell(boxes, 8, 'ArrowUp')).toBe(5)
})

it('goes up to the cell above', () => {
  expect(nextCell(boxes, 7, 'ArrowUp')).toBe(5)
  expect(nextCell(boxes, 4, 'ArrowUp')).toBe(0)
})

it('leaves upward from the first row, and stops on the last cell going down', () => {
  expect(nextCell(boxes, 2, 'ArrowUp')).toBe('above')
  expect(nextCell(boxes, 6, 'ArrowDown')).toBe(8)
})

it('stays put for a cell that is not there', () => {
  expect(nextCell(boxes, 20, 'ArrowDown')).toBe(20)
  expect(nextCell([], 0, 'ArrowRight')).toBe(0)
})
