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
  it('ticks every tool the agent holds, in groups, each saying what it does', () => {
    setup(['web_search', 'update_self'])
    const web = screen.getByRole('region', { name: 'Web' })
    expect(within(web).getByText('1 of 3')).toBeInTheDocument()
    expect(within(web).getByRole('checkbox', { name: /Web search/ })).toBeChecked()
    expect(within(web).getByRole('checkbox', { name: /Web fetch/ })).not.toBeChecked()
    expect(within(web).getByText('Search the web and return results.')).toBeInTheDocument()
    expect(within(screen.getByRole('region', { name: 'This card and alerts' })).getByRole('checkbox', { name: /Update self/ })).toBeChecked()
    expect(screen.getByRole('region', { name: 'Read the vault' })).toBeInTheDocument()
    expect(screen.getByRole('region', { name: 'Change the vault' })).toBeInTheDocument()
  })

  it('gives and takes one tool, or a whole group', async () => {
    const { onchange } = setup(['web_search'])
    await userEvent.click(screen.getByRole('checkbox', { name: /Get card/ }))
    expect(onchange).toHaveBeenLastCalledWith(['web_search', 'get_card'])
    await userEvent.click(screen.getByRole('checkbox', { name: /Web search/ }))
    expect(onchange).toHaveBeenLastCalledWith([])
    await userEvent.click(screen.getByRole('button', { name: 'Give all of Web' }))
    expect(onchange).toHaveBeenLastCalledWith(['web_fetch', 'web_search', 'http_request'])
    await userEvent.click(screen.getByRole('button', { name: 'Give none of Web' }))
    expect(onchange).toHaveBeenLastCalledWith([])
    expect(screen.getByRole('button', { name: 'Give none of Read the vault' })).toBeDisabled()
  })

  it('shows an MCP server’s tools under the server’s name', async () => {
    const { onchange } = setup([], [...options().tools, { id: 'notes__read_file', description: 'Read a file.', group: 'mcp:notes', writes: true }])
    const notes = screen.getByRole('region', { name: 'MCP server: notes' })
    await userEvent.click(within(notes).getByRole('checkbox', { name: /Read file/ }))
    expect(onchange).toHaveBeenCalledWith(['notes__read_file'])
  })

  it('says an agent with no tools can only answer in words', () => {
    setup([])
    expect(screen.getByRole('note')).toHaveTextContent('No tools are ticked: the agent can only answer in words.')
  })

  it('still shows a tool the agent holds that is not on offer, to be taken away', async () => {
    const { onchange } = setup(['get_card', 'old_tool'])
    const gone = screen.getByRole('region', { name: 'Granted but not available' })
    expect(within(gone).getByRole('checkbox', { name: 'Old tool' })).toBeChecked()
    expect(within(gone).queryByRole('button', { name: /Give all/ })).not.toBeInTheDocument()
    await userEvent.click(within(gone).getByRole('checkbox', { name: 'Old tool' }))
    expect(onchange).toHaveBeenLastCalledWith(['get_card'])
  })

  it('says the tools are being read, and shows what the agent holds all the same', () => {
    setup(['get_card'], null)
    expect(screen.getByText('Loading…')).toBeInTheDocument()
    expect(screen.getByRole('checkbox', { name: 'Get card' })).toBeChecked()
  })

  it('says why the tools on offer could not be read', () => {
    setup([], null, 'offline')
    expect(screen.getByRole('alert')).toHaveTextContent("Couldn't read the tools an agent may use: offline")
  })
})
