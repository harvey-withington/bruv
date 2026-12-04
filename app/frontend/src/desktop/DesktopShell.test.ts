import { render, screen } from '@testing-library/svelte'
import { createRawSnippet } from 'svelte'
import { describe, expect, it } from 'vitest'
import DesktopShell from './DesktopShell.svelte'

describe('DesktopShell', () => {
  it('puts its content in the main area beside the sidebar', () => {
    const children = createRawSnippet(() => ({ render: () => '<p>the project</p>' }))
    render(DesktopShell, { children })
    expect(screen.getByRole('main')).toHaveTextContent('the project')
    expect(screen.getByRole('navigation', { name: 'BRUV' })).toBeInTheDocument()
  })
})
