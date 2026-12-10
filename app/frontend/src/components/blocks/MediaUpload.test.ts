import { fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { VaultStore } from '../../lib/vault.svelte'
import MediaUpload from './MediaUpload.svelte'

const HINT = 'Drop images or videos here or click to upload'

function setup(attachFiles: (files: readonly File[]) => Promise<string[]>) {
  const host = { vault: { attachFiles } as unknown as VaultStore, cardId: 'c1', cardTitle: 'Cats', categoryIds: [] }
  const onuploaded = vi.fn()
  const view = render(MediaUpload, { host, onuploaded })
  return { onuploaded, zone: view.container.querySelector('.upload')! }
}

const file = (name: string, type: string) => new File(['x'], name, { type })

function drop(target: Element, files: File[]) {
  return fireEvent.drop(target, { dataTransfer: { files, types: ['Files'] } })
}

describe('MediaUpload', () => {
  it('uploads the files picked and hands back each reference and kind', async () => {
    const { onuploaded } = setup(async (files) => [`attachment:c1/${files[0]!.name}`])
    await userEvent.upload(screen.getByLabelText(HINT), [file('cat.png', 'image/png'), file('clip.mp4', 'video/mp4')])
    await waitFor(() =>
      expect(onuploaded).toHaveBeenCalledExactlyOnceWith([
        { ref: 'attachment:c1/cat.png', mime: 'image/png' },
        { ref: 'attachment:c1/clip.mp4', mime: 'video/mp4' },
      ]),
    )
  })

  it('takes files dropped on it, leaving out one that could not be attached (the vault has said why)', async () => {
    const { onuploaded, zone } = setup(async (files) => (files[0]!.name === 'bad.png' ? [] : ['attachment:c1/good']))
    await drop(zone, [file('bad.png', 'image/png'), file('good.png', 'image/png')])
    await waitFor(() => expect(onuploaded).toHaveBeenCalledExactlyOnceWith([{ ref: 'attachment:c1/good', mime: 'image/png' }]))
  })

  it('shows, disabled, that uploads need a card', () => {
    render(MediaUpload, { onuploaded: vi.fn() })
    expect(screen.getByRole('button', { name: 'Uploads are added on a card; a template takes an address' })).toBeDisabled()
  })
})
