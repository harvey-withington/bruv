import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { TemplatePrefs } from '../../lib/api/contract.gen'
import { slideVault } from '../../lib/slides/fixtures'
import { loadedForm } from '../settingsFixtures'
import SlideTemplateSettingsPanel from './SlideTemplateSettingsPanel.svelte'

async function setup(prefs: TemplatePrefs = {}) {
  const made = slideVault({}, { prefs })
  const { form } = await loadedForm({}, false, made.vault)
  render(SlideTemplateSettingsPanel, { form })
  return { ...made, form }
}

const names = () => screen.getAllByRole('listitem').map((row) => row.querySelector('.tpl-name')?.textContent)

describe('SlideTemplateSettingsPanel', () => {
  it('lists the templates Auto chooses between, in the order it tries them', async () => {
    await setup({ order: ['yt-video'] })
    expect(names()).toEqual(['YouTube Video', 'X Post', 'Truth Social Post', 'Reddit Post'])
    // Each shows its own pattern until the vault gives it another.
    expect(screen.getByRole('textbox', { name: 'Pattern for X Post' })).toHaveAttribute('placeholder', '^https?://(mobile\\.)?(twitter|x)\\.com/')
    // Reset is offered only for a pattern of the vault's own.
    expect(screen.queryByRole('button', { name: 'Reset the pattern for X Post' })).not.toBeInTheDocument()
    expect(screen.getAllByText('URL pattern')).toHaveLength(4)
  })

  it('keeps a pattern of the vault’s own in the working copy until Save, and resets it', async () => {
    const { form, updateSlideTemplatePrefs } = await setup()
    await userEvent.type(screen.getByRole('textbox', { name: 'Pattern for X Post' }), '^https://nitter\\.net/')
    await userEvent.tab()
    expect(updateSlideTemplatePrefs).not.toHaveBeenCalled()
    expect(form.slideTemplates.draft?.urlOverrides).toEqual({ 'x-post': '^https://nitter\\.net/' })
    await userEvent.click(screen.getByRole('button', { name: 'Reset the pattern for X Post' }))
    expect(form.slideTemplates.draft?.urlOverrides).toEqual({})
    await userEvent.type(screen.getByRole('textbox', { name: 'Pattern for Reddit Post' }), 'reddit')
    expect(await form.save()).toEqual([])
    expect(updateSlideTemplatePrefs).toHaveBeenCalledExactlyOnceWith({ urlOverrides: { 'reddit-post': 'reddit' } })
  })

  it('says a pattern that is not one will not be used', async () => {
    await setup({ urlOverrides: { 'reddit-post': '([' } })
    expect(screen.getByRole('alert')).toHaveTextContent('Invalid pattern — the built-in one stays in effect.')
    expect(screen.getByRole('textbox', { name: 'Pattern for Reddit Post' })).toHaveAttribute('aria-invalid', 'true')
  })

  it('says so as an invalid pattern is typed', async () => {
    await setup()
    await userEvent.type(screen.getByRole('textbox', { name: 'Pattern for X Post' }), '[[')
    expect(screen.getByRole('alert')).toHaveTextContent('Invalid pattern')
  })

  it('shows nothing when the search matches no slide template setting', async () => {
    const { form } = await loadedForm({}, false, slideVault({}, { prefs: {} }).vault)
    render(SlideTemplateSettingsPanel, { form, visible: () => false })
    expect(screen.queryByRole('list')).not.toBeInTheDocument()
  })

  it('says a vault must be open when none is', async () => {
    const { form } = await loadedForm()
    render(SlideTemplateSettingsPanel, { form })
    expect(screen.getByText('Open a vault to set how its slides pick a template.')).toBeInTheDocument()
  })
})
