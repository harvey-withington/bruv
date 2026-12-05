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
    expect(groups.at(-1)).toEqual({ id: 'unavailable', server: '', rows: [{ id: 'old_server_tool', name: 'Old server tool', hint: '', granted: true }], granted: 1 })
  })

  it('gives each MCP server a group of its own, after BRUV’s, its tools by their own names', () => {
    const offered = [...options().tools, { id: 'notes__read_file', description: 'Read a file. Anywhere.', group: 'mcp:notes', writes: true }, { id: 'files__list', description: 'List files.', group: 'mcp:files', writes: true }]
    const groups = toolGroups(offered, ['notes__read_file', 'gone__tool'])
    expect(groups.map((group) => [group.id, group.server])).toEqual([['web', ''], ['self', ''], ['read', ''], ['write', ''], ['mcp:files', 'files'], ['mcp:notes', 'notes'], ['unavailable', '']])
    expect(groups[5]!.rows).toEqual([{ id: 'notes__read_file', name: 'Read file', hint: 'Read a file.', granted: true }])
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
