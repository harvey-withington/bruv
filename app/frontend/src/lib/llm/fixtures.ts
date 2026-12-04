// What the AI settings tests share: a server holding two providers, three
// models and a router, and a store that has read them.
import { vi } from 'vitest'
import type { LLMAccount, LLMAccountDraft, LLMAccountEdit, LLMModel, LLMRouter, LLMRouting, LLMStatus, ProviderInfo, ServerApi } from '../api/contract.gen'
import { mockBackend } from '../api/mock'
import { LLMSettings } from './settings.svelte'

export const kinds: ProviderInfo[] = [
  { kind: 'anthropic', label: 'Anthropic', default_base_url: 'https://api.anthropic.com', default_model: 'claude-opus-5', uses_key: true },
  { kind: 'openai', label: 'OpenAI', default_base_url: 'https://api.openai.com/v1', default_model: 'gpt-5.5', uses_key: true },
  { kind: 'ollama', label: 'Ollama', default_base_url: 'http://localhost:11434', default_model: 'llama3.1', uses_key: false },
  { kind: 'openai_compatible', label: 'OpenAI-compatible', default_base_url: '', default_model: '', uses_key: true },
]

export const claude: LLMAccount = { id: 'acc-claude', label: 'Work Claude', provider: 'anthropic', base_url: '', has_key: true, key_hint: 'wxyz', key_storage: 'keychain' }
export const local: LLMAccount = { id: 'acc-local', label: 'Local', provider: 'ollama', base_url: '', has_key: false, key_hint: '', key_storage: '' }

export const opus: LLMModel = { id: 'm-opus', account_id: claude.id, name: 'claude-opus-5', label: 'Opus', tier: 'powerful', supports_tools: true, enabled: true }
export const haiku: LLMModel = { id: 'm-haiku', account_id: claude.id, name: 'claude-haiku-5', tier: 'fast', supports_tools: true, enabled: false }
export const llama: LLMModel = { id: 'm-llama', account_id: local.id, name: 'llama3.1', tier: 'balanced', supports_tools: false, enabled: true }

export const router: LLMRouter = {
  id: 'r-auto',
  name: 'Everyday',
  kind: 'rules',
  rules: [
    { id: 'rule-low', bands: ['low'], target: 'tier:fast' },
    { id: 'rule-high', name: 'Hard ones', bands: ['high'], tools: 'yes', target: 'model:m-opus' },
  ],
  fallback: 'tier:balanced',
  thresholds: { medium: 30, high: 60 },
}

export const routing = (): LLMRouting => structuredClone({ models: [opus, haiku, llama], routers: [router], default: 'model:m-opus', tasks: { agent_run: 'router:r-auto' } })

export const configured: LLMStatus = { configured: true, key_storage: 'keychain' }

/** A backend holding the settings above. Each change answers what it was sent, as the server would save it. */
export function llmBackend(server: Partial<ServerApi> = {}) {
  const updateLLMRouting = vi.fn(async (sent: LLMRouting) => sent)
  const createLLMAccount = vi.fn(async (draft: LLMAccountDraft): Promise<LLMAccount> => ({ id: 'acc-new', label: draft.label ?? 'New', provider: draft.provider, base_url: draft.base_url ?? '', has_key: Boolean(draft.api_key), key_hint: '', key_storage: 'keychain' }))
  const updateLLMAccount = vi.fn(async (_id: string, edit: LLMAccountEdit): Promise<LLMAccount> => ({ ...claude, label: edit.label ?? claude.label, base_url: edit.base_url ?? claude.base_url, has_key: edit.api_key !== '' }))
  const deleteLLMAccount = vi.fn(async () => {})
  const reorderLLMAccounts = vi.fn(async () => {})
  const backend = mockBackend({
    server: {
      getBuildInfo: async () => ({ version: '2.0.0', desktop: false }),
      listRepos: async () => [],
      listPairingRequests: async () => [],
      listLLMAccounts: async () => [claude, local],
      listLLMProviderKinds: async () => kinds,
      getLLMStatus: async () => configured,
      getLLMRouting: async () => routing(),
      updateLLMRouting,
      createLLMAccount,
      updateLLMAccount,
      deleteLLMAccount,
      reorderLLMAccounts,
      ...server,
    },
  })
  return { backend, updateLLMRouting, createLLMAccount, updateLLMAccount, deleteLLMAccount, reorderLLMAccounts }
}

/** A store that has read its settings. */
export async function loadedLLM(server: Partial<ServerApi> = {}) {
  const made = llmBackend(server)
  const llm = new LLMSettings(made.backend.server)
  await llm.load()
  return { llm, ...made }
}

/** The routing the last save sent. */
export const lastSaved = (updateLLMRouting: { mock: { calls: LLMRouting[][] } }): LLMRouting => updateLLMRouting.mock.calls.at(-1)![0]!
