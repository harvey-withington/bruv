import { describe, expect, it } from 'vitest'
import type { UIPreferences } from './api/contract.gen'
import { mockBackend } from './api/mock'
import { devicePreferences, usableLimit } from './devicePreferences.svelte'

const stored = { inbox_recent_cards_limit: 5, inbox_activity_limit: 9000 } as UIPreferences

describe('devicePreferences', () => {
  it('uses the defaults where there is no shell', async () => {
    await devicePreferences.load(null)
    expect(devicePreferences.value).toBeNull()
    expect(devicePreferences.recentLimit).toBe(21)
    expect(devicePreferences.activityLimit).toBe(25)
  })

  it('reads the limits the shell keeps, within what the vault allows', async () => {
    await devicePreferences.load(mockBackend({ shell: { getUIPreferences: async () => stored } }).shell)
    expect(devicePreferences.recentLimit).toBe(5)
    expect(devicePreferences.activityLimit).toBe(500)
  })

  it('falls back to the defaults when the shell cannot be read', async () => {
    await devicePreferences.load(mockBackend({ shell: {} }).shell)
    expect(devicePreferences.recentLimit).toBe(21)
  })

  it('refuses a limit that is no count', () => {
    expect(usableLimit(0, 21, 100)).toBe(21)
    expect(usableLimit(Number.NaN, 21, 100)).toBe(21)
    expect(usableLimit(7.9, 21, 100)).toBe(7)
  })
})
