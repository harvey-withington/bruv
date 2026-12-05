import { describe, expect, it } from 'vitest'
import { captured, image, preview, prefs, video } from './fixtures'
import { askReasons, captureOptions, captureWarnings, defaultChoices, linkDescription, platformName, sharedFromLocation, sharedPost, sizeText, targetOptions, type CaptureTarget } from './options'

const NOWHERE: CaptureTarget = { categoryId: '', deck: null }
const DECK = { cardId: 'deck-card', blockId: 'deck-block', title: 'Monday show' }

describe('defaultChoices', () => {
  it('chooses nothing for media the post does not have', () => {
    expect(defaultChoices(preview())).toEqual({ title: 'Egg on launch day', video: null, imageMode: null })
  })

  it('starts on the quality the vault would take', () => {
    expect(defaultChoices(preview({ media: [video()] })).video).toEqual({ kind: 'variant', id: '720' })
  })

  it('links a video none of whose qualities fit, rather than storing the biggest', () => {
    expect(defaultChoices(preview({ media: [video({ defaultVariantId: '' })] })).video).toEqual({ kind: 'link' })
  })

  it('stores a video that came with no qualities to pick from', () => {
    expect(defaultChoices(preview({ media: [video({ variants: [], defaultVariantId: undefined })] })).video).toEqual({ kind: 'variant', id: '' })
  })

  it.each(['link', 'skip'] as const)('follows a vault that would %s videos', (videoMode) => {
    expect(defaultChoices(preview({ media: [video()], prefs: prefs({ videoMode }) })).video).toEqual({ kind: videoMode })
  })

  it('takes the vault’s way with pictures, and stores them all when it has none', () => {
    expect(defaultChoices(preview({ media: [image('a')], prefs: prefs({ imageMode: 'first' }) })).imageMode).toBe('first')
    expect(defaultChoices(preview({ media: [image('a')], prefs: prefs({ imageMode: '' }) })).imageMode).toBe('all')
  })
})

describe('captureOptions', () => {
  it('sends only the target when nothing was decided', () => {
    const found = preview()
    expect(captureOptions(NOWHERE, defaultChoices(found), found)).toEqual({ includeInDeck: false, deckCardID: '', deckBlockID: '', categoryID: '' })
  })

  it('names the deck and the category the card goes to', () => {
    expect(targetOptions({ categoryId: 'todo', deck: DECK })).toEqual({ includeInDeck: true, deckCardID: 'deck-card', deckBlockID: 'deck-block', categoryID: 'todo' })
  })

  it('sends the title only when it was changed', () => {
    const found = preview()
    expect(captureOptions(NOWHERE, { ...defaultChoices(found), title: '  Launch day  ' }, found).title).toBe('Launch day')
    expect(captureOptions(NOWHERE, { ...defaultChoices(found), title: '' }, found).title).toBeUndefined()
  })

  it('says "store it" outright for a quality the user picked', () => {
    const found = preview({ media: [video()], prefs: prefs({ videoMode: 'skip' }) })
    const options = captureOptions(NOWHERE, { ...defaultChoices(found), video: { kind: 'variant', id: '1080' } }, found)
    expect(options).toMatchObject({ videoMode: 'fit', videoVariantId: '1080' })
  })

  it('sends a video kept as a link or left out, and what to do with the pictures', () => {
    const found = preview({ media: [video(), image('a'), image('b')] })
    const options = captureOptions(NOWHERE, { ...defaultChoices(found), video: { kind: 'link' }, imageMode: 'first' }, found)
    expect(options).toMatchObject({ videoMode: 'link', imageMode: 'first' })
    expect(options.videoVariantId).toBeUndefined()
  })
})

describe('what the user is told', () => {
  it('reads sizes as a person does, and says nothing of a size it does not know', () => {
    expect(sizeText(40 * 1024 * 1024)).toBe('40.0 MB')
    expect(sizeText(0)).toBe('')
    expect(sizeText(undefined)).toBe('')
  })

  it('names the platforms it knows, and gives the id of one it does not', () => {
    expect(platformName('truthsocial')).toBe('Truth Social')
    expect(platformName('mastodon')).toBe('mastodon')
  })

  it('says why the vault wants a decision, once for each reason it knows', () => {
    expect(askReasons(preview({ askReasons: ['video_large', 'video_large', 'from_the_future'] }))).toEqual(['You asked to decide about large videos.'])
  })

  it('warns of everything a capture did other than what was asked', () => {
    const options = targetOptions({ categoryId: 'todo', deck: DECK })
    const result = captured({ pinFailed: true, pinError: 'To do takes only tasks', mediaNotes: ['The video is kept as a link: it is 3.5 GB.'] })
    expect(captureWarnings(result, options)).toEqual(['The card was captured but not pinned, and is in the Inbox: To do takes only tasks', 'The video is kept as a link: it is 3.5 GB.', 'The card was captured, but its slide could not be added to the deck.'])
    expect(captureWarnings(captured({ slideAppended: true }), options)).toEqual([])
    // A pending clip's slide is bound already: nothing went missing.
    expect(captureWarnings(captured({ pending: true }), options)).toEqual([])
  })
})

describe('a share from another app', () => {
  it('keeps an address that was given as one', () => {
    expect(sharedPost('Title', 'Some words', ' https://x.com/a/status/1 ')).toEqual({ title: 'Title', text: 'Some words', url: 'https://x.com/a/status/1' })
  })

  it('lifts the address out of the text when it came there', () => {
    expect(sharedPost('', 'Check this out https://youtu.be/abc123.', '')).toEqual({ title: '', text: 'Check this out', url: 'https://youtu.be/abc123' })
    expect(sharedPost('', 'No link here', '')).toEqual({ title: '', text: 'No link here', url: '' })
  })

  it('reads a share from the address the app was opened at', () => {
    expect(sharedFromLocation({ pathname: '/share', search: '?title=Hi&text=Look%20https%3A%2F%2Fx.com%2Fa%2Fstatus%2F1' })).toEqual({ title: 'Hi', text: 'Look', url: 'https://x.com/a/status/1' })
    expect(sharedFromLocation({ pathname: '/share', search: '' })).toBeNull()
    expect(sharedFromLocation({ pathname: '/', search: '?url=https%3A%2F%2Fx.com' })).toBeNull()
  })

  it('describes a link card with the address and what came with it, once', () => {
    expect(linkDescription({ title: '', text: 'Worth a read', url: 'https://example.com' })).toBe('https://example.com\n\nWorth a read')
    expect(linkDescription({ title: '', text: 'https://example.com', url: 'https://example.com' })).toBe('https://example.com')
  })
})
