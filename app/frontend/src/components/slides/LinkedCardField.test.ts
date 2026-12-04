import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { RecentCard, RepoApi } from '../../lib/api/contract.gen'
import { slideVault } from '../../lib/slides/fixtures'
import LinkedCardField from './LinkedCardField.svelte'

const recent = (id: string, title: string) => ({ id, title, places: [] }) as unknown as RecentCard
const hit = (card_id: string, title: string) => ({ card_id, title, type: 'note', project_context: '' })

function setup(cardId?: string, repo: Partial<RepoApi> = {}) {
  const listRecentCards = vi.fn<RepoApi['listRecentCards']>(async () => [recent('c1', 'Monday show'), recent('c2', 'Egg on launch day'), recent('c3', '')])
  const searchCards = vi.fn<RepoApi['searchCards']>(async () => [hit('c4', 'Launch plan')])
  const { vault } = slideVault({ listRecentCards, searchCards, ...repo })
  const onlink = vi.fn()
  const onunlink = vi.fn()
  render(LinkedCardField, { vault, hostCardId: 'c1', cardId, onlink, onunlink })
  return { onlink, onunlink, searchCards }
}

describe('LinkedCardField', () => {
  it('offers the cards touched last, but not the one the deck is on', async () => {
    const { onlink } = setup()
    expect(screen.getByText('A slide that shows a card can take its fields from the card’s blocks.'.replace('’', "'"))).toBeInTheDocument()
    await userEvent.click(screen.getByRole('searchbox', { name: 'Card it shows' }))
    const results = await screen.findByRole('list', { name: 'Cards to link' })
    expect([...results.querySelectorAll('button')].map((button) => button.textContent)).toEqual(['Egg on launch day', 'Untitled card'])
    await userEvent.click(screen.getByRole('button', { name: 'Egg on launch day' }))
    expect(onlink).toHaveBeenCalledExactlyOnceWith('c2')
  })

  it('searches for what is typed, and says when nothing matches', async () => {
    const { searchCards } = setup()
    await userEvent.type(screen.getByRole('searchbox', { name: 'Card it shows' }), 'launch')
    expect(await screen.findByRole('button', { name: 'Launch plan' })).toBeInTheDocument()
    expect(searchCards).toHaveBeenLastCalledWith('launch', 8)
    searchCards.mockResolvedValue([])
    await userEvent.type(screen.getByRole('searchbox', { name: 'Card it shows' }), 'x')
    expect(await screen.findByText('No card matches.')).toBeInTheDocument()
  })

  it('says why the cards could not be searched', async () => {
    setup(undefined, { listRecentCards: async () => Promise.reject(new Error('offline')) })
    await userEvent.click(screen.getByRole('searchbox', { name: 'Card it shows' }))
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't search the cards: offline")
  })

  it('names the linked card by its title now, and unlinks it', async () => {
    const { onunlink } = setup('c2')
    expect(await screen.findByText('Egg on launch day')).toBeInTheDocument()
    expect(screen.queryByRole('searchbox')).toBeNull()
    await userEvent.click(screen.getByRole('button', { name: 'Unlink the card' }))
    expect(onunlink).toHaveBeenCalledTimes(1)
  })
})
