import { describe, expect, it } from 'vitest'
import type { DeviceAddress } from './api/contract.gen'
import { addressChoices, addressHint, linkAddress, savedAddress } from './deviceAddresses'

const found: DeviceAddress[] = [
  { url: 'https://bruv.example', kind: 'saved' },
  { url: 'http://ripped:9870', kind: 'host' },
  { url: 'http://192.168.1.20:9870', kind: 'network', interface: 'Ethernet' },
]

describe('deviceAddresses', () => {
  it("offers the page's own address first, once", () => {
    expect(addressChoices(found, '').map((a) => a.url)).toEqual(['https://bruv.example', 'http://ripped:9870', 'http://192.168.1.20:9870'])
    expect(addressChoices(found, 'http://ripped:9870')).toHaveLength(3)
    expect(addressChoices(found, 'https://other.example')[0]).toEqual({ url: 'https://other.example', kind: 'page' })
  })

  it('says what each address is', () => {
    expect(found.map(addressHint)).toEqual(['Saved in Settings, Devices', "This computer's name", 'On Ethernet'])
    expect(addressHint({ url: 'http://10.0.0.2:9870', kind: 'network' })).toBe('A network address of this computer')
    expect(addressHint({ url: 'https://x', kind: 'page' })).toBe('The address this page is open on')
  })

  it('finds the setting among them', () => {
    expect(savedAddress(found)).toBe('https://bruv.example')
    expect(savedAddress(found.slice(1))).toBe('')
  })

  it('takes the address out of a pairing link', () => {
    expect(linkAddress('https://bruv.example/#/pair/ABCDE23456')).toBe('https://bruv.example')
    expect(linkAddress('https://bruv.example/bruv/#/pair/ABCDE23456')).toBe('https://bruv.example/bruv')
    expect(linkAddress(undefined)).toBe('')
  })
})
