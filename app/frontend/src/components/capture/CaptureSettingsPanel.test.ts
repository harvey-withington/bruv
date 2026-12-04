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
    expect(await screen.findByRole('radio', { name: /The best that fits/ })).toBeChecked()
    expect(screen.getByRole('radio', { name: /Store every picture/ })).toBeChecked()
    expect(screen.getByRole('radio', { name: /Ask when it matters/ })).toBeChecked()
    await userEvent.click(screen.getByRole('radio', { name: /The best quality/ }))
    await waitFor(() => expect(updateCapturePrefs).toHaveBeenLastCalledWith(prefs({ videoMode: 'best' })))
    await waitFor(() => expect(screen.getByRole('radio', { name: /The best quality/ })).toBeChecked())
  })

  it('takes whole numbers for the sizes, and a budget of at least one', async () => {
    const { updateCapturePrefs } = setup()
    const budget = await screen.findByRole('spinbutton', { name: 'Largest video to store, in MB' })
    await userEvent.clear(budget)
    await userEvent.tab()
    await waitFor(() => expect(updateCapturePrefs).toHaveBeenLastCalledWith(prefs({ videoBudgetMB: 1 })))
    const over = screen.getByRole('spinbutton', { name: 'A post has more pictures than' })
    await waitFor(() => expect(over).toBeEnabled())
    await userEvent.clear(over)
    await userEvent.type(over, '12.7')
    await userEvent.tab()
    await waitFor(() => expect(updateCapturePrefs).toHaveBeenLastCalledWith(expect.objectContaining({ triggers: expect.objectContaining({ galleryOverCount: 12 }) })))
  })

  it('changes one condition and keeps the others, the ones it does not show included', async () => {
    const { updateCapturePrefs } = setup()
    await userEvent.click(await screen.findByRole('switch', { name: 'The platform refuses BRUV, so the post would be a pending clip' }))
    await waitFor(() => expect(updateCapturePrefs).toHaveBeenCalledExactlyOnceWith(prefs({ triggers: { ...prefs().triggers, blocked: false } })))
  })

  it('keeps the conditions visible but off when they do not apply, and says when they do', async () => {
    setup(prefs({ askMode: 'always' }))
    expect(await screen.findByText('These apply when BRUV asks only when it matters.')).toBeInTheDocument()
    expect(screen.getByRole('spinbutton', { name: 'The video to store is larger than, in MB' })).toBeDisabled()
    expect(screen.getByRole('switch', { name: "BRUV can't capture the address, so it would be a plain link" })).toBeDisabled()
  })

  it('says a change could not be saved, and shows what the vault still holds', async () => {
    setup(prefs(), { updateCapturePrefs: async () => Promise.reject(new Error('the vault is read-only')) })
    await userEvent.click(await screen.findByRole('radio', { name: /Never ask/ }))
    await waitFor(() => expect(toasts.items.map((toast) => toast.message)).toEqual(["Couldn't save the capture settings: the vault is read-only"]))
    await waitFor(() => expect(screen.getByRole('radio', { name: /Ask when it matters/ })).toBeChecked())
  })

  it('says why the settings could not be read, and reads them again', async () => {
    const getCapturePrefs = vi.fn<RepoApi['getCapturePrefs']>().mockRejectedValueOnce(new Error('offline')).mockResolvedValue(prefs())
    setup(prefs(), { getCapturePrefs })
    expect(await screen.findByText("Couldn't load the capture settings: offline")).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByRole('radio', { name: /Never ask/ })).toBeInTheDocument()
  })

  it('says a vault must be open when none is', () => {
    render(CaptureSettingsPanel)
    expect(screen.getByText('Open a vault to set how it captures.')).toBeInTheDocument()
  })
})
