import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { DeckLiveState, RepoApi } from '../../lib/api/contract.gen'
import type { DeckSlide } from '../../lib/slides/deck'
import { postSlide, slide, slideVault } from '../../lib/slides/fixtures'
import { toasts } from '../../lib/toast.svelte'
import DeckConsole from './DeckConsole.svelte'

function setup(slides: DeckSlide[], start: { live?: DeckLiveState; presenting?: string[]; repo?: Partial<RepoApi> } = {}) {
  const made = slideVault(start.repo, start)
  render(DeckConsole, { vault: made.vault, cardId: 'c1', blockId: 'deck', slides })
  return made
}

const button = (name: string) => screen.getByRole('button', { name })
const messages = () => toasts.items.map((toast) => toast.message)
const three = [slide('a'), slide('b'), slide('c')]

beforeEach(() => {
  toasts.items = []
})
afterEach(() => vi.unstubAllGlobals())

describe('DeckConsole', () => {
  it('says which slide is up and moves between them, stopping at the ends', async () => {
    const { updateDeckLiveState } = setup(three)
    expect(await screen.findByText('1 / 3')).toBeInTheDocument()
    expect(button('Previous slide')).toBeDisabled()
    await userEvent.click(button('Next slide'))
    expect(updateDeckLiveState).toHaveBeenLastCalledWith('c1', 'deck', { currentIndex: 1 })
    expect(screen.getByText('2 / 3')).toBeInTheDocument()
    await userEvent.click(button('Next slide'))
    expect(button('Next slide')).toBeDisabled()
    await userEvent.click(button('Previous slide'))
    expect(screen.getByText('2 / 3')).toBeInTheDocument()
  })

  it('starts where the presentation is, and follows another device', async () => {
    const { backend } = setup(three, { live: { currentIndex: 2 } })
    expect(await screen.findByText('3 / 3')).toBeInTheDocument()
    backend.feed.emit('deck.live', { card_id: 'c1', block_id: 'deck', state: { currentIndex: 0 } })
    expect(await screen.findByText('1 / 3')).toBeInTheDocument()
  })

  it('switches the output on and off, and shows when it is on', async () => {
    const { updatePresenting } = setup(three)
    const present = button('Present')
    expect(present).toHaveAttribute('title', 'Switch the output on: the output page shows this deck')
    await userEvent.click(present)
    expect(updatePresenting).toHaveBeenCalledExactlyOnceWith('c1', true)
    const stop = await screen.findByRole('button', { name: 'Stop' })
    expect(stop).toHaveAttribute('aria-pressed', 'true')
    await userEvent.click(stop)
    expect(updatePresenting).toHaveBeenLastCalledWith('c1', false)
  })

  it('knows the output was already on', async () => {
    setup(three, { presenting: ['c1'] })
    expect(await screen.findByRole('button', { name: 'Stop' })).toBeInTheDocument()
  })

  it('plays, pauses and enlarges the video of the slide that is up', async () => {
    const { updateDeckLiveState } = setup([slide('v', { contentTypeId: 'video', values: { video: 'https://v.test/a.mp4' } })])
    await userEvent.click(button('Play the video'))
    expect(updateDeckLiveState).toHaveBeenLastCalledWith('c1', 'deck', { currentIndex: 0, videoSeq: 1, videoAction: 'play' })
    await userEvent.click(button('Fill the output with the video'))
    expect(updateDeckLiveState).toHaveBeenLastCalledWith('c1', 'deck', { currentIndex: 0, videoSeq: 1, videoAction: 'play', videoFull: true })
    await userEvent.click(button('Pause the video'))
    expect(updateDeckLiveState).toHaveBeenLastCalledWith('c1', 'deck', { currentIndex: 0, videoSeq: 2, videoAction: 'pause', videoFull: true })
    expect(screen.queryByRole('button', { name: 'Fill the output with the picture' })).toBeNull()
  })

  it('steps through the gallery of a slide whose pictures are on the card it shows', async () => {
    const { updateDeckLiveState } = setup([postSlide()])
    await userEvent.click(await screen.findByRole('button', { name: 'Next picture' }))
    expect(updateDeckLiveState).toHaveBeenLastCalledWith('c1', 'deck', { currentIndex: 0, carouselSeq: 1, carouselDir: 1 })
    await userEvent.click(button('Previous picture'))
    expect(updateDeckLiveState).toHaveBeenLastCalledWith('c1', 'deck', { currentIndex: 0, carouselSeq: 2, carouselDir: -1 })
    await userEvent.click(button('Fill the output with the picture'))
    expect(button('Put the picture back in its slide')).toHaveAttribute('aria-pressed', 'true')
  })

  it('pages a slide that scrolls, and offers a slide of words nothing more', async () => {
    const { updateDeckLiveState } = setup([slide('s', { overflow: 'scroll' }), slide('b')])
    await userEvent.click(button('Scroll the slide down'))
    expect(updateDeckLiveState).toHaveBeenLastCalledWith('c1', 'deck', { currentIndex: 0, scrollSeq: 1, scrollDir: 1 })
    await userEvent.click(button('Next slide'))
    expect(screen.queryByRole('button', { name: 'Scroll the slide down' })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Play the video' })).toBeNull()
  })

  it('opens the output page, and copies its address for a browser source', async () => {
    const open = vi.fn()
    const writeText = vi.fn(async () => undefined)
    vi.stubGlobal('open', open)
    vi.stubGlobal('navigator', { ...navigator, clipboard: { writeText } })
    setup(three)
    const address = `${location.origin}/present/c1?sig=abc`
    await userEvent.click(button('Open the output in a browser'))
    await waitFor(() => expect(open).toHaveBeenCalledExactlyOnceWith(address, '_blank', 'noopener'))
    await userEvent.click(button('Copy the output link, for a browser source in OBS'))
    await waitFor(() => expect(writeText).toHaveBeenCalledExactlyOnceWith(address))
    expect(messages()).toEqual(['Copied the output link'])
  })

  it('puts the slide back and says why when the server refuses a command', async () => {
    setup(three, { repo: { updateDeckLiveState: async () => Promise.reject(new Error('offline')) } })
    await userEvent.click(button('Next slide'))
    await waitFor(() => expect(messages()).toEqual(["Couldn't tell the output: offline"]))
    expect(screen.getByText('1 / 3')).toBeInTheDocument()
  })

  it('stays visible but off for a deck with no slides, and says what is missing', () => {
    setup([])
    expect(button('Present')).toBeDisabled()
    expect(button('Present')).toHaveAttribute('title', 'Add a slide first')
    expect(button('Next slide')).toBeDisabled()
    expect(button('Open the output in a browser')).toBeDisabled()
    expect(screen.getByText('0 / 0')).toBeInTheDocument()
  })
})
