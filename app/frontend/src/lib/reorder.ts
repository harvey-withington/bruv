// The arithmetic of a drag-and-drop reorder, on lists keyed by stable ids
// (never by index), so it can be tested without a component.

export interface Identified {
  id: string
}

/** Drop after the last item. */
export const DROP_END = '__end__'
export type DropTarget = string | typeof DROP_END

function positions<T extends Identified>(items: readonly T[], draggedId: string, dropBeforeId: DropTarget) {
  const from = items.findIndex((item) => item.id === draggedId)
  const to = dropBeforeId === DROP_END ? items.length : items.findIndex((item) => item.id === dropBeforeId)
  return { from, to }
}

/**
 * Whether dropping here would change the list. A drop onto the dragged
 * item, or into the gap right after it, moves nothing, so the UI shows no
 * insertion line there.
 */
export function wouldReorder<T extends Identified>(items: readonly T[], draggedId: string, dropBeforeId: DropTarget): boolean {
  const { from, to } = positions(items, draggedId, dropBeforeId)
  return from >= 0 && to >= 0 && from !== to && from !== to - 1
}

/** The list after the move; the same array when nothing would change. */
export function reorder<T extends Identified>(items: readonly T[], draggedId: string, dropBeforeId: DropTarget): readonly T[] {
  if (!wouldReorder(items, draggedId, dropBeforeId)) return items
  const { from, to } = positions(items, draggedId, dropBeforeId)
  const next = [...items]
  const [moved] = next.splice(from, 1)
  next.splice(to > from ? to - 1 : to, 0, moved!)
  return next
}

/** The position the dragged item ends up at, for a move the server performs. */
export function dropIndex<T extends Identified>(items: readonly T[], draggedId: string, dropBeforeId: DropTarget): number {
  const { from, to } = positions(items, draggedId, dropBeforeId)
  if (to < 0) return items.length
  return from >= 0 && to > from ? to - 1 : to
}
