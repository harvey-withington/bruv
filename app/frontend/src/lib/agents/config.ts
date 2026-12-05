// An agent's settings in the editor: which of them are the user's to
// set, and which the server keeps (when it ran, what it has cost).
import type { AgentConfig } from '../api/contract.gen'

export const DEFAULT_MAX_TURNS = 25
export const DEFAULT_TOKEN_BUDGET = 50000
export const DEFAULT_MIN_INTERVAL = 5

/** What the server alone changes; the editor carries these as it read them. */
const SERVER_FACTS = ['status', 'last_run_at', 'next_run_at', 'run_started_at', 'retry_count', 'cost_spent_usd', 'llm_account_id', 'llm_model'] as const satisfies readonly (keyof AgentConfig)[]

const blank = (): AgentConfig => ({ enabled: false, goal: '', schedule: '', allowed_tools: [], status: 'disabled' })

/** A copy of an agent's settings for the editor to change; a card with no agent starts blank. */
export function editable(config: AgentConfig | null): AgentConfig {
  return config ? { ...config, allowed_tools: [...config.allowed_tools], notify_on: [...(config.notify_on ?? [])] } : blank()
}

/** The settings with nothing in them left out, so two that mean the same compare the same. */
function settled(config: AgentConfig): Record<string, unknown> {
  const out: Record<string, unknown> = {}
  for (const [key, value] of Object.entries(config)) {
    if ((SERVER_FACTS as readonly string[]).includes(key)) continue
    if (value === undefined || value === null || value === '' || value === 0 || value === false) continue
    if (Array.isArray(value)) {
      if (value.length > 0) out[key] = [...value].sort()
      continue
    }
    out[key] = value
  }
  return out
}

/** Whether two sets of settings ask for the same agent, whatever the server has noted on either. */
export function sameSettings(a: AgentConfig, b: AgentConfig): boolean {
  const left = settled(a)
  const right = settled(b)
  const keys = new Set([...Object.keys(left), ...Object.keys(right)])
  for (const key of keys) {
    if (JSON.stringify(left[key]) !== JSON.stringify(right[key])) return false
  }
  return true
}

/** What is being edited, with the server's facts as they are now. */
export function withServerFacts(draft: AgentConfig, server: AgentConfig): AgentConfig {
  const next: AgentConfig = { ...draft }
  const facts: Partial<AgentConfig> = {}
  for (const key of SERVER_FACTS) Object.assign(facts, { [key]: server[key] })
  return { ...next, ...facts }
}

/** The channels of a comma-separated list. */
export function channelsOf(list: string | undefined): string[] {
  return (list ?? '')
    .split(',')
    .map((channel) => channel.trim())
    .filter((channel) => channel !== '' && channel !== 'in-app')
}

/** A list with one entry in or out. */
export function toggled(list: readonly string[], entry: string, on: boolean): string[] {
  const rest = list.filter((each) => each !== entry)
  return on ? [...rest, entry] : rest
}

/** A whole number typed into a limit's field; anything else is 0, the default. */
export function wholeNumber(text: string): number {
  const value = Math.floor(Number(text))
  return Number.isFinite(value) && value > 0 ? value : 0
}

/** 1.0's word on the next run: overdue, in minutes, hours and minutes, or on a date. */
export function untilNextRun(iso: string, now: number = Date.now()): { overdue: true } | { overdue: false; time: string } {
  const when = new Date(iso)
  const diff = when.getTime() - now
  if (diff < 0) return { overdue: true }
  const minutes = Math.floor(diff / 60000)
  if (minutes < 60) return { overdue: false, time: `${minutes}m` }
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return { overdue: false, time: `${hours}h ${minutes % 60}m` }
  return { overdue: false, time: when.toLocaleDateString() }
}
