import { describe, expect, it } from 'vitest'
import type { Block } from '../api/contract.gen'
import { hasSettings, limitsInOrder, settingsChange, settingsDraft } from './settings'

const block = (type: string, meta?: Record<string, unknown>): Block => ({ id: 'b1', type, label: '', key: 'k', value: null, meta })

describe('block settings', () => {
  it('belong to numbers and ratings', () => {
    expect(['number', 'rating', 'text', 'progress'].filter(hasSettings)).toEqual(['number', 'rating'])
  })

  it('start from what the block has', () => {
    expect(settingsDraft(block('number', { min: 0, max: 100, suffix: 'kg' }))).toEqual({ min: '0', max: '100', suffix: 'kg', stars: '10' })
    expect(settingsDraft(block('rating'))).toEqual({ min: '', max: '', suffix: '', stars: '5' })
  })

  it('write a number its limits and unit, dropping the ones left empty', () => {
    expect(settingsChange('number', { min: ' 1.5 ', max: '', suffix: ' % ', stars: '' })).toEqual({ meta: { min: 1.5, max: undefined, suffix: '%' } })
    expect(settingsChange('number', { min: 'abc', max: '9', suffix: '', stars: '' })).toEqual({ meta: { min: undefined, max: 9, suffix: undefined } })
  })

  it('write a rating its stars, kept between one and ten', () => {
    expect(settingsChange('rating', { min: '', max: '', suffix: '', stars: '7' })).toEqual({ meta: { max: 7 } })
    expect(settingsChange('rating', { min: '', max: '', suffix: '', stars: '99' })).toEqual({ meta: { max: 10 } })
    expect(settingsChange('rating', { min: '', max: '', suffix: '', stars: '' })).toEqual({ meta: { max: 5 } })
  })

  it('know limits that are the wrong way round', () => {
    expect(limitsInOrder({ min: '5', max: '1', suffix: '', stars: '' })).toBe(false)
    expect(limitsInOrder({ min: '1', max: '1', suffix: '', stars: '' })).toBe(true)
    expect(limitsInOrder({ min: '5', max: '', suffix: '', stars: '' })).toBe(true)
  })
})
