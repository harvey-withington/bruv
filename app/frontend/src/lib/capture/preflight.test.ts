import { afterEach, describe, expect, it, vi } from 'vitest'
import type { CapturePreview } from '../api/contract.gen'
import { POST, preview } from './fixtures'
import { PREFLIGHT_DELAY, Preflight } from './preflight.svelte'

afterEach(() => vi.useRealTimers())

describe('Preflight', () => {
  it('gives a verdict only for the address it checked', async () => {
    const preflight = new Preflight(async (url) => preview({ url }))
    await preflight.check(` ${POST} `)
    expect(preflight.verdict(POST)?.title).toBe('Egg on launch day')
    expect(preflight.verdict(`${POST}0`)).toBeNull()
    expect(preflight.checking).toBe(false)
  })

  it('says a failed check failed, which is not the same as an address it cannot capture', async () => {
    const preflight = new Preflight(async () => Promise.reject(new Error('offline')))
    await preflight.check(POST)
    expect(preflight.error).toBe('offline')
    expect(preflight.verdict(POST)).toBeNull()
  })

  it('drops an answer about an address since replaced', async () => {
    const answers = new Map<string, (found: CapturePreview) => void>()
    const preflight = new Preflight((url) => new Promise((resolve) => answers.set(url, resolve)))
    const first = preflight.check('https://x.com/a')
    const second = preflight.check('https://x.com/b')
    answers.get('https://x.com/b')?.(preview({ title: 'B' }))
    answers.get('https://x.com/a')?.(preview({ title: 'A' }))
    await Promise.all([first, second])
    expect(preflight.verdict('https://x.com/b')?.title).toBe('B')
    expect(preflight.verdict('https://x.com/a')).toBeNull()
  })

  it('waits for typing to pause, and asks nothing about an empty field', async () => {
    vi.useFakeTimers()
    const read = vi.fn(async (url: string) => preview({ url }))
    const preflight = new Preflight(read)
    preflight.schedule('https://x.com/a')
    preflight.schedule(POST)
    expect(preflight.checking).toBe(true)
    await vi.advanceTimersByTimeAsync(PREFLIGHT_DELAY)
    expect(read).toHaveBeenCalledExactlyOnceWith(POST)
    await preflight.check('  ')
    expect(read).toHaveBeenCalledTimes(1)
    expect(preflight.checking).toBe(false)
  })

  it('asks nothing once cancelled', async () => {
    vi.useFakeTimers()
    const read = vi.fn(async (url: string) => preview({ url }))
    const preflight = new Preflight(read)
    preflight.schedule(POST)
    preflight.cancel()
    await vi.advanceTimersByTimeAsync(PREFLIGHT_DELAY * 2)
    expect(read).not.toHaveBeenCalled()
  })
})
