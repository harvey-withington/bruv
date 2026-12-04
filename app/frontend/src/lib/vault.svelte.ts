// One open vault as the UI sees it: the tree, the project on show, the
// open card, kept current by the vault's event feed. Components read this
// and call its methods; they never hold their own copy of server data.
import { t } from './i18n'
import type { RepoBackend } from './api/client'
import type { CardDetail, CardSummary, CategoryView, Project, ProjectView, RepoApi, RepoEvents, Stream, Brand, Tree } from './api/contract.gen'
import type { FeedState } from './api/events'
import { DROP_END, reorder, type DropTarget } from './reorder'
import { errorMessage, showToast } from './toast.svelte'

export type LoadState = 'idle' | 'loading' | 'ready' | 'error'

export interface ProjectPath {
  brand: Brand
  stream: Stream
  project: Project
}

export class VaultStore {
  readonly repoId: string
  readonly #api: RepoApi
  readonly #stop: () => void

  tree = $state<Tree | null>(null)
  treeState = $state<LoadState>('idle')
  treeError = $state('')

  projectId = $state<string | null>(null)
  view = $state<ProjectView | null>(null)
  viewState = $state<LoadState>('idle')
  viewError = $state('')

  cardId = $state<string | null>(null)
  card = $state<CardDetail | null>(null)
  cardState = $state<LoadState>('idle')
  cardError = $state('')
  /** A card created a moment ago and not yet named: closing it untouched throws it away. */
  freshCardId = $state<string | null>(null)

  feed = $state<FeedState>('connecting')

  constructor(repoId: string, backend: RepoBackend) {
    this.repoId = repoId
    this.#api = backend.api
    this.#stop = backend.subscribe({
      onEvent: (topic, payload) => this.#onEvent(topic, payload),
      onReset: () => this.reload(),
      onState: (state) => (this.feed = state),
    })
  }

  close(): void {
    this.#stop()
  }

  /** Reloads everything on show: the feed could not say what changed. */
  reload(): void {
    void this.loadTree()
    void this.#loadView(false)
    void this.#loadCard(false)
  }

  // ---- loading -------------------------------------------------------------

  async loadTree(): Promise<void> {
    if (!this.tree) this.treeState = 'loading'
    try {
      this.tree = await this.#api.getTree()
      this.treeState = 'ready'
    } catch (error) {
      this.treeError = errorMessage(error)
      if (!this.tree) this.treeState = 'error'
    }
  }

  /** Puts a project on show, or none. */
  async showProject(id: string | null): Promise<void> {
    if (id === this.projectId && this.viewState !== 'error') return
    this.projectId = id
    this.view = null
    await this.#loadView(true)
  }

  retryProject(): Promise<void> {
    return this.#loadView(true)
  }

  // A reload asked for while one is running runs once more afterwards,
  // however many times it was asked.
  #viewLoading = false
  #viewStale = false

  async #loadView(visibly: boolean): Promise<void> {
    const id = this.projectId
    if (!id) {
      this.viewState = 'idle'
      return
    }
    if (this.#viewLoading) {
      this.#viewStale = true
      return
    }
    this.#viewLoading = true
    if (visibly) this.viewState = 'loading'
    try {
      const view = await this.#api.getProjectView(id)
      if (this.projectId === id) {
        this.view = view
        this.viewState = 'ready'
      }
    } catch (error) {
      if (this.projectId === id && !this.view) {
        this.viewError = errorMessage(error)
        this.viewState = 'error'
      }
    } finally {
      this.#viewLoading = false
      if (this.#viewStale || this.projectId !== id) {
        this.#viewStale = false
        void this.#loadView(this.projectId !== id)
      }
    }
  }

  /** Opens a card, or closes the open one. */
  async openCard(id: string | null): Promise<void> {
    if (id === this.cardId) return
    this.cardId = id
    this.card = null
    await this.#loadCard(true)
  }

  async #loadCard(visibly: boolean): Promise<void> {
    const id = this.cardId
    if (!id) {
      this.cardState = 'idle'
      return
    }
    if (visibly) this.cardState = 'loading'
    try {
      const card = await this.#api.getCard(id)
      if (this.cardId === id) {
        this.card = card
        this.cardState = 'ready'
      }
    } catch (error) {
      if (this.cardId === id && !this.card) {
        this.cardError = errorMessage(error)
        this.cardState = 'error'
      }
    }
  }

  // ---- lookups -------------------------------------------------------------

  /** A project with the brand and stream it sits in. */
  path(projectId: string | null): ProjectPath | null {
    for (const brand of this.tree?.brands ?? []) {
      for (const stream of brand.streams) {
        const project = stream.projects.find((candidate) => candidate.id === projectId)
        if (project) return { brand, stream, project }
      }
    }
    return null
  }

  category(id: string): CategoryView | null {
    return this.view?.categories.find((category) => category.id === id) ?? null
  }

  // ---- changes -------------------------------------------------------------

  /**
   * Runs a change against the vault. A failure is shown to the user (the
   * message named by `failKey`, with the reason) and resolves undefined;
   * what is on show is reloaded so an optimistic update is undone.
   */
  async attempt<T>(failKey: string, change: (api: RepoApi) => Promise<T>): Promise<T | undefined> {
    try {
      return await change(this.#api)
    } catch (error) {
      showToast(t(failKey, { error: errorMessage(error) }), 'error')
      this.reload()
      return undefined
    }
  }

  /** Moves (or with `copy`, duplicates) a card to sit before another in a category. */
  async placeCard(cardId: string, fromCategoryId: string, toCategoryId: string, before: DropTarget, copy = false): Promise<void> {
    const beforeId = before === DROP_END ? '' : before
    if (copy) {
      await this.attempt('error.copy', (api) => api.copyCard(cardId, toCategoryId, beforeId))
      return
    }
    const from = this.category(fromCategoryId)
    const to = this.category(toCategoryId)
    const card = from?.cards.find((candidate) => candidate.id === cardId)
    if (from && to && card) {
      // Show it where it was dropped at once; the server's answer follows.
      if (from === to) {
        to.cards = [...reorder(to.cards, cardId, before)]
      } else {
        from.cards = from.cards.filter((candidate) => candidate.id !== cardId)
        const rest = to.cards.filter((candidate) => candidate.id !== cardId)
        const at = before === DROP_END ? -1 : rest.findIndex((candidate) => candidate.id === before)
        to.cards = at < 0 ? [...rest, card] : [...rest.slice(0, at), card, ...rest.slice(at)]
      }
    }
    await this.attempt('error.move', (api) => api.moveCard(cardId, fromCategoryId, toCategoryId, beforeId))
  }

  /** Reorders the project's categories. */
  async placeCategory(categoryId: string, before: DropTarget): Promise<void> {
    const view = this.view
    if (!view) return
    const next = reorder(view.categories, categoryId, before)
    if (next === view.categories) return
    view.categories = [...next]
    await this.attempt('error.move', (api) => api.reorderCategories(view.project.id, next.map((category) => category.id)))
  }

  // ---- the feed --------------------------------------------------------------

  #onEvent<K extends keyof RepoEvents>(topic: K, payload: RepoEvents[K]): void {
    switch (topic) {
      case 'tree.changed':
        void this.loadTree()
        void this.#loadView(false)
        break
      case 'project.changed':
        if ((payload as RepoEvents['project.changed']).project_id === this.projectId) void this.#loadView(false)
        break
      case 'card.updated':
        this.#cardUpdated(payload as RepoEvents['card.updated'])
        break
      case 'card.deleted':
        this.#cardDeleted((payload as RepoEvents['card.deleted']).card_id)
        break
    }
  }

  #cardUpdated({ card, summary }: RepoEvents['card.updated']): void {
    for (const category of this.view?.categories ?? []) {
      const at = category.cards.findIndex((candidate: CardSummary) => candidate.id === summary.id)
      if (at >= 0) category.cards[at] = summary
    }
    if (this.card && this.card.card.id === card.id) this.card = { ...this.card, card }
  }

  #cardDeleted(id: string): void {
    for (const category of this.view?.categories ?? []) {
      category.cards = category.cards.filter((candidate) => candidate.id !== id)
    }
  }
}
