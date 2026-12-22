// What the agent tests share: an agent's settings, a run, the tools on
// offer, and a vault whose backend holds one card's agent.
import { vi } from 'vitest'
import type { AgentConfig, AgentOptions, AgentRun, AgentRunEntry, AgentScheduler, AgentStats, AgentSummary, AgentTool, CardAgent, RepoApi } from '../api/contract.gen'
import { mockBackend } from '../api/mock'
import { VaultStore } from '../vault.svelte'

export const config = (patch: Partial<AgentConfig> = {}): AgentConfig => ({ enabled: true, goal: 'Check the fares to Bali.', schedule: '6h', allowed_tools: ['web_search', 'update_self'], status: 'idle', ...patch })

export const run = (id: string, patch: Partial<AgentRun> = {}): AgentRun => ({ id, card_id: 'c1', started_at: '2026-03-01T09:00:00Z', finished_at: '2026-03-01T09:00:42Z', status: 'success', summary: 'Bali from $85.', tokens_used: 1200, cost_usd: 0.012, model_used: 'llama3', ...patch })

export const entry = (id: string, title: string, patch: Partial<AgentRunEntry> = {}): AgentRunEntry => ({ ...run(id), card_title: title, ...patch })

export const cardAgent = (patch: Partial<CardAgent> = {}): CardAgent => ({ card_id: 'c1', exists: true, config: config(), running: false, runs: [], ...patch })

export const summary = (cardId: string, title: string, patch: Partial<AgentSummary> = {}): AgentSummary => ({ card_id: cardId, card_title: title, config: config(), running: false, last_run: null, ...patch })

const tool = (id: string, group: string, writes = false, description = `Does ${id}.`): AgentTool => ({ id, group, writes, description })

export const options = (): AgentOptions => ({
  tools: [tool('web_fetch', 'web'), tool('web_search', 'web', false, 'Search the web and return results. Use it sparingly.'), tool('http_request', 'web'), tool('notify', 'agent'), tool('update_self', 'agent', true), tool('get_card', 'board'), tool('search_cards', 'board'), tool('create_card', 'board', true)],
  notify_on: ['success', 'failure'],
  notify_channels: ['system', 'email', 'webhook'],
  clis: [],
})

export const stats = (patch: Partial<AgentStats> = {}): AgentStats => ({ agents: 2, enabled: 1, runs: 4, succeeded: 3, failed: 1, tokens: 4800, cost_usd: 0.05, cost_today: 0.01, cost_week: 0.04, cost_by_model: [{ model: 'llama3', cost_usd: 0.05 }], ...patch })

/** A vault whose backend holds the agent of card c1, and answers for the overview. */
export function agentVault(repo: Partial<RepoApi> = {}, start: { agent?: CardAgent; agents?: AgentSummary[]; runs?: AgentRunEntry[]; scheduler?: AgentScheduler } = {}) {
  const held = { agent: start.agent ?? cardAgent(), agents: start.agents ?? [], runs: start.runs ?? [], scheduler: start.scheduler ?? { paused: false, running: 0 } }
  const getCardAgent = vi.fn<RepoApi['getCardAgent']>(async () => held.agent)
  const updateCardAgent = vi.fn<RepoApi['updateCardAgent']>(async (_cardId, next) => (held.agent = { ...held.agent, exists: true, config: next }))
  const deleteCardAgent = vi.fn<RepoApi['deleteCardAgent']>(async () => {
    held.agent = cardAgent({ exists: false, config: config({ enabled: false, goal: '', schedule: '', allowed_tools: [], status: 'disabled' }) })
  })
  const createAgentRun = vi.fn<RepoApi['createAgentRun']>(async () => undefined)
  const deleteAgentRun = vi.fn<RepoApi['deleteAgentRun']>(async () => true)
  const deleteAgentHistory = vi.fn<RepoApi['deleteAgentHistory']>(async () => {
    held.agent = { ...held.agent, runs: [] }
  })
  const getAgentOptions = vi.fn<RepoApi['getAgentOptions']>(async () => options())
  const listAgentScheduleRuns = vi.fn<RepoApi['listAgentScheduleRuns']>(async () => ['2026-03-01T12:00:00Z', '2026-03-01T18:00:00Z'])
  const listAgents = vi.fn<RepoApi['listAgents']>(async () => held.agents)
  const listAgentRuns = vi.fn<RepoApi['listAgentRuns']>(async () => held.runs)
  const getAgentStats = vi.fn<RepoApi['getAgentStats']>(async () => stats())
  const getAgentScheduler = vi.fn<RepoApi['getAgentScheduler']>(async () => held.scheduler)
  const updateAgentScheduler = vi.fn<RepoApi['updateAgentScheduler']>(async (paused) => (held.scheduler = { ...held.scheduler, paused }))
  const backend = mockBackend({ repo: { getCardAgent, updateCardAgent, deleteCardAgent, createAgentRun, deleteAgentRun, deleteAgentHistory, getAgentOptions, listAgentScheduleRuns, listAgents, listAgentRuns, getAgentStats, getAgentScheduler, updateAgentScheduler, ...repo } })
  const vault = new VaultStore('r1', backend.repo('r1'))
  return { vault, backend, held, getCardAgent, updateCardAgent, deleteCardAgent, createAgentRun, deleteAgentRun, deleteAgentHistory, getAgentOptions, listAgentScheduleRuns, listAgents, listAgentRuns, getAgentStats, getAgentScheduler, updateAgentScheduler }
}
