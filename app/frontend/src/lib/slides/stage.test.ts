import { afterEach, describe, expect, it, vi } from 'vitest'
import { POST_CARD, slideVault } from './fixtures'
import { MEDIA_URL_LIFE_MS } from './stage.svelte'

afterEach(() => vi.useRealTimers())

describe('Stage', () => {
  it('reads where a deck is once, and is at the first slide until then', async () => {
    const { vault, getDeckLiveState } = slideVault({}, { live: { currentIndex: 2 } })
    expect(vault.stage.live('c1', 'deck')).toEqual({ currentIndex: 0 })
    await vi.waitFor(() => expect(vault.stage.live('c1', 'deck')).toEqual({ currentIndex: 2 }))
    expect(getDeckLiveState).toHaveBeenCalledExactlyOnceWith('c1', 'deck')
  })

  it('shows a command at once, and puts it back when the server refuses', async () => {
    const { vault, updateDeckLiveState } = slideVault()
    await vault.stage.send('c1', 'deck', { currentIndex: 1 })
    expect(vault.stage.live('c1', 'deck')).toEqual({ currentIndex: 1 })
    updateDeckLiveState.mockRejectedValueOnce(new Error('offline'))
    const sent = vault.stage.send('c1', 'deck', { currentIndex: 2 })
    expect(vault.stage.live('c1', 'deck')).toEqual({ currentIndex: 2 })
    await expect(sent).rejects.toThrow('offline')
    expect(vault.stage.live('c1', 'deck')).toEqual({ currentIndex: 1 })
  })

  it('follows another device’s commands over the feed, deck by deck', () => {
    const { vault, backend } = slideVault()
    backend.feed.emit('deck.live', { card_id: 'c1', block_id: 'deck', state: { currentIndex: 3 } })
    expect(vault.stage.live('c1', 'deck')).toEqual({ currentIndex: 3 })
    expect(vault.stage.live('c1', 'other')).toEqual({ currentIndex: 0 })
  })

  it('knows which outputs are on, and hears when one is switched', async () => {
    const { vault, backend, updatePresenting } = slideVault({}, { presenting: ['c1'] })
    expect(vault.stage.presenting('c1')).toBe(false)
    await vi.waitFor(() => expect(vault.stage.presenting('c1')).toBe(true))
    backend.feed.emit('presenting.changed', { card_id: 'c1', active: false })
    expect(vault.stage.presenting('c1')).toBe(false)
    await vault.stage.setPresenting('c7', true)
    expect(updatePresenting).toHaveBeenCalledExactlyOnceWith('c7', true)
    expect(vault.stage.presenting('c7')).toBe(true)
    backend.feed.emit('card.deleted', { card_id: 'c7' })
    expect(vault.stage.presenting('c7')).toBe(false)
  })

  it('gives the output page’s address in full', async () => {
    const { vault } = slideVault()
    expect(await vault.stage.outputUrl('c1')).toBe(`${location.origin}/present/c1?sig=abc`)
  })

  it('reads a card slides show once, and keeps it current from the feed', async () => {
    const { vault, backend, getCard } = slideVault()
    expect(vault.stage.card('c2')).toBeUndefined()
    await vi.waitFor(() => expect(vault.stage.card('c2')?.title).toBe('Egg on launch day'))
    backend.feed.emit('card.updated', { card: { ...POST_CARD, title: 'Renamed' }, summary: { id: 'c2', title: 'Renamed' } as never })
    expect(vault.stage.card('c2')?.title).toBe('Renamed')
    expect(getCard).toHaveBeenCalledTimes(1)
    backend.feed.emit('card.deleted', { card_id: 'c2' })
    expect(vault.stage.card('c2')).toBeUndefined()
  })

  it('leaves a card that cannot be read unknown, and asks again when next needed', async () => {
    const { vault, getCard } = slideVault()
    expect(vault.stage.card('gone')).toBeUndefined()
    await vi.waitFor(() => expect(getCard).toHaveBeenCalledTimes(1))
    await Promise.resolve()
    expect(vault.stage.card('gone')).toBeUndefined()
    await vi.waitFor(() => expect(getCard).toHaveBeenCalledTimes(2))
  })

  it('shows an address as it is, and fetches one for an attachment', async () => {
    const { vault, getCardAttachmentURL } = slideVault()
    expect(vault.stage.mediaUrl('https://img.test/a.jpg')).toBe('https://img.test/a.jpg')
    expect(vault.stage.mediaUrl('not an address')).toBeUndefined()
    expect(vault.stage.mediaUrl('attachment:c1/a1')).toBeUndefined()
    await vi.waitFor(() => expect(vault.stage.mediaUrl('attachment:c1/a1')).toBe('/files/c1/a1?sig=abc'))
    expect(getCardAttachmentURL).toHaveBeenCalledExactlyOnceWith('c1', 'a1')
  })

  it('asks again for an attachment’s address once it is too old to work', async () => {
    vi.useFakeTimers()
    const { vault, getCardAttachmentURL } = slideVault()
    vault.stage.mediaUrl('attachment:c1/a1')
    await vi.advanceTimersByTimeAsync(1)
    expect(vault.stage.mediaUrl('attachment:c1/a1')).toBe('/files/c1/a1?sig=abc')
    await vi.advanceTimersByTimeAsync(MEDIA_URL_LIFE_MS)
    // The old address is shown while the new one is fetched.
    expect(vault.stage.mediaUrl('attachment:c1/a1')).toBe('/files/c1/a1?sig=abc')
    await vi.advanceTimersByTimeAsync(1)
    expect(getCardAttachmentURL).toHaveBeenCalledTimes(2)
  })

  it('reads the template preferences on first use, and again when another device changes them', async () => {
    const { vault, backend, held, getSlideTemplatePrefs } = slideVault({}, { prefs: { order: ['yt-video'] } })
    backend.feed.emit('repoprefs.changed', { kind: 'slide_templates' })
    expect(getSlideTemplatePrefs).not.toHaveBeenCalled()
    expect(vault.stage.prefs()).toEqual({})
    await vi.waitFor(() => expect(vault.stage.prefs()).toEqual({ order: ['yt-video'] }))
    held.prefs = { order: ['x-post'] }
    backend.feed.emit('repoprefs.changed', { kind: 'capture' })
    expect(getSlideTemplatePrefs).toHaveBeenCalledTimes(1)
    backend.feed.emit('repoprefs.changed', { kind: 'slide_templates' })
    await vi.waitFor(() => expect(vault.stage.templatePrefs).toEqual({ order: ['x-post'] }))
  })

  it('saves the template preferences, and says why they could not be read', async () => {
    const { vault, updateSlideTemplatePrefs, getSlideTemplatePrefs } = slideVault()
    await vault.stage.saveTemplatePrefs({ order: ['reddit-post'] })
    expect(updateSlideTemplatePrefs).toHaveBeenCalledExactlyOnceWith({ order: ['reddit-post'] })
    expect(vault.stage.templatePrefs).toEqual({ order: ['reddit-post'] })
    getSlideTemplatePrefs.mockRejectedValueOnce(new Error('offline'))
    await vault.stage.loadTemplatePrefs()
    expect(vault.stage.prefsError).toBe('offline')
    expect(vault.stage.prefsState).toBe('error')
  })

  it('reads everything again after the feed was lost', async () => {
    const { vault, backend, held, getDeckLiveState } = slideVault()
    vault.stage.live('c1', 'deck')
    await vi.waitFor(() => expect(getDeckLiveState).toHaveBeenCalledTimes(1))
    held.live = { currentIndex: 4 }
    backend.feed.reset()
    await vi.waitFor(() => expect(vault.stage.live('c1', 'deck')).toEqual({ currentIndex: 4 }))
  })
})
