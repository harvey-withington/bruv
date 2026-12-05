import { describe, expect, it } from 'vitest'
import { argsOf, argsText, blankSpec, cleaned, commandLine, specProblem } from './spec'

describe('MCP server settings', () => {
  it('shows the exact command a server runs', () => {
    expect(commandLine({ command: 'npx', args: ['-y', '@scope/server', 'C:\\notes'] })).toBe('npx -y @scope/server C:\\notes')
    expect(commandLine({ command: 'python' })).toBe('python')
  })

  it('edits the arguments one a line', () => {
    expect(argsText(['-y', 'server'])).toBe('-y\nserver')
    expect(argsOf('-y\n\n  server  \n')).toEqual(['-y', 'server'])
    expect(argsOf('')).toEqual([])
  })

  it('sends the settings trimmed, with no empty or repeated names', () => {
    expect(cleaned({ name: ' files ', description: '  ', command: ' npx ', args: ['-y', ''], env_names: ['TOKEN', ' TOKEN ', ''], enabled: true })).toEqual({ name: 'files', description: undefined, command: 'npx', args: ['-y'], env_names: ['TOKEN'], enabled: true })
  })

  it('says what is wrong before a server is saved', () => {
    const spec = { ...blankSpec(), name: 'files', command: 'npx' }
    expect(specProblem(spec, [])).toBe('')
    expect(specProblem({ ...spec, name: ' ' }, [])).toBe('mcp.problem.name')
    expect(specProblem({ ...spec, name: 'my__files' }, [])).toBe('mcp.problem.name_separator')
    expect(specProblem(spec, ['Files'])).toBe('mcp.problem.name_taken')
    expect(specProblem({ ...spec, command: '' }, [])).toBe('mcp.problem.command')
  })
})
