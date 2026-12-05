import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { RepoApi, TemplatePrefs } from '../../lib/api/contract.gen'
import { session } from '../../lib/session.svelte'
import { slideVault } from '../../lib/slides/fixtures'
import { toasts } from '../../lib/toast.svelte'
import SlideTemplateSettingsPanel from './SlideTemplateSettingsPanel.svelte'

function setup(prefs: TemplatePrefs = {}, repo: Partial<RepoApi> = {}) {
  const made = slideVault(repo, { prefs })
  session.vault = made.vault
  render(SlideTemplateSettingsPanel)
  return made
}

const names = () => screen.getAllByRole('listitem').map((row) => row.querySelector('.tpl-name')?.textContent)
const ORDER = ['x-post', 'truth-post', 'reddit-post', 'yt-video']

beforeEach(() => {
  toasts.items = []
})
afterEach(() => {
  session.vault = null
})

describe('SlideTemplateSettingsPanel', () => {
  it('lists the templates Auto chooses between, in the order it tries them', async () => {
    setup({ order: ['yt-video'] })
    await screen.findByText('YouTube Video')
    expect(names()).toEqual(['YouTube Video', 'X Post', 'Truth Social Post', 'Reddit Post'])
    // Each shows its own pattern until the vault gives it another.
    expect(screen.getByRole('textbox', { name: 'Pattern for X Post' })).toHaveAttribute('placeholder', '^https?://(mobile\\.)?(twitter|x)\\.com/')
    // Reset is offered only for a pattern of the vault's own.
    expect(screen.queryByRole('button', { name: 'Reset the pattern for X Post' })).not.toBeInTheDocument()
    expect(screen.getAllByText('URL pattern')).toHaveLength(4)
  })

  it('saves a pattern of the vault’s own when the field is left, and resets it', async () => {
    const { updateSlideTemplatePrefs } = setup()
    const pattern = await screen.findByRole('textbox', { name: 'Pattern for X Post' })
    await userEvent.type(pattern, '^https://nitter\\.net/')
    expect(updateSlideTemplatePrefs).not.toHaveBeenCalled()
    await userEvent.tab()
    await waitFor(() => expect(updateSlideTemplatePrefs).toHaveBeenCalledExactlyOnceWith({ order: ORDER, urlOverrides: { 'x-post': '^https://nitter\\.net/' } }))
    const reset = await screen.findByRole('button', { name: 'Reset the pattern for X Post' })
    expect(reset).toHaveTextContent('Reset')
    await waitFor(() => expect(reset).toBeEnabled())
    await userEvent.click(reset)
    await waitFor(() => expect(updateSlideTemplatePrefs).toHaveBeenLastCalledWith({ order: ORDER, urlOverrides: {} }))
  })

  it('says a pattern that is not one will not be used', async () => {
    setup({ urlOverrides: { 'reddit-post': '([' } })
    expect(await screen.findByRole('alert')).toHaveTextContent('Invalid pattern — the built-in one stays in effect.')
    expect(screen.getByRole('textbox', { name: 'Pattern for Reddit Post' })).toHaveAttribute('aria-invalid', 'true')
  })

  it('says so as an invalid pattern is typed, before it is saved', async () => {
    const { updateSlideTemplatePrefs } = setup()
    await userEvent.type(await screen.findByRole('textbox', { name: 'Pattern for X Post' }), '[[')
    expect(screen.getByRole('alert')).toHaveTextContent('Invalid pattern')
    expect(updateSlideTemplatePrefs).not.toHaveBeenCalled()
  })

  it('shows nothing when the search matches no slide template setting', () => {
    session.vault = slideVault({}, { prefs: {} }).vault
    render(SlideTemplateSettingsPanel, { visible: () => false })
    expect(screen.queryByRole('list')).not.toBeInTheDocument()
  })

  it('says a change could not be saved, and shows what the vault still holds', async () => {
    setup({}, { updateSlideTemplatePrefs: async () => Promise.reject(new Error('the vault is read-only')) })
    await userEvent.type(await screen.findByRole('textbox', { name: 'Pattern for X Post' }), 'abc')
    await userEvent.tab()
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't save the slide template settings: the vault is read-only"]))
    await waitFor(() => expect(screen.getByRole('textbox', { name: 'Pattern for X Post' })).toHaveValue(''))
  })

  it('says why the settings could not be read, and reads them again', async () => {
    const getSlideTemplatePrefs = vi.fn<RepoApi['getSlideTemplatePrefs']>().mockRejectedValueOnce(new Error('offline')).mockResolvedValue({})
    setup({}, { getSlideTemplatePrefs })
    expect(await screen.findByText("Couldn't load the slide template settings: offline")).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByText('X Post')).toBeInTheDocument()
  })

  it('says a vault must be open when none is', () => {
    render(SlideTemplateSettingsPanel)
    expect(screen.getByText('Open a vault to set how its slides pick a template.')).toBeInTheDocument()
  })
})
