import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { createRawSnippet } from 'svelte'
import { beforeEach, describe, expect, it } from 'vitest'
import type { SidebarSlot } from '../lib/shell'
import { updates } from '../lib/updates.svelte'
import { updateStatus } from '../lib/updates.fixtures'
import MobileShell from './MobileShell.svelte'

const snippet = (html: string) => createRawSnippet(() => ({ render: () => html }))

function setup() {
  let navigated: () => void = () => {}
  const sidebar = createRawSnippet<[SidebarSlot]>((slot) => {
    navigated = slot().navigated
    return { render: () => '<p>the tree</p>' }
  })
  render(MobileShell, { sidebar, header: snippet('<p>where you are</p>'), children: snippet('<p>the project</p>') })
  return { navigate: () => navigated() }
}

beforeEach(() => updates.disconnect())

describe('MobileShell', () => {
  it('says a newer BRUV is out under the top bar, without opening the drawer', () => {
    updates.received(updateStatus())
    setup()
    expect(screen.getByRole('status')).toHaveTextContent('BRUV 2.1.0 is available.')
    expect(screen.queryByText('the tree')).toBeNull()
  })

  it('shows the content under the top bar, with the sidebar put away', () => {
    setup()
    expect(screen.getByRole('main')).toHaveTextContent('the project')
    expect(screen.getByRole('banner')).toHaveTextContent('where you are')
    expect(screen.queryByText('the tree')).toBeNull()
  })

  it('opens the sidebar as a drawer and closes it on Escape', async () => {
    setup()
    await userEvent.click(screen.getByRole('button', { name: 'Open the menu' }))
    expect(screen.getByRole('complementary', { name: 'Menu' })).toHaveTextContent('the tree')
    await userEvent.keyboard('{Escape}')
    expect(screen.queryByText('the tree')).toBeNull()
  })

  it('closes the drawer when the sidebar says it has navigated, or the backdrop is tapped', async () => {
    const { navigate } = setup()
    await userEvent.click(screen.getByRole('button', { name: 'Open the menu' }))
    navigate()
    await Promise.resolve()
    expect(screen.queryByText('the tree')).toBeNull()

    await userEvent.click(screen.getByRole('button', { name: 'Open the menu' }))
    await userEvent.click(screen.getByRole('button', { name: 'Close' }))
    expect(screen.queryByText('the tree')).toBeNull()
  })
})
