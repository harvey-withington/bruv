import { render, screen, waitFor } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { VaultStore } from '../../lib/vault.svelte'
import { block } from './fixtures'
import MediaBlock from './MediaBlock.svelte'

const media = () => [
  { id: 'med-1', url: 'https://a.example/cat.png', caption: 'A cat', mime: 'image' },
  { id: 'med-2', url: 'https://a.example/dog.jpg', mime: 'image' },
  { id: 'med-3', url: 'https://a.example/clip.mp4', mime: 'video' },
]

function setup(value: unknown = media()) {
  const onchange = vi.fn()
  const view = render(MediaBlock, { block: block('media', value), onchange })
  return { onchange, view }
}

describe('MediaBlock', () => {
  it('says so when there is nothing in it', () => {
    setup([])
    expect(screen.getByText('No media yet. Upload images or videos, or add an address below.')).toBeInTheDocument()
  })

  it('uploads images and videos as the card attachments, keeping what kind each is', async () => {
    const attachFiles = vi.fn(async (files: readonly File[]) => [`attachment:c1/att-${files[0]!.name}`])
    const host = { vault: { attachFiles, stage: { mediaUrl: (ref: string) => ref } } as unknown as VaultStore, cardId: 'c1', cardTitle: 'Pets', categoryIds: [] }
    const onchange = vi.fn()
    render(MediaBlock, { block: block('media', []), onchange, host })
    const files = [new File(['x'], 'cat.png', { type: 'image/png' }), new File(['y'], 'clip.mp4', { type: 'video/mp4' })]
    await userEvent.upload(screen.getByLabelText('Drop images or videos here or click to upload'), files)
    await waitFor(() => expect(onchange).toHaveBeenCalledOnce())
    expect(onchange.mock.lastCall![0].value).toMatchObject([
      { url: 'attachment:c1/att-cat.png', mime: 'image/png' },
      { url: 'attachment:c1/att-clip.mp4', mime: 'video/mp4' },
    ])
  })

  it('says uploads need a card when it is in a template', () => {
    setup([])
    expect(screen.getByRole('button', { name: /Uploads are added on a card/ })).toBeDisabled()
  })

  it('shows images lazily and videos with their controls', () => {
    const { view } = setup()
    const cat = screen.getByRole('img', { name: 'A cat' })
    expect(cat).toHaveAttribute('src', 'https://a.example/cat.png')
    expect(cat).toHaveAttribute('loading', 'lazy')
    const video = view.container.querySelector('video')!
    expect(video).toHaveAttribute('src', 'https://a.example/clip.mp4')
    expect(video).toHaveAttribute('preload', 'metadata')
    expect(video.controls).toBe(true)
  })

  it('shows one image whole at a time', async () => {
    setup()
    const [cat, dog] = screen.getAllByRole('button', { name: 'Show the whole image' })
    await userEvent.click(cat!)
    expect(cat).toHaveAttribute('aria-expanded', 'true')
    expect(cat).toHaveAccessibleName('Show the image small')
    await userEvent.click(dog!)
    expect(cat).toHaveAttribute('aria-expanded', 'false')
    expect(dog).toHaveAttribute('aria-expanded', 'true')
    await userEvent.click(dog!)
    expect(dog).toHaveAttribute('aria-expanded', 'false')
  })

  it('adds by address, working out what kind it is', async () => {
    const { onchange } = setup([])
    await userEvent.type(screen.getByLabelText('New media address'), ' https://a.example/clip.webm {Enter}')
    const [added] = onchange.mock.lastCall![0].value
    expect(added).toMatchObject({ url: 'https://a.example/clip.webm', mime: 'video' })
    expect(added.id).toMatch(/^med-[0-9a-f]{8}$/)
  })

  it('edits a caption in place, and drops one that is emptied', async () => {
    const { onchange } = setup()
    const [first, second] = screen.getAllByLabelText('Caption')
    await userEvent.type(second!, 'A dog{Enter}')
    expect(onchange.mock.lastCall![0].value[1]).toMatchObject({ id: 'med-2', caption: 'A dog' })
    await userEvent.clear(first!)
    await userEvent.tab()
    expect(onchange.mock.lastCall![0].value[0].caption).toBeUndefined()
  })

  it('opens an item in a new window, and removes one without asking', async () => {
    const { onchange } = setup()
    const open = screen.getAllByRole('link', { name: 'Open' })[0]!
    expect(open).toHaveAttribute('href', 'https://a.example/cat.png')
    expect(open).toHaveAttribute('target', '_blank')
    await userEvent.click(screen.getAllByRole('button', { name: 'Remove' })[0]!)
    expect(onchange.mock.lastCall![0].value.map((item: { id: string }) => item.id)).toEqual(['med-2', 'med-3'])
  })

  it('shows an attachment reference as it is, with nothing to open', () => {
    setup([{ id: 'med-1', url: 'attachment:c1/att-1' }])
    expect(screen.getByRole('img')).toHaveAttribute('src', 'attachment:c1/att-1')
    expect(screen.queryByRole('link')).toBeNull()
  })
})
