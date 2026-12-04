import { fireEvent, render, screen } from '@testing-library/svelte'
import { createRawSnippet } from 'svelte'
import { beforeEach, describe, expect, it } from 'vitest'
import { sidebarLayout } from '../lib/sidebarLayout.svelte'
import DesktopShell from './DesktopShell.svelte'

const snippet = (html: string) => createRawSnippet(() => ({ render: () => html }))
const shell = () => render(DesktopShell, { sidebar: snippet('<p>the tree</p>'), header: snippet('<p>where you are</p>'), children: snippet('<p>the project</p>') })

beforeEach(() => {
  localStorage.clear()
  sidebarLayout.reset()
})

describe('DesktopShell', () => {
  it('puts the sidebar beside the content, under the header', () => {
    shell()
    expect(screen.getByRole('main')).toHaveTextContent('the project')
    expect(screen.getByRole('complementary')).toHaveTextContent('the tree')
    expect(screen.getByRole('banner')).toHaveTextContent('where you are')
  })

  it('resizes the sidebar from its edge, and remembers the width', async () => {
    const { container } = shell()
    const edge = screen.getByRole('slider', { name: 'Sidebar width' })
    await fireEvent.input(edge, { target: { value: '340' } })
    await fireEvent.change(edge)
    expect(sidebarLayout.width).toBe(340)
    expect(container.querySelector<HTMLElement>('.shell')!.style.getPropertyValue('--sidebar-width')).toBe('340px')
    expect(localStorage.getItem('bruv-sidebar-width')).toBe('340')
  })

  it('narrows to a rail when collapsed, with no edge to drag', () => {
    sidebarLayout.toggle()
    const { container } = shell()
    expect(container.querySelector<HTMLElement>('.shell')!.style.getPropertyValue('--sidebar-width')).toBe('48px')
    expect(screen.queryByRole('slider')).toBeNull()
  })
})
