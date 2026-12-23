import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ENTER_KEY_KEY, enterKey, sendsOn, type EnterPress } from './enterKey.svelte'

const press = (over: Partial<EnterPress> = {}): EnterPress => ({ key: 'Enter', shiftKey: false, ctrlKey: false, metaKey: false, isComposing: false, ...over })

beforeEach(() => {
  localStorage.clear()
  enterKey.reload()
})
afterEach(() => vi.unstubAllGlobals())

const onTouchScreen = () => vi.stubGlobal('matchMedia', (query: string) => ({ matches: query === '(pointer: coarse)' }))

describe('what Enter does in the message box', () => {
  it('sends by default, but starts a new line on a touch screen', () => {
    expect(enterKey.choice).toBe('send')
    onTouchScreen()
    enterKey.reload()
    expect(enterKey.choice).toBe('newline')
  })

  it('starts a new line when chosen; Ctrl+Enter or Cmd+Enter sends', () => {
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

  it.each(['send', 'newline'] as const)('keeps %s in this browser, whatever the device', (choice) => {
    enterKey.set(choice)
    expect(localStorage.getItem(ENTER_KEY_KEY)).toBe(choice)
    enterKey.reload()
    expect(enterKey.choice).toBe(choice)
    onTouchScreen()
    enterKey.reload()
    expect(enterKey.choice).toBe(choice)
  })
})
