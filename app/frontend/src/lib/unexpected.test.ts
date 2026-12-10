import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { toasts } from './toast.svelte'
import { REPEAT_MS, reportUnexpectedErrors } from './unexpected'

function rejection(reason: unknown): Event {
  const event = new Event('unhandledrejection')
  Object.assign(event, { reason, promise: Promise.resolve() })
  return event
}

describe('reportUnexpectedErrors', () => {
  let clock = 0
  let stop: () => void

  beforeEach(() => {
    toasts.items = []
    clock = 0
    stop = reportUnexpectedErrors(window, () => clock)
  })
  afterEach(() => stop())

  it('shows an error nobody caught as an error toast', () => {
    window.dispatchEvent(new ErrorEvent('error', { error: new TypeError('crypto.randomUUID is not a function') }))
    expect(toasts.items).toMatchObject([{ kind: 'error', message: "Couldn't finish that: crypto.randomUUID is not a function" }])
  })

  it('shows a promise that failed with nobody waiting on it', () => {
    window.dispatchEvent(rejection(new Error('the server went away')))
    expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't finish that: the server went away"])
  })

  it('shows the same failure once while it repeats, and again once it has stopped', () => {
    for (let i = 0; i < 3; i++) window.dispatchEvent(rejection(new Error('again')))
    expect(toasts.items).toHaveLength(1)
    clock = REPEAT_MS
    window.dispatchEvent(rejection(new Error('again')))
    expect(toasts.items).toHaveLength(2)
  })

  it('ignores an error event with no error on it, and stops when asked', () => {
    window.dispatchEvent(new ErrorEvent('error', { message: 'ResizeObserver loop completed with undelivered notifications.' }))
    stop()
    window.dispatchEvent(rejection(new Error('after')))
    expect(toasts.items).toEqual([])
  })
})
