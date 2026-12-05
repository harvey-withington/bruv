import { describe, expect, it } from 'vitest'
import { options } from './fixtures'
import { firstSentence, toolGroups, withGroup } from './tools'

describe('toolGroups', () => {
  it('groups what the server offers by what it lets an agent do', () => {
    const groups = toolGroups(options().tools, ['web_search', 'update_self'])
    expect(groups.map((group) => [group.id, group.rows.map((row) => row.id), group.granted])).toEqual([
      ['web', ['web_fetch', 'web_search', 'http_request'], 1],
      ['self', ['notify', 'update_self'], 1],
      ['read', ['get_card', 'search_cards'], 0],
      ['write', ['create_card'], 0],
    ])
    const search = groups[0]!.rows[1]
    expect(search).toEqual({ id: 'web_search', name: 'Web search', hint: 'Search the web and return results.', granted: true })
  })

  it('shows a tool the agent holds that is no longer offered, so it can be taken away', () => {
    const groups = toolGroups(options().tools, ['get_card', 'old_server_tool'])
    expect(groups.at(-1)).toEqual({ id: 'unavailable', rows: [{ id: 'old_server_tool', name: 'Old server tool', hint: '', granted: true }], granted: 1 })
  })

  it('gives or takes a whole group', () => {
    const web = toolGroups(options().tools, ['web_search', 'get_card'])[0]!
    expect(withGroup(['web_search', 'get_card'], web, true)).toEqual(['get_card', 'web_fetch', 'web_search', 'http_request'])
    expect(withGroup(['web_search', 'get_card'], web, false)).toEqual(['get_card'])
  })
})

describe('firstSentence', () => {
  it('keeps the first sentence of the first line', () => {
    expect(firstSentence('Update this card. Use the keys.\nMore.')).toBe('Update this card.')
    expect(firstSentence('Fetch a page (e.g. example.com) as text')).toBe('Fetch a page (e.g. example.com) as text')
  })
})
