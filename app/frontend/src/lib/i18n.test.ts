import { describe, expect, it } from 'vitest'
import { t } from './i18n'

describe('t', () => {
  it('returns the string for a key', () => {
    expect(t('app.name')).toBe('BRUV')
  })
  it('fills placeholders', () => {
    expect(t('status.version', { version: '1.2.3' })).toBe('Version 1.2.3')
  })
  it('leaves a placeholder it was given no value for', () => {
    expect(t('status.version')).toBe('Version {version}')
  })
  it('returns the key itself when there is no string', () => {
    expect(t('no.such.key')).toBe('no.such.key')
  })
})
