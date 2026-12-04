import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { loadedForm } from './settingsFixtures'
import SettingsNotificationsTab from './SettingsNotificationsTab.svelte'

async function setup() {
  const made = await loadedForm()
  render(SettingsNotificationsTab, { form: made.form })
  return made
}

describe('SettingsNotificationsTab', () => {
  it('shows the reminders, the email settings and the webhook', async () => {
    await setup()
    expect(screen.getByRole('region', { name: 'Due-date reminders' })).toBeInTheDocument()
    expect(screen.getByRole('region', { name: 'Email (SMTP)' })).toBeInTheDocument()
    expect(screen.getByRole('region', { name: 'Webhook' })).toBeInTheDocument()
    expect(screen.getByLabelText('Port')).toHaveValue(587)
    expect(screen.getByRole('switch', { name: 'Use TLS' })).toHaveAttribute('aria-checked', 'true')
  })

  it('edits the email settings in the working copy, the password hidden', async () => {
    const { form, updateNotifyConfig } = await setup()
    await userEvent.type(screen.getByLabelText('SMTP host'), 'smtp.example.com')
    await userEvent.type(screen.getByLabelText('To address'), 'me@example.com')
    const password = screen.getByLabelText('Password')
    expect(password).toHaveAttribute('type', 'password')
    await userEvent.type(password, 'hunter2')
    await userEvent.click(screen.getByRole('switch', { name: 'Use TLS' }))
    expect(form.notify.draft).toMatchObject({ smtp_host: 'smtp.example.com', smtp_to_addr: 'me@example.com', smtp_password: 'hunter2', smtp_tls: false })
    expect(updateNotifyConfig).not.toHaveBeenCalled()
  })

  it('edits the webhook, its authorization hidden', async () => {
    const { form } = await setup()
    await userEvent.type(screen.getByLabelText('Webhook URL'), 'https://example.com/hook')
    const auth = screen.getByLabelText('Authorization header')
    expect(auth).toHaveAttribute('type', 'password')
    await userEvent.type(auth, 'Bearer abc')
    expect(form.notify.draft).toMatchObject({ webhook_url: 'https://example.com/hook', webhook_auth_header: 'Bearer abc' })
  })
})
