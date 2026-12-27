import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mockBackend, type Stubs } from '../lib/api/mock'
import type { Tree } from '../lib/api/contract.gen'
import { confirmState } from '../lib/confirm.svelte'
import { VaultStore } from '../lib/vault.svelte'
import VaultTree from './VaultTree.svelte'

const NOW = '2027-01-01T00:00:00Z'
const base = { position: 0, created_at: NOW, updated_at: NOW }
const full: Tree = {
  brands: [
    {
      ...base, id: 'b1', name: 'Good Egg', slug: 'good-egg',
      streams: [{ ...base, id: 's1', brand_id: 'b1', name: 'Apps', slug: 'apps', projects: [{ ...base, id: 'p1', stream_id: 's1', brand_id: 'b1', name: 'BRUV', slug: 'bruv', categories: [] }] }],
    },
  ],
}

async function setup(tree: Tree, repo: Stubs['repo'] = {}, selected: string | null = null) {
  const vault = new VaultStore('r1', mockBackend({ repo: { getTree: async () => tree, ...repo } }).repo('r1'))
  await vault.loadTree()
  const onselect = vi.fn()
  const onimport = vi.fn()
  render(VaultTree, { vault, selected, onselect, onimport })
  return { vault, onselect, onimport }
}

beforeEach(() => confirmState.answer(false))

describe('VaultTree', () => {
  it('shows the whole tree open, and selects a project on click', async () => {
    const { onselect } = await setup(full, {}, 'p1')
    expect(screen.getByRole('button', { name: 'Apps' })).toBeInTheDocument()
    const project = screen.getByRole('button', { name: 'BRUV' })
    expect(project).toHaveAttribute('aria-current', 'page')
    await userEvent.click(project)
    expect(onselect).toHaveBeenCalledWith('p1')
  })

  it('collapses and reopens a brand', async () => {
    await setup(full)
    await userEvent.click(screen.getByRole('button', { name: 'Good Egg' }))
    expect(screen.queryByRole('button', { name: 'Apps' })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Good Egg' }))
    expect(screen.getByRole('button', { name: 'Apps' })).toBeInTheDocument()
  })

  it('says when there are no brands, and still offers to add one', async () => {
    await setup({ brands: [] })
    expect(screen.getByText('No brands yet.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '+ Add brand' })).toBeInTheDocument()
  })

  it('creates a brand and goes straight into naming it', async () => {
    const created = { ...base, id: 'b2', name: 'New Brand', slug: 'new-brand' }
    let tree: Tree = { brands: [] }
    const createBrand = vi.fn(async () => {
      tree = { brands: [{ ...created, streams: [] }] }
      return created
    })
    const updateBrand = vi.fn(async () => created)
    const vault = new VaultStore('r1', mockBackend({ repo: { getTree: async () => tree, createBrand, updateBrand } }).repo('r1'))
    await vault.loadTree()
    render(VaultTree, { vault, selected: null, onselect: vi.fn(), onimport: vi.fn() })

    await userEvent.click(screen.getByRole('button', { name: '+ Add brand' }))
    const field = await screen.findByLabelText('Name')
    expect(field).toHaveValue('New Brand')
    await userEvent.keyboard('Good Egg{Enter}')
    expect(updateBrand).toHaveBeenCalledWith('b2', { name: 'Good Egg' })
  })

  it('throws away a just-created row when its naming is cancelled', async () => {
    const created = { ...base, id: 's2', brand_id: 'b1', name: 'New Stream', slug: 'new-stream' }
    let tree = full
    const createStream = vi.fn(async () => {
      tree = { brands: [{ ...full.brands[0]!, streams: [...full.brands[0]!.streams, { ...created, projects: [] }] }] }
      return created
    })
    const deleteStream = vi.fn(async () => {})
    const vault = new VaultStore('r1', mockBackend({ repo: { getTree: async () => tree, createStream, deleteStream } }).repo('r1'))
    await vault.loadTree()
    render(VaultTree, { vault, selected: null, onselect: vi.fn(), onimport: vi.fn() })

    await userEvent.click(screen.getByRole('button', { name: '+ Add stream' }))
    await screen.findByLabelText('Name')
    await userEvent.keyboard('{Escape}')
    await waitFor(() => expect(deleteStream).toHaveBeenCalledWith('s2'))
  })

  it('keeps an existing row when its rename is cancelled', async () => {
    const deleteBrand = vi.fn(async () => {})
    await setup(full, { deleteBrand })
    await userEvent.click(screen.getByRole('button', { name: 'Rename Good Egg' }))
    await userEvent.keyboard('{Escape}')
    expect(deleteBrand).not.toHaveBeenCalled()
    expect(screen.getByRole('button', { name: 'Good Egg' })).toBeInTheDocument()
  })

  it('asks before deleting, and clears the selection when the project on show goes', async () => {
    const deleteBrand = vi.fn(async () => {})
    const { onselect } = await setup(full, { deleteBrand }, 'p1')
    await userEvent.click(screen.getByRole('button', { name: 'Delete Good Egg' }))
    expect(confirmState.pending?.message).toContain('Good Egg')
    expect(deleteBrand).not.toHaveBeenCalled()

    confirmState.answer(true)
    await waitFor(() => expect(deleteBrand).toHaveBeenCalledWith('b1'))
    await waitFor(() => expect(onselect).toHaveBeenCalledWith(null))
  })

  it('does not delete when the answer is no', async () => {
    const deleteProject = vi.fn(async () => {})
    await setup(full, { deleteProject })
    await userEvent.click(screen.getByRole('button', { name: 'Delete BRUV' }))
    confirmState.answer(false)
    await Promise.resolve()
    expect(deleteProject).not.toHaveBeenCalled()
  })

  it('shows a load failure with a way to retry', async () => {
    const getTree = vi.fn().mockRejectedValueOnce(new Error('disk on fire')).mockResolvedValue(full)
    const vault = new VaultStore('r1', mockBackend({ repo: { getTree } }).repo('r1'))
    await vault.loadTree()
    render(VaultTree, { vault, selected: null, onselect: vi.fn(), onimport: vi.fn() })
    expect(screen.getByRole('alert')).toHaveTextContent('disk on fire')
    await userEvent.click(within(screen.getByRole('navigation')).getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('button', { name: 'Good Egg' })).toBeInTheDocument()
  })

  it('keeps a just-created row whose name is accepted as it is', async () => {
    const created = { ...base, id: 'b2', name: 'New Brand', slug: 'new-brand' }
    let tree: Tree = { brands: [] }
    const createBrand = vi.fn(async () => {
      tree = { brands: [{ ...created, streams: [] }] }
      return created
    })
    const deleteBrand = vi.fn(async () => {})
    const vault = new VaultStore('r1', mockBackend({ repo: { getTree: async () => tree, createBrand, deleteBrand } }).repo('r1'))
    await vault.loadTree()
    render(VaultTree, { vault, selected: null, onselect: vi.fn(), onimport: vi.fn() })
    await userEvent.click(screen.getByRole('button', { name: '+ Add brand' }))
    await screen.findByLabelText('Name')
    await userEvent.keyboard('{Enter}')
    expect(await screen.findByRole('button', { name: 'New Brand' })).toBeInTheDocument()
    expect(deleteBrand).not.toHaveBeenCalled()
  })

  it('saves a description written while renaming', async () => {
    const updateStream = vi.fn(async () => full.brands[0]!.streams[0]!)
    await setup(full, { updateStream })
    await userEvent.click(screen.getByRole('button', { name: 'Rename Apps' }))
    await userEvent.click(screen.getByLabelText('Description'))
    await userEvent.keyboard('What we ship{Enter}')
    expect(updateStream).toHaveBeenCalledWith('s1', { description: 'What we ship' })
  })

  it('saves the icon picked for a row', async () => {
    const updateProject = vi.fn(async () => full.brands[0]!.streams[0]!.projects[0]!)
    await setup(full, { updateProject })
    await userEvent.click(screen.getByRole('button', { name: 'Pick an icon for BRUV' }))
    const picker = within(await screen.findByRole('dialog'))
    await userEvent.click(picker.getByRole('button', { name: 'star' }))
    await userEvent.click(picker.getByRole('button', { name: 'Apply' }))
    expect(updateProject).toHaveBeenCalledWith('p1', { icon: 'star' })
  })

  it('collapses and expands everything, and remembers the mode', async () => {
    localStorage.clear()
    await setup(full)
    await userEvent.click(screen.getByRole('button', { name: 'Collapse all' }))
    expect(screen.queryByRole('button', { name: 'Apps' })).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Expand all' }))
    expect(screen.getByRole('button', { name: 'BRUV' })).toBeInTheDocument()
    const mode = screen.getByRole('button', { name: 'One open at a time' })
    expect(mode.getAttribute('aria-pressed')).toBe('false')
    expect(localStorage.getItem('bruv:accordionMode')).toBe('multi')
    await userEvent.click(mode)
    expect(localStorage.getItem('bruv:accordionMode')).toBe('single')
  })

  it('offers to import a Trello board into a stream, beside its Add project', async () => {
    const { onimport } = await setup(full)
    await userEvent.click(screen.getByRole('button', { name: 'Import a Trello board into Apps' }))
    expect(onimport).toHaveBeenCalledExactlyOnceWith('s1')
    expect(screen.getByRole('button', { name: 'Import a Trello board into Apps' })).toHaveAttribute('title', 'Import from Trello…')
  })
})
