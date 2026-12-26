import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { session } from '../lib/session.svelte'
import ServerNameField from './ServerNameField.svelte'
import { loadedForm } from './settingsFixtures'

afterEach(() => vi.restoreAllMocks())

async function setup(named: boolean) {
  vi.spyOn(session, 'serverPlace', 'get').mockReturnValue('RIPPED')
  vi.spyOn(session, 'identity', 'get').mockReturnValue(named ? { name: 'RIPPED', computer: 'RIPPED' } : null)
  const { form } = await loadedForm()
  const preferences = form.preferences.draft!
  render(ServerNameField, { preferences })
  return preferences
}

describe('ServerNameField', () => {
  it("names the server, its computer's name standing in while it is empty", async () => {
    const preferences = await setup(true)
    const field = screen.getByLabelText("Server's name")
    expect(field).toHaveAttribute('placeholder', 'RIPPED')
    expect(screen.getByText(/What BRUV on RIPPED is called on every device/)).toBeInTheDocument()
    await userEvent.type(field, 'Den')
    expect(preferences.server_name).toBe('Den')
  })

  it('stays in sight, off, saying why, with a server too old to have a name', async () => {
    await setup(false)
    expect(screen.getByLabelText("Server's name")).toBeDisabled()
    expect(screen.getByText(/runs an older BRUV/)).toBeInTheDocument()
  })
})
