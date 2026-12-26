import { describe, expect, it } from 'vitest'
import { hostOf, thisPC } from './serverNames'

describe('serverNames', () => {
  it("marks the desktop app's own computer, Local while its name isn't known", () => {
    expect(thisPC('DEVIANT')).toBe('DEVIANT (this PC)')
    expect(thisPC('')).toBe('Local')
  })

  it("takes an address's host, or the text itself when it is no address", () => {
    expect(hostOf('http://ripped.local:9870')).toBe('ripped.local')
    expect(hostOf('nonsense')).toBe('nonsense')
  })
})
