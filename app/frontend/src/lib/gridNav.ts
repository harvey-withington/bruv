// Arrow keys through cells laid out in rows, by where the cells are on
// screen and not by a column count: the rows may wrap, differ in length,
// and belong to different groups (the icon picker's categories).

export interface CellBox {
  left: number
  top: number
  width: number
  height: number
}

export type ArrowKey = 'ArrowLeft' | 'ArrowRight' | 'ArrowUp' | 'ArrowDown'

export function isArrowKey(key: string): key is ArrowKey {
  return key === 'ArrowLeft' || key === 'ArrowRight' || key === 'ArrowUp' || key === 'ArrowDown'
}

/** Tops closer than this are the same row. */
const SAME_ROW = 1

/**
 * The cell an arrow key moves to from cell `from`; `boxes` are in reading
 * order. Left and right step through reading order and stop at the ends.
 * Up and down go to the nearest row that way, to the cell most nearly in
 * line. Down from the last row goes to the last cell; up from the first
 * row answers 'above', for the caller to leave the grid.
 */
export function nextCell(boxes: readonly CellBox[], from: number, key: ArrowKey): number | 'above' {
  const here = boxes[from]
  if (!here) return from
  if (key === 'ArrowLeft') return Math.max(0, from - 1)
  if (key === 'ArrowRight') return Math.min(boxes.length - 1, from + 1)

  const down = key === 'ArrowDown'
  const beyond = boxes.map((box, index) => ({ box, index })).filter(({ box }) => (down ? box.top > here.top + SAME_ROW : box.top < here.top - SAME_ROW))
  if (beyond.length === 0) return down ? boxes.length - 1 : 'above'

  const rowTop = beyond.reduce((nearest, { box }) => (down ? Math.min(nearest, box.top) : Math.max(nearest, box.top)), down ? Infinity : -Infinity)
  const centre = (box: CellBox) => box.left + box.width / 2
  const row = beyond.filter(({ box }) => Math.abs(box.top - rowTop) <= SAME_ROW)
  return row.reduce((best, cell) => (Math.abs(centre(cell.box) - centre(here)) < Math.abs(centre(best.box) - centre(here)) ? cell : best)).index
}
