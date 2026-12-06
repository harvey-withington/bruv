import { beforeEach, describe, expect, it } from 'vitest'
import type { Call } from '../api/client'
import type { Card, CardDetail, WorkspaceFileContent } from '../api/contract.gen'
import { OfflineEngine, OfflineUnavailableError, type SyncReport } from './engine.svelte'
import { card, FakeServer, post } from './fixtures'
import { MemoryStorage } from './storage'

const b64 = (value: string) => btoa(value)

let server: FakeServer
let engine: OfflineEngine
let reports: SyncReport[]
let now: number
const call = (method: string, ...params: unknown[]) => engine.handle(method, params, server.send)
const open = async (id = 'post') => ((await call('GetCard', id)) as CardDetail).card
const atHome = (id = 'post') => server.cards.get(id) as Card

beforeEach(async () => {
  // jsdom has no addresses for blobs.
  URL.createObjectURL = () => 'blob:kept'
  URL.revokeObjectURL = () => {}
  server = new FakeServer()
  server.add(post(), { a1: 'seat 4' })
  server.filed.set('post', ['drafts'])
  reports = []
  now = 1_000_000
  engine = new OfflineEngine({ storage: new MemoryStorage(), onReport: (report) => reports.push(report), now: () => now })
  await engine.attach('https://ripped|vault', { send: server.send, fetchFile: server.fetchFile })
  await engine.mark('post')
})

function goOffline(): void {
  server.down = true
  engine.setWorking(true)
}
async function comeBack(): Promise<SyncReport> {
  server.down = false
  engine.setWorking(false)
  return engine.sync()
}

describe('marking a card', () => {
  it('downloads the card, where it is filed, its attachments and what its dialog reads', async () => {
    expect(engine.cards).toMatchObject([{ cardId: 'post', title: 'Plane post', status: 'synced', categoryIds: ['drafts'], created: false }])
    goOffline()
    expect(await call('GetCard', 'post')).toMatchObject({ card: { title: 'Plane post' }, category_ids: ['drafts'] })
    expect(await call('ListCardComments', 'post')).toMatchObject([{ text: 'Looks good' }])
    expect(await call('ListCardTypes')).toEqual([{ id: 'blog', name: 'Blog article' }])
    expect(await call('GetTree')).toEqual({ brands: [] })
    expect(String(await call('GetCardAttachmentURL', 'post', 'a1'))).toMatch(/^blob:/)
    expect(await call('GetCardAttachmentText', 'post', 'a1')).toEqual({ content: 'seat 4', stamp: { size: 6 } } satisfies WorkspaceFileContent)
  })

  it('refuses offline what it cannot do by itself', async () => {
    goOffline()
    await expect(call('GetCard', 'another')).rejects.toBeInstanceOf(OfflineUnavailableError)
    await expect(call('PinCard', 'post', 'done', '')).rejects.toBeInstanceOf(OfflineUnavailableError)
    await expect(call('GetProjectView', 'p1')).rejects.toBeInstanceOf(OfflineUnavailableError)
  })

  it('skips an attachment too big to keep', async () => {
    const small = new OfflineEngine({ storage: new MemoryStorage(), maxFileBytes: 3 })
    await small.attach('scope', { send: server.send, fetchFile: server.fetchFile })
    await small.mark('post')
    server.down = true
    small.setWorking(true)
    await expect(small.handle('GetCardAttachmentURL', ['post', 'a1'], server.send)).rejects.toBeInstanceOf(OfflineUnavailableError)
  })

  it('says which attachments it kept, and which it skipped and why', async () => {
    expect(engine.summary('post')).toMatchObject({ kept: ['a1'], skipped: [] })

    const small = new OfflineEngine({ storage: new MemoryStorage(), maxFileBytes: 3 })
    await small.attach('scope', { send: server.send, fetchFile: server.fetchFile })
    await small.mark('post')
    expect(small.summary('post')).toMatchObject({ kept: [], skipped: [{ id: 'a1', name: 'ticket.txt', reason: 'too_big' }] })

    server.files.clear() // at home, the file can't be read
    const other = new OfflineEngine({ storage: new MemoryStorage() })
    await other.attach('scope', { send: server.send, fetchFile: server.fetchFile })
    await other.mark('post')
    expect(other.summary('post')).toMatchObject({ kept: [], skipped: [{ id: 'a1', reason: 'failed' }] })
  })

  it('forgets a card that is no longer kept', async () => {
    await engine.unmark('post')
    expect(engine.cards).toEqual([])
    goOffline()
    await expect(call('GetCard', 'post')).rejects.toBeInstanceOf(OfflineUnavailableError)
    await expect(call('ListCardTypes')).rejects.toBeInstanceOf(OfflineUnavailableError)
  })

  it('passes everything through until it is attached', async () => {
    const idle = new OfflineEngine({ storage: new MemoryStorage() })
    expect(await idle.handle('GetCard', ['post'], server.send)).toMatchObject({ card: { id: 'post' } })
  })
})

describe('online', () => {
  it('keeps the copy fresh from what the server answers and says', async () => {
    server.homeEdit('post', { title: 'Renamed at home' })
    await open()
    await Promise.resolve()
    await expect.poll(() => engine.summary('post')?.title).toBe('Renamed at home')
    engine.noteServerCard({ ...atHome(), title: 'Renamed again' })
    await expect.poll(() => engine.summary('post')?.title).toBe('Renamed again')
  })

  it('answers from the device when a call fails for want of a network, and takes the edit home later', async () => {
    server.down = true
    expect((await call('UpdateCard', 'post', { title: 'Typed in a tunnel' })) as Card).toMatchObject({ title: 'Typed in a tunnel' })
    expect(engine.summary('post')).toMatchObject({ status: 'pending', title: 'Typed in a tunnel' })
    expect(engine.pendingCount).toBe(1)
    // A card that was not kept still fails.
    await expect(call('UpdateCard', 'another', { title: 'x' })).rejects.toMatchObject({ code: 'unavailable' })

    server.down = false
    // It goes on answering itself until its edits are home, so they stay in order.
    expect((await open()).title).toBe('Typed in a tunnel')
    await engine.afterReconnect()
    expect(atHome().title).toBe('Typed in a tunnel')
    expect(engine.summary('post')?.status).toBe('synced')
  })

  it('freshens stale copies when the server is back', async () => {
    server.homeEdit('post', { description: 'rewritten at home' })
    now += 5 * 60 * 1000
    await engine.afterReconnect()
    goOffline()
    expect((await open()).description).toBe('rewritten at home')
  })
})

describe('taking edits home', () => {
  it('saves offline edits when the card did not change meanwhile', async () => {
    goOffline()
    await call('UpdateCard', 'post', { description: 'intro\nbody, written on the plane\noutro' })
    await call('UpdateCard', 'post', { tags: ['blog', 'travel'], due_date: '2026-11-01T00:00:00Z' })
    expect(await open()).toMatchObject({ tags: ['blog', 'travel'], due_date: '2026-11-01T00:00:00Z' })
    expect(await comeBack()).toEqual({ synced: 1, conflicts: 0, failed: 0 })
    expect(atHome()).toMatchObject({ description: 'intro\nbody, written on the plane\noutro', tags: ['blog', 'travel'], due_date: '2026-11-01T00:00:00Z', rev: 5 })
    expect(engine.summary('post')).toMatchObject({ status: 'synced', syncedAt: now })
    expect(reports).toEqual([{ synced: 1, conflicts: 0, failed: 0 }])
  })

  it('merges with edits made at home meanwhile', async () => {
    goOffline()
    await call('UpdateCard', 'post', { description: 'intro, rewritten\nbody\noutro' })
    server.homeEdit('post', { description: 'intro\nbody\noutro, reviewed', title: 'Plane post (reviewed)' })
    await comeBack()
    expect(atHome()).toMatchObject({ title: 'Plane post (reviewed)', description: 'intro, rewritten\nbody\noutro, reviewed' })
    expect(engine.summary('post')?.status).toBe('synced')
  })

  it('never writes over a newer edit made at home to the same thing', async () => {
    goOffline()
    await call('UpdateCard', 'post', { title: 'Mine' })
    server.homeEdit('post', { title: 'Theirs' })
    expect(await comeBack()).toEqual({ synced: 0, conflicts: 1, failed: 0 })
    expect(atHome().title).toBe('Theirs')
    expect(engine.summary('post')).toMatchObject({ status: 'conflict', conflicts: 1 })
  })

  it('holds a conflict for the person, then takes their choice home', async () => {
    goOffline()
    await call('UpdateCard', 'post', { title: 'Mine', description: 'intro\nbody\noutro\nmy line' })
    server.homeEdit('post', { title: 'Theirs' })
    await comeBack()
    const { conflicts } = await engine.conflictsFor('post')
    expect(conflicts).toMatchObject([{ id: 'title', mine: 'Mine', theirs: 'Theirs' }])
    // The card on this device still reads as it was edited here.
    expect((await open()).title).toBe('Mine')

    await engine.resolve('post', 'title', 'mine')
    expect(atHome()).toMatchObject({ title: 'Mine', description: 'intro\nbody\noutro\nmy line' })
    expect(engine.summary('post')).toMatchObject({ status: 'synced', conflicts: 0 })
    expect((await engine.conflictsFor('post')).conflicts).toEqual([])
  })

  it('tries again when the card changes at home in the middle of a save', async () => {
    goOffline()
    await call('UpdateCard', 'post', { description: 'intro, rewritten\nbody\noutro' })
    server.down = false
    engine.setWorking(false)
    await engine.sync()
    // Now a change sneaks in between the read and the save.
    await call('UpdateCard', 'post', { title: 'Second edit' })
    const real = server.send
    let sneaked = false
    const sneaky: Call = async (method, params) => {
      if (method === 'UpdateCard' && !sneaked) {
        sneaked = true
        server.homeEdit('post', { tags: ['blog', 'sneaked'] })
      }
      return real(method, params)
    }
    await engine.attach('https://ripped|vault', { send: sneaky, fetchFile: server.fetchFile })
    server.down = true
    await engine.handle('UpdateCard', ['post', { title: 'Third edit' }], sneaky)
    server.down = false
    await engine.sync()
    expect(atHome()).toMatchObject({ title: 'Third edit', tags: ['blog', 'sneaked'] })
  })

  it('says why a card could not be taken home, and tries again next time', async () => {
    goOffline()
    await call('UpdateCard', 'post', { title: 'Edited' })
    server.cards.delete('post')
    expect(await comeBack()).toEqual({ synced: 0, conflicts: 0, failed: 1 })
    expect(engine.summary('post')).toMatchObject({ status: 'pending', syncError: 'no such card' })
    server.add(post())
    await engine.sync()
    expect(engine.summary('post')).toMatchObject({ status: 'synced', syncError: null })
  })

  it('keeps edits made while a sync runs', async () => {
    goOffline()
    await call('UpdateCard', 'post', { title: 'First' })
    server.down = false
    engine.setWorking(false)
    const running = engine.sync()
    await call('UpdateCard', 'post', { description: 'typed while it synced' })
    await running
    await engine.sync()
    expect(atHome()).toMatchObject({ title: 'First', description: 'typed while it synced' })
    expect(engine.summary('post')?.status).toBe('synced')
  })
})

describe('a card made offline', () => {
  it('is made at home under the same id, with the edits made to it here', async () => {
    goOffline()
    const made = await engine.createOffline('Idea on the train')
    expect(engine.summary(made.id)).toMatchObject({ status: 'pending', created: true, categoryIds: [] })
    expect(await call('ListCardComments', made.id)).toEqual([])
    await call('UpdateCard', made.id, { description: 'More about it' })
    await comeBack()
    expect(atHome(made.id)).toMatchObject({ id: made.id, title: 'Idea on the train', description: 'More about it' })
    expect(engine.summary(made.id)).toMatchObject({ status: 'synced', created: false })
  })

  it('stays on the device, even online, until it has been taken home', async () => {
    goOffline()
    const made = await engine.createOffline('Idea')
    server.down = false
    engine.working = false
    expect((await open(made.id)).title).toBe('Idea')
    expect(server.cards.has(made.id)).toBe(false)
  })

  it('is not made twice when the first answer never arrived', async () => {
    goOffline()
    const made = await engine.createOffline('Idea')
    await call('UpdateCard', made.id, { title: 'Idea, renamed' })
    server.add(card({ id: made.id, title: 'Idea', rev: 1 }))
    await comeBack()
    expect(atHome(made.id).title).toBe('Idea, renamed')
  })

  it('is forgotten when it is thrown away before going home', async () => {
    goOffline()
    const made = await engine.createOffline('Not wanted')
    await call('DeleteCard', made.id)
    expect(engine.isMarked(made.id)).toBe(false)
  })
})

describe('attachments added offline', () => {
  it('show at once, open offline and go up with the next sync', async () => {
    goOffline()
    const edited = (await call('CreateCardAttachment', 'post', { name: 'notes.txt', data: b64('gate 12') })) as Card
    const added = edited.file_attachments?.find((attachment) => attachment.name === 'notes.txt')
    expect(added?.id).toMatch(/^offline-/)
    expect(await call('GetCardAttachmentText', 'post', added?.id)).toMatchObject({ content: 'gate 12' })
    expect(engine.summary('post')?.status).toBe('pending')

    await comeBack()
    expect(atHome().file_attachments?.map((attachment) => attachment.name)).toEqual(['ticket.txt', 'notes.txt'])
    expect(engine.summary('post')?.status).toBe('synced')
    // Fetched back under the server's id, it still opens offline.
    goOffline()
    expect((await open()).file_attachments?.map((attachment) => attachment.id)).toEqual(['a1', 'att-notes.txt'])
    expect(await call('GetCardAttachmentText', 'post', 'att-notes.txt')).toMatchObject({ content: 'gate 12' })
  })

  it('are forgotten when taken back before they went up', async () => {
    goOffline()
    const edited = (await call('CreateCardAttachment', 'post', { name: 'notes.txt', data: b64('gate 12') })) as Card
    const id = edited.file_attachments?.at(-1)?.id
    const after = (await call('DeleteCardAttachment', 'post', id)) as Card
    expect(after.file_attachments?.map((attachment) => attachment.id)).toEqual(['a1'])
    await comeBack()
    expect(atHome().file_attachments).toHaveLength(1)
  })
})
