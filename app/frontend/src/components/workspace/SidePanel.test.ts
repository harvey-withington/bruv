import { fireEvent, render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { BotMessageSquare, Briefcase } from 'lucide-svelte'
import { createRawSnippet } from 'svelte'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { DEFAULT_WIDTH, sidePanel, type SideTab } from '../../lib/sidePanel.svelte'
import { viewport } from '../../lib/viewport.svelte'
import SidePanel, { type SidePanelTab } from './SidePanel.svelte'

const tabs: SidePanelTab[] = [
  { id: 'chat', label: 'Project Chat', icon: BotMessageSquare },
  { id: 'workspace', label: 'Workspace', icon: Briefcase },
]
// Rendered with the tab in front when the panel opens (Workspace, below).
const children = createRawSnippet((active: () => SideTab) => ({ render: () => `<p>${active() === 'chat' ? 'The chat' : 'The files'}</p>` }))

function setup() {
  render(SidePanel, { props: { tabs, children } })
  return { panel: () => screen.getByRole('complementary') }
}

beforeEach(() => {
  localStorage.clear()
  viewport.layout = 'wide'
  sidePanel.reset()
  sidePanel.show('workspace')
})
afterEach(() => (viewport.layout = 'wide'))

describe('SidePanel', () => {
  it('sits beside the board at the width kept on the device, on the tab in front', () => {
    const { panel } = setup()
    expect(panel()).toHaveAccessibleName('Workspace')
    expect(panel().style.width).toBe(`${DEFAULT_WIDTH}px`)
    expect(screen.getByText('The files')).toBeInTheDocument()
    expect(screen.getByRole('tab', { name: 'Workspace' })).toHaveAttribute('aria-selected', 'true')
  })

  it("switches tabs from 1.0's tab bar along its foot, and closes from it", async () => {
    setup()
    await userEvent.click(screen.getByRole('tab', { name: 'Project Chat' }))
    expect(sidePanel.tab).toBe('chat')
    expect(screen.getByRole('complementary', { name: 'Project Chat' })).toBeInTheDocument()
    expect(screen.getByRole('tab', { name: 'Project Chat' })).toHaveAttribute('aria-selected', 'true')
    expect(localStorage.getItem('bruv-side-panel-tab')).toBe('chat')
    await userEvent.click(screen.getByRole('button', { name: 'Close' }))
    expect(sidePanel.open).toBe(false)
  })

  it('is resized from its edge with the arrow keys, and keeps the width', async () => {
    const { panel } = setup()
    const splitter = screen.getByRole('slider', { name: 'Resize the panel' })
    await fireEvent.input(splitter, { target: { value: '508' } })
    expect([sidePanel.width, panel().style.width]).toEqual([508, '508px'])
    expect(localStorage.getItem('bruv-side-panel-width')).toBeNull()
    await fireEvent.change(splitter)
    expect(localStorage.getItem('bruv-side-panel-width')).toBe('508')
  })

  it('is the whole screen on a phone, with its tabs, and Escape closes it', async () => {
    viewport.layout = 'phone'
    const { panel } = setup()
    expect(panel().parentElement).toBe(document.body)
    expect(screen.queryByRole('slider')).toBeNull()
    expect(screen.getAllByRole('tab')).toHaveLength(2)
    await fireEvent.keyDown(document.body, { key: 'Escape' })
    expect(sidePanel.open).toBe(false)
  })
})
