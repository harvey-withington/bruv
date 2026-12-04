import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { WorkspaceTree } from '../../lib/workspace/tree.svelte'
import WorkspaceToolbar from './WorkspaceToolbar.svelte'

async function setup(reindexing = false) {
  const tree = new WorkspaceTree(async (dir) => (dir === '' ? [{ path: 'notes', is_dir: true }] : []))
  await tree.ensure('')
  await tree.ensure('notes')
  const handlers = { onnew: vi.fn(), onreindex: vi.fn(), ondetach: vi.fn() }
  render(WorkspaceToolbar, { tree, reindexing, ...handlers })
  return { tree, ...handlers }
}

describe('WorkspaceToolbar', () => {
  it("makes a file, a folder or a folder from a template in the workspace's own folder", async () => {
    const { onnew } = await setup()
    for (const name of ['New file', 'New folder', 'New from template']) await userEvent.click(screen.getByRole('button', { name }))
    expect(onnew.mock.calls).toEqual([['file'], ['folder'], ['template']])
  })

  it('unfolds what has been read and folds everything', async () => {
    const { tree } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Expand what has been read' }))
    expect(tree.isOpen('notes')).toBe(true)
    await userEvent.click(screen.getByRole('button', { name: 'Collapse all' }))
    expect(tree.isOpen('notes')).toBe(false)
  })

  it('keeps one folder open at a time when asked, on the device', async () => {
    const { tree } = await setup()
    const accordion = screen.getByRole('button', { name: 'Keep one folder open at a time' })
    expect(accordion).toHaveAttribute('aria-pressed', 'false')
    await userEvent.click(accordion)
    expect(accordion).toHaveAttribute('aria-pressed', 'true')
    expect([tree.accordion, localStorage.getItem('bruv-workspace-tree-accordion')]).toEqual([true, 'true'])
  })

  it('rebuilds the index and disconnects through whoever shows it', async () => {
    const { onreindex, ondetach } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Rebuild the index' }))
    await userEvent.click(screen.getByRole('button', { name: 'Disconnect' }))
    expect([onreindex.mock.calls.length, ondetach.mock.calls.length]).toEqual([1, 1])
  })

  it('waits while the folder is being read again', async () => {
    await setup(true)
    expect(screen.getByRole('button', { name: 'Rebuild the index' })).toBeDisabled()
  })
})
