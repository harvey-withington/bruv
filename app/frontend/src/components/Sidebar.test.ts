import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mockBackend } from '../lib/api/mock'
import type { RepoInfo } from '../lib/api/contract.gen'
import * as download from '../lib/download'
import { offlineView } from '../lib/offline.svelte'
import { session } from '../lib/session.svelte'
import { agentScreens } from '../lib/agents/dialog.svelte'
import Sidebar from './Sidebar.svelte'

const repos: RepoInfo[] = [
  { id: 'r1', name: 'Home', path: '/vaults/home' },
  { id: 'r2', name: 'Work', path: '/vaults/work' },
  { id: 'r3', name: 'Off', path: '/vaults/off', disabled: true },
]

async function start(list = repos) {
  await session.start(
    mockBackend({
      server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => list },
      repo: { getTree: async () => ({ brands: [] }) },
    }),
  )
  render(Sidebar, { selected: null, onselect: vi.fn() })
}

beforeEach(() => {
  session.close()
  localStorage.clear()
})

describe('Sidebar', () => {
  it('shows the open vault\'s tree', async () => {
    await start()
    expect(await screen.findByText('No brands yet.')).toBeInTheDocument()
  })

  it('with no vault, says how to start, and keeps the Inbox and the agents visible but off', async () => {
    await start([])
    expect(screen.getByText('Add a vault, or connect to a BRUV Server, to get started.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Inbox' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Agents' })).toBeDisabled()
  })

  it("opens the overview of the vault's agents", async () => {
    await start()
    await userEvent.click(screen.getByRole('button', { name: 'Agents' }))
    expect(agentScreens.overview).toBe(true)
    agentScreens.closeOverview()
  })

  it('shows the open vault\'s description and saves a change to it', async () => {
    const updateRepo = vi.fn(async (id: string, edit: { description?: string | null }) => ({ ...repos[0]!, id, description: edit.description ?? '' }))
    await session.start(
      mockBackend({
        server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => repos, updateRepo },
        repo: { getTree: async () => ({ brands: [] }) },
      }),
    )
    render(Sidebar, { selected: null, onselect: vi.fn() })
    await userEvent.click(screen.getByRole('button', { name: 'Vault description' }))
    await userEvent.keyboard('Everything at home{Enter}')
    expect(updateRepo).toHaveBeenCalledWith('r1', { description: 'Everything at home' })
    expect(await screen.findByRole('button', { name: 'Everything at home' })).toBeInTheDocument()
  })

  it('offers the Inbox, with how many cards are unfiled', async () => {
    const onselect = vi.fn()
    await session.start(
      mockBackend({
        server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => repos },
        repo: { getTree: async () => ({ brands: [] }), listUnfiledCards: async () => [{ id: 'a' }, { id: 'b' }] as never },
      }),
    )
    render(Sidebar, { selected: 'p1', onselect })
    const inbox = await screen.findByRole('button', { name: /Inbox/ })
    await waitFor(() => expect(inbox).toHaveTextContent('2'))
    await userEvent.click(inbox)
    expect(onselect).toHaveBeenCalledWith(null)
  })

  it('folds to a rail that keeps the Inbox and the app\'s controls', async () => {
    const onselect = vi.fn()
    const ontogglecollapse = vi.fn()
    await session.start(
      mockBackend({
        server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => repos },
        repo: { getTree: async () => ({ brands: [] }), listUnfiledCards: async () => [] },
      }),
    )
    render(Sidebar, { selected: 'p1', onselect, collapsed: true, ontogglecollapse })
    expect(screen.queryByRole('navigation')).toBeNull()
    expect(screen.getByRole('button', { name: 'Settings' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Inbox' }))
    expect(onselect).toHaveBeenCalledWith(null)
    await userEvent.click(screen.getByRole('button', { name: 'Expand the sidebar' }))
    expect(ontogglecollapse).toHaveBeenCalled()
  })

  it('offers to fold only where it can', async () => {
    await start()
    expect(screen.queryByRole('button', { name: 'Collapse the sidebar' })).toBeNull()
  })

  it('imports a Trello board into a stream and goes to the project it made', async () => {
    const NOW = '2027-01-01T00:00:00Z'
    const node = (id: string, name: string) => ({ id, name, slug: id, position: 0, created_at: NOW, updated_at: NOW })
    const project = { ...node('p9', 'Roadmap'), stream_id: 's1', brand_id: 'b1' }
    const tree = { brands: [{ ...node('b1', 'Good Egg'), streams: [{ ...node('s1', 'Apps'), brand_id: 'b1', projects: [] }] }] }
    const createProjectFromTrello = vi.fn(async () => ({ project, categories: 1, cards: 2, tags: 0, comments: 0, attachments: 0, linked_attachments: 0, archived: 0, skipped_closed: 0 }))
    const getPreferences = async () => ({ default_category_name: 'Ideas', trello_api_key: '', trello_api_token: '', due_date_notify: true, due_date_thresholds: [], due_date_channels: 'in-app', updates: 'auto' })
    vi.spyOn(download, 'pickFile').mockResolvedValue({ name: 'roadmap.json', text: '{}' })
    await session.start(
      mockBackend({
        server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => repos, getPreferences },
        repo: { getTree: async () => tree, createProjectFromTrello },
      }),
    )
    const onselect = vi.fn()
    render(Sidebar, { selected: null, onselect })
    await userEvent.click(await screen.findByRole('button', { name: 'Import a Trello board into Apps' }))
    const dialog = await screen.findByRole('dialog', { name: 'Import from Trello' })
    await userEvent.click(within(dialog).getByRole('button', { name: /Choose a Trello JSON file…/ }))
    await within(dialog).findByText('roadmap.json')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Import' }))
    await waitFor(() => expect(onselect).toHaveBeenCalledExactlyOnceWith('p9'))
    expect(createProjectFromTrello).toHaveBeenCalledExactlyOnceWith('s1', { json: '{}', archive_mode: 'archive' })
    expect(screen.queryByRole('dialog')).toBeNull()
    vi.restoreAllMocks()
  })

  it('opens the cards kept on this device, on a server that can go out of reach', async () => {
    await start()
    await userEvent.click(await screen.findByRole('button', { name: 'Offline cards' }))
    expect(offlineView.open).toBe(true)
  })
})
