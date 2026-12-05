import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { FileAttachment, RepoApi } from '../lib/api/contract.gen'
import AttachmentPreview from './AttachmentPreview.svelte'
import { openVault } from './cardFixtures'

const file = (name: string, mime: string): FileAttachment => ({ id: 'att-1', name, mime, size: 10, added_at: '2027-01-01T00:00:00Z' })

async function setup(attachment: FileAttachment, repo: Partial<RepoApi> = {}) {
  const { vault } = await openVault({}, { getCardAttachmentURL: async () => '/signed', ...repo })
  const ondownload = vi.fn()
  const onclose = vi.fn()
  render(AttachmentPreview, { vault, attachment, ondownload, onclose })
  return { ondownload, onclose }
}

/** The frame a file is shown in (its header carries the same title). */
const frameTitled = (title: string) =>
  waitFor(() => {
    const frame = screen.getAllByTitle(title).find((el) => el.tagName === 'IFRAME')
    if (!frame) throw new Error('no frame yet')
    return frame
  })

describe('AttachmentPreview', () => {
  it('shows text as text', async () => {
    await setup(file('notes.md', 'text/markdown'), { getCardAttachmentText: async () => ({ content: '# Hello', stamp: { hash: 'h', mod_time: '', size: 7 } }) as never })
    expect(await screen.findByText('# Hello')).toBeInTheDocument()
  })

  it('runs a web page in a sandbox that cannot reach BRUV', async () => {
    await setup(file('page.html', 'text/html'))
    const frame = await frameTitled('page.html')
    expect(frame.getAttribute('sandbox')).toBe('allow-scripts')
    expect(frame.getAttribute('src')).toBe('/signed')
  })

  it('shows a PDF in place', async () => {
    await setup(file('paper.pdf', 'application/pdf'))
    expect((await frameTitled('paper.pdf')).hasAttribute('sandbox')).toBe(false)
  })

  it('offers only the download for a file it cannot show', async () => {
    const { ondownload } = await setup(file('archive.zip', 'application/zip'))
    expect(screen.getByText('No preview available for this file type.')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Download to View' }))
    expect(ondownload).toHaveBeenCalled()
  })

  it('says when the preview could not be loaded', async () => {
    await setup(file('photo.png', 'image/png'), { getCardAttachmentURL: async () => Promise.reject(new Error('gone')) })
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load the preview.")
  })

  it('says it is loading, then shows the image, and closes from its header', async () => {
    const { onclose } = await setup(file('photo.png', 'image/png'))
    expect(screen.getByText('Loading preview…')).toBeInTheDocument()
    expect(await screen.findByAltText('photo.png')).toHaveAttribute('src', '/signed')
    await userEvent.click(screen.getByTitle('Close'))
    expect(onclose).toHaveBeenCalled()
  })
})
