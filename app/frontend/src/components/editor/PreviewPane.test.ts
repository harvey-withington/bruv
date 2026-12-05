import { render, screen } from '@testing-library/svelte'
import { afterEach, describe, expect, it, vi } from 'vitest'
import PreviewPane from './PreviewPane.svelte'

afterEach(() => vi.useRealTimers())

describe('PreviewPane', () => {
  it('shows Markdown as the app shows it anywhere', () => {
    render(PreviewPane, { text: '# Today\n\n**Walk**', format: 'markdown' })
    const preview = screen.getByRole('region', { name: 'Preview' })
    expect(preview).toContainElement(screen.getByRole('heading', { name: 'Today' }))
    expect(screen.getByText('Walk').tagName).toBe('STRONG')
  })

  it('shows a Fountain script as a screenplay, its text escaped', () => {
    render(PreviewPane, { text: 'Title: Brick\n\nINT. HOUSE - DAY\n\nBRICK\n(beat)\nYes. <b>no</b>', format: 'fountain' })
    expect(screen.getByText('INT. HOUSE - DAY')).toHaveClass('fn-scene-heading')
    expect(screen.getByText('BRICK')).toHaveClass('fn-character')
    expect(screen.getByText('Yes. <b>no</b>')).toHaveClass('fn-dialogue')
    expect(screen.getByText('Brick')).toHaveClass('fn-tp-title')
  })

  it('shows any other text as it is', () => {
    render(PreviewPane, { text: '# not a heading', format: 'plaintext' })
    expect(screen.getByText('# not a heading').tagName).toBe('PRE')
  })

  it('follows the typing a beat behind', async () => {
    vi.useFakeTimers()
    const { rerender } = render(PreviewPane, { text: 'one', format: 'plaintext' })
    await rerender({ text: 'one two' })
    expect(screen.getByRole('region', { name: 'Preview' })).toHaveTextContent(/^one$/)
    await vi.advanceTimersByTimeAsync(150)
    expect(screen.getByRole('region', { name: 'Preview' })).toHaveTextContent('one two')
  })
})
