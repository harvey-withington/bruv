import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { captureVault } from '../../lib/capture/fixtures'
import { toasts } from '../../lib/toast.svelte'
import { card } from '../cardFixtures'
import PendingClipBanner from './PendingClipBanner.svelte'

const messages = () => toasts.items.map((toast) => toast.message)

beforeEach(() => {
  toasts.items = []
})

describe('PendingClipBanner', () => {
  it('says nothing of a card that is not a pending clip', () => {
    const { vault } = captureVault()
    render(PendingClipBanner, { vault, card: card({ tags: ['twitter'] }) })
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })

  it('points at the clipper for a pending clip, and retries the capture when asked', async () => {
    const { vault, updateCaptureFromSource } = captureVault()
    render(PendingClipBanner, { vault, card: card({ tags: ['twitter', 'clip-pending'] }) })
    expect(screen.getByRole('status')).toHaveTextContent('Waiting for desktop capture')
    expect(screen.getByRole('status')).toHaveTextContent('Complete it from the BRUV Clipper in your browser')
    await userEvent.click(screen.getByRole('button', { name: 'Retry capture' }))
    expect(updateCaptureFromSource).toHaveBeenCalledExactlyOnceWith('c1')
    await waitFor(() => expect(messages()).toEqual(['Clip captured']))
  })

  it('says why a retry failed', async () => {
    const { vault } = captureVault(undefined, { updateCaptureFromSource: async () => Promise.reject(new Error('x.com answered 403')) })
    render(PendingClipBanner, { vault, card: card({ tags: ['clip-pending'] }) })
    await userEvent.click(screen.getByRole('button', { name: 'Retry capture' }))
    await waitFor(() => expect(messages()).toEqual(["Couldn't finish the clip: x.com answered 403"]))
    expect(screen.getByRole('button', { name: 'Retry capture' })).toBeEnabled()
  })
})
