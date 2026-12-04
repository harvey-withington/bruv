import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import type { DeckSlide, DeckTheme } from '../../lib/slides/deck'
import { POST_CARD, postSlide, slide } from '../../lib/slides/fixtures'
import SlideRenderer from './SlideRenderer.svelte'

const asIs = (value: string) => (value.startsWith('http') ? value : undefined)

function setup(shown: DeckSlide, props: { linked?: boolean; theme?: DeckTheme } = {}) {
  const { container } = render(SlideRenderer, { slide: shown, card: props.linked ? POST_CARD : undefined, theme: props.theme, mediaUrl: asIs })
  return { container, frame: container.querySelector('.frame') as HTMLElement }
}

describe('SlideRenderer', () => {
  it('draws a title slide: heading over subheading, with its template’s entrance', () => {
    const { container } = setup(slide('a', { values: { title: 'Welcome', subtitle: 'To the show' } }))
    expect(container.querySelector('.heading')).toHaveTextContent('Welcome')
    expect(container.querySelector('.subheading')).toHaveTextContent('To the show')
    expect(container.querySelector('.content')).toHaveClass('enter-fadeIn')
  })

  it('draws a quote with its mark and who said it', () => {
    const { container } = setup(slide('q', { contentTypeId: 'quote', values: { quote: 'To be', author: 'Hamlet' } }))
    expect(container.querySelector('blockquote')).toHaveTextContent('To be')
    expect(screen.getByText('— Hamlet')).toBeInTheDocument()
  })

  it('says so on a slide with nothing on it', () => {
    setup(slide('a', { values: {} }))
    expect(screen.getByText('Nothing on this slide yet')).toBeInTheDocument()
  })

  it('draws a post from the card it shows, in the skin of the platform its link names', () => {
    const { container, frame } = setup(postSlide(), { linked: true })
    expect(screen.getByText('Good Egg')).toBeInTheDocument()
    expect(screen.getByText('We are live.')).toBeInTheDocument()
    expect(container.querySelector('.glyph')).not.toBeNull()
    expect(frame.style.getPropertyValue('--card-bg')).toBe('#000000')
    expect(container.querySelector('.content')).toHaveClass('enter-slideInUp')
  })

  it('steps a gallery one picture at a time, round to the first', async () => {
    const { container } = setup(postSlide(), { linked: true })
    const picture = () => container.querySelector('img.media')?.getAttribute('src')
    expect(picture()).toBe('https://img.test/a.jpg')
    expect(screen.getByText('1/2')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Next picture' }))
    expect(picture()).toBe('https://img.test/b.jpg')
    await userEvent.click(screen.getByRole('button', { name: 'Next picture' }))
    expect(picture()).toBe('https://img.test/a.jpg')
  })

  it('shows a video at rest, an embedded player for a platform that streams, and what a media value says when it cannot be shown', () => {
    const video = setup(slide('v', { contentTypeId: 'video', values: { video: 'https://v.test/a.mp4', caption: 'The intro' } }))
    expect(video.container.querySelector('video')).toHaveAttribute('src', 'https://v.test/a.mp4')
    expect(video.container.querySelector('video')).not.toHaveAttribute('autoplay')
    expect(screen.getByText('The intro')).toBeInTheDocument()
    const embedded = setup(slide('e', { contentTypeId: 'video', values: { video: 'embed://youtube/abc123' } }))
    expect(embedded.container.querySelector('iframe')).toHaveAttribute('src', 'https://www.youtube.com/embed/abc123?rel=0&enablejsapi=1')
    expect(screen.getByTitle('Embedded video')).toBeInTheDocument()
    setup(slide('m', { contentTypeId: 'image', values: { image: 'attachment:c1/a1' } }))
    expect(screen.getByText('attachment:c1/a1')).toBeInTheDocument()
  })

  it('wears the deck’s theme over the defaults, and marks a slide that scrolls', () => {
    const { container, frame } = setup(slide('a', { overflow: 'scroll' }), { theme: { backgroundColor: 'navy', accentColor: 'gold' } })
    expect(frame.style.getPropertyValue('--slide-bg')).toBe('navy')
    expect(frame.style.getPropertyValue('--slide-accent')).toBe('gold')
    expect(container.querySelector('.stage')).toHaveClass('scroll')
    expect(setup(slide('b'), { theme: { transparent: true, backgroundColor: 'navy' } }).frame.style.getPropertyValue('--slide-bg')).toBe('transparent')
  })
})
