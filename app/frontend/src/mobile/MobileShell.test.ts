import { render, screen } from '@testing-library/svelte'
import { createRawSnippet } from 'svelte'
import { describe, expect, it } from 'vitest'
import MobileShell from './MobileShell.svelte'

describe('MobileShell', () => {
  it('puts its content in the main area under the top bar', () => {
    const children = createRawSnippet(() => ({ render: () => '<p>the project</p>' }))
    render(MobileShell, { children })
    expect(screen.getByRole('main')).toHaveTextContent('the project')
    expect(screen.getByRole('banner')).toHaveTextContent('BRUV')
  })
})
