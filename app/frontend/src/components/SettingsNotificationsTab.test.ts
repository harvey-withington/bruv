import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { FieldVisible } from '../lib/settingsSearch'
import { loadedForm } from './settingsFixtures'
import SettingsNotificationsTab from './SettingsNotificationsTab.svelte'

async function setup(visible?: FieldVisible) {
  const made = await loadedForm()
  render(SettingsNotificationsTab, { form: made.form, visible })
  return made
}

describe('SettingsNotificationsTab', () => {
  it('shows this device, the email settings, the webhook and the reminders, as 1.0 did', async () => {
    await setup()
    const sections = [...document.querySelectorAll('.field-section-label')].map((label) => label.textContent)
    expect(sections).toEqual(['Email (SMTP)', 'Webhook', 'Due Date Notifications'])
    expect(screen.getByLabelText('Notify this device when BRUV is closed')).toBeInTheDocument()
    expect(screen.getByLabelText('Port')).toHaveValue(587)
    expect(screen.getByLabelText('Use TLS')).toBeChecked()
  })

  it('edits the email settings in the working copy, the password hidden until shown', async () => {
    const { form, updateNotifyConfig } = await setup()
    await userEvent.type(screen.getByLabelText('SMTP Host'), 'smtp.example.com')
    await userEvent.type(screen.getByLabelText('To address'), 'me@example.com')
    const password = screen.getByLabelText('Password')
    expect(password).toHaveAttribute('type', 'password')
    await userEvent.type(password, 'hunter2')
    await userEvent.click(screen.getByRole('button', { name: 'Show key' }))
    expect(password).toHaveAttribute('type', 'text')
    await userEvent.click(screen.getByLabelText('Use TLS'))
    expect(form.notify.draft).toMatchObject({ smtp_host: 'smtp.example.com', smtp_to_addr: 'me@example.com', smtp_password: 'hunter2', smtp_tls: false })
    expect(updateNotifyConfig).not.toHaveBeenCalled()
  })

  it('edits the webhook', async () => {
    const { form } = await setup()
    await userEvent.type(screen.getByLabelText('Webhook URL'), 'https://example.com/hook')
    const auth = screen.getByLabelText('Authorization header')
    expect(auth).toHaveAttribute('placeholder', 'Bearer token...')
    await userEvent.type(auth, 'Bearer abc')
    expect(form.notify.draft).toMatchObject({ webhook_url: 'https://example.com/hook', webhook_auth_header: 'Bearer abc' })
  })

  it('shows only the sections the search leaves on show', async () => {
    await setup((key) => key === 'webhook')
    expect(screen.getByLabelText('Webhook URL')).toBeInTheDocument()
    expect(screen.queryByLabelText('SMTP Host')).toBeNull()
    expect(screen.queryByText('Due Date Notifications')).toBeNull()
  })
})
