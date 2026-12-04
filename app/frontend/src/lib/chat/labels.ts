// How a chat's records are worded: what a tool did, why a turn ended
// unusually, which model answered, and what a turn cost.
import type { ChatNotice, ChatUsage, RouteDecision, ToolAction } from '../api/contract.gen'
import { t } from '../i18n'

const NOTICES = ['budget_reached', 'over_budget', 'cut_off', 'refused', 'empty', 'stopped', 'failed', 'rate_limited'] as const
const SOURCES = ['override', 'task', 'default', 'first', 'legacy'] as const

const known = <T extends string>(list: readonly T[], value: string): value is T => (list as readonly string[]).includes(value)

/** `set_card_title` as "Set card title". */
export function toolName(tool: string): string {
  const words = tool.replace(/_/g, ' ').trim()
  return words ? words.charAt(0).toUpperCase() + words.slice(1) : tool
}

/** What a tool call did, in the server's words when it left any. */
export function toolLabel(action: Pick<ToolAction, 'tool' | 'result'>): string {
  return action.result ? `${toolName(action.tool)}: ${action.result}` : toolName(action.tool)
}

export function noticeText(notice: ChatNotice): string {
  if (!known(NOTICES, notice.code)) return t('chat.notice.unknown')
  if (notice.code === 'rate_limited' && !notice.retry_after) return t('chat.notice.rate_limited_soon')
  return t(`chat.notice.${notice.code}`, { budget: notice.budget ?? 0, used: notice.used ?? 0, seconds: notice.retry_after ?? 0 })
}

/** The model that answered, by the name the user gave it. */
export function routeLabel(route: RouteDecision): string {
  return route.model_label || route.model
}

/** Why that model answered: whose choice it was, and by which router. */
export function routeReason(route: RouteDecision): string {
  const parts = [route.provider_label || route.provider]
  if (known(SOURCES, route.source)) parts.push(t(`chat.route.source.${route.source}`))
  if (route.router_name) parts.push(t('chat.route.router', { name: route.router_name }))
  for (const skipped of route.skipped ?? []) parts.push(t('chat.route.skipped', { why: skipped.why }))
  return parts.filter(Boolean).join(' · ')
}

export function usageText(usage: ChatUsage): string {
  const tokens = t('chat.usage.tokens', { count: usage.total_tokens.toLocaleString() })
  return usage.cost_usd > 0 ? `${tokens} · ${t('chat.usage.cost', { cost: usage.cost_usd < 0.01 ? usage.cost_usd.toFixed(4) : usage.cost_usd.toFixed(2) })}` : tokens
}

/** How long a turn has been running, as "8s" or "1m 05s". */
export function elapsedText(startedAt: string, now: number): string {
  const seconds = Math.max(0, Math.floor((now - new Date(startedAt).getTime()) / 1000))
  return seconds < 60 ? `${seconds}s` : `${Math.floor(seconds / 60)}m ${String(seconds % 60).padStart(2, '0')}s`
}
