import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { CardSummary, ProjectTag, ProjectView, RepoApi } from '../lib/api/contract.gen'
import { mockBackend } from '../lib/api/mock'
import { confirmState } from '../lib/confirm.svelte'
import { toasts } from '../lib/toast.svelte'
import { VaultStore } from '../lib/vault.svelte'
import ProjectTagsDialog from './ProjectTagsDialog.svelte'

const NOW = '2027-01-01T00:00:00Z'
const card = (id: string, tags: string[]): CardSummary => ({ id, type: 'note', title: id, tags, project_tag_ids: [], due_date: null, has_description: false, checklist_done: 0, checklist_total: 0, attachment_count: 0, updated_at: NOW })
const urgent: ProjectTag = { id: 't1', name: 'Urgent', color: '#eb5a46' }
const later: ProjectTag = { id: 't2', name: 'Later', color: '#0079bf' }

function view(tags: ProjectTag[]): ProjectView {
  const category = (id: string, cards: CardSummary[]) => ({ id, project_id: 'p1', name: id, slug: id, position: 0, created_at: NOW, updated_at: NOW, cards })
  return {
    project: { id: 'p1', stream_id: 's1', brand_id: 'b1', name: 'BRUV', slug: 'bruv', position: 0, created_at: NOW, updated_at: NOW },
    // One card is filed twice: it still counts once.
    categories: [category('todo', [card('a', ['urgent']), card('b', ['Urgent'])]), category('done', [card('a', ['urgent'])])],
    tags,
  }
}

async function setup(repo: Partial<RepoApi> = {}, tags: ProjectTag[] = [urgent, later]) {
  const vault = new VaultStore('r1', mockBackend({ repo: { getProjectView: async () => view(tags), ...repo } }).repo('r1'))
  await vault.showProject('p1')
  const onclose = vi.fn()
  render(ProjectTagsDialog, { vault, onclose })
  const search = screen.getByLabelText('Search or create tag...')
  await waitFor(() => expect(search).toHaveFocus())
  return { vault, onclose, search }
}

const row = (name: string) => screen.getByText(name).closest('li') as HTMLElement
const rows = () => within(screen.getByRole('list')).getAllByRole('listitem').map((row) => row.textContent?.replace(/\s+/g, ' ').trim())

beforeEach(() => {
  confirmState.answer(false)
  toasts.items = []
})

describe('ProjectTagsDialog', () => {
  it('lists the tags with how many cards carry each', async () => {
    await setup()
    expect(rows()).toEqual(['Urgent 2', 'Later unused'])
  })

  it('says so when the project has no tags', async () => {
    await setup({}, [])
    expect(screen.getByText('No tags yet')).toBeInTheDocument()
  })

  it('narrows as you type, and offers to create a name that is new', async () => {
    const createProjectTag = vi.fn(async () => [urgent, later, { id: 't3', name: 'Soon', color: '#61bd4f' }])
    const { search } = await setup({ createProjectTag })
    await userEvent.keyboard('urg')
    expect(rows()).toEqual(['Urgent 2', 'Create "urg"'])
    await userEvent.clear(search)
    await userEvent.keyboard('LATER')
    expect(rows()).toEqual(['Later unused'])
    await userEvent.clear(search)
    await userEvent.keyboard('Soon{Enter}')
    expect(createProjectTag).toHaveBeenCalledExactlyOnceWith('p1', { name: 'Soon' })
    await waitFor(() => expect(rows()).toEqual(['Urgent 2', 'Later unused', 'Soon unused']))
    expect(search).toHaveValue('')
  })

  it('renames a tag in place', async () => {
    const updateProjectTag = vi.fn(async () => [{ ...urgent, name: 'Now' }, later])
    await setup({ updateProjectTag })
    await userEvent.click(screen.getByRole('button', { name: 'Rename tag Urgent' }))
    await userEvent.keyboard('Now{Enter}')
    expect(updateProjectTag).toHaveBeenCalledExactlyOnceWith('p1', 't1', { name: 'Now' })
    await waitFor(() => expect(rows()[0]).toBe('Now unused'))
  })

  it('changes a colour from the swatches under the tag', async () => {
    const updateProjectTag = vi.fn(async () => [{ ...urgent, color: '#61bd4f' }, later])
    await setup({ updateProjectTag })
    await userEvent.click(within(row('Urgent')).getByRole('button', { name: 'Change tag color' }))
    expect(screen.getByRole('radio', { name: '#eb5a46' })).toBeChecked()
    await userEvent.click(screen.getByRole('radio', { name: '#61bd4f' }))
    expect(updateProjectTag).toHaveBeenCalledExactlyOnceWith('p1', 't1', { color: '#61bd4f' })
    expect(screen.queryByRole('radiogroup')).toBeNull()
  })

  it('asks before deleting, saying how many cards lose the tag', async () => {
    const deleteProjectTag = vi.fn(async () => [later])
    await setup({ deleteProjectTag })
    await userEvent.click(within(row('Urgent')).getByRole('button', { name: 'Remove from project' }))
    expect(confirmState.pending?.title).toBe('Delete tag "Urgent"?')
    expect(confirmState.pending?.message).toBe('This tag is used on 2 card(s). It will be removed from all of them.')
    confirmState.answer(false)
    await userEvent.click(within(row('Later')).getByRole('button', { name: 'Remove from project' }))
    expect(confirmState.pending?.title).toBe('Delete the unused tag "Later"?')
    expect(deleteProjectTag).not.toHaveBeenCalled()
    confirmState.answer(true)
    await waitFor(() => expect(deleteProjectTag).toHaveBeenCalledExactlyOnceWith('p1', 't2'))
  })

  it('shows a failure and keeps what was typed', async () => {
    const { search } = await setup({ createProjectTag: async () => Promise.reject(new Error('disk full')) })
    await userEvent.keyboard('Soon{Enter}')
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toContain("Couldn't create that tag: disk full"))
    expect(search).toHaveValue('Soon')
  })

  it('empties the field on Escape, then closes', async () => {
    const { onclose, search } = await setup()
    await userEvent.keyboard('urg{Escape}')
    expect(search).toHaveValue('')
    expect(onclose).not.toHaveBeenCalled()
    await userEvent.keyboard('{Escape}')
    expect(onclose).toHaveBeenCalledOnce()
  })
})
