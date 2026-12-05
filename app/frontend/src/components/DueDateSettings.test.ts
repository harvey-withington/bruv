import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { session } from '../lib/session.svelte'
import { desktopSession } from '../lib/thisComputer.fixtures'
import DueDateSettings from './DueDateSettings.svelte'
import { loadedForm } from './settingsFixtures'

async function setup() {
  const made = await loadedForm()
  render(DueDateSettings, { form: made.form })
  return made
}

beforeEach(() => {
  session.close()
})

describe('DueDateSettings', () => {
  it('shows when and how reminders are sent, the app itself always', async () => {
    await setup()
    expect(screen.getByRole('switch', { name: 'Send due-date reminders' })).toHaveAttribute('aria-checked', 'true')
    expect(screen.getByLabelText('24 hours before')).toBeChecked()
    expect(screen.getByLabelText('When overdue')).not.toBeChecked()
    expect(screen.getByLabelText('The app')).toBeChecked()
    expect(screen.getByLabelText('The app')).toBeDisabled()
  })

  it('switches a threshold and a channel in the working copy', async () => {
    const { form } = await setup()
    await userEvent.click(screen.getByLabelText('When overdue'))
    await userEvent.click(screen.getByLabelText('1 hour before'))
    expect(form.preferences.draft?.due_date_thresholds).toEqual(['24h', '0', 'overdue'])
    await userEvent.click(screen.getByLabelText(/^Webhook/))
    expect(form.preferences.draft?.due_date_channels).toBe('in-app,system,webhook')
  })

  it('says what a channel still needs', async () => {
    const { form } = await setup()
    await userEvent.click(screen.getByLabelText(/^Email/))
    expect(screen.getByText('Set the SMTP host and the To address below first.')).toBeInTheDocument()
    form.notify.draft!.smtp_host = 'smtp.example.com'
    form.notify.draft!.smtp_to_addr = 'me@example.com'
    expect(await screen.findByLabelText('Email')).toBeChecked()
    expect(screen.queryByText('Set the SMTP host and the To address below first.')).toBeNull()
  })

  it('keeps the system channel visible but off on a server with no screen, saying why', async () => {
    await setup()
    const system = screen.getByLabelText(/^System notification/)
    expect(system).toBeDisabled()
    expect(system).toBeChecked()
    expect(screen.getByText(/Only where the server is the desktop app/)).toBeInTheDocument()
  })

  it('offers the system channel where the server is the desktop app', async () => {
    await desktopSession()
    const { form } = await setup()
    const system = screen.getByLabelText(/^System notification/)
    expect(system).toBeEnabled()
    expect(screen.queryByText(/Only where the server is the desktop app/)).toBeNull()
    await userEvent.click(system)
    expect(form.preferences.draft?.due_date_channels).toBe('in-app')
  })

  it('keeps the choices visible but off while reminders are off', async () => {
    const { form } = await setup()
    await userEvent.click(screen.getByRole('switch', { name: 'Send due-date reminders' }))
    expect(form.preferences.draft?.due_date_notify).toBe(false)
    expect(screen.getByText('Reminders are off. Alarms on cards still go off.')).toBeInTheDocument()
    expect(screen.getByRole('group', { name: 'Remind me' })).toBeDisabled()
    expect(screen.getByRole('group', { name: 'Send them by' })).toBeDisabled()
  })
})
