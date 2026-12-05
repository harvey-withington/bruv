import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { CapturePrefs, RepoApi } from '../../lib/api/contract.gen'
import { captureVault, prefs, preview } from '../../lib/capture/fixtures'
import { loadedForm } from '../settingsFixtures'
import CaptureSettingsPanel from './CaptureSettingsPanel.svelte'

async function setup(start: CapturePrefs = prefs(), repo: Partial<RepoApi> = {}) {
  const made = captureVault(preview(), repo, { prefs: start })
  const { form } = await loadedForm({}, false, made.vault)
  render(CaptureSettingsPanel, { form })
  return { ...made, form }
}

describe('CaptureSettingsPanel', () => {
  it('shows how the vault captures, and changes only the working copy until Save', async () => {
    const { form, updateCapturePrefs } = await setup()
    const video = screen.getByRole('combobox', { name: 'Video' })
    expect(video).toHaveValue('fit')
    expect(screen.getByRole('combobox', { name: 'Images' })).toHaveValue('all')
    expect(screen.getByRole('combobox', { name: 'Ask before capturing' })).toHaveValue('triggers')
    expect(screen.getByText(/These defaults belong to this vault, not this device/)).toBeInTheDocument()
    await userEvent.selectOptions(video, 'Always best quality')
    expect(updateCapturePrefs).not.toHaveBeenCalled()
    expect(await form.save()).toEqual([])
    expect(updateCapturePrefs).toHaveBeenCalledExactlyOnceWith(prefs({ videoMode: 'best' }))
  })

  it('takes whole numbers for the sizes, and a budget of at least one', async () => {
    const { form } = await setup()
    const budget = screen.getByRole('spinbutton', { name: 'Budget' })
    await userEvent.clear(budget)
    await userEvent.tab()
    expect(form.capture.draft?.videoBudgetMB).toBe(1)
    const over = screen.getByRole('spinbutton', { name: 'Gallery over (images)' })
    await userEvent.clear(over)
    await userEvent.type(over, '12.7')
    await userEvent.tab()
    expect(form.capture.draft?.triggers.galleryOverCount).toBe(12)
  })

  it('changes one condition and keeps the others, the ones it does not show included', async () => {
    const { form, updateCapturePrefs } = await setup()
    await userEvent.click(screen.getByRole('checkbox', { name: 'Platform blocked the server' }))
    await form.save()
    expect(updateCapturePrefs).toHaveBeenCalledExactlyOnceWith(prefs({ triggers: { ...prefs().triggers, blocked: false } }))
  })

  it('keeps the budget and the conditions on show while they don’t apply, disabled, saying what turns them on', async () => {
    await setup(prefs({ askMode: 'always', videoMode: 'best' }))
    expect(screen.getByRole('spinbutton', { name: 'Budget' })).toBeDisabled()
    expect(screen.getByText('Used when Video is "Best that fits".')).toBeInTheDocument()
    expect(screen.getByRole('spinbutton', { name: 'Video larger than (MB)' })).toBeDisabled()
    expect(screen.getByRole('checkbox', { name: "Platform isn't supported" })).toBeDisabled()
    expect(screen.getByText('Used when Ask before capturing is "When it matters".')).toBeInTheDocument()
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Ask before capturing' }), 'When it matters')
    expect(screen.getByRole('checkbox', { name: "Platform isn't supported" })).toBeEnabled()
  })

  it('says a vault must be open when none is', async () => {
    const { form } = await loadedForm()
    render(CaptureSettingsPanel, { form })
    expect(screen.getByText('Open a vault to set how it captures.')).toBeInTheDocument()
  })

  it('hides the section when the search matches none of its fields', async () => {
    const { form } = await loadedForm()
    render(CaptureSettingsPanel, { form, visible: () => false })
    expect(screen.queryByText('Open a vault to set how it captures.')).not.toBeInTheDocument()
  })
})
