import { describe, expect, it, vi } from 'vitest'
import { submitOnEnter } from './forms'

function enter(tag: string, init: KeyboardEventInit = {}): KeyboardEvent {
  const event = new KeyboardEvent('keydown', { key: 'Enter', ...init })
  Object.defineProperty(event, 'target', { value: document.createElement(tag) })
  return event
}

describe('submitOnEnter', () => {
  it('submits on Enter in a field', () => {
    const submit = vi.fn()
    expect(submitOnEnter(submit)(enter('input'))).toBeUndefined()
    expect(submit).toHaveBeenCalledOnce()
  })

  it.each(['textarea', 'button', 'select'])('leaves plain Enter to a %s', (tag) => {
    const submit = vi.fn()
    expect(submitOnEnter(submit)(enter(tag))).toBe(false)
    expect(submit).not.toHaveBeenCalled()
  })

  it('submits on Ctrl+Enter wherever the focus is', () => {
    const submit = vi.fn()
    submitOnEnter(submit)(enter('textarea', { ctrlKey: true }))
    expect(submit).toHaveBeenCalledOnce()
  })
})
