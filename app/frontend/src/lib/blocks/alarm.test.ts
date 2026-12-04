import { describe, expect, it } from 'vitest'
import { alarmChannels, alarmWhen, withChannel } from './alarm'

describe('alarmChannels', () => {
  it('always has in-app, first and once', () => {
    expect(alarmChannels('')).toEqual(['in-app'])
    expect(alarmChannels('system, in-app,system ,email')).toEqual(['in-app', 'system', 'email'])
  })
})

describe('withChannel', () => {
  it('turns a channel on and off, keeping in-app', () => {
    expect(withChannel('in-app,system', 'email', true)).toBe('in-app,system,email')
    expect(withChannel('in-app,system', 'system', false)).toBe('in-app')
    expect(withChannel('', 'system', true)).toBe('in-app,system')
    expect(withChannel('in-app,email', 'email', true)).toBe('in-app,email')
  })
})

describe('alarmWhen', () => {
  it('formats a time, and gives nothing for one it cannot read', () => {
    expect(alarmWhen('2027-03-04T09:30:00Z')).toMatch(/2027/)
    expect(alarmWhen('soon')).toBe('')
  })
})
