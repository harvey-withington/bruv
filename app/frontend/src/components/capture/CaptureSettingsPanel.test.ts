import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { CapturePrefs, RepoApi } from '../../lib/api/contract.gen'
import { captureVault, prefs, preview } from '../../lib/capture/fixtures'
import { session } from '../../lib/session.svelte'
import { toasts } from '../../lib/toast.svelte'
import CaptureSettingsPanel from './CaptureSettingsPanel.svelte'

function setup(start: CapturePrefs = prefs(), repo: Partial<RepoApi> = {}) {
  const made = captureVault(preview(), repo, { prefs: start })
  session.vault = made.vault
  render(CaptureSettingsPanel)
  return made
}

beforeEach(() => {
  toasts.items = []
})
afterEach(() => {
  session.vault = null
})

describe('CaptureSettingsPanel', () => {
  it('shows how the vault captures, and saves each change as it is made', async () => {
    const { updateCapturePrefs } = setup()
    const video = await screen.findByRole('combobox', { name: 'Video' })
    expect(video).toHaveValue('fit')
    expect(screen.getByRole('combobox', { name: 'Images' })).toHaveValue('all')
    expect(screen.getByRole('combobox', { name: 'Ask before capturing' })).toHaveValue('triggers')
    expect(screen.getByText(/These defaults belong to this vault, not this device/)).toBeInTheDocument()
    await userEvent.selectOptions(video, 'Always best quality')
    await waitFor(() => expect(updateCapturePrefs).toHaveBeenLastCalledWith(prefs({ videoMode: 'best' })))
    await waitFor(() => expect(screen.getByRole('combobox', { name: 'Video' })).toHaveValue('best'))
  })

  it('takes whole numbers for the sizes, and a budget of at least one', async () => {
    const { updateCapturePrefs } = setup()
    const budget = await screen.findByRole('spinbutton', { name: /^Budget/ })
    await userEvent.clear(budget)
    await userEvent.tab()
    await waitFor(() => expect(updateCapturePrefs).toHaveBeenLastCalledWith(prefs({ videoBudgetMB: 1 })))
    const over = screen.getByRole('spinbutton', { name: /^Gallery over \(images\)/ })
    await waitFor(() => expect(over).toBeEnabled())
    await userEvent.clear(over)
    await userEvent.type(over, '12.7')
    await userEvent.tab()
    await waitFor(() => expect(updateCapturePrefs).toHaveBeenLastCalledWith(expect.objectContaining({ triggers: expect.objectContaining({ galleryOverCount: 12 }) })))
  })

  it('changes one condition and keeps the others, the ones it does not show included', async () => {
    const { updateCapturePrefs } = setup()
    await userEvent.click(await screen.findByRole('checkbox', { name: 'Platform blocked the server' }))
    await waitFor(() => expect(updateCapturePrefs).toHaveBeenCalledExactlyOnceWith(prefs({ triggers: { ...prefs().triggers, blocked: false } })))
  })

  it('shows the budget only for the best that fits, and the conditions only when it asks when it matters', async () => {
    setup(prefs({ askMode: 'always', videoMode: 'best' }))
    expect(await screen.findByRole('combobox', { name: 'Ask before capturing' })).toHaveValue('always')
    expect(screen.queryByRole('spinbutton', { name: /^Budget/ })).not.toBeInTheDocument()
    expect(screen.queryByRole('spinbutton', { name: /^Video larger than/ })).not.toBeInTheDocument()
    expect(screen.queryByRole('checkbox', { name: "Platform isn't supported" })).not.toBeInTheDocument()
  })

  it('says a change could not be saved, and shows what the vault still holds', async () => {
    setup(prefs(), { updateCapturePrefs: async () => Promise.reject(new Error('the vault is read-only')) })
    await userEvent.selectOptions(await screen.findByRole('combobox', { name: 'Ask before capturing' }), 'Never')
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't save the capture settings: the vault is read-only"]))
    await waitFor(() => expect(screen.getByRole('combobox', { name: 'Ask before capturing' })).toHaveValue('triggers'))
  })

  it('says why the settings could not be read, and reads them again', async () => {
    const getCapturePrefs = vi.fn<RepoApi['getCapturePrefs']>().mockRejectedValueOnce(new Error('offline')).mockResolvedValue(prefs())
    setup(prefs(), { getCapturePrefs })
    expect(await screen.findByText("Couldn't load the capture settings: offline")).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('combobox', { name: 'Ask before capturing' })).toBeInTheDocument()
  })

  it('says a vault must be open when none is', () => {
    render(CaptureSettingsPanel)
    expect(screen.getByText('Open a vault to set how it captures.')).toBeInTheDocument()
  })

  it('hides the section when the search matches none of its fields', () => {
    setup()
    document.body.innerHTML = ''
    render(CaptureSettingsPanel, { visible: () => false })
    expect(screen.queryByText('Open a vault to set how it captures.')).not.toBeInTheDocument()
    expect(screen.queryByRole('combobox')).not.toBeInTheDocument()
  })
})
