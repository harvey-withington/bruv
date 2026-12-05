import { beforeEach, describe, expect, it, vi } from 'vitest'
import { claude, lastSaved, loadedLLM, local, routing } from './fixtures'
import type { LLMAccount, LLMRouter } from '../api/contract.gen'
import { mockBackend } from '../api/mock'
import { toasts } from '../toast.svelte'
import { blankFields } from './account'
import { LLMSettings } from './settings.svelte'

beforeEach(() => {
  toasts.items = []
})

describe('LLMSettings', () => {
  it('reads the providers, their kinds, the status and the routing', async () => {
    const { llm } = await loadedLLM()
    expect(llm.state).toBe('ready')
    expect(llm.accounts.map((account) => llm.label(account))).toEqual(['Work Claude', 'Local'])
    expect(llm.providers[0]).toEqual({ id: 'acc-claude', label: 'Work Claude', provider: 'anthropic' })
    expect(llm.modelsOf('acc-claude').map((model) => model.name)).toEqual(['claude-opus-5', 'claude-haiku-5'])
    expect(llm.kind('ollama')?.uses_key).toBe(false)
    expect(llm.status?.configured).toBe(true)
    expect(llm.dirty).toBe(false)
  })

  it('says why it could not load, and loads when asked again', async () => {
    const listLLMAccounts = vi.fn<() => Promise<LLMAccount[]>>().mockRejectedValueOnce(new Error('disk full')).mockResolvedValue([claude])
    const { llm } = await loadedLLM({ listLLMAccounts })
    expect(llm.state).toBe('error')
    expect(llm.error).toBe('disk full')
    await llm.load()
    expect(llm.state).toBe('ready')
  })

  it('changes the routing being edited, and saves the whole document only on Save', async () => {
    const { llm, updateLLMRouting } = await loadedLLM()
    llm.updateModel('m-haiku', { enabled: true })
    expect(llm.routing.models[1]!.enabled).toBe(true)
    expect(llm.dirty).toBe(true)
    expect(updateLLMRouting).not.toHaveBeenCalled()
    await llm.save()
    expect(updateLLMRouting).toHaveBeenCalledTimes(1)
    expect(lastSaved(updateLLMRouting).models.map((model) => model.enabled)).toEqual([true, true, true])
    expect(lastSaved(updateLLMRouting).routers).toHaveLength(1)
    expect(llm.dirty).toBe(false)
    expect(await llm.save()).toBeNull()
    expect(updateLLMRouting).toHaveBeenCalledTimes(1)
  })

  it('rejects with why a save failed, and keeps what was changed', async () => {
    const { llm } = await loadedLLM({ updateLLMRouting: async () => Promise.reject(new Error('a model needs a name')) })
    llm.updateModel('m-opus', { name: '' })
    await expect(llm.save()).rejects.toThrow('a model needs a name')
    expect(llm.routing.models[0]!.name).toBe('')
    expect(llm.dirty).toBe(true)
  })

  it('makes the first model there ever is the default', async () => {
    const { llm } = await loadedLLM({ getLLMRouting: async () => ({ models: [], routers: [], tasks: {} }) })
    llm.addModels('acc-local', [{ name: 'llama3.1', tier: 'balanced' }])
    expect(llm.routing.models[0]).toMatchObject({ account_id: 'acc-local', name: 'llama3.1', tier: 'balanced', supports_tools: true, enabled: true })
    const first = llm.routing.default
    expect(first).toBe(`model:${llm.routing.models[0]!.id}`)
    llm.addModels('acc-local', [{ name: 'qwen', tier: 'fast' }])
    expect(llm.routing.default).toBe(first)
  })

  it('deletes a model with every choice of it', async () => {
    const { llm } = await loadedLLM()
    llm.removeModel('m-opus')
    expect(llm.routing.default).toBe('')
    expect(llm.routing.routers[0]!.rules![1]!.target).toBe('tier:balanced')
  })

  it('adds a router from the server, named as none is yet, and removes one with the tasks that chose it', async () => {
    const getLLMRouterDraft = vi.fn(async (name: string): Promise<LLMRouter> => ({ id: '', name, kind: 'rules', rules: [{ id: '', bands: ['low'], target: 'tier:fast' }], fallback: 'tier:balanced', thresholds: {} }))
    const { llm } = await loadedLLM({ getLLMRouterDraft })
    const id = await llm.addRouter()
    expect(getLLMRouterDraft).toHaveBeenCalledWith('Router 2')
    const added = llm.routing.routers[1]!
    expect(added.id).toBe(id)
    expect(added.id).not.toBe('')
    expect(added.rules![0]!.id).not.toBe('')

    llm.removeRouter('r-auto')
    expect(llm.routing.routers.map((router) => router.name)).toEqual(['Router 2'])
    expect(llm.routing.tasks).toEqual({})
  })

  it('says a router could not be added', async () => {
    const { llm } = await loadedLLM({ getLLMRouterDraft: async () => Promise.reject(new Error('offline')) })
    expect(await llm.addRouter()).toBeUndefined()
    expect(toasts.items[0]!.message).toBe("Couldn't add a router: offline")
  })

  it('saves the providers first, then the routing that names them: made, changed, deleted, ordered', async () => {
    const { llm, createLLMAccount, updateLLMAccount, deleteLLMAccount, reorderLLMAccounts, updateLLMRouting } = await loadedLLM()
    const added = llm.addAccount({ ...blankFields('openai'), label: 'Mine', api_key: 'sk-1' })
    llm.addModels(added.id, [{ name: 'gpt-5.5', tier: 'powerful' }])
    llm.accounts[0]!.fields.label = 'Home Claude'
    llm.removeAccount('acc-local')
    llm.moveAccount(added.key, 'acc-claude')
    expect(createLLMAccount).not.toHaveBeenCalled()

    await llm.save()
    expect(createLLMAccount).toHaveBeenCalledWith({ provider: 'openai', label: 'Mine', api_key: 'sk-1' })
    expect(updateLLMAccount).toHaveBeenCalledWith('acc-claude', { label: 'Home Claude' })
    expect(deleteLLMAccount).toHaveBeenCalledWith('acc-local')
    expect(reorderLLMAccounts).toHaveBeenCalledWith(['acc-new', 'acc-claude'])
    const saved = lastSaved(updateLLMRouting)
    expect(saved.models.map((model) => [model.name, model.account_id])).toEqual([
      ['claude-opus-5', 'acc-claude'],
      ['claude-haiku-5', 'acc-claude'],
      ['gpt-5.5', 'acc-new'],
    ])
    expect(createLLMAccount.mock.invocationCallOrder[0]).toBeLessThan(updateLLMRouting.mock.invocationCallOrder[0]!)
    expect(deleteLLMAccount.mock.invocationCallOrder[0]).toBeLessThan(reorderLLMAccounts.mock.invocationCallOrder[0]!)
    expect(added.id).toBe('acc-new')
    expect(llm.dirty).toBe(false)
  })

  it('picks up where a failed save stopped, making a provider only once', async () => {
    const { llm, createLLMAccount, updateLLMRouting } = await loadedLLM()
    updateLLMRouting.mockRejectedValueOnce(new Error('busy'))
    const added = llm.addAccount(blankFields('ollama'))
    llm.addModels(added.id, [{ name: 'qwen', tier: 'fast' }])
    await expect(llm.save()).rejects.toThrow('busy')
    expect(llm.dirty).toBe(true)
    await llm.save()
    expect(createLLMAccount).toHaveBeenCalledTimes(1)
    expect(lastSaved(updateLLMRouting).models.at(-1)).toMatchObject({ name: 'qwen', account_id: 'acc-new' })
  })

  it('deletes a provider with its models, clearing what chose them', async () => {
    const { llm } = await loadedLLM()
    llm.removeAccount('acc-claude')
    expect(llm.accounts.map((account) => account.id)).toEqual(['acc-local'])
    expect(llm.routing.models.map((model) => model.id)).toEqual(['m-llama'])
    expect(llm.routing.default).toBe('')
  })

  it('forgets a saved key on Save, and sends a key only when typed', async () => {
    const { llm, updateLLMAccount } = await loadedLLM()
    llm.forgetKey(llm.accounts[0]!)
    await llm.save()
    expect(updateLLMAccount).toHaveBeenCalledExactlyOnceWith('acc-claude', { api_key: '' })
  })

  it('saves what is being edited before asking a provider for its models', async () => {
    const { llm, createLLMAccount } = await loadedLLM({ listLLMProviderModels: async (id) => [{ id: `model-of-${id}`, tier: 'fast' }] })
    const added = llm.addAccount(blankFields('openai'))
    expect(await llm.discover(added)).toEqual([{ id: 'model-of-acc-new', tier: 'fast' }])
    expect(createLLMAccount).toHaveBeenCalledOnce()
  })

  it('tests a model once what is being edited has been saved, and keeps the answer', async () => {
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
    llm.updateModel('m-opus', { name: 'claude-opus-5-5' })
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

  it('reads again what another device changed, unless it is being edited here', async () => {
    const listLLMAccounts = vi.fn(async () => [claude, local])
    const getLLMRouting = vi.fn(async () => routing())
    const { llm } = await loadedLLM({ listLLMAccounts, getLLMRouting })
    llm.changedElsewhere('llm_accounts')
    llm.changedElsewhere('llm_routing')
    llm.changedElsewhere('llm_config')
    await vi.waitFor(() => expect(listLLMAccounts).toHaveBeenCalledTimes(2))
    await vi.waitFor(() => expect(getLLMRouting).toHaveBeenCalledTimes(2))
    llm.setDefault('model:m-llama')
    llm.changedElsewhere('llm_routing')
    expect(getLLMRouting).toHaveBeenCalledTimes(2)
  })

  it('reads nothing again before it has loaded', () => {
    const getLLMRouting = vi.fn(async () => routing())
    const llm = new LLMSettings(mockBackend({ server: { getLLMRouting } }).server)
    llm.changedElsewhere('llm_routing')
    expect(getLLMRouting).not.toHaveBeenCalled()
  })
})
