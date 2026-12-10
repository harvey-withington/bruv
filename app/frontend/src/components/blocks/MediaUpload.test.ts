import { fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { VaultStore } from '../../lib/vault.svelte'
import MediaUpload from './MediaUpload.svelte'

const HINT = 'Drop an image here or click to upload'

function setup(attachFiles: (files: readonly File[]) => Promise<string[]>, multiple = false) {
  const host = { vault: { attachFiles } as unknown as VaultStore, cardId: 'c1', cardTitle: 'Cats', categoryIds: [] }
  const onuploaded = vi.fn()
  const view = render(MediaUpload, { host, accept: 'image/*', multiple, hint: HINT, onuploaded })
  return { onuploaded, zone: view.container.querySelector('.upload')! }
}

const png = (name: string) => new File(['x'], name, { type: 'image/png' })

function drop(target: Element, files: File[]) {
  return fireEvent.drop(target, { dataTransfer: { files, types: ['Files'] } })
}

describe('MediaUpload', () => {
  it('uploads a picked file and hands back its reference and kind', async () => {
    const { onuploaded } = setup(async () => ['attachment:c1/att-1'])
    await userEvent.upload(screen.getByLabelText(HINT), png('cat.png'))
    await waitFor(() => expect(onuploaded).toHaveBeenCalledExactlyOnceWith([{ ref: 'attachment:c1/att-1', mime: 'image/png' }]))
  })

  it('takes files dropped on it, only the first unless it takes several', async () => {
    const attachFiles = vi.fn(async (files: readonly File[]) => [`attachment:c1/${files[0]!.name}`])
    const { onuploaded, zone } = setup(attachFiles)
    await drop(zone, [png('a.png'), png('b.png')])
    await waitFor(() => expect(onuploaded).toHaveBeenCalledOnce())
    expect(onuploaded.mock.lastCall![0]).toEqual([{ ref: 'attachment:c1/a.png', mime: 'image/png' }])
  })

  it('leaves out a file that could not be attached (the vault has said why)', async () => {
    const attachFiles = vi.fn(async (files: readonly File[]) => (files[0]!.name === 'bad.png' ? [] : ['attachment:c1/good']))
    const { onuploaded, zone } = setup(attachFiles, true)
    await drop(zone, [png('bad.png'), png('good.png')])
    await waitFor(() => expect(onuploaded).toHaveBeenCalledExactlyOnceWith([{ ref: 'attachment:c1/good', mime: 'image/png' }]))
  })

  it('shows, disabled, that uploads need a card', () => {
    render(MediaUpload, { accept: 'image/*', hint: HINT, onuploaded: vi.fn() })
    expect(screen.getByRole('button', { name: 'Uploads are added on a card; a template takes an address' })).toBeDisabled()
  })
})
