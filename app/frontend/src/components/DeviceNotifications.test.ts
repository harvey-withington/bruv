import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { mockBackend } from '../lib/api/mock'
import { fakeBrowser, fakePushServer } from '../lib/push.fixtures'
import type { PushBrowser } from '../lib/push.svelte'
import { session } from '../lib/session.svelte'
import { desktopSession } from '../lib/thisComputer.fixtures'
import { toasts } from '../lib/toast.svelte'
import DeviceNotifications from './DeviceNotifications.svelte'

const toggle = () => screen.getByRole('switch', { name: 'Notify this device when BRUV is closed' })

async function inBrowser(browser: PushBrowser, subscribed = false) {
  const server = fakePushServer(subscribed)
  await session.start(mockBackend({ server: { getBuildInfo: async () => ({ version: '2.0.0', desktop: false }), listRepos: async () => [], ...server } }))
  render(DeviceNotifications, { browser })
  return server
}

beforeEach(() => {
  session.close()
  toasts.items = []
})

describe('DeviceNotifications', () => {
  it('subscribes this device when turned on, and unsubscribes it when turned off', async () => {
    const server = await inBrowser(fakeBrowser())
    expect(toggle()).toHaveAttribute('aria-checked', 'false')
    expect(screen.getByText(/The browser asks for permission first/)).toBeInTheDocument()

    await userEvent.click(toggle())
    await waitFor(() => expect(toggle()).toHaveAttribute('aria-checked', 'true'))
    expect(server.createPushSubscription).toHaveBeenCalledOnce()
    expect(screen.getByText('This device is told of notifications even when BRUV is closed.')).toBeInTheDocument()

    await userEvent.click(toggle())
    await waitFor(() => expect(toggle()).toHaveAttribute('aria-checked', 'false'))
    expect(server.deletePushSubscription).toHaveBeenCalledOnce()
  })

  it('shows a device that is already subscribed as on', async () => {
    await inBrowser(fakeBrowser({}, 'granted', true), true)
    await waitFor(() => expect(toggle()).toHaveAttribute('aria-checked', 'true'))
  })

  it.each([
    [{ secure: false }, /opened over plain HTTP/],
    [{ supported: false }, /add BRUV to the Home Screen/],
    [{ permission: () => 'denied' as const }, /blocked for this site/],
  ])('stays visible but disabled where it cannot be used, saying why', async (over, why) => {
    await inBrowser(fakeBrowser(over))
    expect(toggle()).toBeDisabled()
    expect(toggle()).toHaveAttribute('aria-checked', 'false')
    expect(screen.getByText(why)).toBeInTheDocument()
  })

  it('is disabled in the desktop app, which notifies through the computer', async () => {
    await desktopSession()
    render(DeviceNotifications, { browser: fakeBrowser() })
    expect(toggle()).toBeDisabled()
    expect(screen.getByText(/Not needed in the desktop app/)).toBeInTheDocument()
  })
})
