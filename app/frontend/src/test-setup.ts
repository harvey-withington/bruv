import '@testing-library/jest-dom/vitest'
import { cleanup } from '@testing-library/svelte'
import { afterEach } from 'vitest'

afterEach(() => {
  cleanup()
  localStorage.clear()
})

// jsdom has no matchMedia; the theme asks it what the system prefers.
if (typeof window !== 'undefined' && !window.matchMedia) {
  window.matchMedia = (query: string): MediaQueryList => {
    const list = new EventTarget() as MediaQueryList
    Object.assign(list, { matches: false, media: query, onchange: null })
    return list
  }
}

// jsdom has no PointerEvent; a MouseEvent carries what drag and drop reads.
if (typeof window !== 'undefined' && !('PointerEvent' in window)) {
  class PointerEventPolyfill extends MouseEvent {
    pointerId: number
    pointerType: string
    constructor(type: string, init: PointerEventInit = {}) {
      super(type, init)
      this.pointerId = init.pointerId ?? 1
      this.pointerType = init.pointerType ?? 'mouse'
    }
  }
  Object.defineProperty(window, 'PointerEvent', { value: PointerEventPolyfill, writable: true })
}

// jsdom lays nothing out, so it has no ResizeObserver; a size bound to an element stays as it starts.
if (typeof window !== 'undefined' && !('ResizeObserver' in window)) {
  class ResizeObserverStub {
    observe(): void {}
    unobserve(): void {}
    disconnect(): void {}
  }
  Object.defineProperty(window, 'ResizeObserver', { value: ResizeObserverStub, writable: true })
}

// jsdom lays nothing out, so it cannot scroll to an element; a test that cares spies on this.
if (typeof Element !== 'undefined' && !Element.prototype.scrollIntoView) {
  Element.prototype.scrollIntoView = function (): void {}
}

// jsdom has no Web Animations; a transition (the card chat sliding away) ends at once.
if (typeof Element !== 'undefined' && !Element.prototype.animate) {
  Element.prototype.animate = function (): Animation {
    const animation = { onfinish: null as ((event: AnimationPlaybackEvent) => void) | null, cancel(): void {}, finished: Promise.resolve(), currentTime: 0, playState: 'finished' } as unknown as Animation
    queueMicrotask(() => animation.onfinish?.call(animation, new Event('finish') as AnimationPlaybackEvent))
    return animation
  }
}
