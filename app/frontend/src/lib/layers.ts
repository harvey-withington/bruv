// One ordered stack of keyboard layers. Everything that opens over the
// page (a dialog, a menu, a picker, an edit in progress) pushes a layer
// while it is open, and Escape and Enter go to the topmost layer only. A
// handled key is consumed, so nothing underneath sees it: Escape closes
// one thing at a time, from the top down.
//
//   Escape          -> the top layer's onEscape
//   Enter           -> the top layer's onEnter, if it has one; otherwise
//                      left alone (the focused control handles it)
//   Ctrl/Cmd+Enter  -> the top layer's onEnter, if it has one; otherwise
//                      swallowed, so the chord never reaches a layer below
//
// A layer declines a key by returning false (or with enabled: false); the
// key then goes to the next layer down.
//
// Back is Escape (lib/back): while a layer is open, Back ends the top one.
//
// Keys pressed inside an embedded app (UNCLI's chat) are its own: it acts
// on Escape and Enter itself (lib/keys).

import { arm, installBack } from './back'
import { inEmbeddedApp } from './keys'

export interface LayerParams {
  /** Escape while this is the top layer. Return false to decline. */
  onEscape: () => void | boolean
  /** Enter, plain or with Ctrl/Cmd, while this is the top layer. Return false to decline. */
  onEnter?: (event: KeyboardEvent) => void | boolean
  /** Stop owning keys without closing (default true). */
  enabled?: boolean
}

interface Layer {
  params: LayerParams
}

const stack: Layer[] = []

function consume(event: KeyboardEvent): void {
  event.preventDefault()
  event.stopPropagation()
}

function escapes(layer: Layer): boolean {
  return layer.params.enabled !== false && layer.params.onEscape() !== false
}

/** Escape without a key: the topmost layer that takes it. */
function escapeTop(): void {
  for (let i = stack.length - 1; i >= 0; i--) {
    if (escapes(stack[i]!)) return
  }
}

function handle(layer: Layer, event: KeyboardEvent): boolean {
  const { params } = layer
  if (params.enabled === false) return false
  if (event.key === 'Escape') {
    if (!escapes(layer)) return false
    consume(event)
    return true
  }
  if (params.onEnter) {
    if (params.onEnter(event) === false) return false
    consume(event)
    return true
  }
  if (event.ctrlKey || event.metaKey) {
    consume(event)
    return true
  }
  return false
}

function onKeydown(event: KeyboardEvent): void {
  if (event.isComposing) return // choosing an IME candidate
  if (event.key !== 'Escape' && event.key !== 'Enter') return
  if (inEmbeddedApp(event)) return
  for (let i = stack.length - 1; i >= 0; i--) {
    if (handle(stack[i]!, event)) return
  }
}

export interface LayerHandle {
  update(params: LayerParams): void
  remove(): void
}

/** Pushes a layer; remove() takes it off wherever it is in the stack. */
export function pushLayer(params: LayerParams): LayerHandle {
  const entry: Layer = { params }
  if (stack.length === 0) window.addEventListener('keydown', onKeydown, true)
  stack.push(entry)
  installBack({ open: hasLayer, escape: escapeTop })
  if (params.enabled !== false) arm()
  return {
    update(next) {
      entry.params = next
      if (next.enabled !== false) arm()
    },
    remove() {
      const index = stack.indexOf(entry)
      if (index === -1) return
      stack.splice(index, 1)
      if (stack.length === 0) window.removeEventListener('keydown', onKeydown, true)
    },
  }
}

/** Action: the layer lives as long as the element it is on. */
export function layer(_node: HTMLElement, params: LayerParams) {
  const handle = pushLayer(params)
  return {
    update(next: LayerParams) {
      handle.update(next)
    },
    destroy() {
      handle.remove()
    },
  }
}

/** True while anything is open over the page: single-key shortcuts stand down. */
export function hasLayer(): boolean {
  return stack.some((entry) => entry.params.enabled !== false)
}
