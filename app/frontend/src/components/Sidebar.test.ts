import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mockBackend } from '../lib/api/mock'
import type { RepoInfo } from '../lib/api/contract.gen'
import { session } from '../lib/session.svelte'
import { theme } from '../lib/theme.svelte'
import Sidebar from './Sidebar.svelte'

const repos: RepoInfo[] = [
  { id: 'r1', name: 'Home', path: '/vaults/home' },
  { id: 'r2', name: 'Work', path: '/vaults/work' },
  { id: 'r3', name: 'Off', path: '/vaults/off', disabled: true },
]

async function start(list = repos) {
  const createRepo = vi.fn(async (draft: { name: string; path: string }) => ({ id: 'r9', name: draft.name || 'Adopted', path: draft.path }))
  await session.start(
    mockBackend({
      server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => list, createRepo },
      repo: { getTree: async () => ({ brands: [] }) },
    }),
  )
  render(Sidebar, { selected: null, onselect: vi.fn() })
  return { createRepo }
}

beforeEach(() => {
  session.close()
  localStorage.clear()
})

describe('Sidebar', () => {
  it('lists the vaults that are on and opens the one picked', async () => {
    await start()
    const picker = screen.getByLabelText('Vault') as HTMLSelectElement
    expect([...picker.options].map((option) => option.text)).toEqual(['Home', 'Work'])
    expect(picker.value).toBe('r1')
    await userEvent.selectOptions(picker, 'r2')
    expect(session.vault?.repoId).toBe('r2')
  })

  it('shows the open vault\'s tree', async () => {
    await start()
    expect(await screen.findByText('No brands yet.')).toBeInTheDocument()
  })

  it('with no vault, keeps the picker visible but off and says how to start', async () => {
    await start([])
    expect(screen.getByLabelText('Vault')).toBeDisabled()
    expect(screen.getByText('Add a vault to get started: a folder where BRUV keeps your cards.')).toBeInTheDocument()
  })

  it('adds a vault from its dialog and opens it', async () => {
    const { createRepo } = await start([])
    await userEvent.click(screen.getByRole('button', { name: 'Add a vault' }))
    await userEvent.type(screen.getByLabelText('Folder'), '/vaults/new')
    await userEvent.type(screen.getByLabelText('Name'), 'New')
    await userEvent.click(screen.getByRole('button', { name: 'Add vault' }))
    expect(createRepo).toHaveBeenCalledWith({ path: '/vaults/new', name: 'New' })
    expect(session.vault?.repoId).toBe('r9')
    expect(screen.queryByRole('dialog')).toBeNull()
  })

  it('switches the theme', async () => {
    await start()
    const before = theme.current
    await userEvent.click(screen.getByRole('button', { name: 'Switch between light and dark' }))
    expect(theme.current).not.toBe(before)
    theme.set('system')
  })

  it('shows which BRUV answered', async () => {
    await start()
    expect(screen.getByText('Version 2.0.0')).toBeInTheDocument()
  })

  it('opens the card types of the open vault, offering the other vaults to import from', async () => {
    await start()
    await userEvent.click(screen.getByRole('button', { name: 'Card types' }))
    expect(screen.getByRole('dialog', { name: 'Card types' })).toBeTruthy()
    await userEvent.click(screen.getByRole('button', { name: 'Import' }))
    expect(screen.getByRole('option', { name: 'The vault Work' })).toBeTruthy()
    expect(screen.queryByRole('option', { name: 'The vault Home' })).toBeNull()
  })

  it('keeps card types visible but off with no vault, saying what is missing', async () => {
    await start([])
    const button = screen.getByRole('button', { name: 'Card types' })
    expect(button).toHaveProperty('disabled', true)
    expect(button.title).toBe('Card types: open a vault first')
  })
})
