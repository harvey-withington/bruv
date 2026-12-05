import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { PendingEdit } from '../../lib/api/contract.gen'
import ChatEdits from './ChatEdits.svelte'

const edit = (id: string, label: string, patch: Partial<PendingEdit> = {}): PendingEdit => ({ id, tool: 'set_card_title', input: {}, label, detail: `${label} in full`, status: 'pending', ...patch })

function setup(edits: PendingEdit[], options: { busy?: boolean; project?: boolean } = {}) {
  const onsettle = vi.fn<(accept: string[], reject: string[]) => void>()
  render(ChatEdits, { edits, onsettle, ...options })
  return { onsettle }
}

describe('ChatEdits', () => {
  it('applies the edits left ticked, and drops the rest', async () => {
    const { onsettle } = setup([edit('e1', 'Rename to Launch'), edit('e2', 'Tag as urgent')])
    expect(screen.getByRole('group', { name: 'Suggested edits' })).toBeInTheDocument()
    expect(screen.getByRole('checkbox', { name: 'Rename to Launch' })).toBeChecked()
    expect(screen.getByText('Rename to Launch in full')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Tag as urgent' }))
    expect(screen.getByRole('checkbox', { name: 'Select all' })).toBePartiallyChecked()
    await userEvent.click(screen.getByRole('button', { name: 'Apply' }))
    expect(onsettle).toHaveBeenCalledExactlyOnceWith(['e1'], ['e2'])
  })

  it('ticks and unticks them all at once', async () => {
    setup([edit('e1', 'Rename'), edit('e2', 'Tag')])
    await userEvent.click(screen.getByRole('checkbox', { name: 'Select all' }))
    expect(screen.getByRole('checkbox', { name: 'Rename' })).not.toBeChecked()
    expect(screen.getByRole('button', { name: 'Apply' })).toBeDisabled()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Select all' }))
    expect(screen.getByRole('checkbox', { name: 'Tag' })).toBeChecked()
  })

  it('rejects everything still waiting', async () => {
    const { onsettle } = setup([edit('e1', 'Rename'), edit('e2', 'Tag'), edit('e3', 'Move', { status: 'accepted' })])
    await userEvent.click(screen.getByRole('button', { name: 'Reject all' }))
    expect(onsettle).toHaveBeenCalledExactlyOnceWith([], ['e1', 'e2'])
  })

  it('counts the cards a project chat would change', () => {
    setup([edit('e1', 'Rename', { input: { card_id: 'c1' } }), edit('e2', 'Tag', { input: { card_id: 'c2' } })], { project: true })
    expect(screen.getByText('2 cards')).toBeInTheDocument()
  })

  it('says how each settled edit ended, and why one was refused', async () => {
    setup([edit('e1', 'Rename', { status: 'accepted' }), edit('e2', 'Tag', { status: 'rejected' }), edit('e3', 'Move', { status: 'failed', error: 'that category takes only tasks' })])
    expect(screen.getByRole('img', { name: 'Accepted' })).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'Rejected' })).toBeInTheDocument()
    expect(screen.getByText('that category takes only tasks')).toBeInTheDocument()
    await userEvent.hover(screen.getByRole('img', { name: 'Failed' }))
    expect(screen.getByText('Not applied: that category takes only tasks')).toBeInTheDocument()
    expect(screen.queryByRole('checkbox')).toBeNull()
    expect(screen.queryByRole('button')).toBeNull()
  })

  it('waits while an answer is being sent', () => {
    setup([edit('e1', 'Rename')], { busy: true })
    expect(screen.getByRole('checkbox', { name: 'Rename' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Apply' })).toBeDisabled()
  })
})
