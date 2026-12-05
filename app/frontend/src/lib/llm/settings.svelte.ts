// The AI's providers, models and routers as Settings, AI shows them: a
// working copy saved with the dialog, as 1.0's was. Save makes the
// providers first (the models name the provider they are on), then
// changes, deletes and orders them, then saves the routing (models,
// routers, who serves what) as one document. What each step saved is kept
// as saved, so a Save that fails part way and is tried again picks up
// where it stopped.
//
// Asking a provider for its models and testing a model are answered by
// the server from what it has, so, as in 1.0, they save the providers and
// models being edited first.
import type { DiscoveredModel, LLMAccount, LLMModel, LLMProviderSummary, LLMRouter, LLMRouting, LLMStatus, ModelRef, ProviderInfo, ProviderKind, RoutePreview, ServerApi, SettingsKind, Task } from '../api/contract.gen'
import { t } from '../i18n'
import { reorder, type DropTarget } from '../reorder'
import type { Section, SectionState } from '../settingsForm.svelte'
import { errorMessage, showToast } from '../toast.svelte'
import { accountDraft, fieldsOf, providerEdit, type AccountFields } from './account'
import { nextRouterName, refTo, shortId, withoutMissingModelRefs, withoutModel, withoutRouter } from './refs'

/** How a model's test stands. */
export type ModelTestResult = { phase: 'running' } | { phase: 'ok'; model: string } | { phase: 'failed'; error: string }

/** A provider account as the settings edit it. */
export interface ProviderDraft {
  /** Stays the same while the dialog is open (the list's key): the id changes when a new provider is made. */
  readonly key: string
  /** The server's id; a made-up one until the provider is made. */
  id: string
  /** The account as the server has it; null for one not made yet. */
  saved: LLMAccount | null
  fields: AccountFields
  /** Forget the saved API key on Save. */
  forgetKey: boolean
}

const emptyRouting = (): LLMRouting => ({ models: [], routers: [], default: '', tasks: {} })
const same = (a: unknown, b: unknown): boolean => JSON.stringify(a) === JSON.stringify(b)
const draftOf = (account: LLMAccount): ProviderDraft => ({ key: account.id, id: account.id, saved: account, fields: fieldsOf(account), forgetKey: false })

export class LLMSettings implements Section {
  readonly nameKey = 'settings.section.ai'
  state = $state<SectionState>('loading')
  error = $state('')
  kinds = $state<ProviderInfo[]>([])
  status = $state<LLMStatus | null>(null)
  accounts = $state<ProviderDraft[]>([])
  routing = $state<LLMRouting>(emptyRouting())
  /** The models' test results, by model id. */
  tests = $state<Record<string, ModelTestResult>>({})
  /** The accounts and the routing as the server has them. */
  #savedAccounts = $state<LLMAccount[]>([])
  #savedRouting = $state<LLMRouting>(emptyRouting())
  #saving: Promise<void> | null = null
  readonly #server: ServerApi

  constructor(server: ServerApi) {
    this.#server = server
  }

  /** The providers as a model picker needs them. */
  get providers(): LLMProviderSummary[] {
    return this.accounts.map((account) => ({ id: account.id, label: this.label(account), provider: account.fields.provider }))
  }

  get dirty(): boolean {
    if (this.state !== 'ready') return false
    const saved = this.#savedAccounts
    if (this.accounts.length !== saved.length) return true
    if (this.accounts.some((account, at) => account.id !== saved[at]?.id || (account.saved !== null && providerEdit(account.saved, account.fields, account.forgetKey) !== null))) return true
    return !same(this.routing, this.#savedRouting)
  }

  /** A provider's name: its label, else (one not made yet, with none typed) its kind's. */
  label(account: ProviderDraft): string {
    return account.fields.label.trim() || account.saved?.label || t(`llm.kind.${account.fields.provider}`)
  }

  kind(provider: ProviderKind): ProviderInfo | undefined {
    return this.kinds.find((kind) => kind.kind === provider)
  }

  modelsOf(accountId: string): LLMModel[] {
    return this.routing.models.filter((model) => model.account_id === accountId)
  }

  async load(): Promise<void> {
    this.state = 'loading'
    try {
      const [accounts, kinds, status, routing] = await Promise.all([this.#server.listLLMAccounts(), this.#server.listLLMProviderKinds(), this.#server.getLLMStatus(), this.#server.getLLMRouting()])
      this.kinds = kinds
      this.status = status
      this.#takeAccounts(accounts)
      this.#takeRouting(routing)
      this.state = 'ready'
    } catch (error) {
      this.error = errorMessage(error)
      this.state = 'error'
    }
  }

  /** Some AI settings changed, here or on another device: read them again, unless they are being edited. */
  changedElsewhere(kind: SettingsKind): void {
    if (this.state !== 'ready' || this.dirty || this.#saving) return
    if (kind === 'llm_accounts') void this.#quietly(async () => this.#takeAccounts(await this.#server.listLLMAccounts()))
    else if (kind === 'llm_routing') void this.#quietly(async () => this.#takeRouting(await this.#server.getLLMRouting()))
  }

  #takeAccounts(accounts: LLMAccount[]): void {
    this.#savedAccounts = accounts
    this.accounts = accounts.map(draftOf)
  }

  #takeRouting(routing: LLMRouting): void {
    this.#savedRouting = routing
    this.routing = structuredClone(routing)
  }

  // A read that keeps what was there when it fails: the next event reads again.
  async #quietly(read: () => Promise<void>): Promise<void> {
    try {
      await read()
    } catch {
      // What is on show is still the last the server said.
    }
  }

  // ---- provider accounts ---------------------------------------------------

  /** Adds a provider, made on Save. */
  addAccount(fields: AccountFields): ProviderDraft {
    const key = `new-${shortId()}`
    this.accounts.push({ key, id: key, saved: null, fields: { ...fields }, forgetKey: false })
    return this.accounts.at(-1)!
  }

  /** Takes a provider and its models out, and clears every choice of one of them. */
  removeAccount(key: string): void {
    const gone = this.accounts.find((account) => account.key === key)
    if (!gone) return
    this.accounts = this.accounts.filter((account) => account !== gone)
    for (const model of this.modelsOf(gone.id)) delete this.tests[model.id]
    this.change((routing) => withoutMissingModelRefs({ ...routing, models: routing.models.filter((model) => model.account_id !== gone.id) }))
  }

  /** Moves a provider in the order of preference. */
  moveAccount(key: string, before: DropTarget): void {
    const keyed = this.accounts.map((account) => ({ id: account.key, account }))
    const next = reorder(keyed, key, before)
    if (next !== keyed) this.accounts = next.map((each) => each.account)
  }

  /** Forgets the saved API key on Save. */
  forgetKey(account: ProviderDraft): void {
    account.forgetKey = true
    account.fields.api_key = ''
  }

  /** Asks a provider which models it offers: also the test of its address and key. Rejects with why not. */
  async discover(account: ProviderDraft): Promise<DiscoveredModel[]> {
    await this.save()
    return this.#server.listLLMProviderModels(account.id)
  }

  // ---- routing -------------------------------------------------------------

  /** Changes the routing being edited. */
  change(edit: (routing: LLMRouting) => LLMRouting): void {
    this.routing = edit($state.snapshot(this.routing) as LLMRouting)
  }

  /** Adds models to a provider. The first model there ever is becomes the default, so the AI works without a visit to Use for. */
  addModels(accountId: string, found: readonly Pick<LLMModel, 'name' | 'label' | 'tier'>[]): void {
    const models = found.map((model): LLMModel => ({ id: shortId(), account_id: accountId, name: model.name, label: model.label, tier: model.tier, supports_tools: true, enabled: true }))
    this.change((routing) => ({
      ...routing,
      models: [...routing.models, ...models],
      default: routing.models.length === 0 && !routing.default && models[0] ? refTo('model', models[0].id) : routing.default,
    }))
  }

  updateModel(id: string, patch: Partial<LLMModel>): void {
    this.change((routing) => ({ ...routing, models: routing.models.map((model) => (model.id === id ? { ...model, ...patch } : model)) }))
  }

  removeModel(id: string): void {
    delete this.tests[id]
    this.change((routing) => withoutModel(routing, id))
  }

  setDefault(ref: ModelRef): void {
    this.change((routing) => ({ ...routing, default: ref }))
  }

  /** Gives a task its own choice; '' puts it back on the default. */
  setTask(task: Task, ref: ModelRef): void {
    this.change((routing) => {
      const tasks = { ...routing.tasks }
      if (ref) tasks[task] = ref
      else delete tasks[task]
      return { ...routing, tasks }
    })
  }

  /** Adds a router with the server's starter rules. Resolves its id, or undefined when it couldn't be made. */
  async addRouter(): Promise<string | undefined> {
    try {
      const draft = await this.#server.getLLMRouterDraft(nextRouterName(this.routing.routers))
      const router: LLMRouter = { ...draft, id: draft.id || shortId(), rules: (draft.rules ?? []).map((rule) => ({ ...rule, id: rule.id || shortId() })) }
      this.change((routing) => ({ ...routing, routers: [...routing.routers, router] }))
      return router.id
    } catch (error) {
      showToast(t('llm.error.add_router', { error: errorMessage(error) }), 'error')
      return undefined
    }
  }

  updateRouter(router: LLMRouter): void {
    this.change((routing) => ({ ...routing, routers: routing.routers.map((existing) => (existing.id === router.id ? router : existing)) }))
  }

  removeRouter(id: string): void {
    this.change((routing) => withoutRouter(routing, id))
  }

  /** Sends a model a small prompt, once what is being edited is saved; the result is kept in `tests`. */
  async testModel(id: string): Promise<void> {
    this.tests[id] = { phase: 'running' }
    try {
      await this.save()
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

  // ---- saving --------------------------------------------------------------

  /** Saves what was changed, one save at a time. Resolves the routing as saved, or null when there was nothing to save; rejects with why not. */
  async save(): Promise<LLMRouting | null> {
    while (this.#saving) await this.#saving.catch(() => undefined)
    if (!this.dirty) return null
    this.#saving = this.#saveChanges()
    try {
      await this.#saving
    } finally {
      this.#saving = null
    }
    return $state.snapshot(this.#savedRouting) as LLMRouting
  }

  async #saveChanges(): Promise<void> {
    const server = this.#server
    for (const account of this.accounts.filter((each) => each.saved === null)) {
      const made = await server.createLLMAccount(accountDraft(account.fields, this.kind(account.fields.provider)))
      const temporary = account.id
      this.change((routing) => ({ ...routing, models: routing.models.map((model) => (model.account_id === temporary ? { ...model, account_id: made.id } : model)) }))
      Object.assign(account, { id: made.id, saved: made, fields: fieldsOf(made), forgetKey: false })
      this.#savedAccounts = [...this.#savedAccounts, made]
    }
    for (const account of this.accounts) {
      const edit = account.saved && providerEdit(account.saved, account.fields, account.forgetKey)
      if (!edit) continue
      const saved = await server.updateLLMAccount(account.id, edit)
      Object.assign(account, { saved, fields: fieldsOf(saved), forgetKey: false })
      this.#savedAccounts = this.#savedAccounts.map((each) => (each.id === saved.id ? saved : each))
    }
    const kept = new Set(this.accounts.map((account) => account.id))
    for (const gone of this.#savedAccounts.filter((each) => !kept.has(each.id))) {
      await server.deleteLLMAccount(gone.id)
      this.#savedAccounts = this.#savedAccounts.filter((each) => each.id !== gone.id)
    }
    const order = this.accounts.map((account) => account.id)
    if (!same(order, this.#savedAccounts.map((each) => each.id))) {
      await server.reorderLLMAccounts(order)
      this.#savedAccounts = this.accounts.map((account) => account.saved!)
    }
    if (!same(this.routing, this.#savedRouting)) this.#takeRouting(await server.updateLLMRouting($state.snapshot(this.routing) as LLMRouting))
    void this.#quietly(async () => {
      this.status = await server.getLLMStatus()
    })
  }
}
