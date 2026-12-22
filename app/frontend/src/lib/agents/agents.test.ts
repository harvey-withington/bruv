import { describe, expect, it, vi } from 'vitest'
import { agentVault, cardAgent, config, run, summary } from './fixtures'

describe('AgentEditor', () => {
  it('reads a card’s agent and holds a copy of its settings to edit', async () => {
    const { vault, getCardAgent, getAgentOptions } = agentVault()
    const editor = vault.agents.edit('c1')
    await vi.waitFor(() => expect(editor.state).toBe('ready'))
    expect(getCardAgent).toHaveBeenCalledExactlyOnceWith('c1')
    await vi.waitFor(() => expect(getAgentOptions).toHaveBeenCalledOnce())
    expect(editor.draft.goal).toBe('Check the fares to Bali.')
    expect(editor.dirty).toBe(false)
    editor.draft.goal = 'Check the fares to Lombok.'
    expect(editor.dirty).toBe(true)
    expect(editor.agent?.config.goal).toBe('Check the fares to Bali.')
    editor.revert()
    expect(editor.dirty).toBe(false)
  })

  it('saves the settings as edited and shows what the server kept', async () => {
    const { vault, updateCardAgent } = agentVault()
    const editor = vault.agents.edit('c1')
    await vi.waitFor(() => expect(editor.state).toBe('ready'))
    editor.draft.schedule = '@daily'
    await editor.save()
    expect(updateCardAgent).toHaveBeenCalledExactlyOnceWith('c1', config({ schedule: '@daily', notify_on: [] }))
    expect(editor.dirty).toBe(false)
    expect(editor.saving).toBe(false)
  })

  it('leaves what was typed when a save is refused', async () => {
    const { vault } = agentVault({ updateCardAgent: async () => Promise.reject(new Error('schedule: invalid')) })
    const editor = vault.agents.edit('c1')
    await vi.waitFor(() => expect(editor.state).toBe('ready'))
    editor.draft.schedule = 'whenever'
    await expect(editor.save()).rejects.toThrow('schedule: invalid')
    expect(editor.draft.schedule).toBe('whenever')
    expect(editor.saving).toBe(false)
  })

  it('reads the agent again when its run starts or ends, keeping what was typed', async () => {
    const { vault, backend, held } = agentVault()
    const editor = vault.agents.edit('c1')
    await vi.waitFor(() => expect(editor.state).toBe('ready'))
    editor.draft.goal = 'Check the fares to Lombok.'
    held.agent = cardAgent({ running: true, config: config({ status: 'running' }) })
    backend.feed.emit('agent.changed', { card_id: 'c2', running: true })
    backend.feed.emit('agent.changed', { card_id: 'c1', running: true })
    await vi.waitFor(() => expect(editor.running).toBe(true))
    expect(editor.draft.goal).toBe('Check the fares to Lombok.')
    expect(editor.draft.status).toBe('running')
    held.agent = cardAgent({ runs: [run('r1')], config: config({ cost_spent_usd: 0.012 }) })
    backend.feed.emit('agent.changed', { card_id: 'c1', running: false })
    await vi.waitFor(() => expect(editor.agent?.runs).toHaveLength(1))
    expect(editor.draft.cost_spent_usd).toBe(0.012)
    expect(editor.dirty).toBe(true)
  })

  it('says why an agent could not be read', async () => {
    const { vault } = agentVault({ getCardAgent: async () => Promise.reject(new Error('offline')) })
    const editor = vault.agents.edit('c1')
    await vi.waitFor(() => expect(editor.state).toBe('error'))
    expect(editor.error).toBe('offline')
  })

  it('runs, stops, clears the history, resets the cost and removes the agent', async () => {
    const { vault, held, createAgentRun, deleteAgentRun, deleteAgentHistory, updateCardAgent, deleteCardAgent } = agentVault({}, { agent: cardAgent({ runs: [run('r1')], config: config({ cost_spent_usd: 2 }) }) })
    const editor = vault.agents.edit('c1')
    await vi.waitFor(() => expect(editor.state).toBe('ready'))
    await editor.run()
    expect(createAgentRun).toHaveBeenCalledExactlyOnceWith('c1')
    expect(await editor.stop()).toBe(true)
    expect(deleteAgentRun).toHaveBeenCalledExactlyOnceWith('c1')
    await editor.clearHistory()
    expect(deleteAgentHistory).toHaveBeenCalledExactlyOnceWith('c1')
    expect(editor.agent?.runs).toEqual([])
    await editor.resetCost()
    expect(updateCardAgent).toHaveBeenCalledExactlyOnceWith('c1', config({ cost_spent_usd: 0 }))
    expect(held.agent.config.cost_spent_usd).toBe(0)
    await editor.remove()
    expect(deleteCardAgent).toHaveBeenCalledExactlyOnceWith('c1')
    expect(editor.agent?.exists).toBe(false)
    expect(editor.draft.goal).toBe('')
  })
})

describe('Agents', () => {
  it('reads the overview, and again when an agent changes, once somebody has asked', async () => {
    const { vault, backend, held, listAgents, getAgentStats } = agentVault({}, { agents: [summary('c1', 'Fares')] })
    backend.feed.emit('agent.changed', { card_id: 'c1', running: false })
    expect(listAgents).not.toHaveBeenCalled()
    await vault.agents.loadOverview()
    expect(vault.agents.list.items.map((agent) => agent.card_title)).toEqual(['Fares'])
    expect(vault.agents.stats?.runs).toBe(4)
    expect(vault.agents.scheduler).toEqual({ paused: false, running: 0 })
    held.agents = [summary('c1', 'Fares'), summary('c2', 'News')]
    backend.feed.emit('agent.changed', { card_id: 'c2', running: false })
    await vi.waitFor(() => expect(vault.agents.list.items).toHaveLength(2))
    expect(getAgentStats).toHaveBeenCalledTimes(2)
  })

  it('pauses the scheduled runs and hears when another device does', async () => {
    const { vault, backend, updateAgentScheduler } = agentVault()
    await vault.agents.setPaused(true)
    expect(updateAgentScheduler).toHaveBeenCalledExactlyOnceWith(true)
    expect(vault.agents.scheduler?.paused).toBe(true)
    backend.feed.emit('agentscheduler.changed', { paused: false, running: 2 })
    expect(vault.agents.scheduler).toEqual({ paused: false, running: 2 })
  })

  it('reads what an agent may be set to each time one is edited, as the CLIs follow the AI settings', async () => {
    const { vault, getAgentOptions } = agentVault()
    vault.agents.edit('c1')
    await vi.waitFor(() => expect(vault.agents.options?.notify_channels).toEqual(['system', 'email', 'webhook']))
    vault.agents.edit('c1')
    await vi.waitFor(() => expect(getAgentOptions).toHaveBeenCalledTimes(2))
  })
})
