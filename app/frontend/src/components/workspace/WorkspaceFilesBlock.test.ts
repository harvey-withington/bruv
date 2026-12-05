import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { RepoApi, WorkspaceState } from '../../lib/api/contract.gen'
import type { BlockChange } from '../../lib/blocks/ops'
import { toasts } from '../../lib/toast.svelte'
import { attached, workspace, workspaceVault } from '../../lib/workspace/fixtures'
import { block } from '../blocks/fixtures'
import WorkspaceFilesBlock from './WorkspaceFilesBlock.svelte'

const entry = (path: string, patch: Record<string, unknown> = {}) => ({ id: `e-${path}`, workspace_id: 'w1', path, ...patch })

interface Options {
  meta?: Record<string, unknown>
  current?: WorkspaceState
  repo?: Partial<RepoApi>
}

async function setup(value: unknown[] = [], options: Options = {}) {
  const made = await workspaceVault(options.current ?? attached(), { getWorkspaceLocation: async () => ({ project_id: 'p1', workspace: workspace() }), ...options.repo })
  const onchange = vi.fn<(change: BlockChange) => void>()
  render(WorkspaceFilesBlock, { block: block('workspace_files', value, { meta: options.meta }), onchange, host: { vault: made.vault, cardId: 'c1', cardTitle: 'Song', categoryIds: ['todo'] } })
  return { ...made, onchange }
}

beforeEach(() => (toasts.items = []))

describe('WorkspaceFilesBlock', () => {
  it('shows the files under the folders their paths share, and opens the one pressed', async () => {
    const { vault } = await setup([entry('notes/today.md'), entry('notes/plan.txt'), entry('README.md')])
    expect(screen.getByRole('button', { name: 'notes' })).toHaveAttribute('aria-expanded', 'true')
    await userEvent.click(screen.getByRole('button', { name: 'today.md' }))
    expect(vault.workspaces.viewing).toEqual({ projectId: 'p1', path: 'notes/today.md' })
  })

  it('shows the files as a list when asked, each with its folder', async () => {
    const { onchange } = await setup([entry('notes/today.md'), entry('README.md')], { meta: { display: 'flat' } })
    expect(screen.queryByRole('button', { name: 'notes' })).toBeNull()
    expect(screen.getByText('notes/')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Show as list' })).toHaveAttribute('aria-pressed', 'true')
    await userEvent.click(screen.getByRole('button', { name: 'Show as tree' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ meta: { display: undefined } })
  })

  it('adds the files ticked in the workspace of the project the card is in', async () => {
    const { onchange } = await setup([entry('README.md')])
    await userEvent.click(screen.getByRole('button', { name: 'Add files' }))
    const picker = await screen.findByRole('dialog', { name: 'Workspace files' })
    await userEvent.click(await within(picker).findByRole('button', { name: 'Select notes' }))
    await userEvent.click(within(picker).getByRole('button', { name: 'Select README.md' }))
    expect(within(picker).getByText('2 selected')).toBeInTheDocument()
    await userEvent.click(within(picker).getByRole('button', { name: 'Add' }))
    // One already on the card is not added twice.
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: [entry('README.md'), expect.objectContaining({ workspace_id: 'w1', path: 'notes', is_dir: true })] })
    expect(screen.queryByRole('dialog', { name: 'Workspace files' })).toBeNull()
  })

  it('marks a file that is no longer in the workspace, and swaps it for the one chosen instead', async () => {
    const { onchange } = await setup([entry('notes/lost.md'), entry('README.md')])
    expect(await screen.findByText('Missing')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'lost.md Missing' })).toBeDisabled()
    // Only the missing one can be chosen again.
    expect(screen.getAllByRole('button', { name: 'Relink' })).toHaveLength(1)
    await userEvent.click(screen.getByRole('button', { name: 'Relink' }))
    const picker = await screen.findByRole('dialog', { name: 'Workspace files' })
    await userEvent.click(within(picker).getByRole('button', { name: 'notes' }))
    await userEvent.click(await within(picker).findByRole('button', { name: 'Select today.md' }))
    await userEvent.click(within(picker).getByRole('button', { name: 'Add' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: [entry('README.md'), expect.objectContaining({ path: 'notes/today.md' })] })
  })

  it('removes a file from the card without asking: the file itself stays', async () => {
    const { onchange } = await setup([entry('README.md'), entry('notes/today.md')])
    await userEvent.click(within(screen.getByRole('button', { name: 'README.md' }).parentElement!).getByRole('button', { name: 'Remove from card' }))
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: [entry('notes/today.md')] })
  })

  it('opens a folder the card names onto what it holds now', async () => {
    const { vault } = await setup([entry('notes', { is_dir: true })])
    const folder = screen.getByRole('button', { name: 'notes' })
    expect(folder).toHaveAttribute('aria-expanded', 'false')
    await userEvent.click(folder)
    await userEvent.click(await screen.findByRole('button', { name: 'plan.txt' }))
    expect(vault.workspaces.viewing).toEqual({ projectId: 'p1', path: 'notes/plan.txt' })
  })

  it('says so when none of the projects the card is in has a workspace', async () => {
    await setup([], { current: { attached: false } })
    expect(screen.getByText('No files yet — add the files this card is about, or drag them in from the Workspace panel.')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Add files' }))
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(["None of this card's projects has a workspace attached. Attach one from the Workspace panel first."]))
    expect(screen.queryByRole('dialog')).toBeNull()
  })

  it('says when a workspace the files are in is no longer attached', async () => {
    await setup([entry('README.md')], { repo: { getWorkspaceLocation: async () => Promise.reject(new Error('not found')) } })
    expect(await screen.findByRole('status')).toHaveTextContent("This workspace is no longer attached — the files can't be opened from here.")
    await userEvent.click(screen.getByRole('button', { name: 'README.md' }))
    expect(toasts.items.map((toast) => toast.message)).toEqual(["This workspace is no longer attached — the files can't be opened from here."])
  })

  it('reads the folders again when the workspace changes', async () => {
    const { backend, listWorkspaceDir } = await setup([entry('README.md')])
    await waitFor(() => expect(listWorkspaceDir).toHaveBeenCalledWith('p1', ''))
    const before = listWorkspaceDir.mock.calls.length
    backend.feed.emit('workspace.changed', { project_id: 'p1' })
    await waitFor(() => expect(listWorkspaceDir.mock.calls.length).toBeGreaterThan(before))
  })

  it('takes a file dragged in from the Workspace panel', async () => {
    const { onchange } = await setup([entry('README.md')])
    const data = new Map([['application/x-bruv-workspace-entry', JSON.stringify({ workspaceId: 'w1', path: 'notes/today.md', isDir: false })]])
    const dataTransfer = { types: [...data.keys()], getData: (type: string) => data.get(type) ?? '', dropEffect: 'none' }
    const block = screen.getByRole('button', { name: 'Add files' }).closest('.wsfiles')!
    await fireEvent.dragOver(block, { dataTransfer })
    expect(block).toHaveClass('drag-over')
    await fireEvent.drop(block, { dataTransfer })
    expect(onchange).toHaveBeenCalledExactlyOnceWith({ value: [entry('README.md'), expect.objectContaining({ workspace_id: 'w1', path: 'notes/today.md' })] })
  })
})
