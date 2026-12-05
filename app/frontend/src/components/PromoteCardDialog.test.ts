import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { PromotedProject, RepoApi } from '../lib/api/contract.gen'
import { toasts } from '../lib/toast.svelte'
import { card, NOW, openVault } from './cardFixtures'
import PromoteCardDialog from './PromoteCardDialog.svelte'

const node = (id: string, name: string) => ({ id, name, slug: id, position: 0, created_at: NOW, updated_at: NOW })
const promoted: PromotedProject = { project: { ...node('p2', 'Buy eggs'), stream_id: 's1', brand_id: 'b1' }, category: { ...node('ideas', 'Ideas'), project_id: 'p2' } }

async function setup(description = '', repo: Partial<RepoApi> = {}) {
  const createProjectFromCard = vi.fn(async () => promoted)
  const { vault } = await openVault({}, { createProjectFromCard, ...repo })
  const onpromoted = vi.fn()
  const onclose = vi.fn()
  render(PromoteCardDialog, { vault, card: card({ description }), onpromoted, onclose })
  const name = screen.getByLabelText('Project name') as HTMLInputElement
  await waitFor(() => expect(name).toHaveFocus())
  return { createProjectFromCard, onpromoted, onclose, name }
}

beforeEach(() => (toasts.items = []))

describe('PromoteCardDialog', () => {
  it('starts from the card: its title, selected, and the first stream', async () => {
    const { name } = await setup()
    expect(name).toHaveValue('Buy eggs')
    expect(name.selectionEnd).toBe('Buy eggs'.length)
    expect(screen.getByLabelText('Brand')).toHaveDisplayValue('Good Egg')
    expect(screen.getByLabelText('Stream')).toHaveDisplayValue('Apps')
    expect(screen.queryByRole('checkbox')).toBeNull()
  })

  it('makes the project on Enter and hands it back', async () => {
    const { createProjectFromCard, onpromoted } = await setup()
    await userEvent.keyboard('Breakfast{Enter}')
    expect(createProjectFromCard).toHaveBeenCalledExactlyOnceWith('c1', { stream_id: 's1', name: 'Breakfast', copy_description: false })
    await waitFor(() => expect(onpromoted).toHaveBeenCalledExactlyOnceWith(promoted))
  })

  it('offers the description only when the card has one, and off to begin with', async () => {
    const { createProjectFromCard } = await setup('Six, free range.')
    const copy = screen.getByRole('checkbox', { name: "Use the card's description as the project description" })
    expect(copy).not.toBeChecked()
    await userEvent.click(copy)
    await userEvent.click(screen.getByRole('button', { name: 'Promote' }))
    expect(createProjectFromCard).toHaveBeenCalledExactlyOnceWith('c1', { stream_id: 's1', name: 'Buy eggs', copy_description: true })
  })

  it('needs a name', async () => {
    const { createProjectFromCard, name } = await setup()
    await userEvent.clear(name)
    expect(screen.getByRole('button', { name: 'Promote' })).toBeDisabled()
    await userEvent.keyboard('{Enter}')
    expect(createProjectFromCard).not.toHaveBeenCalled()
  })

  it('says so with no stream to put it in', async () => {
    await setup('', { getTree: async () => ({ brands: [] }) })
    expect(screen.getByText('No streams yet — create a brand and stream first.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Promote' })).toBeDisabled()
  })

  it('shows a failure and stays open', async () => {
    const { onpromoted } = await setup('', { createProjectFromCard: async () => Promise.reject(new Error('disk full')) })
    await userEvent.click(screen.getByRole('button', { name: 'Promote' }))
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toContain("Couldn't promote the card: disk full"))
    expect(onpromoted).not.toHaveBeenCalled()
    expect(screen.getByRole('button', { name: 'Promote' })).toBeEnabled()
  })
})
