import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mockBackend, type Stubs } from './lib/api/mock'
import type { Tree } from './lib/api/contract.gen'
import { captureDialog } from './lib/capture/dialog.svelte'
import { preview } from './lib/capture/fixtures'
import { editorView } from './lib/editor/editor.fixtures'
import { rememberProject } from './lib/lastProject'
import { route } from './lib/route.svelte'
import { session } from './lib/session.svelte'
import { sidePanel } from './lib/sidePanel.svelte'
import { viewport } from './lib/viewport.svelte'
import { attached } from './lib/workspace/fixtures'
import Workspace from './Workspace.svelte'

const NOW = '2027-01-01T00:00:00Z'
const base = { position: 0, created_at: NOW, updated_at: NOW }
const project = { ...base, id: 'p1', stream_id: 's1', brand_id: 'b1', name: 'BRUV', slug: 'bruv' }
const tree: Tree = {
  brands: [{ ...base, id: 'b1', name: 'Good Egg', slug: 'good-egg', streams: [{ ...base, id: 's1', brand_id: 'b1', name: 'Apps', slug: 'apps', projects: [{ ...project, categories: [] }] }] }],
}
const card = { id: 'c1', type: 'note', title: 'Buy eggs', created_at: NOW, updated_at: NOW, context_level: 'project' as const, due_date: null, tags: [], blocks: [] }
const summary = { id: 'c1', type: 'note', title: 'Buy eggs', tags: [], project_tag_ids: [], due_date: null, has_description: false, checklist_done: 0, checklist_total: 0, attachment_count: 0, updated_at: NOW }
const view = { project, tags: [], categories: [{ ...base, id: 'todo', project_id: 'p1', name: 'To do', slug: 'to-do', cards: [summary] }] }

async function start(repos = [{ id: 'r1', name: 'Home', path: '/vaults/home' }], repo: Stubs['repo'] = {}) {
  await session.start(
    mockBackend({
      server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: true }), listRepos: async () => repos },
      repo: { getTree: async () => tree, getProjectView: async () => view, getCard: async () => ({ card, category_ids: ['todo'] }), ...repo },
    }),
  )
  render(Workspace)
}

beforeEach(() => {
  session.close()
  captureDialog.close()
  localStorage.clear()
  sidePanel.reset()
  route.replace({ project: null, card: null })
})
afterEach(() => (viewport.layout = 'wide'))

describe('Workspace', () => {
  it('welcomes a first run, making no vault and offering to add one or connect to a server', async () => {
    await start([])
    expect(screen.getByText('Your most organised best bud.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Add a vault…' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Connect to a server…' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Back to the connection & vault picker' }))
    expect(screen.getByRole('button', { name: 'Add a vault' })).toBeInTheDocument()
  })

  it('shows a project picked in the tree, names it in the breadcrumb and remembers it', async () => {
    await start()
    await userEvent.click(await screen.findByRole('button', { name: 'BRUV' }))
    expect(await screen.findByRole('region', { name: 'To do' })).toBeInTheDocument()
    expect(screen.getByRole('navigation', { name: 'Where you are' })).toHaveTextContent('Good Egg › Apps › BRUV')
    expect(location.hash).toBe('#/p/p1')
    expect(localStorage.getItem('bruv-last-project:r1')).toBe('p1')
  })

  it('goes back to the project the vault was last showing', async () => {
    rememberProject('r1', 'p1')
    await start()
    expect(await screen.findByRole('region', { name: 'To do' })).toBeInTheDocument()
  })

  it('ignores a remembered project that no longer exists', async () => {
    rememberProject('r1', 'gone')
    await start()
    expect(await screen.findByRole('region', { name: 'Uncategorized Cards' })).toBeInTheDocument()
  })

  it("shows the Inbox when the address names a project this vault doesn't have (the last vault's, on another server)", async () => {
    route.replace({ project: 'elsewhere', card: null })
    await start()
    expect(await screen.findByRole('region', { name: 'Uncategorized Cards' })).toBeInTheDocument()
    expect(location.hash).not.toContain('elsewhere')
  })

  it('says a project could not be loaded, asking the server once until Try again', async () => {
    const getProjectView = vi.fn(async () => {
      throw new Error('the disk is full')
    })
    route.replace({ project: 'p1', card: null })
    await start(undefined, { getProjectView })
    expect(await screen.findByText(/the disk is full/)).toBeInTheDocument()
    await new Promise((resolve) => setTimeout(resolve, 50))
    expect(getProjectView).toHaveBeenCalledOnce()
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    await waitFor(() => expect(getProjectView).toHaveBeenCalledTimes(2))
  })

  it('opens a card from the board and closes it with Escape, as Back would', async () => {
    route.replace({ project: 'p1', card: null })
    await start()
    await userEvent.click(await screen.findByRole('button', { name: /Buy eggs/ }))
    expect(await screen.findByRole('dialog', { name: 'Buy eggs' })).toBeInTheDocument()
    expect(location.hash).toBe('#/p/p1/c/c1')
    await userEvent.keyboard('{Escape}')
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
    await waitFor(() => expect(location.hash).toBe('#/p/p1'))
  })

  it('closes a card on Back, and closing it with X leaves no entry that Back would open it again from', async () => {
    route.replace({ project: 'p1', card: null })
    await start()
    await userEvent.click(await screen.findByRole('button', { name: /Buy eggs/ }))
    expect(await screen.findByRole('dialog', { name: 'Buy eggs' })).toBeInTheDocument()
    history.back()
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
    await waitFor(() => expect(location.hash).toBe('#/p/p1'))

    await userEvent.click(await screen.findByRole('button', { name: /Buy eggs/ }))
    await userEvent.click(await screen.findByRole('button', { name: 'Close card detail' }))
    await waitFor(() => expect(location.hash).toBe('#/p/p1'))
    await new Promise((resolve) => setTimeout(resolve, 20))
    history.back()
    await new Promise((resolve) => setTimeout(resolve, 50))
    expect(screen.queryByRole('dialog')).toBeNull()
  })

  it('opens the card an address names', async () => {
    route.replace({ project: 'p1', card: 'c1' })
    await start()
    expect(await screen.findByRole('dialog', { name: 'Buy eggs' })).toBeInTheDocument()
  })

  it('on a phone keeps the tree in a drawer that closes once a project is picked', async () => {
    viewport.layout = 'phone'
    await start()
    expect(screen.queryByRole('button', { name: 'BRUV' })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Open the menu' }))
    await userEvent.click(await screen.findByRole('button', { name: 'BRUV' }))
    expect(await screen.findByRole('region', { name: 'To do' })).toBeInTheDocument()
    expect(screen.queryByRole('complementary', { name: 'Menu' })).toBeNull()
  })

  it('keeps the notifications in the top bar, in either layout', async () => {
    await start()
    expect(screen.getByRole('button', { name: 'Notifications' })).toBeInTheDocument()
    viewport.layout = 'phone'
    await waitFor(() => expect(screen.getByRole('button', { name: 'Open the menu' })).toBeInTheDocument())
    expect(screen.getByRole('button', { name: 'Notifications' })).toBeInTheDocument()
  })

  it('goes from a recent card in the Inbox to the project it is filed in', async () => {
    const place = { brand_id: 'b1', brand_name: 'Good Egg', stream_id: 's1', stream_name: 'Apps', project_id: 'p1', project_name: 'BRUV', category_id: 'todo', category_name: 'To do' }
    await start(undefined, { listUnfiledCards: async () => [], listRecentCards: async () => [{ ...summary, places: [place] }], listActivity: async () => [] })
    await userEvent.click(await screen.findByRole('button', { name: 'Good Egg / Apps / BRUV / To do' }))
    expect(await screen.findByRole('region', { name: 'To do' })).toBeInTheDocument()
    expect(location.hash).toBe('#/p/p1')
  })

  it('keeps Project Settings in the top bar: off in the Inbox, saying why, and opening with a project on show', async () => {
    await start()
    const off = await screen.findByRole('button', { name: 'Project Settings' })
    expect(off).toBeDisabled()
    expect(off).toHaveAttribute('title', 'Open a project to change its settings')
    await userEvent.click(await screen.findByRole('button', { name: 'BRUV' }))
    await screen.findByRole('region', { name: 'To do' })
    await userEvent.click(screen.getByRole('button', { name: 'Project Settings' }))
    expect(await screen.findByRole('dialog', { name: 'Project Settings' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Export project…' })).toBeEnabled()
  })

  it("opens the chat about a project in 1.0's side panel beside its board, and switches it to the Workspace", async () => {
    await start(undefined, { getChat: async () => ({ chat: { kind: 'project', id: 'p1' }, messages: [], turn: null, model: '', engine: 'builtin' }), getWorkspace: async () => attached(), listWorkspaceDir: async () => [] })
    const chat = await screen.findByRole('button', { name: 'Chat' })
    expect(chat).toBeDisabled()
    expect(chat).toHaveAttribute('title', 'Open a project to chat with the AI about it')
    await userEvent.click(await screen.findByRole('button', { name: 'BRUV' }))
    await screen.findByRole('region', { name: 'To do' })
    expect(chat).toHaveAttribute('title', 'Project AI Chat')

    await userEvent.click(chat)
    const workspace = screen.getByRole('button', { name: 'Workspace' })
    expect([chat.getAttribute('aria-pressed'), workspace.getAttribute('aria-pressed')]).toEqual(['true', 'false'])
    const panel = screen.getByRole('complementary', { name: 'Project Chat' })
    expect(await within(panel).findByText('No messages yet. Start a conversation.')).toBeInTheDocument()
    // The chat's header has no Close of its own: the tab bar's closes the panel.
    expect(within(panel).queryByRole('button', { name: 'Close the chat' })).toBeNull()

    await userEvent.click(within(panel).getByRole('tab', { name: 'Workspace' }))
    expect([chat.getAttribute('aria-pressed'), workspace.getAttribute('aria-pressed')]).toEqual(['false', 'true'])
    expect(screen.getByRole('complementary', { name: 'Workspace' })).toBeInTheDocument()
    expect(screen.queryByText('No messages yet. Start a conversation.')).not.toBeVisible()

    // A top bar button opens its tab, and closes the panel when that tab is already in front.
    await userEvent.click(chat)
    expect(screen.getByRole('complementary', { name: 'Project Chat' })).toBeInTheDocument()
    await userEvent.click(chat)
    expect(screen.queryByRole('complementary', { name: /Project Chat|Workspace/ })).toBeNull()
    expect([localStorage.getItem('bruv-side-panel-open'), localStorage.getItem('bruv-side-panel-tab')]).toEqual(['false', 'chat'])
  })

  it('opens and closes the side panel with P and W, as 1.0, but not while typing or off a project', async () => {
    await start(undefined, { getChat: async () => ({ chat: { kind: 'project', id: 'p1' }, messages: [], turn: null, model: '', engine: 'builtin' }), getWorkspace: async () => attached(), listWorkspaceDir: async () => [] })
    await screen.findByRole('button', { name: 'BRUV' })
    await userEvent.keyboard('p')
    expect(screen.queryByRole('complementary', { name: 'Project Chat' })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'BRUV' }))
    await screen.findByRole('region', { name: 'To do' })

    await userEvent.keyboard('w')
    expect(screen.getByRole('complementary', { name: 'Workspace' })).toBeInTheDocument()
    await userEvent.keyboard('p')
    expect(screen.getByRole('complementary', { name: 'Project Chat' })).toBeInTheDocument()
    const search = screen.getByRole('searchbox')
    await userEvent.type(search, 'pw')
    expect(screen.getByRole('complementary', { name: 'Project Chat' })).toBeInTheDocument()
    search.blur()
    await userEvent.keyboard('p')
    expect(screen.queryByRole('complementary', { name: /Project Chat|Workspace/ })).toBeNull()
  })

  it('captures a post from the top bar, wherever the vault is showing', async () => {
    await start(undefined, { listPendingCaptures: async () => [] })
    const open = await screen.findByRole('button', { name: 'Capture' })
    expect(open).toHaveAttribute('title', 'Capture a post from its address')
    await userEvent.click(open)
    const dialog = screen.getByRole('dialog', { name: 'Capture a post' })
    expect(within(dialog).getByRole('textbox', { name: 'Post address' })).toHaveValue('')
    await userEvent.click(within(dialog).getByRole('button', { name: 'Cancel' }))
    expect(screen.queryByRole('dialog', { name: 'Capture a post' })).toBeNull()
  })

  it('opens the capture on what another app shared, and forgets the share once it has it', async () => {
    history.replaceState(null, '', '/share?text=Look%20https%3A%2F%2Fx.com%2Fegg%2Fstatus%2F1')
    const getCapturePreview = vi.fn(async (url: string) => preview({ url, shouldAsk: true }))
    await start(undefined, { listPendingCaptures: async () => [], getCapturePreview })
    const dialog = await screen.findByRole('dialog', { name: 'Capture a post' })
    expect(within(dialog).getByRole('textbox', { name: 'Post address' })).toHaveValue('https://x.com/egg/status/1')
    expect(await within(dialog).findByText('A post on X.')).toBeInTheDocument()
    expect(location.pathname).toBe('/')
  })

  it('opens the Workspace panel beside a project, and a file from it in the editor', async () => {
    const files = { getWorkspace: async () => attached(), listWorkspaceDir: async () => [{ path: 'README.md' }], getWorkspaceFile: async () => ({ content: '# BRUV', stamp: { hash: 'h1', size: 6 } }) }
    await start(undefined, files)
    const toggle = await screen.findByRole('button', { name: 'Workspace' })
    expect(toggle).toBeDisabled()
    expect(toggle).toHaveAttribute('title', 'Open a project to see its workspace')
    await userEvent.click(await screen.findByRole('button', { name: 'BRUV' }))
    await screen.findByRole('region', { name: 'To do' })
    expect(screen.queryByRole('complementary', { name: 'Workspace' })).toBeNull()

    await userEvent.click(toggle)
    expect(toggle).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('complementary', { name: 'Workspace' })).toBeInTheDocument()
    await userEvent.click(await screen.findByRole('button', { name: 'README.md' }))
    expect(await screen.findByRole('dialog', { name: 'README.md' })).toBeInTheDocument()
    expect((await editorView('README.md')).state.doc.toString()).toBe('# BRUV')

    await userEvent.click(within(screen.getByRole('dialog', { name: 'README.md' })).getByTitle('Close'))
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
    await userEvent.click(within(screen.getByRole('complementary', { name: 'Workspace' })).getByRole('button', { name: 'Close' }))
    expect(screen.queryByRole('complementary', { name: 'Workspace' })).toBeNull()
    expect(toggle).toHaveAttribute('aria-pressed', 'false')
    expect(localStorage.getItem('bruv-side-panel-open')).toBe('false')
  })
})
