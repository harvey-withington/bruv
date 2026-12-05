import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { PendingCapture, RepoApi } from '../../lib/api/contract.gen'
import { captureVault, pendingClip, preview } from '../../lib/capture/fixtures'
import { toasts } from '../../lib/toast.svelte'
import PendingCaptures from './PendingCaptures.svelte'

function setup(pending: PendingCapture[], repo: Partial<RepoApi> = {}) {
  const made = captureVault(preview(), repo, { pending })
  const onopencard = vi.fn()
  render(PendingCaptures, { vault: made.vault, onopencard })
  return { ...made, onopencard }
}

const messages = () => toasts.items.map((toast) => toast.message)

beforeEach(() => {
  toasts.items = []
})

describe('PendingCaptures', () => {
  it('says so when no clip is waiting', async () => {
    setup([])
    expect(await screen.findByText('No clips are waiting to be finished.')).toBeInTheDocument()
  })

  it('reads a clip’s post again, and takes it off the list once it is finished', async () => {
    const { updateCaptureFromSource } = setup([pendingClip('c1', { title: 'Egg on launch day' }), pendingClip('c2')])
    await userEvent.click(await screen.findByRole('button', { name: 'Retry capture: Egg on launch day' }))
    expect(updateCaptureFromSource).toHaveBeenCalledExactlyOnceWith('c1')
    await waitFor(() => expect(screen.queryByText('Egg on launch day')).toBeNull())
    expect(screen.getByText('Clip c2')).toBeInTheDocument()
    expect(messages()).toEqual(['Clip captured'])
  })

  it('leaves a clip waiting when the platform still refuses, and says why', async () => {
    setup([pendingClip('c1')], { updateCaptureFromSource: async () => Promise.reject(new Error('x.com answered 403')) })
    await userEvent.click(await screen.findByRole('button', { name: 'Retry capture: Clip c1' }))
    await waitFor(() => expect(messages()).toEqual(["Couldn't finish the clip: x.com answered 403"]))
    expect(screen.getByText('Clip c1')).toBeInTheDocument()
  })

  it('keeps Retry capture visible but off for a clip that cannot be read again, and says why', async () => {
    setup([pendingClip('c1', { url: '', platform: '' }), pendingClip('c2', { platform: '' })])
    expect(await screen.findByRole('button', { name: 'Retry capture: Clip c1' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Retry capture: Clip c1' })).toHaveAttribute('title', 'The card has lost its Source block, so there is no address to read again')
    expect(screen.getByRole('button', { name: 'Retry capture: Clip c2' })).toHaveAttribute('title', 'No platform BRUV captures from claims this address any more')
  })

  it('opens a clip’s card', async () => {
    const { onopencard } = setup([pendingClip('c1')])
    await userEvent.click(await screen.findByText('Clip c1'))
    expect(onopencard).toHaveBeenCalledExactlyOnceWith('c1')
  })

  it('says why the clips could not be read, and reads them again', async () => {
    const listPendingCaptures = vi.fn<RepoApi['listPendingCaptures']>().mockRejectedValueOnce(new Error('offline')).mockResolvedValue([pendingClip('c1')])
    setup([], { listPendingCaptures })
    expect(await screen.findByText("Couldn't load the pending clips: offline")).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByText('Clip c1')).toBeInTheDocument()
  })
})
