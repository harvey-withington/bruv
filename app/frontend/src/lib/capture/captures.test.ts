import { describe, expect, it, vi } from 'vitest'
import type { Card, RepoApi } from '../api/contract.gen'
import { captureVault, pendingClip, prefs, preview } from './fixtures'

describe('Captures', () => {
  it('keeps the pending clips current once somebody has asked for them', async () => {
    const { vault, backend, held, listPendingCaptures } = captureVault(preview(), {}, { pending: [pendingClip('c1')] })
    backend.feed.emit('card.deleted', { card_id: 'c7' })
    expect(listPendingCaptures).not.toHaveBeenCalled()
    await vault.captures.pending.refresh()
    expect(vault.captures.pending.items.map((clip) => clip.cardId)).toEqual(['c1'])
    held.pending = []
    backend.feed.emit('card.deleted', { card_id: 'c1' })
    await vi.waitFor(() => expect(vault.captures.pending.items).toEqual([]))
  })

  it('reads the preferences, and again when another device changes them', async () => {
    const { vault, backend, held, getCapturePrefs } = captureVault()
    backend.feed.emit('repoprefs.changed', { kind: 'capture' })
    expect(getCapturePrefs).not.toHaveBeenCalled()
    await vault.captures.loadPrefs()
    expect(vault.captures.prefs?.videoMode).toBe('fit')
    held.prefs = prefs({ videoMode: 'best' })
    backend.feed.emit('repoprefs.changed', { kind: 'slide_templates' })
    expect(getCapturePrefs).toHaveBeenCalledTimes(1)
    backend.feed.emit('repoprefs.changed', { kind: 'capture' })
    await vi.waitFor(() => expect(vault.captures.prefs?.videoMode).toBe('best'))
  })

  it('says why the preferences could not be read', async () => {
    const { vault } = captureVault(preview(), { getCapturePrefs: async () => Promise.reject(new Error('offline')) })
    await vault.captures.loadPrefs()
    expect(vault.captures.prefsState).toBe('error')
    expect(vault.captures.prefsError).toBe('offline')
  })

  it('shows the preferences as the vault saved them', async () => {
    const { vault, updateCapturePrefs } = captureVault()
    await vault.captures.savePrefs(prefs({ askMode: 'never' }))
    expect(updateCapturePrefs).toHaveBeenCalledExactlyOnceWith(prefs({ askMode: 'never' }))
    expect(vault.captures.prefs?.askMode).toBe('never')
  })

  it('keeps an address it cannot capture as a card holding the link', async () => {
    const createCard = vi.fn<RepoApi['createCard']>(async (draft) => ({ id: 'c5', title: draft.title }) as Card)
    const updateCard = vi.fn<RepoApi['updateCard']>(async () => ({ id: 'c5' }) as Card)
    const { vault } = captureVault(preview(), { createCard, updateCard })
    expect(await vault.captures.saveLink({ title: '', text: 'Worth a read', url: 'https://example.com/a' }, 'todo')).toBe('c5')
    expect(createCard).toHaveBeenCalledExactlyOnceWith({ title: 'https://example.com/a', category_id: 'todo' })
    expect(updateCard).toHaveBeenCalledExactlyOnceWith('c5', { description: 'https://example.com/a\n\nWorth a read' })
  })
})
