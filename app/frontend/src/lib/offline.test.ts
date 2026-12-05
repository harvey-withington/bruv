import { beforeEach, describe, expect, it } from 'vitest'
import { keepAll, keepsCards, offline, offlineView, setKept, withOffline, workingOffline, workOffline } from './offline.svelte'
import { fakeVault, goOffline, keptVault, offlineVault } from './offline.fixtures'
import { card, FakeServer } from './offline/fixtures'
import { toasts } from './toast.svelte'

const messages = () => toasts.items.map((toast) => toast.message)
/** Listens to a vault's feed, as the app's vault store does. */
const listening = { onEvent: () => {}, onReset: () => {} }

beforeEach(() => {
  toasts.items = []
})

describe('a vault opened on a server that can go out of reach', () => {
  it('answers from the device once a kept card cannot be fetched', async () => {
    const { server, api } = await keptVault()
    server.down = true
    expect((await api.getCard('c1')).card.title).toBe('Post')
    expect((await api.updateCard('c1', { title: 'Typed in a tunnel' })).title).toBe('Typed in a tunnel')
    await expect(api.getCard('other')).rejects.toMatchObject({ code: 'unavailable' })
  })

  it('takes what waits home when the feed comes back, and stops working offline', async () => {
    const { server, backend, api, repo } = await keptVault()
    repo.subscribe(listening)
    backend.feed.state('retrying')
    goOffline(server)
    await api.updateCard('c1', { title: 'Edited offline' })
    server.down = false
    backend.feed.state('live')
    expect(offline.working).toBe(false)
    await expect.poll(() => server.cards.get('c1')?.title).toBe('Edited offline')
  })

  it('freshens a kept card when the feed says it changed', async () => {
    const { server, backend, repo } = await keptVault()
    repo.subscribe(listening)
    const changed = { ...card(), title: 'Changed at home', rev: 9 }
    backend.feed.emit('card.updated', { card: changed, summary: { id: 'c1', type: 'blog', title: 'Changed at home', due_date: null, tags: [], project_tag_ids: [], has_description: true, checklist_done: 0, checklist_total: 0, attachment_count: 0, updated_at: '' } })
    await expect.poll(() => offline.summary('c1')?.title).toBe('Changed at home')
    expect(server.cards.get('c1')?.title).toBe('Post')
  })

  it("takes no part with the desktop app's own server", async () => {
    await keptVault()
    const local = fakeVault(new FakeServer(), { local: true })
    const repo = withOffline(local, 'r1')
    expect(offline.scope).toBeNull()
    expect(repo.api).toBe(local.repo('r1').api)
  })
})

describe('working offline', () => {
  it('opens a vault on what the device keeps of it, and shows that', async () => {
    const { server, backend } = await keptVault()
    server.down = true
    offline.detach()
    expect(await keepsCards(backend, 'r1')).toBe(true)
    const repo = await workingOffline(backend, 'r1')
    expect(offline.working).toBe(true)
    expect(offlineView).toMatchObject({ open: true, afterOutage: true })
    expect((await repo.api.getCard('c1')).card.title).toBe('Post')
  })

  it('is only offered for a vault this device keeps cards of', async () => {
    const { backend } = offlineVault()
    expect(await keepsCards(backend, 'r1')).toBe(false)
    expect(await keepsCards(backend, null)).toBe(false)
    await offline.mark('c1')
    expect(await keepsCards(backend, 'r1')).toBe(true)
    expect(await keepsCards(backend, 'another')).toBe(false)
    expect(await keepsCards(fakeVault(new FakeServer(), { local: true }), 'r1')).toBe(false)
  })

  it('can be chosen while the server is out of reach', async () => {
    const { server } = await keptVault()
    server.down = true
    workOffline()
    expect(offline.working).toBe(true)
    expect(offlineView.open).toBe(true)
  })
})

describe('keeping cards', () => {
  it('keeps one, and stops keeping it, saying so', async () => {
    offlineVault()
    await setKept('c1', 'Post', true)
    expect(offline.isMarked('c1')).toBe(true)
    await setKept('c1', 'Post', false)
    expect(offline.isMarked('c1')).toBe(false)
    expect(messages()).toEqual(['“Post” is available offline', '“Post” is no longer kept offline'])
  })

  it('says why a card could not be kept', async () => {
    const { server } = offlineVault()
    server.down = true
    await setKept('c1', 'Post', true)
    expect(messages()).toEqual(["Couldn't make the card available offline: Can't reach the server."])
  })

  it('keeps a batch, counting what it kept and what it could not', async () => {
    const { server } = offlineVault()
    server.add(card({ id: 'c2', title: 'Second' }))
    await keepAll(['c1', 'c2', 'gone'])
    expect(offline.cards.map((kept) => kept.cardId)).toEqual(['c1', 'c2'])
    expect(messages()).toEqual(['2 cards are now available offline', "1 cards couldn't be made available offline"])
    toasts.items = []
    await keepAll(['c1', 'c2'])
    expect(messages()).toEqual(['Every card in this category is already available offline'])
  })
})
