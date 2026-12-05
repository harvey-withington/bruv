import { render, screen, waitFor, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { loadRecents, rememberColor } from '../lib/colorRecents'
import ColorPicker from './ColorPicker.svelte'

async function setup(value = '#3b82f6') {
  const onapply = vi.fn()
  const onclose = vi.fn()
  render(ColorPicker, { value, onapply, onclose })
  const hex = screen.getByLabelText<HTMLInputElement>('Hex colour')
  await waitFor(() => expect(hex).toHaveFocus())
  return { onapply, onclose, hex }
}

const palette = () => within(screen.getByRole('group', { name: 'Colour palette' }))
const pressed = () => palette().getAllByRole('button', { pressed: true })

describe('ColorPicker', () => {
  it('opens on the colour it was given, with the hex field focused and the palette under it', async () => {
    const { hex } = await setup()
    expect(screen.getByRole('dialog', { name: 'Pick a colour' })).toBeInTheDocument()
    expect(hex).toHaveValue('#3b82f6')
    expect(palette().getAllByRole('button')).toHaveLength(96)
    expect(pressed().map((swatch) => swatch.title)).toEqual(['#3b82f6'])
    expect(screen.queryByText('Recent')).not.toBeInTheDocument()
  })

  it('takes a typed colour once it is six hex digits, and ignores anything else', async () => {
    const { hex, onapply } = await setup()
    await userEvent.clear(hex)
    await userEvent.type(hex, '22C5')
    expect(pressed().map((swatch) => swatch.title)).toEqual(['#3b82f6'])
    await userEvent.type(hex, '5E')
    expect(pressed().map((swatch) => swatch.title)).toEqual(['#22c55e'])
    await userEvent.click(screen.getByRole('button', { name: 'Apply' }))
    expect(onapply).toHaveBeenCalledExactlyOnceWith('#22c55e')
  })

  it('previews a swatch on a click without applying it', async () => {
    const { hex, onapply, onclose } = await setup()
    await userEvent.click(palette().getByRole('button', { name: '#dc2626' }))
    expect(hex).toHaveValue('#dc2626')
    expect(pressed().map((swatch) => swatch.title)).toEqual(['#dc2626'])
    expect(onapply).not.toHaveBeenCalled()
    expect(onclose).not.toHaveBeenCalled()
  })

  it('applies a swatch on a double click, closes, and remembers the colour', async () => {
    const { onapply, onclose } = await setup()
    await userEvent.dblClick(palette().getByRole('button', { name: '#dc2626' }))
    expect(onapply).toHaveBeenCalledExactlyOnceWith('#dc2626')
    expect(onclose).toHaveBeenCalledOnce()
    expect(loadRecents()).toEqual(['#dc2626'])
  })

  it('offers the colours applied lately, most recent first', async () => {
    rememberColor('#123456')
    rememberColor('#abcdef')
    const { hex } = await setup()
    const recent = within(screen.getByRole('group', { name: 'Recent' }))
    expect(recent.getAllByRole('button').map((swatch) => swatch.title)).toEqual(['#abcdef', '#123456'])
    await userEvent.click(recent.getByRole('button', { name: '#123456' }))
    expect(hex).toHaveValue('#123456')
  })

  it('applies on Enter in the hex field', async () => {
    const first = await setup()
    await userEvent.keyboard('{Enter}')
    expect(first.onapply).toHaveBeenCalledExactlyOnceWith('#3b82f6')
    expect(first.onclose).toHaveBeenCalledOnce()
  })

  it('previews the focused swatch on Enter, and applies it on Ctrl+Enter', async () => {
    const { onapply, hex } = await setup()
    palette().getByRole('button', { name: '#16a34a' }).focus()
    await userEvent.keyboard('{Enter}')
    expect(hex).toHaveValue('#16a34a')
    expect(onapply).not.toHaveBeenCalled()
    await userEvent.keyboard('{Control>}{Enter}{/Control}')
    expect(onapply).toHaveBeenCalledExactlyOnceWith('#16a34a')
  })

  it('moves through the palette with the arrows, from the one swatch Tab stops on', async () => {
    await setup()
    const stops = palette()
      .getAllByRole('button')
      .filter((swatch) => swatch.tabIndex === 0)
    expect(stops.map((swatch) => swatch.title)).toEqual(['#3b82f6'])
    stops[0]!.focus()
    await userEvent.keyboard('{ArrowRight}')
    expect(palette().getByRole('button', { name: '#60a5fa' })).toHaveFocus()
  })

  it('closes on Escape and on Close, applying nothing', async () => {
    const { onapply, onclose } = await setup()
    await userEvent.keyboard('{Escape}')
    expect(onclose).toHaveBeenCalledOnce()
    await userEvent.click(screen.getAllByRole('button', { name: 'Close' }).at(-1)!)
    expect(onclose).toHaveBeenCalledTimes(2)
    expect(onapply).not.toHaveBeenCalled()
    expect(loadRecents()).toEqual([])
  })

  it('starts on the default when given something that is no colour', async () => {
    const { hex } = await setup('tomato')
    expect(hex).toHaveValue('#3b82f6')
  })
})
