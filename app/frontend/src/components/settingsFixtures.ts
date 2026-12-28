// What the settings tests share: a server (and, when asked, a desktop
// shell) holding settings, the AI's providers and models among them, and
// a form that has read them (with the open vault's, when one is given).
import { vi } from 'vitest'
import type { LLMConfig, NotifyConfig, Preferences, Profile, Sharing, SharingStatus, UIPreferences } from '../lib/api/contract.gen'
import { mockBackend, type Stubs } from '../lib/api/mock'
import { claude, configured, kinds, llmBackend, local, routing } from '../lib/llm/fixtures'
import { SettingsForm } from '../lib/settingsForm.svelte'
import type { VaultStore } from '../lib/vault.svelte'

export const preferences: Preferences = { default_category_name: 'Ideas', trello_api_key: '', trello_api_token: '', due_date_notify: true, due_date_thresholds: ['24h', '1h', '0'], due_date_channels: 'in-app,system', updates: 'auto' }
export const notifyConfig: NotifyConfig = { system_enabled: true, smtp_port: 587, smtp_tls: true }
export const profile: Profile = { display_name: 'Harvey', role: '', bio: '', expertise: ['Go'], avatar_url: '' }
export const llmConfig: LLMConfig = { context: '', ai_mode: 'edit', min_confidence: '', chat_budget_mode: 'warn', chat_budget_tokens: 16000, prompt_cache: '5m', chat_engine: 'builtin', uncli_runs_on: { provider: '', model: '' }, uncli_project_runs_on: { provider: '', model: '' }, uncli_carry_on: false, agents_on_cli: false }
export const uiPreferences: UIPreferences = {
  reopen_last_repo: true,
  theme: 'dark',
  locale: 'en',
  confirm_before_delete: true,
  sidebar_width: 260,
  type_badge_display: 'color',
  inbox_recent_cards_limit: 21,
  inbox_activity_limit: 25,
  sidebar_collapse_default: false,
  llm_nudge_shown: false,
  local_server_port: 0,
  document_layouts: {},
  document_outline: false,
  chat_engine: 'builtin',
  uncli_runs_on: { provider: '', model: '' }, uncli_project_runs_on: { provider: '', model: '' }, uncli_carry_on: false,
}

export const sharing: Sharing = { enabled: false, keep_awake: 'plugged_in', start_at_sign_in: false }
export const sharingStatus: SharingStatus = { listening: false, port: 9870, error: '', tailscale: { installed: false, running: false, url: '' }, tailscale_error: '' }

/** A backend holding the settings above; each update answers what it was sent, merged in. */
export function settingsBackend(stubs: Stubs = {}, desktop = false) {
  const updatePreferences = vi.fn(async (edit: object) => ({ ...preferences, ...edit }) as Preferences)
  const updateNotifyConfig = vi.fn(async (edit: object) => ({ ...notifyConfig, ...edit }) as NotifyConfig)
  const updateProfile = vi.fn(async (edit: object) => ({ ...profile, ...edit }) as Profile)
  const updateLLMConfig = vi.fn(async (edit: object) => ({ ...llmConfig, ...edit }) as LLMConfig)
  const updateUIPreferences = vi.fn(async (edit: object) => ({ ...uiPreferences, ...edit }) as UIPreferences)
  const updateSharing = vi.fn(async (edit: object) => ({ ...sharing, ...edit }) as Sharing)
  const ai = llmBackend()
  const { updateLLMRouting, createLLMAccount, updateLLMAccount, deleteLLMAccount, reorderLLMAccounts } = ai
  const llm = { listLLMAccounts: async () => [claude, local], listLLMProviderKinds: async () => kinds, getLLMStatus: async () => configured, getLLMRouting: async () => routing(), updateLLMRouting, createLLMAccount, updateLLMAccount, deleteLLMAccount, reorderLLMAccounts }
  const backend = mockBackend({
    ...stubs,
    server: { getPreferences: async () => preferences, getNotifyConfig: async () => notifyConfig, getProfile: async () => profile, getLLMConfig: async () => llmConfig, updatePreferences, updateNotifyConfig, updateProfile, updateLLMConfig, ...llm, ...stubs.server },
    shell: desktop || stubs.shell ? { getUIPreferences: async () => uiPreferences, updateUIPreferences, getSharing: async () => sharing, updateSharing, getSharingStatus: async () => sharingStatus, ...stubs.shell } : undefined,
  })
  return { backend, updatePreferences, updateNotifyConfig, updateProfile, updateLLMConfig, updateUIPreferences, updateSharing, updateLLMRouting, createLLMAccount, updateLLMAccount, deleteLLMAccount, reorderLLMAccounts }
}

/** A form that has read its settings, and the vault's when one is given. */
export async function loadedForm(stubs: Stubs = {}, desktop = false, vault: VaultStore | null = null) {
  const made = settingsBackend(stubs, desktop)
  const form = new SettingsForm(made.backend.server, made.backend.shell, vault)
  await form.load()
  return { form, ...made }
}
