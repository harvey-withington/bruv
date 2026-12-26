// The Settings dialog's search, as 1.0's: each searchable field has a key
// (what a tab gates its fields on) and the words that find it. A tab with
// no match is dimmed, and the dialog moves to the first tab that has one.

/** Whether a field is shown: everything is, while nothing is searched for. */
export type FieldVisible = (key: string) => boolean

interface SettingsField {
  /** The tab's id in settingsTabs. */
  tab: string
  key: string
  /** The words that find it, besides its key. */
  words: string
}

const FIELDS: readonly SettingsField[] = [
  { tab: 'general', key: 'theme', words: 'theme dark light system' },
  { tab: 'general', key: 'enter_key', words: 'enter key return send new line message box chat composer ctrl shift keyboard' },
  { tab: 'general', key: 'sidebar_width', words: 'sidebar width' },
  { tab: 'general', key: 'type_badge_display', words: 'category type badges' },
  { tab: 'general', key: 'default_category_name', words: 'default category name' },
  { tab: 'general', key: 'server_name', words: 'server name computer called rename' },
  { tab: 'general', key: 'updates', words: 'updates update newer version install' },
  { tab: 'general', key: 'inbox_recent_cards_limit', words: 'inbox recently updated card limit' },
  { tab: 'general', key: 'inbox_activity_limit', words: 'inbox activity limit' },
  { tab: 'general', key: 'local_server_port', words: 'local server port fixed stable clipper pairing' },
  { tab: 'ai', key: 'accounts', words: 'ai providers accounts provider openai anthropic ollama openrouter lm studio compatible local api key models find discover tier tools' },
  { tab: 'ai', key: 'use_for', words: 'use for model per task default card chat project chat create with ai agents assign' },
  { tab: 'ai', key: 'routers', words: 'routers routing auto automatic rules complexity heuristic fallback keywords try' },
  { tab: 'ai', key: 'chat_engine', words: 'chats run on engine cli uncli claude code codex gemini subscription this computer new chats open on model phones browsers server shared sign-in' },
  { tab: 'ai', key: 'agent_engine', words: 'agents run on api keys cli uncli subscription terms of service claude code unattended' },
  { tab: 'ai', key: 'ai_mode', words: 'ai mode chat edit card fields' },
  { tab: 'ai', key: 'min_confidence', words: 'minimum confidence ai suggestion pin threshold' },
  { tab: 'ai', key: 'chat_budget', words: 'response budget tokens output limit cost warn stop chat reply' },
  { tab: 'ai', key: 'prompt_cache', words: 'conversation prompt cache caching duration ttl hour minutes cost price claude anthropic' },
  { tab: 'ai', key: 'context', words: 'ai context additional' },
  { tab: 'notifications', key: 'system_enabled', words: 'desktop system notifications test' },
  { tab: 'notifications', key: 'push', words: 'push notifications this device browser phone' },
  { tab: 'notifications', key: 'smtp', words: 'email smtp host server port username password recipient to from address tls' },
  { tab: 'notifications', key: 'webhook', words: 'webhook url post auth header' },
  { tab: 'notifications', key: 'due_date', words: 'due date notifications reminder overdue' },
  { tab: 'slide-templates', key: 'slide_templates', words: 'slide templates auto matching priority url pattern regex social post clipper' },
  { tab: 'capture', key: 'capture_video', words: 'capture video quality mode best fit smallest link skip budget mb size' },
  { tab: 'capture', key: 'capture_images', words: 'capture images gallery all first only link skip' },
  { tab: 'capture', key: 'capture_ask', words: 'capture ask before dialog always never triggers when it matters' },
  { tab: 'capture', key: 'capture_triggers', words: 'capture triggers consequential video size gallery count unsupported platform blocked' },
  { tab: 'devices', key: 'sharing', words: 'let other devices connect share sharing network wifi phone tablet https tailscale awake sleep sign in start login tray' },
  { tab: 'devices', key: 'device_address', words: 'address devices use pairing link qr code network host name url vpn proxy' },
  { tab: 'devices', key: 'devices', words: 'devices pairing pair code phone browser revoke' },
  { tab: 'servers', key: 'servers', words: 'servers server connect remote address token add' },
]

/** The fields Capture's panel gates as one. */
export const CAPTURE_KEYS: readonly string[] = ['capture_video', 'capture_images', 'capture_ask', 'capture_triggers']

/** The keys a search matches, or null while nothing is searched for (everything shows). */
export function matchSettings(query: string): ReadonlySet<string> | null {
  const q = query.trim().toLowerCase()
  if (!q) return null
  return new Set(FIELDS.filter((field) => field.words.includes(q) || field.key.includes(q)).map((field) => field.key))
}

/** The tabs with a field among the keys, or null while nothing is searched for. */
export function tabsMatching(keys: ReadonlySet<string> | null): ReadonlySet<string> | null {
  if (!keys) return null
  return new Set(FIELDS.filter((field) => keys.has(field.key)).map((field) => field.tab))
}

/** The visibility test a tab is given. */
export function fieldVisibility(keys: ReadonlySet<string> | null): FieldVisible {
  return (key) => !keys || keys.has(key)
}

/** Every field is shown: what a tab uses when it is shown outside the dialog's search. */
export const allVisible: FieldVisible = () => true
