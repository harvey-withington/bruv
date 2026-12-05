// How a chat's records are worded: what a tool did, why a turn ended
// unusually, which model answered, what a turn cost, and when.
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

const record = (value: unknown): Record<string, unknown> => (value && typeof value === 'object' && !Array.isArray(value) ? (value as Record<string, unknown>) : {})

/** One line for what the AI did in a chat, worded as 1.0 worded it; a tool it doesn't know is named as it is. */
export function actionLabel(action: Pick<ToolAction, 'tool' | 'input' | 'result'>): string {
  const input = record(action.input)
  const text = (key: string): string => (typeof input[key] === 'string' ? (input[key] as string) : '')
  const list = (key: string): string[] => (Array.isArray(input[key]) ? (input[key] as unknown[]).map(String) : [])
  switch (action.tool) {
    case 'set_card_title':
    case 'set_title':
      return t('chat.action.title', { title: text('title') || '?' })
    case 'set_card_description':
    case 'set_description':
      return t(text('description') ? 'chat.action.set_description' : 'chat.action.description_cleared')
    case 'set_card_due_date':
    case 'set_due_date':
      return text('due_date') ? t('chat.action.due_date', { date: text('due_date') }) : t('chat.action.due_date_cleared')
    case 'set_card_type':
      return t('chat.action.set_type', { type: text('card_type') || '?' })
    case 'create_card_type':
      return t('chat.action.created_type', { type: text('label') || '?' })
    case 'set_card_fields':
    case 'set_fields':
    case 'update_blocks':
      return t('chat.action.updated_fields', { fields: Object.keys(record(input.fields ?? input.blocks)).join(', ') || '?' })
    case 'add_card_blocks': {
      const blocks = Array.isArray(input.blocks) ? input.blocks.map(record) : []
      return t('chat.action.added_blocks', { fields: blocks.map((block) => String(block.label || block.key || '?')).join(', ') || '?' })
    }
    case 'add_card_tags':
    case 'add_tags':
      return t('chat.action.added_tags', { tags: list('tags').join(', ') })
    case 'remove_card_tags':
      return input.all === true ? t('chat.action.removed_all_tags') : t('chat.action.removed_tags', { tags: list('tags').join(', ') })
    case 'add_field':
      return t('chat.action.added_field', { field: text('label') || text('key') || '?', type: text('field_type') || '?' })
    case 'add_card_comment':
      return t('chat.action.commented')
    case 'pin_card':
      return t('chat.action.pinned_card')
    case 'unpin_card':
      return t('chat.action.unpinned_card')
    case 'suggest_pin':
      return t('chat.action.suggested_pin', { result: action.result || '?' })
    case 'create_card':
      return t('chat.action.created_card', { title: text('title') || '?' })
    case 'create_brand':
    case 'create_stream':
    case 'create_project':
    case 'create_category':
      return t('chat.action.created_named', { name: text('name') || '?' })
    case 'add_tags_to_cards':
      return t('chat.action.tagged_cards', { count: list('card_ids').length, tags: list('tags').join(', ') })
    case 'update_cards':
      return t('chat.action.updated_cards', { count: Array.isArray(input.updates) ? input.updates.length : list('card_ids').length })
    case 'move_card':
      return t('chat.action.moved_card')
    case 'update_card':
      return action.result || t('chat.action.updated_card')
    case 'configure_card_agent':
      return t('chat.action.configured_agent')
    default:
      return action.tool
  }
}

/** The card a create_card call made, from its "(ID: …)" result. */
export function createdCardId(action: Pick<ToolAction, 'tool' | 'result'>): string | null {
  if (action.tool !== 'create_card') return null
  return action.result?.match(/\(ID: ([^)]+)\)/)?.[1] ?? null
}

export function noticeText(notice: ChatNotice): string {
  if (!known(NOTICES, notice.code)) return t('chat.notice.unknown')
  if (notice.code === 'rate_limited' && !notice.retry_after) return t('chat.notice.rate_limited_soon')
  return t(`chat.notice.${notice.code}`, { budget: (notice.budget ?? 0).toLocaleString(), used: (notice.used ?? 0).toLocaleString(), seconds: notice.retry_after ?? 0 })
}

/** A notice that means the reply is missing or incomplete; stopped and over budget only inform. */
export const noticeWarns = (notice: ChatNotice): boolean => notice.code !== 'stopped' && notice.code !== 'over_budget'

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

/** When a message was written, as "Jan 1, 09:30". */
export function messageTime(timestamp: string): string {
  const at = new Date(timestamp)
  return Number.isNaN(at.getTime()) ? '' : at.toLocaleString(undefined, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

/** How long a turn has been running, as "m:ss". */
export function elapsedText(startedAt: string, now: number): string {
  const seconds = Math.max(0, Math.floor((now - new Date(startedAt).getTime()) / 1000))
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`
}
