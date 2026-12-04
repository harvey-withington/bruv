import { render, screen, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { WorkspaceEntry } from '../../lib/api/contract.gen'
import { WorkspaceTree, type TreeNode } from '../../lib/workspace/tree.svelte'
import WorkspaceFileTree from './WorkspaceFileTree.svelte'

const DISK: Record<string, WorkspaceEntry[]> = {
  '': [{ path: 'README.md' }, { path: 'notes', is_dir: true }, { path: 'starter', is_dir: true }, { path: 'empty', is_dir: true }],
  notes: [{ path: 'notes/today.md' }],
  starter: [{ path: 'starter/.ft', is_dir: true }],
  empty: [],
}

function setup(props: { selected?: ReadonlySet<string>; picker?: boolean; disk?: Record<string, WorkspaceEntry[]> } = {}) {
  const disk = props.disk ?? DISK
  const load = vi.fn(async (dir: string) => {
    const entries = disk[dir]
    if (!entries) throw new Error('no such folder')
    return entries
  })
  const tree = new WorkspaceTree(load)
  const onopen = vi.fn()
  const onnew = vi.fn()
  const ontoggle = vi.fn<(node: TreeNode) => void>()
  render(WorkspaceFileTree, { tree, onopen, ...(props.selected ? { selected: props.selected, ontoggle } : { onnew }) })
  return { tree, load, onopen, onnew, ontoggle }
}

const rows = () => screen.getAllByRole('button', { expanded: undefined }).filter((button) => button.classList.contains('label')).map((button) => button.textContent?.trim())

describe('WorkspaceFileTree', () => {
  it('lists the folder, and reads a folder inside it only when that is opened', async () => {
    const { load, onopen } = setup()
    expect(await screen.findByRole('list', { name: 'Files' })).toBeInTheDocument()
    expect(rows()).toEqual(['README.md', 'notes', 'starter', 'empty'])
    expect(load).toHaveBeenCalledExactlyOnceWith('')

    const notes = screen.getByRole('button', { name: 'notes' })
    expect(notes).toHaveAttribute('aria-expanded', 'false')
    await userEvent.click(notes)
    expect(await screen.findByRole('button', { name: 'today.md' })).toBeInTheDocument()
    expect(notes).toHaveAttribute('aria-expanded', 'true')
    expect(load).toHaveBeenLastCalledWith('notes')

    await userEvent.click(screen.getByRole('button', { name: 'today.md' }))
    expect(onopen).toHaveBeenCalledExactlyOnceWith('notes/today.md')
    await userEvent.click(notes)
    expect(screen.queryByRole('button', { name: 'today.md' })).toBeNull()
  })

  it('tells an empty folder from one that could not be read, and reads that one again', async () => {
    const disk = { ...DISK }
    delete disk.notes
    const { load } = setup({ disk })
    await userEvent.click(await screen.findByRole('button', { name: 'empty' }))
    expect(await screen.findByText('Empty')).toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: 'notes' }))
    const failed = await screen.findByRole('alert')
    expect(failed).toHaveTextContent("Couldn't read this folder.")
    disk.notes = DISK.notes!
    await userEvent.click(within(failed).getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('button', { name: 'today.md' })).toBeInTheDocument()
    expect(load).toHaveBeenCalledTimes(4)
  })

  it('says so when the workspace has nothing in it', async () => {
    setup({ disk: { '': [] } })
    expect(await screen.findByText('This folder is empty.')).toBeInTheDocument()
  })

  it('makes a file, a folder or a folder from a template inside a folder', async () => {
    const { onnew } = setup()
    await userEvent.click(await screen.findByRole('button', { name: 'New file in notes' }))
    await userEvent.click(screen.getByRole('button', { name: 'New folder in notes' }))
    await userEvent.click(screen.getByRole('button', { name: 'New from template in notes' }))
    expect(onnew.mock.calls).toEqual([
      ['file', 'notes'],
      ['folder', 'notes'],
      ['template', 'notes'],
    ])
    // A file has no such buttons.
    expect(screen.queryByRole('button', { name: /in README\.md/ })).toBeNull()
  })

  it('is a picker when given what is ticked: a file is ticked, never opened', async () => {
    const { onopen, ontoggle } = setup({ selected: new Set(['README.md']) })
    expect(await screen.findByRole('button', { name: 'Select README.md' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'Select notes' })).toHaveAttribute('aria-pressed', 'false')
    await userEvent.click(screen.getByRole('button', { name: 'README.md' }))
    await userEvent.click(screen.getByRole('button', { name: 'Select notes' }))
    expect(ontoggle.mock.calls.map(([node]) => node.path)).toEqual(['README.md', 'notes'])
    expect(onopen).not.toHaveBeenCalled()
    expect(screen.queryByRole('button', { name: /^New file in/ })).toBeNull()
  })
})
