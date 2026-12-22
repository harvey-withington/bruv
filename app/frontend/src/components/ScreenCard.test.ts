import { render, screen } from '@testing-library/svelte'
import { createRawSnippet } from 'svelte'
import { describe, expect, it } from 'vitest'
import ScreenCard from './ScreenCard.svelte'

const children = createRawSnippet(() => ({ render: () => '<div><h1>Connect to BRUV</h1><p>Pair it once.</p></div>' }))

describe('ScreenCard', () => {
  it('shows its content as the screen', () => {
    render(ScreenCard, { children })
    expect(screen.getByRole('main')).toContainElement(screen.getByRole('heading', { name: 'Connect to BRUV' }))
    expect(screen.getByText('Pair it once.')).toBeInTheDocument()
  })
})
