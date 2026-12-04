import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { PendingEdit } from '../../lib/api/contract.gen'
import ChatEdits from './ChatEdits.svelte'

const edit = (id: string, label: string, patch: Partial<PendingEdit> = {}): PendingEdit => ({ id, tool: 'set_card_title', input: {}, label, detail: `${label} in full`, status: 'pending', ...patch })

function setup(edits: PendingEdit[], busy = false) {
  const onsettle = vi.fn<(accept: string[], reject: string[]) => void>()
  render(ChatEdits, { edits, busy, onsettle })
  return { onsettle }
}

describe('ChatEdits', () => {
  it('applies the changes left ticked, and leaves the rest waiting', async () => {
    const { onsettle } = setup([edit('e1', 'Rename to Launch'), edit('e2', 'Tag as urgent')])
    expect(screen.getByRole('group', { name: 'Suggested changes' })).toBeInTheDocument()
    expect(screen.getByRole('checkbox', { name: 'Rename to Launch' })).toBeChecked()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Tag as urgent' }))
    await userEvent.click(screen.getByRole('button', { name: 'Apply (1)' }))
    expect(onsettle).toHaveBeenCalledExactlyOnceWith(['e1'], [])
  })

  it('rejects everything still waiting', async () => {
    const { onsettle } = setup([edit('e1', 'Rename'), edit('e2', 'Tag'), edit('e3', 'Move', { status: 'accepted' })])
    await userEvent.click(screen.getByRole('button', { name: 'Reject all' }))
    expect(onsettle).toHaveBeenCalledExactlyOnceWith([], ['e1', 'e2'])
  })

  it('has nothing to apply once every change is unticked', async () => {
    setup([edit('e1', 'Rename')])
    await userEvent.click(screen.getByRole('checkbox', { name: 'Rename' }))
    expect(screen.getByRole('button', { name: 'Apply (0)' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Reject all' })).toBeEnabled()
  })

  it('says how each settled change ended, and why one was refused', () => {
    setup([edit('e1', 'Rename', { status: 'accepted' }), edit('e2', 'Tag', { status: 'rejected' }), edit('e3', 'Move', { status: 'failed', error: 'that category takes only tasks' })])
    expect(screen.getByText('Made')).toBeInTheDocument()
    expect(screen.getByText('Rejected')).toBeInTheDocument()
    expect(screen.getByText('Refused')).toBeInTheDocument()
    expect(screen.getByText('that category takes only tasks')).toBeInTheDocument()
    expect(screen.queryByRole('checkbox')).toBeNull()
    expect(screen.queryByRole('button')).toBeNull()
  })

  it('waits while an answer is being sent', () => {
    setup([edit('e1', 'Rename')], true)
    expect(screen.getByRole('checkbox', { name: 'Rename' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Apply (1)' })).toBeDisabled()
  })
})
