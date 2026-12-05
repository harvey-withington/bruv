import { render, screen, waitFor } from '@testing-library/svelte'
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
    await userEvent.click(screen.getByRole('searchbox', { name: 'Linked card' }))
    const results = await screen.findByRole('list', { name: 'Cards to link' })
    expect([...results.querySelectorAll('button')].map((button) => button.textContent)).toEqual(['Egg on launch day', 'Untitled card'])
    await userEvent.click(screen.getByRole('button', { name: 'Egg on launch day' }))
    expect(onlink).toHaveBeenCalledExactlyOnceWith('c2')
  })

  it('closes the list on Escape', async () => {
    setup()
    await userEvent.click(screen.getByRole('searchbox', { name: 'Linked card' }))
    await screen.findByRole('list', { name: 'Cards to link' })
    await userEvent.keyboard('{Escape}')
    expect(screen.queryByRole('list', { name: 'Cards to link' })).toBeNull()
  })

  it('searches for what is typed, and lists nothing when nothing matches', async () => {
    const { searchCards } = setup()
    await userEvent.type(screen.getByRole('searchbox', { name: 'Linked card' }), 'launch')
    expect(await screen.findByRole('button', { name: 'Launch plan' })).toBeInTheDocument()
    expect(searchCards).toHaveBeenLastCalledWith('launch', 8)
    searchCards.mockResolvedValue([])
    await userEvent.type(screen.getByRole('searchbox', { name: 'Linked card' }), 'x')
    await waitFor(() => expect(screen.queryByRole('list', { name: 'Cards to link' })).toBeNull())
  })

  it('says why the cards could not be searched', async () => {
    setup(undefined, { listRecentCards: async () => Promise.reject(new Error('offline')) })
    await userEvent.click(screen.getByRole('searchbox', { name: 'Linked card' }))
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't search the cards: offline")
  })

  it('names the linked card by its title now, and unlinks it', async () => {
    const { onunlink } = setup('c2')
    expect(await screen.findByText('Egg on launch day')).toBeInTheDocument()
    expect(screen.queryByRole('searchbox')).toBeNull()
    expect(screen.getByText("Bind fields to this card's blocks with the link icon.")).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Unlink card' }))
    expect(onunlink).toHaveBeenCalledTimes(1)
  })
})
