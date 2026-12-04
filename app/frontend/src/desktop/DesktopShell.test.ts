import { render, screen } from '@testing-library/svelte'
import { createRawSnippet } from 'svelte'
import { describe, expect, it } from 'vitest'
import DesktopShell from './DesktopShell.svelte'

const snippet = (html: string) => createRawSnippet(() => ({ render: () => html }))

describe('DesktopShell', () => {
  it('puts the sidebar beside the content, under the header', () => {
    render(DesktopShell, { sidebar: snippet('<p>the tree</p>'), header: snippet('<p>where you are</p>'), children: snippet('<p>the project</p>') })
    expect(screen.getByRole('main')).toHaveTextContent('the project')
    expect(screen.getByRole('complementary')).toHaveTextContent('the tree')
    expect(screen.getByRole('banner')).toHaveTextContent('where you are')
  })
})
