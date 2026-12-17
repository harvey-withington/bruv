import { afterEach, describe, expect, it, vi } from 'vitest'
import { mockBackend } from './api/mock'
import { reportWindowFocus } from './windowFocus'

afterEach(() => vi.restoreAllMocks())

describe('the window focus', () => {
  it('is reported now and as it changes, once for each change, until stopped', async () => {
    const updateWindowFocus = vi.fn(async () => {})
    const { shell } = mockBackend({ shell: { updateWindowFocus } })
    const hasFocus = vi.spyOn(document, 'hasFocus').mockReturnValue(true)
    const stop = reportWindowFocus(shell!)
    expect(updateWindowFocus).toHaveBeenLastCalledWith(true)
    hasFocus.mockReturnValue(false)
    window.dispatchEvent(new Event('blur'))
    window.dispatchEvent(new Event('blur'))
    expect(updateWindowFocus.mock.calls).toEqual([[true], [false]])
    stop()
    hasFocus.mockReturnValue(true)
    window.dispatchEvent(new Event('focus'))
    expect(updateWindowFocus).toHaveBeenCalledTimes(2)
  })
})
