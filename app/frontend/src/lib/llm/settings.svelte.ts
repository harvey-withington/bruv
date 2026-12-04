// The AI's providers, models and routers as the settings show them.
//
// Nothing here waits for a Save button. A provider account is created,
// changed and deleted by a call of its own (its API key can't be held
// here: the server never sends one back). The routing (models, routers,
// who serves what) is one document: a change shows at once and the whole
// document is saved behind it, one save at a time; a save that fails says
// so and puts back what the server has.
import type {
  DiscoveredModel,
  LLMAccount,
  LLMAccountDraft,
  LLMAccountEdit,
  LLMModel,
  LLMProviderSummary,
  LLMRouter,
  LLMRouting,
  LLMStatus,
  ModelRef,
  ProviderInfo,
  RoutePreview,
  ServerApi,
  SettingsKind,
  Task,
} from '../api/contract.gen'
import { t } from '../i18n'
import { reorder, type DropTarget } from '../reorder'
import { SaveQueue } from '../saveQueue'
import { errorMessage, showToast } from '../toast.svelte'
import { hasMissingModelRefs, nextRouterName, refTo, shortId, withoutMissingModelRefs, withoutModel, withoutRouter } from './refs'

export type LoadPhase = 'loading' | 'ready' | 'error'

/** How a model's test stands. */
export type ModelTestResult = { phase: 'running' } | { phase: 'ok'; model: string } | { phase: 'failed'; error: string }

const emptyRouting = (): LLMRouting => ({ models: [], routers: [], default: '', tasks: {} })

export class LLMSettings {
  phase = $state<LoadPhase>('loading')
  error = $state('')
  accounts = $state<LLMAccount[]>([])
  kinds = $state<ProviderInfo[]>([])
  status = $state<LLMStatus | null>(null)
  routing = $state<LLMRouting>(emptyRouting())
  /** The models' test results, by model id. */
  tests = $state<Record<string, ModelTestResult>>({})
  readonly #server: ServerApi
  readonly #saves: SaveQueue<LLMRouting>

  constructor(server: ServerApi) {
    this.#server = server
    // The whole document goes each time, so of two waiting saves only the later matters.
    this.#saves = new SaveQueue<LLMRouting>(
      async (routing) => {
        const saved = await server.updateLLMRouting(routing)
        if (!this.#saves.hasWaiting) this.routing = saved
      },
      (_earlier, later) => later,
    )
  }

  /** The accounts as a model picker needs them. */
  get providers(): LLMProviderSummary[] {
    return this.accounts.map(({ id, label, provider }) => ({ id, label, provider }))
  }

  kind(account: Pick<LLMAccount, 'provider'>): ProviderInfo | undefined {
    return this.kinds.find((kind) => kind.kind === account.provider)
  }

  modelsOf(accountId: string): LLMModel[] {
    return this.routing.models.filter((model) => model.account_id === accountId)
  }

  async load(): Promise<void> {
    this.phase = 'loading'
    try {
      const [accounts, kinds, status, routing] = await Promise.all([this.#server.listLLMAccounts(), this.#server.listLLMProviderKinds(), this.#server.getLLMStatus(), this.#server.getLLMRouting()])
      this.accounts = accounts
      this.kinds = kinds
      this.status = status
      this.routing = routing
      this.phase = 'ready'
    } catch (error) {
      this.error = errorMessage(error)
      this.phase = 'error'
    }
  }

  /** Some AI settings changed, here or on another device: read them again. */
  changedElsewhere(kind: SettingsKind): void {
    if (this.phase !== 'ready') return
    if (kind === 'llm_accounts') void this.#reloadAccounts()
    else if (kind === 'llm_routing') void this.#reloadRouting()
  }

  async #reloadAccounts(): Promise<void> {
    await this.#quietly(async () => {
      this.accounts = await this.#server.listLLMAccounts()
    })
    await this.#reloadStatus()
  }

  async #reloadRouting(): Promise<void> {
    await this.#quietly(async () => {
      const routing = await this.#server.getLLMRouting()
      // A save under way will answer with something newer than this.
      if (!this.#saves.busy) this.routing = routing
    })
    await this.#reloadStatus()
  }

  #reloadStatus(): Promise<void> {
    return this.#quietly(async () => {
      this.status = await this.#server.getLLMStatus()
    })
  }

  // A read that keeps what was there when it fails: the next change, or the next event, reads again.
  async #quietly(read: () => Promise<void>): Promise<void> {
    try {
      await read()
    } catch {
      // What is on show is still the last the server said.
    }
  }

  async #attempt<T>(failKey: string, work: () => Promise<T>): Promise<T | undefined> {
    try {
      return await work()
    } catch (error) {
      showToast(t(failKey, { error: errorMessage(error) }), 'error')
      return undefined
    }
  }

  // ---- provider accounts ---------------------------------------------------

  async createAccount(draft: LLMAccountDraft): Promise<LLMAccount | undefined> {
    const account = await this.#attempt('llm.error.add_provider', () => this.#server.createLLMAccount(draft))
    if (account && !this.accounts.some((existing) => existing.id === account.id)) this.accounts = [...this.accounts, account]
    return account
  }

  async updateAccount(id: string, edit: LLMAccountEdit): Promise<boolean> {
    const account = await this.#attempt('llm.error.save_provider', () => this.#server.updateLLMAccount(id, edit))
    if (!account) return false
    this.accounts = this.accounts.map((existing) => (existing.id === id ? account : existing))
    void this.#reloadStatus()
    return true
  }

  /** Deletes a provider and its models, and clears every choice of one of them. */
  async deleteAccount(id: string): Promise<boolean> {
    await this.#saves.settled()
    const done = await this.#attempt('llm.error.delete_provider', async () => {
      await this.#server.deleteLLMAccount(id)
      return true
    })
    if (!done) return false
    this.accounts = this.accounts.filter((account) => account.id !== id)
    await this.#reloadRouting()
    // The server takes the models away but leaves what chose them pointing at nothing.
    if (hasMissingModelRefs(this.routing)) await this.change(withoutMissingModelRefs)
    return true
  }

  /** Moves a provider in the order of preference: at once here, then on the server. */
  async moveAccount(id: string, before: DropTarget): Promise<void> {
    const next = reorder(this.accounts, id, before)
    if (next === this.accounts) return
    this.accounts = [...next]
    const done = await this.#attempt('llm.error.reorder_providers', async () => {
      await this.#server.reorderLLMAccounts(next.map((account) => account.id))
      return true
    })
    if (!done) await this.#reloadAccounts()
  }

  /** Asks a provider which models it offers: also the test of its address and key. Rejects with why not. */
  discover(accountId: string): Promise<DiscoveredModel[]> {
    return this.#server.listLLMProviderModels(accountId)
  }

  // ---- routing -------------------------------------------------------------

  /** Changes the routing: shown at once, saved behind. Resolves whether the save worked. */
  async change(edit: (routing: LLMRouting) => LLMRouting): Promise<boolean> {
    const next = edit($state.snapshot(this.routing) as LLMRouting)
    this.routing = next
    const failure = await this.#saves.push(next)
    if (!failure) {
      void this.#reloadStatus()
      return true
    }
    showToast(t('llm.error.save_routing', { error: errorMessage(failure.error) }), 'error')
    await this.#reloadRouting()
    return false
  }

  /** Adds models to a provider. The first model there ever is becomes the default, so the AI works without a visit to Use for. */
  addModels(accountId: string, found: readonly Pick<LLMModel, 'name' | 'label' | 'tier'>[]): Promise<boolean> {
    const models = found.map((model): LLMModel => ({ id: shortId(), account_id: accountId, name: model.name, label: model.label, tier: model.tier, supports_tools: true, enabled: true }))
    return this.change((routing) => ({
      ...routing,
      models: [...routing.models, ...models],
      default: routing.models.length === 0 && !routing.default && models[0] ? refTo('model', models[0].id) : routing.default,
    }))
  }

  updateModel(id: string, patch: Partial<LLMModel>): Promise<boolean> {
    return this.change((routing) => ({ ...routing, models: routing.models.map((model) => (model.id === id ? { ...model, ...patch } : model)) }))
  }

  removeModel(id: string): Promise<boolean> {
    delete this.tests[id]
    return this.change((routing) => withoutModel(routing, id))
  }

  setDefault(ref: ModelRef): Promise<boolean> {
    return this.change((routing) => ({ ...routing, default: ref }))
  }

  /** Gives a task its own choice; '' puts it back on the default. */
  setTask(task: Task, ref: ModelRef): Promise<boolean> {
    return this.change((routing) => {
      const tasks = { ...routing.tasks }
      if (ref) tasks[task] = ref
      else delete tasks[task]
      return { ...routing, tasks }
    })
  }

  /** Adds a router with the server's starter rules. Resolves its id, or undefined when it couldn't be made. */
  async addRouter(): Promise<string | undefined> {
    const draft = await this.#attempt('llm.error.add_router', () => this.#server.getLLMRouterDraft(nextRouterName(this.routing.routers)))
    if (!draft) return undefined
    const router: LLMRouter = { ...draft, id: draft.id || shortId(), rules: (draft.rules ?? []).map((rule) => ({ ...rule, id: rule.id || shortId() })) }
    return (await this.change((routing) => ({ ...routing, routers: [...routing.routers, router] }))) ? router.id : undefined
  }

  updateRouter(router: LLMRouter): Promise<boolean> {
    return this.change((routing) => ({ ...routing, routers: routing.routers.map((existing) => (existing.id === router.id ? router : existing)) }))
  }

  removeRouter(id: string): Promise<boolean> {
    return this.change((routing) => withoutRouter(routing, id))
  }

  /** Sends a saved model a small prompt; the result is kept in `tests`. */
  async testModel(id: string): Promise<void> {
    this.tests[id] = { phase: 'running' }
    await this.#saves.settled() // the server tests the model as saved
    try {
      const result = await this.#server.getLLMModelTest(id)
      this.tests[id] = { phase: 'ok', model: result.model }
    } catch (error) {
      this.tests[id] = { phase: 'failed', error: errorMessage(error) }
    }
  }

  /** How a router would treat a message, against the routing as it is on show. Calls no model. */
  preview(routerId: string, task: Task, message: string, toolsOffered: boolean): Promise<RoutePreview> {
    return this.#server.getLLMRoutePreview({
      routing: $state.snapshot(this.routing) as LLMRouting,
      account_ids: this.accounts.map((account) => account.id),
      router_id: routerId,
      task,
      message,
      tools_offered: toolsOffered,
    })
  }
}
