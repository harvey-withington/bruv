import { describe, expect, it } from 'vitest'
import { layoutFor, PHONE_MAX_WIDTH, viewport } from './viewport.svelte'

describe('layoutFor', () => {
  it('is phone up to the breakpoint and wide past it', () => {
    expect(layoutFor(390)).toBe('phone')
    expect(layoutFor(PHONE_MAX_WIDTH)).toBe('phone')
    expect(layoutFor(PHONE_MAX_WIDTH + 1)).toBe('wide')
    expect(layoutFor(1440)).toBe('wide')
  })
})

describe('viewport', () => {
  it('follows the window as it resizes', () => {
    const resize = (width: number) => {
      Object.defineProperty(window, 'innerWidth', { value: width, configurable: true })
      window.dispatchEvent(new Event('resize'))
    }
    resize(400)
    expect(viewport.layout).toBe('phone')
    resize(1200)
    expect(viewport.layout).toBe('wide')
  })
})
