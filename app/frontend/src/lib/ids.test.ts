import { afterEach, describe, expect, it, vi } from 'vitest'
import { randomHex, uuid } from './ids'

describe('ids', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('makes hex of the length asked for', () => {
    expect(randomHex(4)).toMatch(/^[0-9a-f]{8}$/)
    expect(randomHex(4)).not.toBe(randomHex(4))
  })

  it('makes version 4 UUIDs', () => {
    expect(uuid()).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/)
  })

  it('works on a page over plain http, which has no crypto.randomUUID', () => {
    vi.stubGlobal('crypto', { getRandomValues: crypto.getRandomValues.bind(crypto) })
    expect(randomHex(4)).toMatch(/^[0-9a-f]{8}$/)
    expect(uuid()).toHaveLength(36)
  })
})
