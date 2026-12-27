import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { viewport } from '../lib/viewport.svelte'
import SettingsTabs from './SettingsTabs.svelte'

const tabs = [
  { id: 'general', labelKey: 'settings.tab.general' },
  { id: 'ai', labelKey: 'settings.tab.ai' },
  { id: 'capture', labelKey: 'settings.tab.capture' },
]

function setup(active = 'general', matching: ReadonlySet<string> | null = null) {
  const onselect = vi.fn()
  render(SettingsTabs, { tabs, active, matching, onselect })
  return onselect
}

afterEach(() => {
  viewport.layout = 'wide'
})

describe('SettingsTabs', () => {
  it('is one tab stop, on the active tab, and a press chooses another', async () => {
    const onselect = setup('ai')
    await userEvent.tab()
    expect(screen.getByRole('tab', { name: 'AI' })).toHaveFocus()
    expect(screen.getByRole('tab', { name: 'AI' })).toHaveAttribute('aria-selected', 'true')
    await userEvent.click(screen.getByRole('tab', { name: 'Capture' }))
    expect(onselect).toHaveBeenCalledExactlyOnceWith('capture')
  })

  it('moves with the arrows, round the ends, and with Home and End', async () => {
    const onselect = setup()
    await userEvent.tab()
    await userEvent.keyboard('{ArrowDown}{ArrowUp}{End}{Home}')
    expect(onselect.mock.calls.flat()).toEqual(['ai', 'capture', 'capture', 'general'])
  })

  it('dims the tabs a search found nothing in', () => {
    setup('ai', new Set(['ai']))
    expect(screen.getByRole('tab', { name: 'General' })).toHaveClass('dimmed')
    expect(screen.getByRole('tab', { name: 'AI' })).not.toHaveClass('dimmed')
  })

  it('runs down the side, and along the top on a phone', async () => {
    setup()
    expect(screen.getByRole('tablist')).toHaveAttribute('aria-orientation', 'vertical')
    viewport.layout = 'phone'
    await vi.waitFor(() => expect(screen.getByRole('tablist')).toHaveAttribute('aria-orientation', 'horizontal'))
  })
})
