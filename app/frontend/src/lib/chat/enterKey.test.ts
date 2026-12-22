import { beforeEach, describe, expect, it } from 'vitest'
import { ENTER_KEY_KEY, enterKey, sendsOn, type EnterPress } from './enterKey.svelte'

const press = (over: Partial<EnterPress> = {}): EnterPress => ({ key: 'Enter', shiftKey: false, ctrlKey: false, metaKey: false, isComposing: false, ...over })

beforeEach(() => {
  localStorage.clear()
  enterKey.reload()
})

describe('what Enter does in the message box', () => {
  it('starts a new line by default; Ctrl+Enter or Cmd+Enter sends', () => {
    expect(enterKey.choice).toBe('newline')
    expect(sendsOn('newline', press())).toBe(false)
    expect(sendsOn('newline', press({ shiftKey: true }))).toBe(false)
    expect(sendsOn('newline', press({ ctrlKey: true }))).toBe(true)
    expect(sendsOn('newline', press({ metaKey: true }))).toBe(true)
  })

  it('sends on Enter when chosen, Shift+Enter starting a new line', () => {
    expect(sendsOn('send', press())).toBe(true)
    expect(sendsOn('send', press({ shiftKey: true }))).toBe(false)
    expect(sendsOn('send', press({ ctrlKey: true }))).toBe(true)
  })

  it('never sends mid-composition or on another key', () => {
    expect(sendsOn('send', press({ isComposing: true }))).toBe(false)
    expect(sendsOn('send', press({ key: 'a' }))).toBe(false)
  })

  it('keeps the choice in this browser, forgetting it when back to the default', () => {
    enterKey.set('send')
    expect(localStorage.getItem(ENTER_KEY_KEY)).toBe('send')
    enterKey.reload()
    expect(enterKey.choice).toBe('send')
    enterKey.set('newline')
    expect(localStorage.getItem(ENTER_KEY_KEY)).toBeNull()
  })
})
