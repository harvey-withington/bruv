// Shared DOM behaviours, as Svelte actions. Check here before writing a
// listener in a component.
import { isArrowKey, nextCell } from './gridNav'

const FOCUSABLE =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'

/** Focuses the element when it mounts; selectAll also selects its text. */
export function focusOnMount(node: HTMLElement, selectAll = false) {
  node.focus()
  if (selectAll && (node instanceof HTMLInputElement || node instanceof HTMLTextAreaElement)) node.select()
}

/**
 * Scrolls the element into view when the flag is (or becomes) true: a thing
 * just added at the end of a long list, which would otherwise arrive out of
 * sight. Waits a frame so whatever opens with it is laid out first.
 */
export function revealWhen(node: HTMLElement, on: boolean) {
  function reveal(now: boolean) {
    if (now) requestAnimationFrame(() => node.scrollIntoView({ behavior: 'smooth', block: 'nearest' }))
  }
  reveal(on)
  return { update: reveal }
}

export interface FileDropParams {
  /** Files dropped from outside the app (a drag within the app is left alone). */
  onfiles: (files: File[]) => void
  /** Whether files are being held over the element, to show where they will land. */
  onover?: (over: boolean) => void
}

/** Takes files dropped on the element from the desktop or a file manager. */
export function fileDrop(node: HTMLElement, params: FileDropParams) {
  let current = params
  function onDragOver(event: DragEvent) {
    if (!event.dataTransfer?.types.includes('Files')) return
    event.preventDefault()
    current.onover?.(true)
  }
  function onDragLeave(event: DragEvent) {
    if (event.relatedTarget instanceof Node && node.contains(event.relatedTarget)) return
    current.onover?.(false)
  }
  function onDrop(event: DragEvent) {
    current.onover?.(false)
    const files = [...(event.dataTransfer?.files ?? [])]
    if (files.length === 0) return
    event.preventDefault()
    current.onfiles(files)
  }
  node.addEventListener('dragover', onDragOver)
  node.addEventListener('dragleave', onDragLeave)
  node.addEventListener('drop', onDrop)
  return {
    update(next: FileDropParams) {
      current = next
    },
    destroy() {
      node.removeEventListener('dragover', onDragOver)
      node.removeEventListener('dragleave', onDragLeave)
      node.removeEventListener('drop', onDrop)
    },
  }
}

/** Moves the element to <body>, out of any parent's stacking or clipping. */
export function portal(node: HTMLElement) {
  document.body.appendChild(node)
  return {
    destroy() {
      node.remove()
    },
  }
}

/**
 * Keeps Tab inside the element, focuses it on mount (or the field inside
 * it marked `data-autofocus`, for a dialog that is there to be typed in),
 * and on unmount gives focus back to whatever had it before: what a
 * dialog needs.
 */
export function focusTrap(node: HTMLElement) {
  const before = document.activeElement
  const focusable = () => [...node.querySelectorAll<HTMLElement>(FOCUSABLE)]

  function onKeydown(event: KeyboardEvent) {
    if (event.key !== 'Tab') return
    const items = focusable()
    const first = items[0]
    const last = items[items.length - 1]
    if (!first || !last) {
      event.preventDefault()
      return
    }
    if (event.shiftKey && (document.activeElement === first || document.activeElement === node)) {
      event.preventDefault()
      last.focus()
    } else if (!event.shiftKey && document.activeElement === last) {
      event.preventDefault()
      first.focus()
    }
  }

  node.addEventListener('keydown', onKeydown)
  // After the current tick: a parent's portal action may still move the
  // node, and moving a focused element drops its focus.
  queueMicrotask(() => {
    if (node.isConnected && !node.contains(document.activeElement)) (node.querySelector<HTMLElement>('[data-autofocus]') ?? node).focus()
  })
  return {
    destroy() {
      node.removeEventListener('keydown', onKeydown)
      if (before instanceof HTMLElement && before.isConnected) before.focus()
    },
  }
}

export interface ClickOutsideParams {
  onOutside: (event: PointerEvent) => void
  /** Elements that count as inside: the button that opens the popover. */
  exclude?: (HTMLElement | null | undefined)[]
}

/** Calls onOutside for a press that lands outside the element. */
export function clickOutside(node: HTMLElement, params: ClickOutsideParams) {
  let current = params
  function onPointerDown(event: PointerEvent) {
    const target = event.target
    if (!(target instanceof Node) || node.contains(target)) return
    if (current.exclude?.some((element) => element?.contains(target))) return
    current.onOutside(event)
  }
  document.addEventListener('pointerdown', onPointerDown, true)
  return {
    update(next: ClickOutsideParams) {
      current = next
    },
    destroy() {
      document.removeEventListener('pointerdown', onPointerDown, true)
    },
  }
}

/**
 * Grows a textarea with its text, up to `max` pixels, so a one-line field
 * can take a paragraph. Pass the bound value so it re-measures when the
 * text is changed from outside (cleared after an add).
 */
export function autoGrow(node: HTMLTextAreaElement, _value?: string) {
  const max = 200
  function fit() {
    node.style.height = 'auto'
    // scrollHeight leaves out the border, which a border-box height takes in.
    const border = node.offsetHeight - node.clientHeight
    node.style.height = `${Math.min(node.scrollHeight + border, max)}px`
    node.style.overflowY = node.scrollHeight > max ? 'auto' : 'hidden'
  }
  node.addEventListener('input', fit)
  fit()
  return {
    update: fit,
    destroy() {
      node.removeEventListener('input', fit)
    },
  }
}

export interface GridKeysParams {
  /** Up from the first row: where focus goes instead (the search field over the grid). */
  onabove?: () => void
}

/**
 * Arrow keys move focus between the element's `[data-cell]` descendants,
 * by where they are on screen (lib/gridNav), so it works for rows that
 * wrap and for cells in several groups. The cells' tab stop is the
 * component's business: give one cell tabindex 0 and the rest -1.
 */
export function gridKeys(node: HTMLElement, params: GridKeysParams = {}) {
  let current = params
  function onKeydown(event: KeyboardEvent) {
    if (!isArrowKey(event.key) || event.altKey || event.ctrlKey || event.metaKey) return
    const cells = [...node.querySelectorAll<HTMLElement>('[data-cell]')]
    const from = cells.findIndex((cell) => cell === event.target)
    if (from === -1) return
    event.preventDefault()
    const next = nextCell(
      cells.map((cell) => cell.getBoundingClientRect()),
      from,
      event.key,
    )
    if (next === 'above') current.onabove?.()
    else cells[next]?.focus()
  }
  node.addEventListener('keydown', onKeydown)
  return {
    update(next: GridKeysParams = {}) {
      current = next
    },
    destroy() {
      node.removeEventListener('keydown', onKeydown)
    },
  }
}

export interface AnchorParams {
  /** The element to sit under (or over, when there is no room below). */
  anchor: HTMLElement | null
  /** Take the anchor's width: a dropdown under its field. */
  matchWidth?: boolean
}

const ANCHOR_GAP = 4
const SCREEN_MARGIN = 8

/**
 * Where a box of this size goes for an anchor at `at`, in a window of this
 * size: under the anchor, else over it, else (too tall for either side, as
 * a long list is on a phone) moved up just enough to be wholly on screen,
 * over the anchor, so none of it is out of reach below the bottom edge.
 */
export function anchoredPosition(at: DOMRect, width: number, height: number, screenWidth: number, screenHeight: number): { left: number; top: number } {
  const below = at.bottom + ANCHOR_GAP
  const above = at.top - ANCHOR_GAP - height
  const lowestOnScreen = screenHeight - SCREEN_MARGIN - height
  const top = below <= lowestOnScreen ? below : above >= SCREEN_MARGIN ? above : Math.max(SCREEN_MARGIN, lowestOnScreen)
  const left = Math.max(SCREEN_MARGIN, Math.min(at.left, screenWidth - width - SCREEN_MARGIN))
  return { left, top }
}

/** Keeps a fixed-position element beside its anchor as the page scrolls and resizes. */
export function anchorTo(node: HTMLElement, params: AnchorParams) {
  let current = params
  function place() {
    const anchor = current.anchor
    if (!anchor) return
    const at = anchor.getBoundingClientRect()
    if (current.matchWidth) node.style.width = `${at.width}px`
    const { left, top } = anchoredPosition(at, node.offsetWidth, node.offsetHeight, window.innerWidth, window.innerHeight)
    node.style.left = `${left}px`
    node.style.top = `${top}px`
  }
  window.addEventListener('scroll', place, true)
  window.addEventListener('resize', place)
  place()
  return {
    update(next: AnchorParams) {
      current = next
      place()
    },
    destroy() {
      window.removeEventListener('scroll', place, true)
      window.removeEventListener('resize', place)
    },
  }
}

/** Where a press can't start moving a dialog: what it means to click. */
const PRESSABLE = 'button, input, textarea, select, a, [contenteditable], [tabindex]:not([tabindex="-1"]), [role="button"], [role="link"]'

/**
 * Action: the element can be moved by dragging its handle (the first
 * element matching `handle` inside it), as 1.0's dialogs were by their
 * title bar. A press on anything clickable in the handle stays a click.
 * Moved once, the element is pinned where it was dropped (position:
 * fixed); until then it stays wherever its layout puts it. Not on a narrow
 * screen, where a dialog is the whole of it.
 */
export function movable(node: HTMLElement, handle: string) {
  let from: { pointerId: number; dx: number; dy: number } | null = null

  function onDown(event: PointerEvent): void {
    if (event.pointerType === 'mouse' && event.button !== 0) return
    if (matchMedia('(max-width: 640px)').matches) return
    const target = event.target
    if (!(target instanceof Element) || target.closest(PRESSABLE)) return
    const bar = node.querySelector(handle)
    if (!bar?.contains(target)) return
    const rect = node.getBoundingClientRect()
    Object.assign(node.style, { position: 'fixed', left: `${rect.left}px`, top: `${rect.top}px`, margin: '0' })
    from = { pointerId: event.pointerId, dx: event.clientX - rect.left, dy: event.clientY - rect.top }
    document.body.dataset.moving = 'true'
    window.addEventListener('pointermove', onMove)
    window.addEventListener('pointerup', onUp)
    window.addEventListener('pointercancel', onUp)
    event.preventDefault()
  }

  function onMove(event: PointerEvent): void {
    if (!from || event.pointerId !== from.pointerId) return
    node.style.left = `${event.clientX - from.dx}px`
    node.style.top = `${event.clientY - from.dy}px`
  }

  function onUp(event: PointerEvent): void {
    if (!from || event.pointerId !== from.pointerId) return
    stop()
  }

  function stop(): void {
    from = null
    delete document.body.dataset.moving
    window.removeEventListener('pointermove', onMove)
    window.removeEventListener('pointerup', onUp)
    window.removeEventListener('pointercancel', onUp)
  }

  node.dataset.movable = handle
  node.addEventListener('pointerdown', onDown)
  return {
    destroy() {
      node.removeEventListener('pointerdown', onDown)
      stop()
    },
  }
}
