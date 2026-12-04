import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { route } from '../lib/route.svelte'
import Markdown from './Markdown.svelte'

afterEach(() => {
  route.replace({ project: null, card: null })
  vi.restoreAllMocks()
})

describe('Markdown', () => {
  it('renders blocks, or only inline marks when asked', () => {
    const { unmount } = render(Markdown, { text: '# Plan\n\n**bold**' })
    expect(screen.getByRole('heading', { name: 'Plan' })).toBeInTheDocument()
    unmount()
    const { container } = render(Markdown, { text: '# Plan **bold**', inline: true })
    expect(container.querySelector('h1')).toBeNull()
    expect(container.querySelector('strong')).toHaveTextContent('bold')
  })

  it('never renders a script', () => {
    const { container } = render(Markdown, { text: 'hi <img src=x onerror=alert(1)><script>alert(1)</script>' })
    expect(container.querySelector('script')).toBeNull()
    expect(container.querySelector('img')?.hasAttribute('onerror')).toBe(false)
  })

  it('opens a card link in the app, without the click reaching what is around it', async () => {
    const outer = vi.fn()
    const { container } = render(Markdown, { text: 'see [the card](bruv:card:c9)' })
    container.addEventListener('click', outer)
    await userEvent.click(screen.getByText('the card'))
    expect(route.card).toBe('c9')
    expect(outer).not.toHaveBeenCalled()
  })

  it('opens a web link in a new window', async () => {
    const open = vi.spyOn(window, 'open').mockReturnValue(null)
    render(Markdown, { text: '[site](https://example.com/)' })
    await userEvent.click(screen.getByText('site'))
    expect(open).toHaveBeenCalledWith('https://example.com/', '_blank', 'noopener')
  })

  it('ticks a task and hands back the changed text', async () => {
    const ontoggle = vi.fn()
    render(Markdown, { text: '- [ ] one\n- [x] two', ontoggle })
    await userEvent.click(screen.getAllByRole('checkbox')[0]!)
    expect(ontoggle).toHaveBeenCalledExactlyOnceWith('- [x] one\n- [x] two')
  })

  it('shows tasks read-only when nothing can save a tick', () => {
    render(Markdown, { text: '- [ ] one' })
    expect(screen.getByRole('checkbox')).toBeDisabled()
  })
})
