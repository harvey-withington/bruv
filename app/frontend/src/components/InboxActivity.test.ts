import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Activity } from '../lib/api/contract.gen'
import { mockBackend, type Stubs } from '../lib/api/mock'
import { boardFilter } from '../lib/boardFilter.svelte'
import { VaultStore } from '../lib/vault.svelte'
import { tree } from './cardFixtures'
import InboxActivity from './InboxActivity.svelte'

const place = { brand_id: 'b1', brand_name: 'Good Egg', stream_id: 's1', stream_name: 'Apps', project_id: 'p1', project_name: 'BRUV', category_id: 'todo', category_name: 'To do' }
const entry = (id: string, patch: Partial<Activity> = {}): Activity => ({ id, timestamp: new Date(Date.now() - 5 * 60_000).toISOString(), actor_id: 'u1', actor: 'Harvey', actor_type: 'user', action: 'created', card_id: 'c1', card_title: 'Buy eggs', card_exists: true, place, ...patch })
const entries = [
  entry('e1'),
  entry('e2', { action: 'updated_title', card_id: 'c2', card_title: 'Call the bank', place: null }),
  entry('e3', { action: 'commented', card_id: 'c3', card_title: 'Old plan', card_exists: false, actor: 'Claude', actor_type: 'llm' }),
]

async function setup(repo: Stubs['repo'] = {}) {
  const vault = new VaultStore('r1', mockBackend({ repo: { getTree: async () => tree, listActivity: async () => entries, ...repo } }).repo('r1'))
  await Promise.all([vault.loadTree(), vault.activity.refresh()])
  const onopencard = vi.fn()
  const onshowproject = vi.fn()
  render(InboxActivity, { vault, onopencard, onshowproject })
  return { vault, onopencard, onshowproject }
}

beforeEach(() => boardFilter.reset())

describe('InboxActivity', () => {
  it('says who did what to which card, where and when', async () => {
    await setup()
    const rows = screen.getAllByRole('listitem')
    expect(rows[0]).toHaveTextContent(/Harvey\s+created\s+Buy eggs/)
    expect(rows[0]).toHaveTextContent('Good Egg › Apps › BRUV › To do')
    expect(rows[0]).toHaveTextContent('5m ago')
    expect(rows[1]).toHaveTextContent(/Harvey\s+renamed\s+Call the bank/)
    expect(rows[2]).toHaveTextContent(/Claude\s+commented on\s+Old plan/)
    expect(screen.getByLabelText('AI')).toBeInTheDocument()
  })

  it('opens the card while it exists, and goes to its project', async () => {
    const { onopencard, onshowproject } = await setup()
    await userEvent.click(screen.getByRole('button', { name: 'Buy eggs' }))
    expect(onopencard).toHaveBeenCalledWith('c1')
    expect(screen.queryByRole('button', { name: 'Old plan' })).toBeNull()
    expect(screen.getByText('(deleted)')).toBeInTheDocument()
    await userEvent.click(screen.getAllByRole('button', { name: 'Good Egg › Apps › BRUV › To do' })[0]!)
    expect(onshowproject).toHaveBeenCalledWith('p1')
  })

  it('narrows to what the search matches, and says when nothing does', async () => {
    await setup()
    boardFilter.query = 'claude'
    expect(await screen.findByText('1 of 3')).toBeInTheDocument()
    boardFilter.query = 'zebra'
    expect(await screen.findByText('No activity matches.')).toBeInTheDocument()
  })

  it('says when there is none, and shows a failed load as a failure', async () => {
    const listActivity = vi.fn<() => Promise<Activity[]>>().mockResolvedValueOnce([]).mockRejectedValue(new Error('disk on fire'))
    const { vault } = await setup({ listActivity })
    expect(screen.getByText(/No activity yet/)).toBeInTheDocument()
    await vault.activity.refresh()
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load the activity: disk on fire")
  })
})
