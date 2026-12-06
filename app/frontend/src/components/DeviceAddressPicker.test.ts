import { render, screen } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { DeviceAddress } from '../lib/api/contract.gen'
import DeviceAddressPicker from './DeviceAddressPicker.svelte'

const addresses: DeviceAddress[] = [
  { url: 'http://ripped:9870', kind: 'host' },
  { url: 'http://192.168.1.20:9870', kind: 'network', interface: 'Ethernet' },
]

describe('DeviceAddressPicker', () => {
  it('lists the addresses found, each saying what it is, and Another address', () => {
    render(DeviceAddressPicker, { legend: 'Address devices use', addresses, value: 'http://ripped:9870', onchange: vi.fn() })
    expect(screen.getByRole('group', { name: 'Address devices use' })).toBeInTheDocument()
    expect(screen.getByRole('radio', { name: "http://ripped:9870 This computer's name" })).toBeChecked()
    expect(screen.getByRole('radio', { name: 'http://192.168.1.20:9870 On Ethernet' })).not.toBeChecked()
    expect(screen.getByRole('radio', { name: 'Another address…' })).not.toBeChecked()
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
  })

  it('takes one of them, or one typed in', async () => {
    const onchange = vi.fn()
    render(DeviceAddressPicker, { legend: 'Address devices use', addresses, value: 'http://ripped:9870', onchange })
    await userEvent.click(screen.getByRole('radio', { name: /On Ethernet/ }))
    expect(onchange).toHaveBeenLastCalledWith('http://192.168.1.20:9870')
    await userEvent.click(screen.getByRole('radio', { name: 'Another address…' }))
    expect(onchange).toHaveBeenLastCalledWith('')
    await userEvent.type(screen.getByRole('textbox', { name: 'Another address…' }), ' https://vpn.example ')
    expect(onchange).toHaveBeenLastCalledWith('https://vpn.example')
  })

  it('offers an empty choice when given one', () => {
    render(DeviceAddressPicker, { legend: 'Address devices use', addresses, value: '', onchange: vi.fn(), empty: { label: 'The address the page was opened on', hint: 'Its own' } })
    expect(screen.getByRole('radio', { name: 'The address the page was opened on Its own' })).toBeChecked()
  })
})
