// What each section of the settings says while it is folded: how it is
// set now, in the words its own fields use, from the dialog's working
// copy, so a change not saved yet shows too.
import type { CapturePrefs, LLMConfig, NotifyConfig, Preferences, UIPreferences } from './api/contract.gen'
import type { EnterKey } from './chat/enterKey.svelte'
import { DEFAULT_ACTIVITY_LIMIT, DEFAULT_RECENT_LIMIT } from './devicePreferences.svelte'
import { THRESHOLDS } from './dueDateSettings'
import { t } from './i18n'
import { refLabel } from './llm/refs'
import type { LLMSettings } from './llm/settings.svelte'
import type { ThemeChoice } from './theme.svelte'

const line = (...parts: (string | false | undefined)[]): string => parts.filter(Boolean).join(' · ')
const names = (list: readonly string[]): string => list.join(', ') || t('settings.summary.none')

export const appearanceSummary = (theme: ThemeChoice, sidebarWidth: number): string => line(t(`settings.theme.${theme}`), t('settings.summary.sidebar', { width: t('settings.pixels', { count: sidebarWidth }) }))

export const writingSummary = (enter: EnterKey, preferences: Preferences | null): string =>
  line(t(`settings.summary.enter.${enter}`), preferences?.default_category_name && t('settings.summary.first_category', { name: preferences.default_category_name }))

export const inboxSummary = (ui: UIPreferences | null): string =>
  t('settings.summary.inbox', { cards: ui?.inbox_recent_cards_limit ?? DEFAULT_RECENT_LIMIT, entries: ui?.inbox_activity_limit ?? DEFAULT_ACTIVITY_LIMIT })

export const serverSummary = (preferences: Preferences | null, computer: string): string =>
  line(preferences?.server_name || computer, preferences !== null && t('settings.summary.updates', { choice: t(`settings.summary.updates.${preferences.updates}`) }))

export const providersSummary = (llm: LLMSettings): string => names(llm.accounts.map((account) => llm.label(account)))

export const routersSummary = (llm: LLMSettings): string => names(llm.routing.routers.map((router) => router.name))

export const useForSummary = (llm: LLMSettings, onCli = false): string =>
  llm.routing.models.length === 0 ? t(onCli ? 'settings.summary.api_models_only' : 'settings.summary.no_models') : t('settings.summary.default_model', { model: refLabel(llm.routing.default, llm.routing, t('llm.use.first_model')) })

/** What chats run on: this app's, in the desktop app, then phones' and browsers'. */
export function clisSummary(ui: UIPreferences | null, llm: LLMConfig | null, thisPlace: string, serverPlace: string): string {
  const app = ui && { builtin: t('uncli.engine.builtin'), uncli: t('uncli.on', { computer: thisPlace }), server: t('uncli.on', { computer: serverPlace }) }[ui.chat_engine]
  const others = llm && (llm.chat_engine === 'uncli' ? t('uncli.on', { computer: serverPlace }) : t('uncli.engine.builtin'))
  return line(app ? t('settings.summary.app_chats', { engine: app }) : '', others ? t('settings.summary.phone_chats', { engine: others }) : '')
}

/** Whether any chats run on a CLI: this app's, or phones' and browsers'. */
export const anyOnCli = (ui: UIPreferences | null, llm: LLMConfig | null): boolean => (ui !== null && ui.chat_engine !== 'builtin') || llm?.chat_engine === 'uncli'

export const agentsSummary = (llm: LLMConfig): string => t(llm.agents_on_cli ? 'settings.summary.agents_cli' : 'settings.summary.agents_api')

export const behaviourSummary = (llm: LLMConfig): string => line(t(`llm.behaviour.mode_${llm.ai_mode}`), t(`llm.behaviour.budget_${llm.chat_budget_mode}`))

export const emailSummary = (notify: NotifyConfig): string => line(notify.smtp_host, notify.smtp_to_addr) || t('settings.summary.not_set_up')

export const webhookSummary = (notify: NotifyConfig): string => notify.webhook_url || t('settings.summary.not_set_up')

export function dueSummary(preferences: Preferences): string {
  if (!preferences.due_date_notify) return t('settings.summary.off')
  return names(THRESHOLDS.filter((threshold) => preferences.due_date_thresholds.includes(threshold)).map((threshold) => t(`settings.due.threshold.${threshold}`)))
}

export const captureSummary = (prefs: CapturePrefs): string =>
  line(
    t('settings.summary.labelled', { label: t('capture.settings.video_mode'), value: t(`capture.settings.video.${prefs.videoMode ?? 'fit'}`) }),
    t('settings.summary.labelled', { label: t('capture.settings.image_mode'), value: t(`capture.settings.images.${prefs.imageMode ?? 'all'}`) }),
  )

export const captureAskSummary = (prefs: CapturePrefs): string => t(`capture.settings.ask.${prefs.askMode ?? 'triggers'}`)
