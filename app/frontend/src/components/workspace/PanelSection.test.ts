import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { createRawSnippet } from 'svelte'
import { beforeEach, describe, expect, it } from 'vitest'
import { workspacePanel } from '../../lib/workspace/panel.svelte'
import PanelSection from './PanelSection.svelte'

const children = createRawSnippet(() => ({ render: () => '<p>D:/work/song</p>' }))
const setup = () => render(PanelSection, { props: { section: 'details', title: 'Details', badge: 'Folder', children } })

beforeEach(() => workspacePanel.reset())

describe('PanelSection', () => {
  it('starts folded, under a heading that says what it is', () => {
    setup()
    const heading = screen.getByRole('button', { name: 'Details Folder' })
    expect(heading).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryByText('D:/work/song')).toBeNull()
  })

  it('unfolds when pressed, and stays so on the device', async () => {
    setup()
    await userEvent.click(screen.getByRole('button', { name: /Details/ }))
    expect(screen.getByText('D:/work/song')).toBeInTheDocument()
    expect(JSON.parse(localStorage.getItem('bruv-workspace-panel-sections') ?? '{}')).toEqual({ details: true })
    await userEvent.click(screen.getByRole('button', { name: /Details/ }))
    expect(screen.queryByText('D:/work/song')).toBeNull()
  })
})
