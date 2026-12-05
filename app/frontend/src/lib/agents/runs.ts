// How an agent's runs are worded and counted: how long one took, what it
// cost, and the days and agents the overview's charts add them up by.
import type { AgentRun, AgentRunEntry, AgentStatus } from '../api/contract.gen'
import { t } from '../i18n'

const RUN_STATUSES = ['success', 'failure', 'cancelled'] as const
const DAY = 24 * 60 * 60 * 1000

/** A run's status in words; one this build doesn't know is shown as it is. */
export function runStatusLabel(status: string): string {
  return (RUN_STATUSES as readonly string[]).includes(status) ? t(`agent.run.status.${status}`) : status
}

export const agentStatusLabel = (status: AgentStatus, running: boolean): string => t(`agent.status.${running ? 'running' : status}`)

/** How long a run took, as "8s" or "1m 05s"; empty while it has no end. */
export function runDuration(run: Pick<AgentRun, 'started_at' | 'finished_at'>): string {
  if (!run.finished_at) return ''
  const seconds = Math.max(0, Math.round((Date.parse(run.finished_at) - Date.parse(run.started_at)) / 1000))
  return seconds < 60 ? `${seconds}s` : `${Math.floor(seconds / 60)}m ${String(seconds % 60).padStart(2, '0')}s`
}

/** Dollars, to the cent, or to a hundredth of one when it is less than a cent. */
export function costText(usd: number): string {
  if (usd <= 0) return '$0.00'
  return usd < 0.01 ? `$${usd.toFixed(4)}` : `$${usd.toFixed(2)}`
}

export const tokensText = (tokens: number): string => t('agent.tokens', { count: tokens.toLocaleString() })

/** Succeeded out of all that ended one way or the other, as a percentage; null with none. */
export function successRate(succeeded: number, failed: number): number | null {
  const ended = succeeded + failed
  return ended === 0 ? null : Math.round((succeeded / ended) * 100)
}

/** The date and time a timestamp was written with, whatever zone that is: "2026-12-07 09:00". */
export function wallClock(timestamp: string): string {
  const match = /^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2})/.exec(timestamp)
  return match ? `${match[1]} ${match[2]}` : timestamp
}

export interface DayCount {
  /** The day, as YYYY-MM-DD in local time. */
  day: string
  succeeded: number
  failed: number
  tokens: number
}

const dayKey = (time: number): string => {
  const date = new Date(time)
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
}

/** The runs of the last `days` days, a row a day, oldest first; a day with none is there as zeros. */
export function dailyCounts(runs: readonly AgentRun[], days: number, now: number = Date.now()): DayCount[] {
  const rows = new Map<string, DayCount>()
  for (let back = days - 1; back >= 0; back--) {
    const day = dayKey(now - back * DAY)
    rows.set(day, { day, succeeded: 0, failed: 0, tokens: 0 })
  }
  for (const run of runs) {
    const row = rows.get(dayKey(Date.parse(run.started_at)))
    if (!row) continue
    if (run.status === 'success') row.succeeded += 1
    else if (run.status === 'failure') row.failed += 1
    row.tokens += run.tokens_used ?? 0
  }
  return [...rows.values()]
}

export interface AgentUsage {
  cardId: string
  title: string
  runs: number
  tokens: number
}

/** What each agent has used, the heaviest first; agents that used nothing are left out. */
export function usageByAgent(runs: readonly AgentRunEntry[]): AgentUsage[] {
  const rows = new Map<string, AgentUsage>()
  for (const run of runs) {
    const row = rows.get(run.card_id) ?? { cardId: run.card_id, title: run.card_title, runs: 0, tokens: 0 }
    row.runs += 1
    row.tokens += run.tokens_used ?? 0
    rows.set(run.card_id, row)
  }
  return [...rows.values()].filter((row) => row.tokens > 0).sort((a, b) => b.tokens - a.tokens)
}
