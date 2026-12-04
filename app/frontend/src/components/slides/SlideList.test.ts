import { render, screen, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { DeckSlide } from '../../lib/slides/deck'
import { postSlide, slide, slideVault } from '../../lib/slides/fixtures'
import SlideList from './SlideList.svelte'

function setup(slides: DeckSlide[], current = 0) {
  const { vault } = slideVault()
  const handlers = { onshow: vi.fn(), onedit: vi.fn(), onduplicate: vi.fn(), ondelete: vi.fn(), onmove: vi.fn() }
  render(SlideList, { vault, blockId: 'deck', slides, current, ...handlers })
  return handlers
}

const rows = () => screen.getAllByRole('listitem')

describe('SlideList', () => {
  it('lists the slides in order, each by its name and kind, and marks the one that is up', () => {
    setup([slide('a', { values: { title: 'Welcome' } }), slide('q', { contentTypeId: 'quote', values: { quote: 'To be' }, durationSec: 20 })], 1)
    expect(rows().map((row) => within(row).getByRole('button', { name: /^Show slide/ }).textContent)).toEqual(['1', '2'])
    expect(within(rows()[0]!).getByText('Welcome')).toBeInTheDocument()
    expect(within(rows()[0]!).getByText('Title')).toBeInTheDocument()
    expect(within(rows()[1]!).getByText('Quote')).toBeInTheDocument()
    expect(within(rows()[1]!).getByText('20s')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Show slide 2' })).toHaveAttribute('aria-current', 'true')
    expect(screen.getByRole('button', { name: 'Show slide 1' })).not.toHaveAttribute('aria-current')
  })

  it('calls a slide that shows a card what the card is called now', async () => {
    setup([postSlide()])
    expect(await screen.findByText('Egg on launch day')).toBeInTheDocument()
  })

  it('falls back to the kind of slide, or its id for a kind it does not know', () => {
    setup([slide('a', { values: {} }), slide('h', { contentTypeId: 'hologram', values: {} })])
    expect(within(rows()[0]!).getAllByText('Title')).toHaveLength(2)
    expect(within(rows()[1]!).getAllByText('hologram')).toHaveLength(2)
  })

  it('puts a slide up from its number, and opens it from its name', async () => {
    const first = slide('a', { values: { title: 'Welcome' } })
    const { onshow, onedit } = setup([first, slide('b')])
    await userEvent.click(screen.getByRole('button', { name: 'Show slide 2' }))
    expect(onshow).toHaveBeenCalledExactlyOnceWith(1)
    await userEvent.click(screen.getByText('Welcome'))
    await userEvent.click(screen.getByRole('button', { name: 'Edit the slide Welcome' }))
    expect(onedit.mock.calls).toEqual([[first], [first]])
  })

  it('duplicates a slide, and hands a delete back with the slide’s name to ask about', async () => {
    const first = slide('a', { values: { title: 'Welcome' } })
    const { onduplicate, ondelete } = setup([first])
    await userEvent.click(screen.getByRole('button', { name: 'Duplicate the slide Welcome' }))
    expect(onduplicate).toHaveBeenCalledExactlyOnceWith(first)
    await userEvent.click(screen.getByRole('button', { name: 'Delete the slide Welcome' }))
    expect(ondelete).toHaveBeenCalledExactlyOnceWith(first, 'Welcome')
  })

  it('has a grip on every row to drag it by', () => {
    setup([slide('a'), slide('b')])
    expect(screen.getAllByTitle('Drag to reorder')).toHaveLength(2)
  })
})
