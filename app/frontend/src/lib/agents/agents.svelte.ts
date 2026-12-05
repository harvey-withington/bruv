// A vault's agents: the one being edited (a card's), and the overview of
// them all. The server says when a run starts or ends (agent.changed)
// and when scheduled runs are paused; what is on show is read again then.
import type { AgentChanged, AgentConfig, AgentOptions, AgentRunEntry, AgentScheduler, AgentStats, AgentSummary, CardAgent, RepoApi, SchedulePreview } from '../api/contract.gen'
import { LiveList, type ListState } from '../liveList.svelte'
import { errorMessage } from '../toast.svelte'
import { editable, sameSettings, withServerFacts } from './config'

/** One card's agent, as it is on the server and as the editor holds it. */
export class AgentEditor {
  readonly cardId: string
  agent = $state<CardAgent | null>(null)
  /** The settings as edited; saved as a whole. */
  draft = $state<AgentConfig>(editable(null))
  state = $state<ListState>('idle')
  error = $state('')
  saving = $state(false)
  readonly #api: RepoApi

  constructor(api: RepoApi, cardId: string) {
    this.#api = api
    this.cardId = cardId
  }

  get dirty(): boolean {
    return this.agent !== null && !sameSettings(this.draft, this.agent.config)
  }

  get running(): boolean {
    return this.agent?.running ?? false
  }

  async load(): Promise<void> {
    if (this.state !== 'ready') this.state = 'loading'
    try {
      this.#took(await this.#api.getCardAgent(this.cardId), false)
      this.state = 'ready'
    } catch (error) {
      this.error = errorMessage(error)
      this.state = 'error'
    }
  }

  /** Something happened to the agent on the server: what was typed stays, the rest is read again. */
  async refresh(): Promise<void> {
    if (this.state !== 'ready') return
    try {
      this.#took(await this.#api.getCardAgent(this.cardId), this.dirty)
    } catch {
      // The next event or the next open reads it again.
    }
  }

  #took(agent: CardAgent, keepDraft: boolean): void {
    this.draft = keepDraft ? withServerFacts(this.draft, agent.config) : editable(agent.config)
    this.agent = agent
  }

  /** Saves the settings as edited. Fails with the server's reason. */
  async save(): Promise<void> {
    this.saving = true
    try {
      this.#took(await this.#api.updateCardAgent(this.cardId, $state.snapshot(this.draft)), false)
    } finally {
      this.saving = false
    }
  }

  revert(): void {
    if (this.agent) this.draft = editable(this.agent.config)
  }

  run(): Promise<void> {
    return this.#api.createAgentRun(this.cardId)
  }

  stop(): Promise<boolean> {
    return this.#api.deleteAgentRun(this.cardId)
  }

  async clearHistory(): Promise<void> {
    await this.#api.deleteAgentHistory(this.cardId)
    await this.refresh()
  }

  /** Starts what the agent has cost again from nothing. */
  async resetCost(): Promise<void> {
    if (!this.agent) return
    this.#took(await this.#api.updateCardAgent(this.cardId, { ...$state.snapshot(this.agent.config), cost_spent_usd: 0 }), this.dirty)
  }

  /** Removes the agent and its history; the card is left a plain card. */
  async remove(): Promise<void> {
    await this.#api.deleteCardAgent(this.cardId)
    await this.load()
  }
}

export class Agents {
  /** Every agent in the vault. Read once the overview asks. */
  readonly list: LiveList<AgentSummary>
  /** The latest runs of every agent. Read once the overview asks. */
  readonly runs: LiveList<AgentRunEntry>
  stats = $state<AgentStats | null>(null)
  scheduler = $state<AgentScheduler | null>(null)
  /** What an agent's settings may be chosen from. */
  options = $state<AgentOptions | null>(null)
  optionsError = $state('')
  /** The agent being edited, if any. */
  editor = $state<AgentEditor | null>(null)
  readonly #api: RepoApi

  constructor(api: RepoApi) {
    this.#api = api
    this.list = new LiveList(() => api.listAgents())
    this.runs = new LiveList(() => api.listAgentRuns(0))
  }

  /** Opens a card's agent for editing. */
  edit(cardId: string): AgentEditor {
    const editor = new AgentEditor(this.#api, cardId)
    this.editor = editor
    void editor.load()
    void this.loadOptions()
    return editor
  }

  close(): void {
    this.editor = null
  }

  async loadOptions(): Promise<void> {
    if (this.options) return
    await this.#readOptions()
  }

  /** The tools on offer changed (an MCP server started or stopped): they are read again if anybody has asked for them. */
  toolsChanged(): void {
    if (this.options) void this.#readOptions()
  }

  async #readOptions(): Promise<void> {
    try {
      this.options = await this.#api.getAgentOptions()
      this.optionsError = ''
    } catch (error) {
      this.optionsError = errorMessage(error)
    }
  }

  /** Reads everything the overview shows. */
  async loadOverview(): Promise<void> {
    await Promise.all([this.list.refresh(), this.runs.refresh(), this.#loadFigures()])
  }

  async #loadFigures(): Promise<void> {
    try {
      const [stats, scheduler] = await Promise.all([this.#api.getAgentStats(), this.#api.getAgentScheduler()])
      this.stats = stats
      this.scheduler = scheduler
    } catch {
      // The lists beside these say what went wrong.
    }
  }

  /** Holds every scheduled run back, or lets them go again. */
  async setPaused(paused: boolean): Promise<void> {
    this.scheduler = await this.#api.updateAgentScheduler(paused)
  }

  /** Runs a card's agent now, from the overview. */
  run(cardId: string): Promise<void> {
    return this.#api.createAgentRun(cardId)
  }

  /** Stops a card's agent's run, from the overview. */
  stop(cardId: string): Promise<boolean> {
    return this.#api.deleteAgentRun(cardId)
  }

  /** When a schedule would next run. Fails with why it can't be read. */
  preview(schedule: SchedulePreview): Promise<string[]> {
    return this.#api.listAgentScheduleRuns(schedule)
  }

  /** The feed says an agent's run started or ended, or its settings changed. */
  changed(payload: AgentChanged): void {
    if (this.editor?.cardId === payload.card_id) void this.editor.refresh()
    this.cardsChanged()
  }

  schedulerChanged(scheduler: AgentScheduler): void {
    this.scheduler = scheduler
  }

  /** The feed could not say what changed: everything on show is read again. */
  reload(): void {
    void this.editor?.refresh()
    this.cardsChanged()
  }

  /** A card changed or went: the overview names cards. */
  cardsChanged(): void {
    if (!this.list.wanted) return
    void this.loadOverview()
  }
}
