import { beforeEach, describe, expect, it, vi } from 'vitest'
import { claude, lastSaved, loadedLLM, local, routing } from './fixtures'
import type { LLMAccount, LLMRouter, LLMRouting } from '../api/contract.gen'
import { mockBackend } from '../api/mock'
import { toasts } from '../toast.svelte'
import { LLMSettings } from './settings.svelte'

beforeEach(() => {
  toasts.items = []
})

describe('LLMSettings', () => {
  it('reads the providers, their kinds, the status and the routing', async () => {
    const { llm } = await loadedLLM()
    expect(llm.phase).toBe('ready')
    expect(llm.accounts.map((account) => account.label)).toEqual(['Work Claude', 'Local'])
    expect(llm.providers[0]).toEqual({ id: 'acc-claude', label: 'Work Claude', provider: 'anthropic' })
    expect(llm.modelsOf('acc-claude').map((model) => model.name)).toEqual(['claude-opus-5', 'claude-haiku-5'])
    expect(llm.kind(local)?.uses_key).toBe(false)
    expect(llm.status?.configured).toBe(true)
  })

  it('says why it could not load, and loads when asked again', async () => {
    const listLLMAccounts = vi.fn<() => Promise<LLMAccount[]>>().mockRejectedValueOnce(new Error('disk full')).mockResolvedValue([claude])
    const { llm } = await loadedLLM({ listLLMAccounts })
    expect(llm.phase).toBe('error')
    expect(llm.error).toBe('disk full')
    await llm.load()
    expect(llm.phase).toBe('ready')
  })

  it('shows a routing change at once and saves the whole document behind it', async () => {
    const { llm, updateLLMRouting } = await loadedLLM()
    const saving = llm.updateModel('m-haiku', { enabled: true })
    expect(llm.routing.models[1]!.enabled).toBe(true)
    expect(await saving).toBe(true)
    expect(updateLLMRouting).toHaveBeenCalledTimes(1)
    expect(lastSaved(updateLLMRouting).models.map((model) => model.enabled)).toEqual([true, true, true])
    expect(lastSaved(updateLLMRouting).routers).toHaveLength(1)
  })

  it('folds changes made while a save is under way into one more save', async () => {
    let release = () => {}
    const updateLLMRouting = vi.fn(async (sent: LLMRouting) => {
      await new Promise<void>((resolve) => (release = resolve))
      return sent
    })
    const { llm } = await loadedLLM({ updateLLMRouting })
    const first = llm.setDefault('model:m-llama')
    const second = llm.setTask('card_chat', 'model:m-opus')
    const third = llm.setTask('agent_run', '')
    release()
    await first
    release()
    await Promise.all([second, third])
    expect(updateLLMRouting).toHaveBeenCalledTimes(2)
    expect(llm.routing.default).toBe('model:m-llama')
    expect(llm.routing.tasks).toEqual({ card_chat: 'model:m-opus' })
  })

  it('says a save failed and puts back what the server has', async () => {
    const { llm } = await loadedLLM({ updateLLMRouting: async () => Promise.reject(new Error('a model needs a name')) })
    expect(await llm.updateModel('m-opus', { name: '' })).toBe(false)
    expect(toasts.items[0]).toMatchObject({ kind: 'error', message: "Couldn't save the models and routers: a model needs a name" })
    expect(llm.routing.models[0]!.name).toBe('claude-opus-5')
  })

  it('makes the first model there ever is the default', async () => {
    const { llm, updateLLMRouting } = await loadedLLM({ getLLMRouting: async () => ({ models: [], routers: [], tasks: {} }) })
    await llm.addModels('acc-local', [{ name: 'llama3.1', tier: 'balanced' }])
    const saved = lastSaved(updateLLMRouting)
    expect(saved.models[0]).toMatchObject({ account_id: 'acc-local', name: 'llama3.1', tier: 'balanced', supports_tools: true, enabled: true })
    expect(saved.default).toBe(`model:${saved.models[0]!.id}`)
    await llm.addModels('acc-local', [{ name: 'qwen', tier: 'fast' }])
    expect(lastSaved(updateLLMRouting).default).toBe(saved.default)
  })

  it('deletes a model with every choice of it', async () => {
    const { llm, updateLLMRouting } = await loadedLLM()
    await llm.removeModel('m-opus')
    expect(lastSaved(updateLLMRouting).default).toBe('')
    expect(lastSaved(updateLLMRouting).routers[0]!.rules![1]!.target).toBe('tier:balanced')
  })

  it('adds a router from the server, named as none is yet, and removes one with the tasks that chose it', async () => {
    const getLLMRouterDraft = vi.fn(async (name: string): Promise<LLMRouter> => ({ id: '', name, kind: 'rules', rules: [{ id: '', bands: ['low'], target: 'tier:fast' }], fallback: 'tier:balanced', thresholds: {} }))
    const { llm, updateLLMRouting } = await loadedLLM({ getLLMRouterDraft })
    const id = await llm.addRouter()
    expect(getLLMRouterDraft).toHaveBeenCalledWith('Router 2')
    const added = lastSaved(updateLLMRouting).routers[1]!
    expect(added.id).toBe(id)
    expect(added.id).not.toBe('')
    expect(added.rules![0]!.id).not.toBe('')

    await llm.removeRouter('r-auto')
    expect(lastSaved(updateLLMRouting).routers.map((router) => router.name)).toEqual(['Router 2'])
    expect(lastSaved(updateLLMRouting).tasks).toEqual({})
  })

  it('adds, changes and reorders providers by calls of their own', async () => {
    const { llm, createLLMAccount, updateLLMAccount, reorderLLMAccounts, updateLLMRouting } = await loadedLLM()
    const made = await llm.createAccount({ provider: 'openai', label: 'Mine', api_key: 'sk-1' })
    expect(createLLMAccount).toHaveBeenCalledWith({ provider: 'openai', label: 'Mine', api_key: 'sk-1' })
    expect(llm.accounts.at(-1)).toEqual(made)

    expect(await llm.updateAccount('acc-claude', { label: 'Home Claude' })).toBe(true)
    expect(updateLLMAccount).toHaveBeenCalledWith('acc-claude', { label: 'Home Claude' })
    expect(llm.accounts[0]!.label).toBe('Home Claude')

    await llm.moveAccount('acc-local', 'acc-claude')
    expect(reorderLLMAccounts).toHaveBeenCalledWith(['acc-local', 'acc-claude', 'acc-new'])
    expect(llm.accounts[0]!.id).toBe('acc-local')
    expect(updateLLMRouting).not.toHaveBeenCalled()
  })

  it('says a provider could not be added, and adds nothing', async () => {
    const { llm } = await loadedLLM({ createLLMAccount: async () => Promise.reject(new Error('an OpenAI-compatible provider needs an address')) })
    expect(await llm.createAccount({ provider: 'openai_compatible' })).toBeUndefined()
    expect(toasts.items[0]!.message).toBe("Couldn't add the provider: an OpenAI-compatible provider needs an address")
    expect(llm.accounts).toHaveLength(2)
  })

  it('puts the order back when the server refuses it', async () => {
    const { llm } = await loadedLLM({ reorderLLMAccounts: async () => Promise.reject(new Error('no')) })
    await llm.moveAccount('acc-local', 'acc-claude')
    expect(toasts.items[0]!.message).toBe("Couldn't reorder the providers: no")
    expect(llm.accounts.map((account) => account.id)).toEqual(['acc-claude', 'acc-local'])
  })

  it('deletes a provider, then clears what chose the models that went with it', async () => {
    let doc = routing()
    const deleteLLMAccount = vi.fn(async () => {
      doc = { ...doc, models: doc.models.filter((model) => model.account_id !== 'acc-claude') }
    })
    const { llm, updateLLMRouting } = await loadedLLM({ deleteLLMAccount, getLLMRouting: async () => doc })
    expect(await llm.deleteAccount('acc-claude')).toBe(true)
    expect(llm.accounts.map((account) => account.id)).toEqual(['acc-local'])
    expect(lastSaved(updateLLMRouting).default).toBe('')
    expect(lastSaved(updateLLMRouting).models.map((model) => model.id)).toEqual(['m-llama'])
  })

  it('tests a model once what is being saved has been, and keeps the answer', async () => {
    const order: string[] = []
    const { llm } = await loadedLLM({
      updateLLMRouting: async (sent) => {
        order.push('save')
        return sent
      },
      getLLMModelTest: async (id) => {
        order.push(`test ${id}`)
        return { model: 'claude-opus-5-20270101', reply: 'ok' }
      },
    })
    void llm.updateModel('m-opus', { name: 'claude-opus-5-5' })
    await llm.testModel('m-opus')
    expect(order).toEqual(['save', 'test m-opus'])
    expect(llm.tests['m-opus']).toEqual({ phase: 'ok', model: 'claude-opus-5-20270101' })
  })

  it('keeps why a model test failed', async () => {
    const { llm } = await loadedLLM({ getLLMModelTest: async () => Promise.reject(new Error('the key was refused')) })
    await llm.testModel('m-opus')
    expect(llm.tests['m-opus']).toEqual({ phase: 'failed', error: 'the key was refused' })
  })

  it('previews a route against the routing on show', async () => {
    const getLLMRoutePreview = vi.fn(async () => ({ assessment: { score: 10, band: 'low' as const, signals: [], message_tokens: 3 }, model_id: 'm-llama' }))
    const { llm } = await loadedLLM({ getLLMRoutePreview })
    await llm.preview('r-auto', 'card_chat', 'hello', true)
    expect(getLLMRoutePreview).toHaveBeenCalledWith({ routing: routing(), account_ids: ['acc-claude', 'acc-local'], router_id: 'r-auto', task: 'card_chat', message: 'hello', tools_offered: true })
  })

  it('reads again what another device changed', async () => {
    const listLLMAccounts = vi.fn(async () => [claude, local])
    const getLLMRouting = vi.fn(async () => routing())
    const { llm } = await loadedLLM({ listLLMAccounts, getLLMRouting })
    llm.changedElsewhere('llm_accounts')
    llm.changedElsewhere('llm_routing')
    llm.changedElsewhere('llm_config')
    llm.changedElsewhere('profile')
    await vi.waitFor(() => expect(listLLMAccounts).toHaveBeenCalledTimes(2))
    await vi.waitFor(() => expect(getLLMRouting).toHaveBeenCalledTimes(2))
  })

  it('reads nothing again before it has loaded', () => {
    const getLLMRouting = vi.fn(async () => routing())
    const llm = new LLMSettings(mockBackend({ server: { getLLMRouting } }).server)
    llm.changedElsewhere('llm_routing')
    expect(getLLMRouting).not.toHaveBeenCalled()
  })
})
