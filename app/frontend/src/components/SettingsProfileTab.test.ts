import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { loadedForm } from './settingsFixtures'
import SettingsProfileTab from './SettingsProfileTab.svelte'

describe('SettingsProfileTab', () => {
  it('edits who uses the server in the working copy', async () => {
    const { form, updateProfile } = await loadedForm()
    render(SettingsProfileTab, { form })
    const name = screen.getByLabelText('Display Name')
    expect(name).toHaveValue('Harvey')
    await userEvent.clear(name)
    await userEvent.type(name, 'Harv')
    await userEvent.type(screen.getByLabelText('Role'), 'Maker')
    await userEvent.type(screen.getByLabelText('Bio'), 'Builds things')
    expect(form.profile.draft).toMatchObject({ display_name: 'Harv', role: 'Maker', bio: 'Builds things' })
    expect(updateProfile).not.toHaveBeenCalled()
  })

  it('adds and removes areas of expertise', async () => {
    const { form } = await loadedForm()
    render(SettingsProfileTab, { form })
    await userEvent.type(screen.getByRole('textbox', { name: 'Add an area of expertise' }), 'Svelte{Enter}')
    expect(form.profile.draft?.expertise).toEqual(['Go', 'Svelte'])
    await userEvent.click(screen.getByRole('button', { name: 'Remove Go' }))
    expect(form.profile.draft?.expertise).toEqual(['Svelte'])
  })
})
