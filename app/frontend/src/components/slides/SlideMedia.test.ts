import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { SlideItem } from '../../lib/slides/resolve'
import SlideMedia from './SlideMedia.svelte'

const item = (value: string, type: SlideItem['type'] = 'image'): SlideItem => ({ role: 'media', type, value })
const known: Record<string, string> = { 'attachment:c1/a1': '/files/c1/a1', 'https://img.test/a.jpg': 'https://img.test/a.jpg', 'https://img.test/b.jpg': 'https://img.test/b.jpg' }

function setup(shown: SlideItem, props: { picture?: number; carded?: boolean } = {}) {
  const onadvance = vi.fn()
  const { container } = render(SlideMedia, { item: shown, mediaUrl: (value: string) => known[value], picture: props.picture ?? 0, onadvance, carded: props.carded })
  return { container, onadvance }
}

describe('SlideMedia', () => {
  it('shows a picture by the address it was given for it', () => {
    const { container } = setup(item('attachment:c1/a1'))
    expect(container.querySelector('img')).toHaveAttribute('src', '/files/c1/a1')
  })

  it('shows the picture of a gallery that is up, and asks for the next when pressed', async () => {
    const { container, onadvance } = setup(item('https://img.test/a.jpg\nhttps://img.test/b.jpg'), { picture: 3 })
    expect(container.querySelector('img')).toHaveAttribute('src', 'https://img.test/b.jpg')
    expect(screen.getByText('2/2')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Next picture' }))
    expect(onadvance).toHaveBeenCalledTimes(1)
  })

  it('says what a picture is while it has no address, but not inside a post', () => {
    setup(item('attachment:c1/unknown'))
    expect(screen.getByText('attachment:c1/unknown')).toBeInTheDocument()
    const { container } = setup(item('attachment:c1/other'), { carded: true })
    expect(container.querySelector('.missing')).toBeNull()
  })

  it('shows one video, never a gallery of them', () => {
    const { container } = setup(item('https://img.test/a.jpg\nhttps://img.test/b.jpg', 'video'))
    expect(container.querySelector('video')).toHaveAttribute('src', 'https://img.test/a.jpg')
    expect(screen.queryByRole('button')).toBeNull()
  })
})
