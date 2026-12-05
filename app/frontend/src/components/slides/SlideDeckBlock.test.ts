import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { BlockChange } from '../../lib/blocks/ops'
import { captureDialog } from '../../lib/capture/dialog.svelte'
import { confirmState } from '../../lib/confirm.svelte'
import { asDeck, type DeckSlide } from '../../lib/slides/deck'
import { deckBlock, slide, slideVault } from '../../lib/slides/fixtures'
import SlideDeckBlock from './SlideDeckBlock.svelte'

function setup(slides: DeckSlide[]) {
  const made = slideVault()
  const onchange = vi.fn<(change: BlockChange) => void>()
  render(SlideDeckBlock, { block: deckBlock(slides), onchange, host: { vault: made.vault, cardId: 'c1', cardTitle: 'Monday show', categoryIds: [] } })
  /** The ids of the slides last saved. */
  const saved = () => asDeck(onchange.mock.lastCall?.[0].value).slides
  return { ...made, onchange, saved }
}

beforeEach(() => {
  captureDialog.close()
  confirmState.answer(false)
})

describe('SlideDeckBlock', () => {
  it('says an empty deck is empty, with the console visible but off', () => {
    setup([])
    expect(screen.getByText('No slides yet. Add one below.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Present' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Add slide' })).toBeEnabled()
  })

  it('adds a slide only once it is saved from the editor', async () => {
    const { onchange, saved } = setup([slide('a')])
    await userEvent.click(screen.getByRole('button', { name: 'Add slide' }))
    const editor = screen.getByRole('dialog', { name: 'Edit slide' })
    await userEvent.click(within(editor).getByRole('button', { name: 'Cancel' }))
    expect(onchange).not.toHaveBeenCalled()

    await userEvent.click(screen.getByRole('button', { name: 'Add slide' }))
    await userEvent.type(screen.getByRole('textbox', { name: 'Title' }), 'Thanks')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(saved().map((each) => each.values.title)).toEqual(['Slide a', 'Thanks'])
    expect(screen.queryByRole('dialog', { name: 'Edit slide' })).toBeNull()
  })

  it('opens a slide to edit, and saves it in its place', async () => {
    const { saved } = setup([slide('a'), slide('b')])
    await userEvent.click(screen.getByText('Slide b'))
    const title = screen.getByRole('textbox', { name: 'Title' })
    await userEvent.clear(title)
    await userEvent.type(title, 'Second')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))
    expect(saved()).toEqual([slide('a'), slide('b', { values: { title: 'Second' } })])
  })

  it('duplicates a slide, and deletes one only once the user is sure', async () => {
    const { onchange, saved } = setup([slide('a'), slide('b')])
    await userEvent.click(screen.getByRole('button', { name: 'Duplicate the slide Slide a' }))
    expect(saved().map((each) => each.values.title)).toEqual(['Slide a', 'Slide a', 'Slide b'])
    await userEvent.click(screen.getByRole('button', { name: 'Delete the slide Slide b' }))
    expect(confirmState.pending?.title).toBe('Delete slide "Slide b"?')
    expect(onchange).toHaveBeenCalledTimes(1)
    confirmState.answer(true)
    await waitFor(() => expect(saved()).toEqual([slide('a')]))
  })

  it('puts a slide up from the list, and the console says so', async () => {
    const { updateDeckLiveState } = setup([slide('a'), slide('b'), slide('c')])
    await userEvent.click(screen.getByRole('button', { name: 'Show slide 3' }))
    expect(updateDeckLiveState).toHaveBeenCalledExactlyOnceWith('c1', 'deck', { currentIndex: 2 })
    expect(await screen.findByText('3 / 3')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Show slide 3' })).toHaveAttribute('aria-current', 'true')
  })

  it('starts a capture that adds its post to this deck', async () => {
    setup([slide('a')])
    await userEvent.click(screen.getByRole('button', { name: 'Capture a post' }))
    expect(captureDialog.request).toEqual({ deck: { cardId: 'c1', blockId: 'deck', title: 'Monday show' } })
  })
})
