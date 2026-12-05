import { describe, expect, it } from 'vitest'
import { options } from './fixtures'
import { toolGroups, withGroup } from './tools'

describe('toolGroups', () => {
  it('groups what the server offers as 1.0 did, each tool in 1.0 order and words', () => {
    const offered = [...options().tools, { id: 'pin_card', description: 'Pin.', group: 'board', writes: true }, { id: 'list_brands', description: 'Brands.', group: 'board', writes: false }, { id: 'brand_new', description: 'New.', group: 'board', writes: true }]
    const groups = toolGroups(offered, ['web_search', 'update_self'])
    expect(groups.map((group) => [group.id, group.rows.map((row) => row.id), group.granted])).toEqual([
      ['web', ['web_fetch', 'web_search', 'http_request'], 1],
      ['self', ['update_self', 'notify'], 1],
      ['read', ['get_card', 'search_cards'], 0],
      ['write', ['create_card'], 0],
      ['filing', ['pin_card'], 0],
      ['board', ['list_brands'], 0],
      ['other', ['brand_new'], 0],
    ])
    expect(groups[0]!.rows[1]).toEqual({ id: 'web_search', name: 'Web Search', hint: 'Search the web and return results', granted: true })
    expect(groups[2]!.rows[0]).toEqual({ id: 'get_card', name: 'Read a card', hint: '', granted: false })
    expect(groups[6]!.rows[0]!.name).toBe('Brand new')
  })

  it('shows a tool the agent holds that is no longer offered, so it can be taken away', () => {
    const groups = toolGroups(options().tools, ['get_card', 'old_server_tool'])
    expect(groups.at(-1)).toEqual({ id: 'unavailable', server: '', rows: [{ id: 'old_server_tool', name: 'old_server_tool', hint: '', granted: true }], granted: 1 })
  })

  it('gives each MCP server a group of its own, after BRUV’s, its tools by their own names', () => {
    const offered = [...options().tools, { id: 'notes__read_file', description: 'Read a file. Anywhere.', group: 'mcp:notes', writes: true }, { id: 'files__list', description: 'List files.', group: 'mcp:files', writes: true }]
    const groups = toolGroups(offered, ['notes__read_file', 'gone__tool'])
    expect(groups.map((group) => [group.id, group.server])).toEqual([['web', ''], ['self', ''], ['read', ''], ['write', ''], ['mcp:files', 'files'], ['mcp:notes', 'notes'], ['unavailable', '']])
    expect(groups[5]!.rows).toEqual([{ id: 'notes__read_file', name: 'read_file', hint: '', granted: true }])
  })

  it('gives or takes a whole group', () => {
    const web = toolGroups(options().tools, ['web_search', 'get_card'])[0]!
    expect(withGroup(['web_search', 'get_card'], web, true)).toEqual(['get_card', 'web_fetch', 'web_search', 'http_request'])
    expect(withGroup(['web_search', 'get_card'], web, false)).toEqual(['get_card'])
  })
})
