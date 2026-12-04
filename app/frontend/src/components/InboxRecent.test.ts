import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Place, RecentCard } from '../lib/api/contract.gen'
import { mockBackend, type Stubs } from '../lib/api/mock'
import { boardFilter } from '../lib/boardFilter.svelte'
import { VaultStore } from '../lib/vault.svelte'
import { tree } from './cardFixtures'
import InboxRecent from './InboxRecent.svelte'

const place = (patch: Partial<Place> = {}): Place => ({ brand_id: 'b1', brand_name: 'Good Egg', stream_id: 's1', stream_name: 'Apps', project_id: 'p1', project_name: 'BRUV', category_id: 'todo', category_name: 'To do', ...patch })
const card = (id: string, title: string, places: Place[]): RecentCard => ({ id, type: '', title, tags: [], project_tag_ids: [], due_date: null, has_description: false, checklist_done: 0, checklist_total: 0, attachment_count: 0, updated_at: '', places })
const cards = [card('a', 'Buy eggs', [place(), place({ category_id: 'done', category_name: 'Done' })]), card('b', 'Call the bank', []), card('c', 'Old plan', [place({ project_id: 'gone', project_name: 'Gone' })])]

async function setup(repo: Stubs['repo'] = {}) {
  const vault = new VaultStore('r1', mockBackend({ repo: { getTree: async () => tree, listRecentCards: async () => cards, ...repo } }).repo('r1'))
  await Promise.all([vault.loadTree(), vault.recent.refresh()])
  const onopencard = vi.fn()
  const onshowproject = vi.fn()
  render(InboxRecent, { vault, onopencard, onshowproject })
  return { vault, onopencard, onshowproject }
}

beforeEach(() => boardFilter.reset())

describe('InboxRecent', () => {
  it('lists the cards changed last, each under where it is filed, and opens one', async () => {
    const { onopencard } = await setup()
    expect(screen.getByRole('region', { name: 'Recently updated' })).toHaveTextContent('3')
    expect(screen.getByText('+1')).toHaveAttribute('title', 'Also in: Good Egg › Apps › BRUV › Done')
    expect(screen.getByText('Unfiled')).toBeInTheDocument()
    await userEvent.click(screen.getByTitle('Buy eggs'))
    expect(onopencard).toHaveBeenCalledWith('a')
  })

  it('goes to the project a card is filed in, when the project is still there', async () => {
    const { onshowproject } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Good Egg › Apps › BRUV › To do' }))
    expect(onshowproject).toHaveBeenCalledWith('p1')
    expect(screen.queryByRole('button', { name: /Gone/ })).toBeNull()
    expect(screen.getByText('Good Egg › Apps › Gone › To do')).toBeInTheDocument()
  })

  it('narrows to what the search matches, and says when nothing does', async () => {
    await setup()
    boardFilter.query = 'bank'
    expect(await screen.findByText('1 of 3')).toBeInTheDocument()
    expect(screen.queryByTitle('Buy eggs')).toBeNull()
    boardFilter.query = 'zebra'
    expect(await screen.findByText('No recent cards match.')).toBeInTheDocument()
  })

  it('says when there are none, and shows a failed load as a failure', async () => {
    const listRecentCards = vi.fn<() => Promise<RecentCard[]>>().mockResolvedValueOnce([]).mockRejectedValue(new Error('disk on fire'))
    const { vault } = await setup({ listRecentCards })
    expect(screen.getByText(/No cards yet/)).toBeInTheDocument()
    await vault.recent.refresh()
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load the recent cards: disk on fire")
  })
})
