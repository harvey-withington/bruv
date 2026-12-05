import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { CardSearchResult, RecentCard, RepoApi } from '../lib/api/contract.gen'
import { mentionable, mentions } from '../lib/mentions.svelte'
import { openVault } from './cardFixtures'
import MentionPicker from './MentionPicker.svelte'

const hit = (card_id: string, title: string): CardSearchResult => ({ card_id, title, type: 'task', project_context: 'Good Egg › Apps › BRUV' })
const place = { brand_id: 'b1', brand_name: 'Good Egg', stream_id: 's1', stream_name: 'Apps', project_id: 'p1', project_name: 'BRUV', category_id: 'todo', category_name: 'To do' }
const touched = (id: string, title: string, places = [place]): RecentCard => ({ id, title, type: 'task', tags: [], project_tag_ids: [], due_date: null, has_description: false, checklist_done: 0, checklist_total: 0, attachment_count: 0, updated_at: '2027-01-01T00:00:00Z', places })
const recent = [touched('c1', 'Buy eggs'), touched('c2', 'Boil [two] eggs', [])]

async function setup(repo: Partial<RepoApi> = {}) {
  const searchCards = vi.fn(async () => [hit('c7', 'Egg timer')])
  const { vault } = await openVault({}, { searchCards, listRecentCards: async () => recent, ...repo })
  const field = document.createElement('textarea')
  document.body.append(field)
  mentionable(field)
  await userEvent.type(field, 'see @')
  render(MentionPicker, { vault })
  await waitFor(() => expect(screen.getByLabelText('Search cards & projects…')).toHaveFocus())
  return { field, searchCards }
}

const options = () => screen.getAllByRole('option').map((option) => option.textContent?.replace(/\s+/g, ' ').trim())

afterEach(() => {
  mentions.field = null
  document.body.replaceChildren()
})

describe('MentionPicker', () => {
  it('offers the cards changed last, each with its type and place', async () => {
    await setup()
    await waitFor(() => expect(options()).toEqual(['Task Buy eggs Good Egg › Apps › BRUV', 'Task Boil [two] eggs']))
  })

  it('puts the highlighted card in the field on Enter, and goes back to it', async () => {
    const { field } = await setup()
    await screen.findByText('Buy eggs')
    await userEvent.keyboard('{ArrowDown}{Enter}')
    expect(field.value).toBe('see [Boil \\[two\\] eggs](bruv:card:c2) ')
    expect(field).toHaveFocus()
    expect(mentions.field).toBeNull()
  })

  it('searches cards and projects as you type', async () => {
    const { field, searchCards } = await setup()
    await userEvent.keyboard('egg')
    await screen.findByText('Egg timer')
    expect(searchCards).toHaveBeenLastCalledWith('egg', 8)
    expect(options()).toEqual(['Task Egg timer Good Egg › Apps › BRUV', 'project Good Egg / Apps / BRUV'])
    await userEvent.click(screen.getByText('Good Egg / Apps / BRUV', { selector: '.mention-label' }))
    expect(field.value).toBe('see [Good Egg / Apps / BRUV](bruv:project:p1) ')
  })

  it('says so when nothing matches what is typed', async () => {
    await setup({ searchCards: async () => [] })
    await userEvent.keyboard('zzz')
    expect(await screen.findByText('No results found')).toBeInTheDocument()
  })

  it('says so when the cards cannot be read', async () => {
    await setup({ listRecentCards: async () => Promise.reject(new Error('offline')) })
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load cards")
  })

  it('closes on Escape, leaving the @ and the caret in the field', async () => {
    const { field } = await setup()
    await userEvent.keyboard('{Escape}')
    expect(mentions.field).toBeNull()
    expect(field.value).toBe('see @')
    expect(field).toHaveFocus()
  })
})
