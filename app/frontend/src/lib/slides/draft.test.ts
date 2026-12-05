import { describe, expect, it } from 'vitest'
import { SlideDraft, attachmentChoices, bindableBlocks, mediaName } from './draft.svelte'
import { HOST, POST_CARD, cardOf, postSlide, slide } from './fixtures'

describe('SlideDraft', () => {
  it('starts as the slide and stores it unchanged', () => {
    const start = postSlide('p', { title: 'Launch', durationSec: 10, notes: 'Wave', overflow: 'scroll' })
    expect(new SlideDraft(start).stored).toEqual(start)
  })

  it('never changes the slide it started from', () => {
    const start = slide('a')
    const draft = new SlideDraft(start)
    draft.setValue('title', 'Changed')
    draft.title = 'Named'
    expect(start).toEqual(slide('a'))
    expect(draft.stored).toEqual({ id: 'a', contentTypeId: 'title', values: { title: 'Changed' }, title: 'Named' })
  })

  it('previews everything typed, and stores only what the kind of slide has', () => {
    const draft = new SlideDraft(slide('a', { values: { title: 'Hello', subtitle: 'World' } }))
    draft.setContentType('quote')
    draft.setValue('quote', 'To be')
    expect(draft.slide.values).toEqual({ title: 'Hello', subtitle: 'World', quote: 'To be' })
    expect(draft.fields.map((field) => field.key)).toEqual(['quote', 'author'])
    expect(draft.stored.values).toEqual({ quote: 'To be' })
  })

  it('drops a template the new kind of slide cannot use, and keeps Auto', () => {
    const named = new SlideDraft(postSlide('p', { templateId: 'reddit-post' }))
    named.setContentType('title')
    expect(named.templateId).toBeUndefined()
    const auto = new SlideDraft(postSlide())
    auto.setContentType('title')
    expect(auto.templateId).toBe('auto')
  })

  it('binds fields to the linked card, and forgets them when the card changes or goes', () => {
    const draft = new SlideDraft(slide('a'))
    draft.link('c2')
    draft.bind('title', 'b-text')
    draft.bind('subtitle', 'b-author')
    draft.unbind('subtitle')
    expect(draft.stored).toMatchObject({ cardId: 'c2', bindings: { title: 'b-text' } })
    draft.link('c2')
    expect(draft.bindings).toEqual({ title: 'b-text' })
    draft.link('c3')
    expect(draft.bindings).toEqual({})
    draft.bind('title', 'b9')
    draft.unlink()
    expect(draft.stored.cardId).toBeUndefined()
    expect(draft.stored.bindings).toBeUndefined()
  })
})

describe('what a field can show', () => {
  it('offers the linked card’s blocks that suit the field', () => {
    expect(bindableBlocks(POST_CARD, 'image').map((block) => block.id)).toEqual(['b-media'])
    expect(bindableBlocks(POST_CARD, 'text').map((block) => block.id)).toEqual(['b-text', 'b-author', 'b-url'])
    expect(bindableBlocks(undefined, 'text')).toEqual([])
  })

  it('offers the attachments that suit it, the deck’s own card’s first', () => {
    const linked = cardOf('c2', 'Post', { file_attachments: [{ id: 'a9', name: 'shot.jpg', mime: 'image/jpeg', size: 1, added_at: '' }] })
    expect(attachmentChoices('image', HOST, linked)).toEqual([
      { ref: 'attachment:c1/a1', name: 'logo.png', linked: false },
      { ref: 'attachment:c2/a9', name: 'shot.jpg', linked: true },
    ])
    expect(attachmentChoices('video', HOST, undefined)).toEqual([{ ref: 'attachment:c1/a2', name: 'intro.mp4', linked: false }])
    expect(attachmentChoices('text', HOST)).toEqual([])
  })

  it('calls an attachment by its file name, and an address by itself', () => {
    expect(mediaName('attachment:c1/a1', HOST)).toBe('logo.png')
    expect(mediaName('attachment:c1/gone', HOST)).toBe('attachment:c1/gone')
    expect(mediaName('https://img.test/a.jpg', HOST)).toBe('https://img.test/a.jpg')
  })
})
