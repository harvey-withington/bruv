import { render, screen } from '@testing-library/svelte'
import { describe, expect, it, vi } from 'vitest'
import { POST_CARD, postSlide } from '../../lib/slides/fixtures'
import { platformGlyph, postParts, slideItems, slideTemplate } from '../../lib/slides/resolve'
import SlidePostCard from './SlidePostCard.svelte'

function setup(values: Record<string, string> = {}, glyph = platformGlyph('twitter')) {
  const shown = postSlide('p', { values: { platform: 'twitter', handle: '@egg', date: '1 Jan 2027', ...values } })
  const parts = postParts(slideItems(shown, slideTemplate(shown, POST_CARD), POST_CARD))
  return render(SlidePostCard, { parts, glyph, mediaUrl: (value: string) => (value.startsWith('http') ? value : undefined), picture: 0, onadvance: vi.fn() })
}

describe('SlidePostCard', () => {
  it('lays a post out as one: who, the text, the media, then the date', () => {
    const { container } = setup({ avatar: 'https://img.test/egg.png' })
    expect(container.querySelector('.avatar')).toHaveAttribute('src', 'https://img.test/egg.png')
    expect(screen.getByText('Good Egg')).toHaveClass('name')
    expect(screen.getByText('@egg')).toHaveClass('handle')
    expect(screen.getByText('We are live.')).toHaveClass('text')
    expect(container.querySelector('img.media')).toHaveAttribute('src', 'https://img.test/a.jpg')
    expect(screen.getByText('1 Jan 2027')).toHaveClass('footer')
    expect(container.querySelector('.glyph path')).toHaveAttribute('d', platformGlyph('twitter'))
  })

  it('leaves out what the post does not have', () => {
    const { container } = setup({}, null)
    expect(container.querySelector('.avatar')).toBeNull()
    expect(container.querySelector('.glyph')).toBeNull()
  })
})
