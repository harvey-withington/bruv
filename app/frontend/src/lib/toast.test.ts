import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { errorMessage, showToast, TOAST_MS, toasts } from './toast.svelte'

beforeEach(() => vi.useFakeTimers())
afterEach(() => {
  for (const toast of [...toasts.items]) toasts.dismiss(toast.id)
  vi.useRealTimers()
})

describe('toasts', () => {
  it('removes an info toast after a few seconds', () => {
    showToast('Saved', 'success')
    expect(toasts.items.map((toast) => toast.message)).toEqual(['Saved'])
    vi.advanceTimersByTime(TOAST_MS)
    expect(toasts.items).toEqual([])
  })

  it('keeps an error until it is dismissed', () => {
    const id = showToast("Couldn't save the card", 'error')
    vi.advanceTimersByTime(TOAST_MS * 10)
    expect(toasts.items).toHaveLength(1)
    toasts.dismiss(id)
    expect(toasts.items).toEqual([])
  })

  it('dismisses by id, leaving the others', () => {
    const first = showToast('one', 'error')
    showToast('two', 'error')
    toasts.dismiss(first)
    expect(toasts.items.map((toast) => toast.message)).toEqual(['two'])
  })
})

describe('errorMessage', () => {
  it('reads an Error or anything else thrown', () => {
    expect(errorMessage(new Error('boom'))).toBe('boom')
    expect(errorMessage('plain')).toBe('plain')
  })
})
