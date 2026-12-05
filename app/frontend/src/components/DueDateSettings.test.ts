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
  it('shows when and how reminders are sent, in-app always', async () => {
    await setup()
    expect(screen.getByText('Due Date Notifications')).toBeInTheDocument()
    expect(screen.getByLabelText('Enable due date notifications')).toBeChecked()
    expect(screen.getByLabelText('24 hours before')).toBeChecked()
    expect(screen.getByLabelText('When overdue')).not.toBeChecked()
    expect(screen.getByLabelText('In-App')).toBeChecked()
    expect(screen.getByLabelText('In-App')).toBeDisabled()
    expect(screen.getByText('In-app notifications are always enabled')).toBeInTheDocument()
  })

  it('switches a threshold and a channel in the working copy', async () => {
    const { form } = await setup()
    await userEvent.click(screen.getByLabelText('When overdue'))
    await userEvent.click(screen.getByLabelText('1 hour before'))
    expect(form.preferences.draft?.due_date_thresholds).toEqual(['24h', '0', 'overdue'])
    await userEvent.click(screen.getByLabelText('Webhook'))
    expect(form.preferences.draft?.due_date_channels).toBe('in-app,system,webhook')
  })

  it('says what a channel still needs', async () => {
    const { form } = await setup()
    await userEvent.click(screen.getByLabelText('Email'))
    expect(screen.getByText('Set the SMTP host and the To address below first.')).toBeInTheDocument()
    form.notify.draft!.smtp_host = 'smtp.example.com'
    form.notify.draft!.smtp_to_addr = 'me@example.com'
    expect(await screen.findByLabelText('Email')).toBeChecked()
    expect(screen.queryByText('Set the SMTP host and the To address below first.')).toBeNull()
  })

  it('keeps the system channel visible but off on a server with no screen, saying why', async () => {
    await setup()
    const system = screen.getByLabelText('System')
    expect(system).toBeDisabled()
    expect(system).toBeChecked()
    expect(screen.getByText(/Only where the server is the desktop app/)).toBeInTheDocument()
  })

  it('offers the system channel where the server is the desktop app', async () => {
    await desktopSession()
    const { form } = await setup()
    const system = screen.getByLabelText('System')
    expect(system).toBeEnabled()
    expect(screen.queryByText(/Only where the server is the desktop app/)).toBeNull()
    await userEvent.click(system)
    expect(form.preferences.draft?.due_date_channels).toBe('in-app')
  })

  it('keeps when and how on show while reminders are off, disabled, saying what turns them on', async () => {
    const { form } = await setup()
    expect(screen.queryByText('Turn on due date notifications to choose when and how.')).toBeNull()
    await userEvent.click(screen.getByLabelText('Enable due date notifications'))
    expect(form.preferences.draft?.due_date_notify).toBe(false)
    expect(screen.getByText('Turn on due date notifications to choose when and how.')).toBeInTheDocument()
    expect(screen.getByRole('group', { name: 'Notify me' })).toBeInTheDocument()
    expect(screen.getByLabelText('24 hours before')).toBeDisabled()
    expect(screen.getByLabelText('Webhook')).toBeDisabled()
    await userEvent.click(screen.getByLabelText('Enable due date notifications'))
    expect(screen.getByLabelText('24 hours before')).toBeEnabled()
  })
})
