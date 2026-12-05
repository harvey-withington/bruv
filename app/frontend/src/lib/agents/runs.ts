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

const runSeconds = (run: Pick<AgentRun, 'started_at' | 'finished_at'>): number | null =>
  run.finished_at ? Math.max(0, Math.round((Date.parse(run.finished_at) - Date.parse(run.started_at)) / 1000)) : null

/** How long a run took, as 1.0's card Runs tab says it: "8s" or "1m 5s"; empty while it has no end. */
export function runDuration(run: Pick<AgentRun, 'started_at' | 'finished_at'>): string {
  const seconds = runSeconds(run)
  if (seconds === null) return ''
  return seconds < 60 ? `${seconds}s` : `${Math.floor(seconds / 60)}m ${seconds % 60}s`
}

/** How long a run took in seconds alone, as 1.0's Agents page lists it: "125s"; "-" while it has no end. */
export function runSecondsText(run: Pick<AgentRun, 'started_at' | 'finished_at'>): string {
  const seconds = runSeconds(run)
  return seconds === null ? '-' : `${seconds}s`
}

/** A count of tokens in a few characters: "950", "12.3k", "1.2M". */
export function shortTokens(tokens: number): string {
  if (tokens >= 1_000_000) return `${(tokens / 1_000_000).toFixed(1)}M`
  if (tokens >= 1000) return `${(tokens / 1000).toFixed(1)}k`
  return String(tokens)
}

/** Dollars to a hundredth of a cent, as 1.0 listed a run's or a model's cost. */
export const fineCost = (usd: number | undefined): string => `$${(usd ?? 0).toFixed(4)}`

/** A run's error as the person should read it: the message out of a JSON error body, or the text as it is. */
export function runError(error: string | undefined): string {
  if (!error) return ''
  if (!error.startsWith('{')) return error
  try {
    const body = JSON.parse(error) as Record<string, unknown>
    const message = body.message ?? body.error ?? body.msg
    return typeof message === 'string' && message ? message : error
  } catch {
    return error
  }
}

/** Text cut to `length` characters, with "..." where it was cut. */
export const truncate = (text: string | undefined, length: number): string => (!text ? '' : text.length > length ? `${text.slice(0, length)}...` : text)

/** Dollars, to the cent, or to a hundredth of one when it is less than a cent. */
export function costText(usd: number): string {
  if (usd <= 0) return '$0.00'
  return usd < 0.01 ? `$${usd.toFixed(4)}` : `$${usd.toFixed(2)}`
}

/** Succeeded out of every run, as a whole percentage; 0 with none. */
export const successRate = (succeeded: number, runs: number): number => (runs > 0 ? Math.round((succeeded / runs) * 100) : 0)

/** The date and time a timestamp was written with, whatever zone that is: "2026-12-07 09:00". */
export function wallClock(timestamp: string): string {
  const match = /^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2})/.exec(timestamp)
  return match ? `${match[1]} ${match[2]}` : timestamp
}

const MINUTE = 60_000
/** Minutes in the unit, its keys back and ahead, and the minutes it is used below. */
const TIME_UNITS: readonly (readonly [number, string, string, number])[] = [
  [1, 'time.minutes_ago', 'time.in_minutes', 60],
  [60, 'time.hours_ago', 'time.in_hours', 24 * 60],
  [24 * 60, 'time.days_ago', 'time.in_days', Infinity],
]

/** A moment before or after now as 1.0's agent screens said it: "just now", "5m ago", "in 2h", "3d ago"; "-" with none. */
export function agentTime(timestamp: string | null | undefined, now: number = Date.now()): string {
  if (!timestamp) return '-'
  const then = Date.parse(timestamp)
  if (Number.isNaN(then)) return ''
  const future = then > now
  const minutes = Math.floor(Math.abs(now - then) / MINUTE)
  if (minutes < 1) return t(future ? 'time.soon' : 'time.just_now')
  const [size, ago, ahead] = TIME_UNITS.find(([, , , below]) => minutes < below) ?? TIME_UNITS[TIME_UNITS.length - 1]!
  return t(future ? ahead : ago, { count: Math.floor(minutes / size) })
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

/** What each agent has used, the heaviest first. */
export function usageByAgent(runs: readonly AgentRunEntry[]): AgentUsage[] {
  const rows = new Map<string, AgentUsage>()
  for (const run of runs) {
    const row = rows.get(run.card_id) ?? { cardId: run.card_id, title: run.card_title, runs: 0, tokens: 0 }
    row.runs += 1
    row.tokens += run.tokens_used ?? 0
    rows.set(run.card_id, row)
  }
  return [...rows.values()].sort((a, b) => b.tokens - a.tokens)
}
