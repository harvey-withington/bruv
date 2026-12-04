import { beforeEach, describe, expect, it, vi } from 'vitest'
import { preferences } from '../components/settingsFixtures'
import type { Preferences, PreferencesEdit, TrelloImportResult } from './api/contract.gen'
import { toasts } from './toast.svelte'
import { boardImportSummary, TrelloAccess } from './trelloImport.svelte'

const saved: Preferences = { ...preferences, trello_api_key: 'key-1', trello_api_token: 'token-1' }

function server(read: () => Promise<Preferences> = async () => saved) {
  const updatePreferences = vi.fn(async (edit: PreferencesEdit) => ({ ...saved, trello_api_key: edit.trello_api_key ?? saved.trello_api_key, trello_api_token: edit.trello_api_token ?? saved.trello_api_token }))
  return { getPreferences: vi.fn(read), updatePreferences }
}

const messages = () => toasts.items.map((toast) => toast.message)

beforeEach(() => (toasts.items = []))

describe('TrelloAccess', () => {
  it('starts on the saved key and token, and gives nothing while they are untouched', async () => {
    const api = server()
    const access = new TrelloAccess()
    await access.load(api)
    expect([access.key, access.token]).toEqual(['key-1', 'token-1'])
    expect(access.given).toEqual({})
    await access.remember(api)
    expect(api.updatePreferences).not.toHaveBeenCalled()
  })

  it('gives and saves only what was changed, trimmed; an emptied one means none', async () => {
    const api = server()
    const access = new TrelloAccess()
    await access.load(api)
    access.token = ' token-2 '
    expect(access.given).toEqual({ api_token: 'token-2' })
    await access.remember(api)
    expect(api.updatePreferences).toHaveBeenCalledExactlyOnceWith({ trello_api_token: 'token-2' })
    expect(access.given).toEqual({})
    access.key = ''
    expect(access.given).toEqual({ api_key: '' })
  })

  it('keeps what was typed before the saved ones arrived', async () => {
    const access = new TrelloAccess()
    access.key = 'typed'
    await access.load(server())
    expect([access.key, access.token]).toEqual(['typed', 'token-1'])
    expect(access.given).toEqual({ api_key: 'typed' })
  })

  it('says so when the saved ones cannot be read, and then never saves a blank over them', async () => {
    const api = server(async () => Promise.reject(new Error('offline')))
    const access = new TrelloAccess()
    await access.load(api)
    expect(messages()).toEqual(["Couldn't read the saved Trello key and token: offline"])
    expect(access.given).toEqual({})
    access.key = 'key-2'
    await access.remember(api)
    expect(api.updatePreferences).toHaveBeenCalledExactlyOnceWith({ trello_api_key: 'key-2' })
  })

  it('says so when they cannot be saved', async () => {
    const api = { ...server(), updatePreferences: vi.fn(async () => Promise.reject(new Error('read-only'))) }
    const access = new TrelloAccess()
    await access.load(api)
    access.key = 'key-2'
    await access.remember(api)
    expect(messages()).toEqual(["Couldn't save the Trello key and token: read-only"])
  })
})

describe('boardImportSummary', () => {
  const NOW = '2027-01-01T00:00:00Z'
  const result: TrelloImportResult = {
    project: { id: 'p9', stream_id: 's1', brand_id: 'b1', name: 'Roadmap', slug: 'roadmap', position: 0, created_at: NOW, updated_at: NOW },
    categories: 3, cards: 12, tags: 4, comments: 7, attachments: 2, linked_attachments: 0, archived: 0, skipped_closed: 0,
  }

  it('names the project and counts what it was given', () => {
    expect(boardImportSummary(result)).toBe('Imported "Roadmap". Categories: 3. Cards: 12. Tags: 4. Comments: 7. Attachments: 2.')
  })

  it('adds what was archived, left out and kept as links, when there is any', () => {
    expect(boardImportSummary({ ...result, archived: 5, skipped_closed: 1, linked_attachments: 3 })).toBe(
      'Imported "Roadmap". Categories: 3. Cards: 12. Tags: 4. Comments: 7. Attachments: 2. Archived cards brought in: 5. Cards left out: 1. Attachments kept as links: 3.',
    )
  })
})
