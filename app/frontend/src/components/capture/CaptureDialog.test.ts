import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { Card, CapturePreview, ProjectView, RepoApi } from '../../lib/api/contract.gen'
import type { CaptureRequest } from '../../lib/capture/dialog.svelte'
import { POST, captureVault, captured, image, pendingClip, preview, prefs, video } from '../../lib/capture/fixtures'
import { toasts } from '../../lib/toast.svelte'
import CaptureDialog from './CaptureDialog.svelte'

const DECK = { cardId: 'deck-card', blockId: 'deck-block', title: 'Monday show' }
const NOWHERE = { includeInDeck: false, deckCardID: '', deckBlockID: '', categoryID: '' }

function setup(found: CapturePreview = preview(), options: { request?: CaptureRequest; repo?: Partial<RepoApi>; onProject?: boolean } = {}) {
  const made = captureVault(found, options.repo)
  if (options.onProject) made.vault.view = { project: { id: 'p1', name: 'BRUV' }, categories: [{ id: 'todo', name: 'To do', cards: [] }], tags: [] } as unknown as ProjectView
  const onclose = vi.fn()
  const onopencard = vi.fn()
  render(CaptureDialog, { vault: made.vault, request: options.request ?? {}, onclose, onopencard })
  return { ...made, onclose, onopencard }
}

async function paste(url: string): Promise<void> {
  await userEvent.click(screen.getByRole('textbox', { name: 'Post address' }))
  await userEvent.paste(url)
}

const messages = () => toasts.items.map((toast) => toast.message)
const capture = () => screen.getByRole('button', { name: 'Capture' })

beforeEach(() => {
  toasts.items = []
})

describe('CaptureDialog', () => {
  it('says what it found at the address, captures it, and opens the card', async () => {
    const { createCapture, onclose, onopencard } = setup()
    expect(capture()).toBeDisabled()
    expect(screen.getByText('Paste the link to a post on X, Reddit, Truth Social or YouTube.')).toBeInTheDocument()
    await paste(POST)
    expect(await screen.findByText('A post on X.')).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Card title' })).toHaveValue('Egg on launch day')
    expect(screen.getByText('Good Egg · @egg')).toBeInTheDocument()
    await userEvent.click(capture())
    await waitFor(() => expect(createCapture).toHaveBeenCalledExactlyOnceWith(POST, NOWHERE))
    await waitFor(() => expect(onopencard).toHaveBeenCalledExactlyOnceWith('c9'))
    expect(onclose).toHaveBeenCalledTimes(1)
    expect(messages()).toEqual(['Captured the post'])
  })

  it('sends what the user chose: the title, the quality, the pictures and the category', async () => {
    const { createCapture } = setup(preview({ media: [video(), image('a'), image('b')], shouldAsk: true, askReasons: ['video_large'] }), { onProject: true })
    await paste(POST)
    expect(await screen.findByText('You asked to decide about large videos.')).toBeInTheDocument()
    const title = screen.getByRole('textbox', { name: 'Card title' })
    await userEvent.clear(title)
    await userEvent.type(title, 'Launch day')
    await userEvent.click(screen.getByRole('radio', { name: '1080p · 3.5 GB' }))
    await userEvent.click(screen.getByRole('radio', { name: 'Store the first picture only' }))
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'File in' }), 'To do')
    await userEvent.click(capture())
    await waitFor(() => expect(createCapture).toHaveBeenCalledExactlyOnceWith(POST, { ...NOWHERE, categoryID: 'todo', title: 'Launch day', videoMode: 'fit', videoVariantId: '1080', imageMode: 'first' }))
  })

  it('adds the post to the deck the capture was started from, unless told not to', async () => {
    const { createCapture } = setup(preview(), { request: { deck: DECK, shared: { title: '', text: '', url: POST } } })
    expect(await screen.findByRole('checkbox', { name: 'Add as a slide to Monday show' })).toBeChecked()
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'File in' }), 'Wherever the deck is filed')
    await userEvent.click(capture())
    await waitFor(() => expect(createCapture).toHaveBeenCalledExactlyOnceWith(POST, { includeInDeck: true, deckCardID: 'deck-card', deckBlockID: 'deck-block', categoryID: '__deck__' }))
  })

  it('keeps the deck choice visible but off away from a deck, and says how to get it', () => {
    setup()
    expect(screen.getByRole('checkbox', { name: 'Add as a slide to a deck' })).toBeDisabled()
    expect(screen.getByText('To add the post to a slide deck, start the capture from the deck.')).toBeInTheDocument()
    expect(screen.getByText('Open a project to file the card in one of its categories.')).toBeInTheDocument()
  })

  it('keeps a post the platform refuses as a pending clip, and stays open to show it waiting', async () => {
    const { held, onclose, onopencard } = setup(preview({ blocked: true, blockedError: 'x.com answered 403', title: POST }), {
      repo: { createCapture: async () => captured({ pending: true }) },
    })
    await paste(POST)
    expect(await screen.findByText(/The platform wouldn't let BRUV read this post\..*It said: x\.com answered 403/)).toBeInTheDocument()
    expect(screen.queryByRole('textbox', { name: 'Card title' })).toBeNull()
    held.pending = [pendingClip('c9')]
    await userEvent.click(capture())
    await waitFor(() => expect(messages()).toEqual(['Kept as a pending clip. It is in the list below.']))
    expect(screen.getByRole('textbox', { name: 'Post address' })).toHaveValue('')
    expect(onclose).not.toHaveBeenCalled()
    expect(onopencard).not.toHaveBeenCalled()
  })

  it('saves an address it cannot capture as a card holding the link', async () => {
    const createCard = vi.fn<RepoApi['createCard']>(async () => ({ id: 'c5' }) as Card)
    const updateCard = vi.fn<RepoApi['updateCard']>(async () => ({ id: 'c5' }) as Card)
    const { createCapture, onopencard } = setup(preview({ supported: false, platform: '', title: 'https://example.com/a' }), { repo: { createCard, updateCard } })
    await paste('https://example.com/a')
    expect(await screen.findByText("BRUV can't capture posts from this address. It can be saved as a plain card holding the link.")).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Save link' }))
    await waitFor(() => expect(onopencard).toHaveBeenCalledExactlyOnceWith('c5'))
    expect(createCard).toHaveBeenCalledExactlyOnceWith({ title: 'https://example.com/a', category_id: undefined })
    expect(createCapture).not.toHaveBeenCalled()
    expect(messages()).toEqual(['Saved the link as a card'])
  })

  it('says a check that failed failed, and checks again', async () => {
    const getCapturePreview = vi.fn<RepoApi['getCapturePreview']>().mockRejectedValueOnce(new Error('offline')).mockResolvedValue(preview())
    setup(preview(), { repo: { getCapturePreview }, request: { shared: { title: '', text: '', url: POST } } })
    expect(await screen.findByText("Couldn't check the address: offline")).toBeInTheDocument()
    expect(capture()).toBeDisabled()
    await userEvent.click(screen.getAllByRole('button', { name: 'Try again' })[0]!)
    expect(await screen.findByText('A post on X.')).toBeInTheDocument()
  })

  it('says why a capture failed, and keeps what was chosen', async () => {
    const { onclose } = setup(preview(), { repo: { createCapture: async () => Promise.reject(new Error('the vault is read-only')) } })
    await paste(POST)
    await screen.findByText('A post on X.')
    await userEvent.click(capture())
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't capture the post: the vault is read-only")
    expect(screen.getByRole('textbox', { name: 'Post address' })).toHaveValue(POST)
    expect(onclose).not.toHaveBeenCalled()
  })

  it('tells the user what a capture did other than what was asked', async () => {
    setup(preview(), { repo: { createCapture: async () => captured({ mediaNotes: ['The video is kept as a link: it is 3.5 GB.'] }) } })
    await paste(POST)
    await screen.findByText('A post on X.')
    await userEvent.click(capture())
    await waitFor(() => expect(messages()).toEqual(['The video is kept as a link: it is 3.5 GB.', 'Captured the post']))
  })

  it('captures a share straight away when the vault has nothing to ask', async () => {
    const { createCapture, onopencard } = setup(preview(), { request: { shared: { title: '', text: '', url: POST }, quick: true } })
    await waitFor(() => expect(createCapture).toHaveBeenCalledExactlyOnceWith(POST, NOWHERE))
    await waitFor(() => expect(onopencard).toHaveBeenCalledExactlyOnceWith('c9'))
  })

  it('stops a share for the user when the vault wants a decision', async () => {
    const { createCapture } = setup(preview({ shouldAsk: true, prefs: prefs({ askMode: 'always' }) }), { request: { shared: { title: '', text: '', url: POST }, quick: true } })
    expect(await screen.findByText('A post on X.')).toBeInTheDocument()
    expect(createCapture).not.toHaveBeenCalled()
  })
})
