import { afterEach, describe, expect, it, vi } from 'vitest'
import { mockBackend } from './api/mock'
import { profile } from './profile.svelte'

const named = (display_name: string) => ({ display_name, role: '', bio: '', expertise: [], avatar_url: '' })

afterEach(() => profile.disconnect())

describe('profile', () => {
  it('says the profile is unnamed only once it has been read and has no name', async () => {
    const getProfile = vi.fn(async () => named('  '))
    profile.connect(mockBackend({ server: { getProfile } }).server)
    expect(profile.unnamed).toBe(false)
    await vi.waitFor(() => expect(profile.unnamed).toBe(true))
    getProfile.mockResolvedValue(named('Harvey'))
    await profile.load()
    expect([profile.unnamed, profile.name]).toEqual([false, 'Harvey'])
  })

  it('shows no dot when the profile cannot be read', async () => {
    profile.connect(mockBackend({ server: { getProfile: async () => Promise.reject(new Error('down')) } }).server)
    await profile.load()
    expect(profile.unnamed).toBe(false)
  })
})
