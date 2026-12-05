// Drag and drop on pointer events, so one implementation serves mouse,
// touch and pen (the HTML5 drag API never fires on touch). Whatever is
// draggable is dragged by itself, with one exception: a row whose body is
// somewhere to type or click (a block, a checklist item, an option) names
// a `handle`, and only a press on that starts the drag.
//
//   <li use:draggable={{ kind: 'card', id: card.id, zone: category.id }}>
//   <li use:draggable={{ kind: 'item', id: item.id, handle: '.grip' }}>
//   <ul use:dropZone={{ id: category.id, accepts, ondrop }}>
//
// A mouse drag starts after a few pixels of movement. A touch drag starts
// after a short hold, so a swipe still scrolls. While dragging, `drag.item`
// and `drag.target` say what is held and where it would land, for the
// insertion line; Escape cancels; Ctrl (or Cmd) makes it a copy.
import { pushLayer, type LayerHandle } from './layers'
import { DROP_END, type DropTarget as Before } from './reorder'

export interface DragItem {
  kind: string
  id: string
  /** The zone the item was picked up from. */
  zone?: string
}

export interface DragTarget {
  zone: string
  /** The id of the item it would land before, or DROP_END. */
  before: Before
}

export interface DraggableParams extends DragItem {
  disabled?: boolean
  /** Selector of the only part that starts a drag; without it the whole element does. */
  handle?: string
  /** Selector of the part that follows the pointer; without it the whole element does. */
  ghost?: string
}

export interface DropZoneParams {
  id: string
  accepts: (item: DragItem) => boolean
  /** The direction the zone's items run in (default 'y'). */
  axis?: 'x' | 'y'
  ondrop: (item: DragItem, before: Before, copy: boolean) => void
}

class DragState {
  item = $state<DragItem | null>(null)
  target = $state<DragTarget | null>(null)
  copy = $state(false)
}

/** What is being dragged and where it would land; null when nothing is. */
export const drag = new DragState()

export const MOUSE_SLOP_PX = 5
export const TOUCH_HOLD_MS = 350
export const TOUCH_SLOP_PX = 10
const SCROLL_EDGE_PX = 48
const SCROLL_STEP_PX = 14

const zones = new Map<Element, DropZoneParams>()

export interface Box {
  id: string
  start: number
  size: number
}

/** The item a pointer at `at` would land before: the first whose middle is past it. */
export function insertionBefore(boxes: readonly Box[], at: number): Before {
  for (const box of boxes) {
    if (at < box.start + box.size / 2) return box.id
  }
  return DROP_END
}

function findTarget(item: DragItem, x: number, y: number): DragTarget | null {
  for (let el = document.elementFromPoint(x, y); el; el = el.parentElement) {
    const zone = zones.get(el)
    if (!zone || !zone.accepts(item)) continue
    const horizontal = zone.axis === 'x'
    const boxes: Box[] = []
    for (const child of el.querySelectorAll<HTMLElement>(`[data-drag-kind="${item.kind}"]`)) {
      if (child.closest('[data-drop-zone]') !== el) continue
      const rect = child.getBoundingClientRect()
      boxes.push({ id: child.dataset.dragId ?? '', start: horizontal ? rect.left : rect.top, size: horizontal ? rect.width : rect.height })
    }
    return { zone: zone.id, before: insertionBefore(boxes, horizontal ? x : y) }
  }
  return null
}

interface Session {
  node: HTMLElement
  item: DragItem
  pointerId: number
  ghost: HTMLElement
  offsetX: number
  offsetY: number
  x: number
  y: number
  layer: LayerHandle
  frame: number
}

let session: Session | null = null

function scrollableAncestors(el: Element | null): HTMLElement[] {
  const found: HTMLElement[] = []
  for (let node = el; node instanceof HTMLElement; node = node.parentElement) {
    const style = getComputedStyle(node)
    if (/(auto|scroll)/.test(style.overflowX + style.overflowY)) found.push(node)
  }
  return found
}

// Scrolls whatever is under the pointer when it nears an edge, so a drag
// can reach a category that is off screen.
function autoScroll(): void {
  if (!session) return
  const { x, y } = session
  for (const el of scrollableAncestors(document.elementFromPoint(x, y))) {
    const rect = el.getBoundingClientRect()
    if (y < rect.top + SCROLL_EDGE_PX) el.scrollTop -= SCROLL_STEP_PX
    else if (y > rect.bottom - SCROLL_EDGE_PX) el.scrollTop += SCROLL_STEP_PX
    if (x < rect.left + SCROLL_EDGE_PX) el.scrollLeft -= SCROLL_STEP_PX
    else if (x > rect.right - SCROLL_EDGE_PX) el.scrollLeft += SCROLL_STEP_PX
  }
  drag.target = findTarget(session.item, x, y)
  session.frame = requestAnimationFrame(autoScroll)
}

function begin(node: HTMLElement, item: DragItem, event: PointerEvent, ghostPart?: string): void {
  const shown = (ghostPart && node.querySelector<HTMLElement>(ghostPart)) || node
  const rect = shown.getBoundingClientRect()
  const ghost = shown.cloneNode(true) as HTMLElement
  ghost.removeAttribute('data-drag-id')
  ghost.setAttribute('aria-hidden', 'true')
  ghost.classList.add('drag-ghost')
  Object.assign(ghost.style, { position: 'fixed', left: '0', top: '0', width: `${rect.width}px`, height: `${rect.height}px`, margin: '0', pointerEvents: 'none', zIndex: '9999' })
  document.body.appendChild(ghost)
  node.dataset.dragging = 'true'
  // Text the press began to select before the drag was told apart from a
  // click goes; while it lasts nothing selects (app.css).
  window.getSelection()?.removeAllRanges()
  document.body.dataset.dragging = item.kind

  session = {
    node,
    item,
    pointerId: event.pointerId,
    ghost,
    offsetX: Math.min(Math.max(event.clientX - rect.left, 0), rect.width),
    offsetY: Math.min(Math.max(event.clientY - rect.top, 0), rect.height),
    x: event.clientX,
    y: event.clientY,
    layer: pushLayer({ onEscape: () => finish(false), onEnter: () => {} }),
    frame: requestAnimationFrame(autoScroll),
  }
  drag.item = item
  move(event)
}

function move(event: PointerEvent): void {
  if (!session || event.pointerId !== session.pointerId) return
  session.x = event.clientX
  session.y = event.clientY
  session.ghost.style.transform = `translate(${event.clientX - session.offsetX}px, ${event.clientY - session.offsetY}px)`
  drag.copy = event.ctrlKey || event.metaKey
  drag.target = findTarget(session.item, event.clientX, event.clientY)
}

function finish(drop: boolean): void {
  if (!session) return
  const { item, node, ghost, layer, frame } = session
  const target = drag.target
  const copy = drag.copy
  session = null
  cancelAnimationFrame(frame)
  layer.remove()
  ghost.remove()
  delete node.dataset.dragging
  delete document.body.dataset.dragging
  drag.item = null
  drag.target = null
  drag.copy = false
  if (!drop || !target) return
  for (const zone of zones.values()) {
    if (zone.id === target.zone) {
      zone.ondrop(item, target.before, copy)
      return
    }
  }
}

// The click that ends a drag belongs to the drag, not to what it lands on.
function swallowNextClick(): void {
  const swallow = (event: MouseEvent) => {
    event.stopPropagation()
    event.preventDefault()
  }
  window.addEventListener('click', swallow, { capture: true, once: true })
  setTimeout(() => window.removeEventListener('click', swallow, true), 0)
}

const EDITABLE = 'input, textarea, select, [contenteditable=""], [contenteditable="true"]'

/** Action: makes the element draggable as `params` describes. */
export function draggable(node: HTMLElement, params: DraggableParams) {
  let current = params
  let armed: { pointerId: number; x: number; y: number; touch: boolean; hold: ReturnType<typeof setTimeout> | null } | null = null

  function sync(): void {
    node.dataset.dragKind = current.kind
    node.dataset.dragId = current.id
    if (current.handle) node.dataset.dragByHandle = 'true'
    else delete node.dataset.dragByHandle
  }

  function disarm(): void {
    if (armed?.hold) clearTimeout(armed.hold)
    armed = null
    window.removeEventListener('pointermove', onMove, true)
    window.removeEventListener('pointerup', onUp, true)
    window.removeEventListener('pointercancel', onCancel, true)
    window.removeEventListener('touchmove', blockScroll, true)
    window.removeEventListener('contextmenu', blockMenu, true)
  }

  function start(event: PointerEvent): void {
    begin(node, { kind: current.kind, id: current.id, zone: current.zone }, event, current.ghost)
  }

  function onDown(event: PointerEvent): void {
    if (current.disabled || session || armed) return
    if (event.pointerType === 'mouse' && event.button !== 0) return
    if (!(event.target instanceof Element) || event.target.closest(EDITABLE)) return
    // A nested draggable (a card inside a category) takes the press itself.
    if (event.target.closest('[data-drag-id]') !== node) return
    if (current.handle && !event.target.closest(current.handle)) return
    // A handle is for nothing but dragging, so a touch on it need not wait
    // to be told apart from a scroll.
    const touch = event.pointerType !== 'mouse' && !current.handle
    armed = { pointerId: event.pointerId, x: event.clientX, y: event.clientY, touch, hold: null }
    if (touch) armed.hold = setTimeout(() => armed && start(event), TOUCH_HOLD_MS)
    window.addEventListener('pointermove', onMove, true)
    window.addEventListener('pointerup', onUp, true)
    window.addEventListener('pointercancel', onCancel, true)
    window.addEventListener('touchmove', blockScroll, { capture: true, passive: false })
    window.addEventListener('contextmenu', blockMenu, true)
  }

  function onMove(event: PointerEvent): void {
    if (!armed || event.pointerId !== armed.pointerId) return
    if (session) {
      move(event)
      return
    }
    const distance = Math.hypot(event.clientX - armed.x, event.clientY - armed.y)
    if (armed.touch) {
      if (distance > TOUCH_SLOP_PX) disarm() // a swipe: let it scroll
    } else if (distance > MOUSE_SLOP_PX) {
      start(event)
    }
  }

  function onUp(event: PointerEvent): void {
    if (!armed || event.pointerId !== armed.pointerId) return
    const dragging = session !== null
    disarm()
    if (dragging) {
      swallowNextClick()
      finish(true)
    }
  }

  function onCancel(event: PointerEvent): void {
    if (!armed || event.pointerId !== armed.pointerId) return
    disarm()
    finish(false)
  }

  function blockScroll(event: TouchEvent): void {
    if (session) event.preventDefault()
  }

  function blockMenu(event: Event): void {
    if (armed?.touch) event.preventDefault()
  }

  sync()
  node.addEventListener('pointerdown', onDown)
  return {
    update(next: DraggableParams) {
      current = next
      sync()
    },
    destroy() {
      node.removeEventListener('pointerdown', onDown)
      if (session?.node === node) finish(false)
      disarm()
    },
  }
}

/** Action: makes the element somewhere draggables can be dropped. */
export function dropZone(node: HTMLElement, params: DropZoneParams) {
  node.dataset.dropZone = params.id
  zones.set(node, params)
  return {
    update(next: DropZoneParams) {
      node.dataset.dropZone = next.id
      zones.set(node, next)
    },
    destroy() {
      zones.delete(node)
    },
  }
}
