import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { WorkspaceTree } from '../../lib/workspace/tree.svelte'
import WorkspaceToolbar from './WorkspaceToolbar.svelte'

async function setup() {
  const tree = new WorkspaceTree(async (dir) => (dir === '' ? [{ path: 'notes', is_dir: true }] : []))
  await tree.ensure('')
  await tree.ensure('notes')
  const onnew = vi.fn()
  render(WorkspaceToolbar, { tree, onnew })
  return { tree, onnew }
}

describe('WorkspaceToolbar', () => {
  it("is 1.0's Files heading, making a file, a folder or a folder from a template in the workspace's own folder", async () => {
    const { onnew } = await setup()
    expect(screen.getByRole('toolbar', { name: 'Files' })).toHaveTextContent('Files')
    for (const name of ['New file', 'New folder', 'From template']) await userEvent.click(screen.getByRole('button', { name }))
    expect(onnew.mock.calls).toEqual([['file'], ['folder'], ['template']])
  })

  it('unfolds the folders already read and folds everything', async () => {
    const { tree } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Expand loaded folders' }))
    expect(tree.isOpen('notes')).toBe(true)
    await userEvent.click(screen.getByRole('button', { name: 'Collapse all' }))
    expect(tree.isOpen('notes')).toBe(false)
  })

  it('switches between one folder open at a time and many, kept on the device', async () => {
    const { tree } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Multi-expand mode' }))
    expect([tree.accordion, localStorage.getItem('bruv-workspace-tree-accordion')]).toEqual([true, 'true'])
    const single = screen.getByRole('button', { name: 'Single-expand mode' })
    expect(single).toHaveAttribute('title', 'Single-expand mode: One item open at a time. Click to switch to multi-expand.')
    await userEvent.click(single)
    expect(tree.accordion).toBe(false)
  })
})
