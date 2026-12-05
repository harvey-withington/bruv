import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { TemplatePrefs } from '../../lib/api/contract.gen'
import type { DeckSlide } from '../../lib/slides/deck'
import { postSlide, slide, slideVault } from '../../lib/slides/fixtures'
import SlideEditorDialog from './SlideEditorDialog.svelte'

function setup(editing: DeckSlide, prefs: TemplatePrefs = {}) {
  const { vault } = slideVault({}, { prefs })
  const onsave = vi.fn<(slide: DeckSlide) => void>()
  const onclose = vi.fn()
  render(SlideEditorDialog, { vault, cardId: 'c1', slide: editing, onsave, onclose })
  return { onsave, onclose, preview: screen.getByRole('region', { name: 'Preview' }) }
}

const template = (name: string) => within(screen.getByRole('group', { name: 'Template' })).getByRole('button', { name })
const save = () => userEvent.click(screen.getByRole('button', { name: 'Save' }))

describe('SlideEditorDialog', () => {
  it('edits a slide as a draft beside its preview, and saves it whole', async () => {
    const { onsave, preview } = setup(slide('a', { values: { title: 'Welcome' } }))
    const title = screen.getByRole('textbox', { name: 'Title' })
    await userEvent.clear(title)
    await userEvent.type(title, 'Hello')
    await userEvent.type(screen.getByRole('textbox', { name: 'Subtitle' }), 'World')
    expect(preview).toHaveTextContent('Hello')
    expect(preview).toHaveTextContent('World')
    await userEvent.type(screen.getByRole('textbox', { name: 'Display title' }), 'Opener')
    await userEvent.type(screen.getByRole('textbox', { name: 'Presenter notes' }), 'Smile')
    await userEvent.type(screen.getByRole('spinbutton', { name: 'Duration (seconds)' }), '15')
    await userEvent.click(within(screen.getByRole('group', { name: 'Overflow' })).getByRole('button', { name: 'Scroll' }))
    expect(onsave).not.toHaveBeenCalled()
    await save()
    expect(onsave).toHaveBeenCalledExactlyOnceWith({ id: 'a', contentTypeId: 'title', values: { title: 'Hello', subtitle: 'World' }, title: 'Opener', notes: 'Smile', durationSec: 15, overflow: 'scroll' })
  })

  it('changes the kind of slide, with the fields and templates that go with it', async () => {
    const { onsave } = setup(slide('a', { values: { title: 'Welcome' } }))
    await userEvent.click(within(screen.getByRole('group', { name: 'Content type' })).getByRole('button', { name: 'Quote' }))
    expect(screen.queryByRole('textbox', { name: 'Title' })).toBeNull()
    await userEvent.type(screen.getByRole('textbox', { name: 'Quote' }), 'To be')
    // One template and no link to go by: nothing to choose, as in 1.0.
    expect(screen.queryByRole('group', { name: 'Template' })).toBeNull()
    await save()
    expect(onsave).toHaveBeenCalledExactlyOnceWith({ id: 'a', contentTypeId: 'quote', values: { quote: 'To be' } })
  })

  it('shows a post from the card it is bound to, and says which template Auto comes to', async () => {
    const { preview } = setup(postSlide())
    expect(await screen.findByText('Egg on launch day')).toBeInTheDocument()
    await waitFor(() => expect(preview).toHaveTextContent('We are live.'))
    expect(template('Auto (X Post)')).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getAllByTitle('Unbind').map((button) => button.textContent?.trim())).toContain('Text')
    expect(screen.getByRole('textbox', { name: 'Display title' })).toHaveAttribute('placeholder', 'Egg on launch day')
  })

  it('follows the vault’s preferences for Auto', async () => {
    setup(postSlide(), { urlOverrides: { 'reddit-post': '^https://x\\.com/' }, order: ['reddit-post'] })
    await waitFor(() => expect(template('Auto (Reddit Post)')).toHaveAttribute('aria-pressed', 'true'))
  })

  it('names a template in place of Auto', async () => {
    const { onsave } = setup(postSlide())
    await screen.findByText('Egg on launch day')
    await userEvent.click(template('Reddit Post'))
    await save()
    expect(onsave.mock.lastCall?.[0].templateId).toBe('reddit-post')
  })

  it('unbinds every field when the card is unlinked, leaving the slide its own values', async () => {
    const { onsave } = setup(postSlide())
    await userEvent.click(await screen.findByRole('button', { name: 'Unlink card' }))
    expect(screen.queryByTitle('Unbind')).toBeNull()
    await userEvent.type(screen.getByRole('textbox', { name: 'Text' }), 'Typed here')
    await save()
    expect(onsave).toHaveBeenCalledExactlyOnceWith({ id: 'p1', contentTypeId: 'post', templateId: 'auto', values: { platform: 'twitter', text: 'Typed here' } })
  })

  it('throws the draft away on Cancel, and saves with Ctrl+Enter from a field', async () => {
    const { onsave, onclose } = setup(slide('a'))
    await userEvent.type(screen.getByRole('textbox', { name: 'Presenter notes' }), 'Later{Control>}{Enter}{/Control}')
    expect(onsave).toHaveBeenCalledTimes(1)
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(onclose).toHaveBeenCalledTimes(1)
  })
})
