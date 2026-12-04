// Shared DOM behaviours, as Svelte actions. Check here before writing a
// listener in a component.

const FOCUSABLE =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'

/** Focuses the element when it mounts; selectAll also selects its text. */
export function focusOnMount(node: HTMLElement, selectAll = false) {
  node.focus()
  if (selectAll && (node instanceof HTMLInputElement || node instanceof HTMLTextAreaElement)) node.select()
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
 * Keeps Tab inside the element, focuses it on mount, and on unmount gives
 * focus back to whatever had it before: what a dialog needs.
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
    if (node.isConnected && !node.contains(document.activeElement)) node.focus()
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
