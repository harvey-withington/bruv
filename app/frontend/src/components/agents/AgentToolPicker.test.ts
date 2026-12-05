import { render, screen, within } from '@testing-library/svelte'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { options } from '../../lib/agents/fixtures'
import type { AgentTool } from '../../lib/api/contract.gen'
import AgentToolPicker from './AgentToolPicker.svelte'

function setup(allowed: string[], offered: AgentTool[] | null = options().tools, failure = '') {
  const onchange = vi.fn<(allowed: string[]) => void>()
  render(AgentToolPicker, { options: offered, failure, allowed, onchange })
  return { onchange }
}

describe('AgentToolPicker', () => {
  it('ticks every tool the agent holds, in 1.0 groups and words', () => {
    setup(['web_search', 'update_self'])
    const web = screen.getByRole('region', { name: 'Web' })
    expect(within(web).getByRole('checkbox', { name: /Web Search/ })).toBeChecked()
    expect(within(web).getByRole('checkbox', { name: /Web Fetch/ })).not.toBeChecked()
    expect(within(web).getByText('Search the web and return results')).toBeInTheDocument()
    expect(within(screen.getByRole('region', { name: 'This card & alerts' })).getByRole('checkbox', { name: /Update Self/ })).toBeChecked()
    expect(within(screen.getByRole('region', { name: 'Read the vault' })).getByRole('checkbox', { name: 'Read a card' })).toBeInTheDocument()
    expect(screen.getByRole('region', { name: 'Create & edit cards' })).toBeInTheDocument()
  })

  it('gives and takes one tool, or a whole group from its header', async () => {
    const { onchange } = setup(['web_search'])
    await userEvent.click(screen.getByRole('checkbox', { name: 'Read a card' }))
    expect(onchange).toHaveBeenLastCalledWith(['web_search', 'get_card'])
    await userEvent.click(screen.getByRole('checkbox', { name: /Web Search/ }))
    expect(onchange).toHaveBeenLastCalledWith([])
    const header = screen.getByRole('checkbox', { name: 'Web' })
    expect((header as HTMLInputElement).indeterminate).toBe(true)
    await userEvent.click(header)
    expect(onchange).toHaveBeenLastCalledWith(['web_fetch', 'web_search', 'http_request'])
  })

  it('takes a whole group back once all of it is ticked', async () => {
    const { onchange } = setup(['web_fetch', 'web_search', 'http_request'])
    await userEvent.click(screen.getByRole('checkbox', { name: 'Web' }))
    expect(onchange).toHaveBeenLastCalledWith([])
  })

  it('shows an MCP server’s tools under the server’s name', async () => {
    const { onchange } = setup([], [...options().tools, { id: 'notes__read_file', description: 'Read a file.', group: 'mcp:notes', writes: true }])
    const notes = screen.getByRole('region', { name: 'notes' })
    await userEvent.click(within(notes).getByRole('checkbox', { name: 'read_file' }))
    expect(onchange).toHaveBeenCalledWith(['notes__read_file'])
  })

  it('says an agent with no tools can only reply in text', () => {
    setup([])
    expect(screen.getByRole('note')).toHaveTextContent('No tools granted: the agent can only reply in text.')
  })

  it('still shows a tool the agent holds that is not on offer, to be taken away', async () => {
    const { onchange } = setup(['get_card', 'old_tool'])
    const gone = screen.getByRole('region', { name: 'Granted but not available' })
    expect(within(gone).getByText('Not available right now — still granted')).toBeInTheDocument()
    await userEvent.click(within(gone).getByRole('checkbox', { name: /old_tool/ }))
    expect(onchange).toHaveBeenLastCalledWith(['get_card'])
  })

  it('says the tools are being read, and shows what the agent holds all the same', () => {
    setup(['get_card'], null)
    expect(screen.getByText('Loading…')).toBeInTheDocument()
    expect(screen.getByRole('checkbox', { name: /get_card/ })).toBeChecked()
  })

  it('says why the tools on offer could not be read', () => {
    setup([], null, 'offline')
    expect(screen.getByRole('alert')).toHaveTextContent("Couldn't read the tools an agent may use: offline")
  })
})
