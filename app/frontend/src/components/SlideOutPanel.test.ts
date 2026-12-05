import { render, screen } from '@testing-library/svelte'
import { createRawSnippet } from 'svelte'
import { describe, expect, it } from 'vitest'
import SlideOutPanel from './SlideOutPanel.svelte'

const children = createRawSnippet(() => ({ render: () => '<p>Chat</p>' }))

describe('SlideOutPanel', () => {
  it('holds its content at the width it opens to', () => {
    render(SlideOutPanel, { width: 480, children })
    const panel = screen.getByText('Chat').parentElement!.parentElement!
    expect(panel.style.getPropertyValue('--panel-width')).toBe('480px')
    expect(panel).not.toHaveClass('fill')
  })

  it('fills its place without a width', () => {
    render(SlideOutPanel, { width: null, children })
    expect(screen.getByText('Chat').parentElement!.parentElement).toHaveClass('fill')
  })
})
