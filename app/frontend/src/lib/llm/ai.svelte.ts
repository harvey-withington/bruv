// What a chat needs to know of the server's AI: whether a model is set up
// at all, how the AI is allowed to act, and the models a chat may choose
// from. Read the first time a chat asks, and again when the settings
// change, here or on another device.
import type { AIMode, LLMProviderSummary, LLMRouting, ServerApi, SettingsKind } from '../api/contract.gen'
import type { UncliChoice } from '../chat/uncli'
import { errorMessage } from '../toast.svelte'

const emptyRouting = (): LLMRouting => ({ models: [], routers: [], default: '', tasks: {} })
const KINDS: readonly SettingsKind[] = ['llm_accounts', 'llm_config', 'llm_routing']

class AIState {
  /** Null until it is known. */
  configured = $state<boolean | null>(null)
  mode = $state<AIMode>('edit')
  /** The CLI and model new chats on the server's UNCLI open on (lib/chat/uncli's runsOnFor). */
  uncliChoice = $state<UncliChoice | null>(null)
  routing = $state<LLMRouting>(emptyRouting())
  providers = $state<LLMProviderSummary[]>([])
  /** Why the settings could not be read; '' when they were. */
  error = $state('')
  #server: ServerApi | null = null
  #asked = false

  connect(server: ServerApi): void {
    this.disconnect()
    this.#server = server
  }

  disconnect(): void {
    this.#server = null
    this.#asked = false
    this.configured = null
    this.mode = 'edit'
    this.uncliChoice = null
    this.routing = emptyRouting()
    this.providers = []
    this.error = ''
  }

  /** Whether the settings have been read, or failed to be. */
  get known(): boolean {
    return this.configured !== null || this.error !== ''
  }

  /** Reads the settings unless they have been asked for already. */
  ensure(): Promise<void> {
    return this.#asked ? Promise.resolve() : this.load()
  }

  async load(): Promise<void> {
    const server = this.#server
    if (!server) return
    this.#asked = true
    try {
      const [status, config, registry] = await Promise.all([server.getLLMStatus(), server.getLLMConfig(), server.getLLMRegistry()])
      if (server !== this.#server) return
      this.configured = status.configured
      this.mode = config.ai_mode
      this.uncliChoice = config
      this.routing = registry.routing
      this.providers = registry.providers
      this.error = ''
    } catch (error) {
      if (server === this.#server) this.error = errorMessage(error)
    }
  }

  /** Changes how the AI may act, for every chat. Shown at once; put back, and the failure thrown, if the server refuses. */
  async setMode(mode: AIMode): Promise<void> {
    const server = this.#server
    if (!server) return
    const was = this.mode
    this.mode = mode
    try {
      const saved = await server.updateLLMConfig({ ai_mode: mode })
      if (server === this.#server) this.mode = saved.ai_mode
    } catch (error) {
      if (server === this.#server) this.mode = was
      throw error
    }
  }

  /** Some of the server's settings changed: the AI's are read again if a chat has asked for them. */
  settingsChanged(kind: SettingsKind): void {
    if (this.#asked && KINDS.includes(kind)) void this.load()
  }
}

export const ai = new AIState()
