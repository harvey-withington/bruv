import { render, screen } from '@testing-library/svelte'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { keepAll, offline, offlineView, setKept, withOffline } from '../lib/offline.svelte'
import { fakeVault } from '../lib/offline.fixtures'
import { card, FakeServer } from '../lib/offline/fixtures'
import { toasts } from '../lib/toast.svelte'
import AttachmentOfflineMark from './AttachmentOfflineMark.svelte'

const MB = 1024 * 1024

/** A card with a visa that fits and a scan too big to keep, on the app's engine. */
function tripVault(): void {
  const server = new FakeServer()
  server.add(
    card({
      title: 'Trip',
      file_attachments: [
        { id: 'visa', name: 'visa.pdf', mime: 'application/pdf', size: 4, added_at: '' },
        { id: 'scan', name: 'scan.pdf', mime: 'application/pdf', size: 30 * MB, added_at: '' },
      ],
    }),
    { visa: 'visa' },
  )
  offline.detach()
  offlineView.close()
  withOffline(fakeVault(server), 'r1')
  // The app downloads a kept file from the address the vault signed.
  vi.stubGlobal('fetch', async (path: string) => new Response(server.files.get(path) ?? null, { status: server.files.has(path) ? 200 : 404 }))
}

beforeEach(() => {
  URL.createObjectURL = () => 'blob:kept'
  URL.revokeObjectURL = () => {}
  toasts.items = []
  tripVault()
})

afterEach(() => vi.unstubAllGlobals())

describe('AttachmentOfflineMark', () => {
  it('shows nothing while the card is not kept', () => {
    render(AttachmentOfflineMark, { cardId: 'c1', attachmentId: 'visa' })
    expect(screen.queryByRole('img')).not.toBeInTheDocument()
  })

  it('says which files are on the device and which are too big to be', async () => {
    await offline.mark('c1')
    render(AttachmentOfflineMark, { cardId: 'c1', attachmentId: 'visa' })
    render(AttachmentOfflineMark, { cardId: 'c1', attachmentId: 'scan' })
    expect(screen.getByRole('img', { name: 'On this device: opens offline' })).not.toHaveClass('missing')
    expect(screen.getByRole('img', { name: "Not on this device: files over 25 MB aren't kept offline" })).toHaveClass('missing')
  })

  it('names, when a card is kept, the files that were left behind', async () => {
    await setKept('c1', 'Trip', true)
    expect(toasts.items).toMatchObject([{ kind: 'error', message: "“Trip” is available offline, but these attachments aren't: scan.pdf (over 25 MB)" }])
  })

  it('counts, when a category is kept, the cards left without some files', async () => {
    await keepAll(['c1'])
    expect(toasts.items.map((toast) => toast.message)).toContain('1 of them are without some of their attachments: open them to see which')
  })
})
