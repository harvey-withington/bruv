import { describe, expect, it } from 'vitest'
import { allVisible, fieldVisibility, matchSettings, tabsMatching } from './settingsSearch'

describe('settingsSearch', () => {
  it('matches nothing and shows everything while nothing is searched for', () => {
    expect(matchSettings('  ')).toBeNull()
    expect(tabsMatching(null)).toBeNull()
    expect(fieldVisibility(null)('theme')).toBe(true)
    expect(allVisible('anything')).toBe(true)
  })

  it('finds a field by its words or its key, whatever the case, and the tabs it is on', () => {
    const keys = matchSettings('SMTP')
    expect(keys).toEqual(new Set(['smtp']))
    expect(tabsMatching(keys)).toEqual(new Set(['notifications']))
    expect(matchSettings('due_date')).toEqual(new Set(['due_date']))
    const visible = fieldVisibility(matchSettings('clipper'))
    expect(visible('local_server_port')).toBe(true)
    expect(visible('slide_templates')).toBe(true)
    expect(visible('theme')).toBe(false)
  })
})
