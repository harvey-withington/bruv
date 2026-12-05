import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mockBackend } from '../lib/api/mock'
import { boardFilter } from '../lib/boardFilter.svelte'
import { devicePreferences } from '../lib/devicePreferences.svelte'
import { VaultStore } from '../lib/vault.svelte'
import { viewport } from '../lib/viewport.svelte'
import { NOW, tree } from './cardFixtures'
import InboxView from './InboxView.svelte'

const summary = { id: 'a', type: '', title: 'Buy eggs', tags: [], project_tag_ids: [], due_date: null, has_description: false, checklist_done: 0, checklist_total: 0, attachment_count: 0, updated_at: NOW }
const entry = { id: 'e1', timestamp: NOW, actor_id: 'u1', actor: 'Harvey', actor_type: 'user', action: 'created', card_id: 'a', card_title: 'Buy eggs', card_exists: true, place: null }

async function setup() {
  const listRecentCards = vi.fn(async () => [{ ...summary, id: 'r', title: 'Recent one', places: [] }])
  const listActivity = vi.fn(async () => [entry])
  const backend = mockBackend({ repo: { getTree: async () => tree, listUnfiledCards: async () => [summary], searchUnfiledCards: async () => [], listRecentCards, listActivity } })
  const vault = new VaultStore('r1', backend.repo('r1'))
  await Promise.all([vault.loadTree(), vault.unfiled.refresh()])
  render(InboxView, { vault, onopencard: vi.fn(), onshowproject: vi.fn() })
  await screen.findByText('Unpinned cards')
  return { backend, vault, listRecentCards, listActivity }
}

beforeEach(() => {
  boardFilter.reset()
  devicePreferences.value = null
})
afterEach(() => (viewport.layout = 'wide'))

describe('InboxView', () => {
  it('shows the unfiled cards, the recent ones and the activity side by side', async () => {
    const { listRecentCards, listActivity } = await setup()
    expect(screen.getByRole('region', { name: 'Unpinned cards' })).toBeInTheDocument()
    expect(await screen.findByTitle('Recent one')).toBeInTheDocument()
    expect(await screen.findByText('created')).toBeInTheDocument()
    expect(screen.queryByRole('tablist')).toBeNull()
    expect(listRecentCards).toHaveBeenCalledWith(21)
    expect(listActivity).toHaveBeenCalledWith(25)
  })

  it('reads both feeds again when the vault says a card changed', async () => {
    const { backend, listRecentCards, listActivity } = await setup()
    await waitFor(() => expect(listActivity).toHaveBeenCalledTimes(1))
    backend.feed.emit('card.deleted', { card_id: 'a' })
    await waitFor(() => expect(listRecentCards).toHaveBeenCalledTimes(2))
    backend.feed.emit('comments.changed', { card_id: 'a' })
    await waitFor(() => expect(listActivity).toHaveBeenCalledTimes(3))
  })

  it('on a phone shows one of the three at a time, behind tabs', async () => {
    viewport.layout = 'phone'
    await setup()
    expect(screen.getByRole('tab', { name: 'Unpinned (1)' })).toHaveAttribute('aria-selected', 'true')
    expect(screen.queryByRole('region', { name: 'Activity' })).toBeNull()
    await userEvent.click(screen.getByRole('tab', { name: 'Activity' }))
    expect(await screen.findByRole('region', { name: 'Activity' })).toBeInTheDocument()
    expect(screen.queryByRole('region', { name: 'Unpinned cards' })).toBeNull()
    await userEvent.click(screen.getByRole('tab', { name: 'Recently updated' }))
    expect(await screen.findByTitle('Recent one')).toBeInTheDocument()
  })
})
