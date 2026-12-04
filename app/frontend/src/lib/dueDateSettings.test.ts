import { describe, expect, it } from 'vitest'
import { parseChannels, withChannel, withThreshold } from './dueDateSettings'

describe('dueDateSettings', () => {
  it('switches a threshold on and off, keeping them in order', () => {
    expect(withThreshold(['24h', '0'], '1h', true)).toEqual(['24h', '1h', '0'])
    expect(withThreshold(['24h', '1h', '0'], '1h', false)).toEqual(['24h', '0'])
    expect(withThreshold(['24h'], '24h', true)).toEqual(['24h'])
  })

  it('keeps a threshold it does not offer', () => {
    expect(withThreshold(['2d', '0'], 'overdue', true)).toEqual(['0', 'overdue', '2d'])
  })

  it('reads the channels besides the app itself', () => {
    expect(parseChannels('in-app, system,email')).toEqual(['system', 'email'])
    expect(parseChannels('')).toEqual([])
  })

  it('switches a channel on and off, always starting with the app', () => {
    expect(withChannel('in-app,system', 'webhook', true)).toBe('in-app,system,webhook')
    expect(withChannel('in-app,system,email', 'system', false)).toBe('in-app,email')
    expect(withChannel('', 'email', true)).toBe('in-app,email')
  })
})
