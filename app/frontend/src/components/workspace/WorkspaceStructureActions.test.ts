import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import WorkspaceStructureActions from './WorkspaceStructureActions.svelte'

describe('WorkspaceStructureActions', () => {
  it('makes a file, a folder or a folder from a template, labelled in the picker', async () => {
    const onnew = vi.fn()
    render(WorkspaceStructureActions, { onnew })
    for (const name of ['New file', 'New folder', 'From template']) {
      const button = screen.getByRole('button', { name })
      expect(button).toHaveTextContent(name)
      await userEvent.click(button)
    }
    expect(onnew.mock.calls).toEqual([['file'], ['folder'], ['template']])
  })

  it('is icons only when compact, named on hover', () => {
    render(WorkspaceStructureActions, { onnew: vi.fn(), compact: true })
    const button = screen.getByRole('button', { name: 'New file' })
    expect(button).toHaveAttribute('title', 'New file')
    expect(button).toHaveTextContent('')
  })
})
