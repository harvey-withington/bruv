// One open vault as the UI sees it: the tree, the project on show, the
// open card, kept current by the vault's event feed. Components read this
// and call its methods; they never hold their own copy of server data.
import { untrack } from 'svelte'
import { Chats } from './chat/session.svelte'
import { Agents } from './agents/agents.svelte'
import { Captures } from './capture/captures.svelte'
import { t } from './i18n'
import { MCPServerList } from './mcp/servers.svelte'
import { Stage } from './slides/stage.svelte'
import type { RepoBackend } from './api/client'
import type { Activity, Block, Brand, Card, CardDetail, CardEdit, CardSearchResult, CardSummary, CardTemplate, CardTypeInfo, ChatRef, Category, CategoryView, Comment, Project, ProjectExport, ProjectFromCard, ProjectTag, ProjectView, PromotedProject, RecentCard, RepoApi, RepoEvents, Stream, Tree, TrelloBoardImport, TrelloCardImportResult, TrelloImportResult } from './api/contract.gen'
import type { FeedState } from './api/events'
import { readBase64 } from './files'
import { DROP_END, reorder, type DropTarget } from './reorder'
import { SaveQueue } from './saveQueue'
import { formatAttachmentRef } from './transfer/attachmentRefs'
import { CardLabels } from './cardLabels.svelte'
import { devicePreferences } from './devicePreferences.svelte'
import { LiveList } from './liveList.svelte'
import { projectLabel } from './pins'
import { errorMessage, showToast } from './toast.svelte'
import { UnfiledCards } from './unfiled.svelte'
import { Workspaces } from './workspace/workspaces.svelte'
import type { DocumentSource } from './workspace/document.svelte'

export type LoadState = 'idle' | 'loading' | 'ready' | 'error'

export interface ProjectPath {
  brand: Brand
  stream: Stream
  project: Project
}

/** A category with everything above it. */
export interface CategoryPath extends ProjectPath {
  category: Category
}

/** The card as it will be once an edit is saved. */
export function withEdit(card: Card, edit: CardEdit): Card {
  const next = { ...card }
  if (typeof edit.title === 'string') next.title = edit.title
  if (typeof edit.description === 'string') next.description = edit.description
  if (typeof edit.due_date === 'string') next.due_date = edit.due_date || null
  if (edit.tags) next.tags = edit.tags
  if (edit.project_tag_ids) next.labels = edit.project_tag_ids
  if (edit.blocks) next.blocks = edit.blocks
  return next
}

export class VaultStore {
  readonly repoId: string
  readonly #api: RepoApi
  readonly #resolve: (path: string) => string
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
  /** True while an edit to the open card is on its way to the vault. */
  cardSaving = $state(false)
  /** A card created a moment ago and not yet named: closing it untouched throws it away. */
  freshCardId = $state<string | null>(null)
  /** The category a card was opened from (its column on the board), as 1.0 kept it: the card dialog leads with the card's pin there and offers the types it takes. */
  openedFrom = $state<{ cardId: string; categoryId: string } | null>(null)

  /** What a link to a card says now: its current title and place. */
  readonly labels: CardLabels

  /** The cards filed nowhere: the Inbox. */
  readonly unfiled: UnfiledCards
  /** The cards changed last, with where each is filed: the Inbox's Recently Updated. Read once the Inbox asks. */
  readonly recent: LiveList<RecentCard>
  /** What was done to cards lately: the Inbox's Activity. Read once the Inbox asks. */
  readonly activity: LiveList<Activity>

  /** The folders of real files projects are connected to. */
  readonly workspaces: Workspaces
  readonly chats: Chats
  readonly captures: Captures
  readonly agents: Agents
  /** The vault's MCP servers: programs whose tools its agents may be given. */
  readonly mcp: MCPServerList
  readonly stage: Stage

  /** The comments on the open card, oldest first. */
  comments = $state<Comment[]>([])
  /** The vault's card types, built-in ones first. */
  cardTypes = $state<CardTypeInfo[]>([])
  /** The vault's card templates: the fields a card of a type starts with. */
  cardTemplates = $state<CardTemplate[]>([])
  /** The colour each tag name has across the vault. */
  tagColors = $state<Record<string, string>>({})

  feed = $state<FeedState>('connecting')

  /** Told which cards' and projects' chats went with them: the session deletes this computer's CLIs' own. */
  onChatsDeleted: (chats: readonly ChatRef[]) => void = () => {}

  constructor(repoId: string, backend: RepoBackend) {
    this.repoId = repoId
    this.#api = backend.api
    this.#resolve = backend.resolve
    this.unfiled = new UnfiledCards(() => this.#api.listUnfiledCards())
    this.recent = new LiveList(() => this.#api.listRecentCards(devicePreferences.recentLimit))
    this.activity = new LiveList(() => this.#api.listActivity(devicePreferences.activityLimit))
    this.labels = new CardLabels(async (cardId) => {
      const { card, category_ids } = await this.#api.getCard(cardId)
      const path = this.categoryPath(category_ids[0] ?? '')
      return { title: card.title, context: path ? projectLabel(path) : '' }
    })
    this.chats = new Chats(backend.api)
    this.captures = new Captures(backend.api)
    this.agents = new Agents(backend.api)
    this.mcp = new MCPServerList(backend.api)
    this.stage = new Stage(backend.api, backend.resolve)
    this.workspaces = new Workspaces(repoId, backend.api, backend.resolve, (failKey, change) => this.attempt(failKey, change))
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
    void this.loadCatalog()
    void this.unfiled.refresh()
    this.#refreshInbox()
    void this.#loadView(false)
    void this.#loadCard(false)
    this.workspaces.reload()
    this.captures.cardsChanged()
    this.agents.reload()
    this.mcp.changed()
    this.stage.reset()
  }

  /** Reads the Inbox's two feeds again, if the Inbox has asked for them. */
  #refreshInbox(): void {
    if (this.recent.wanted) void this.recent.refresh()
    if (this.activity.wanted) void this.activity.refresh()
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

  /** Loads what cards everywhere are described with: the card types and the tag colours. */
  async loadCatalog(): Promise<void> {
    await Promise.all([this.#loadCardTypes(), this.#loadTagColors()])
  }

  async #loadCardTypes(): Promise<void> {
    try {
      const [types, templates] = await Promise.all([this.#api.listCardTypes(), this.#api.listCardTemplates()])
      // Each id once, the first kept: a server from before it did this itself
      // listed an older vault's own "task" beside the built-in one, and a
      // repeated id stops every list keyed by it (the type menu among them).
      this.cardTypes = types.filter((type, index) => types.findIndex((other) => other.id === type.id) === index)
      this.cardTemplates = templates
    } catch (error) {
      showToast(t('error.load_types', { error: errorMessage(error) }), 'error')
    }
  }

  async #loadTagColors(): Promise<void> {
    try {
      this.tagColors = await this.#api.getTagColors()
    } catch {
      // Tags without their colours are still tags; the next change tries again.
    }
  }

  /**
   * Puts a project on show, or none; the one on show again only if it
   * failed to load. Untracked: an effect that calls this must not run again
   * because the load failed, or it would ask the server again for ever.
   */
  async showProject(id: string | null): Promise<void> {
    if (untrack(() => id === this.projectId && this.viewState !== 'error')) return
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
    this.cardSaving = false
    this.comments = []
    await Promise.all([this.#loadCard(true), this.#loadComments()])
  }

  async #loadComments(): Promise<void> {
    const id = this.cardId
    if (!id) return
    try {
      const comments = await this.#api.listCardComments(id)
      if (this.cardId === id) this.comments = comments
    } catch {
      // The card itself says so if it cannot be read; comments follow it.
    }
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

  /** Every project in the vault, each with what it sits in. */
  projectPaths(): ProjectPath[] {
    return (this.tree?.brands ?? []).flatMap((brand) => brand.streams.flatMap((stream) => stream.projects.map((project) => ({ brand, stream, project }))))
  }

  /**
   * The category the open card is seen from: the one it was opened from,
   * else its pin on the board on show; none in the Inbox.
   */
  get cardCategoryId(): string | null {
    const detail = this.card
    if (!detail) return null
    if (this.openedFrom?.cardId === detail.card.id) return this.openedFrom.categoryId
    return detail.category_ids.find((id) => this.category(id) !== null) ?? null
  }

  category(id: string): CategoryView | null {
    return this.view?.categories.find((category) => category.id === id) ?? null
  }

  /** Every category in the vault, each with what it sits in. */
  categoryPaths(): CategoryPath[] {
    return (this.tree?.brands ?? []).flatMap((brand) =>
      brand.streams.flatMap((stream) => stream.projects.flatMap((project) => project.categories.map((category) => ({ brand, stream, project, category })))),
    )
  }

  categoryPath(id: string): CategoryPath | null {
    return this.categoryPaths().find((path) => path.category.id === id) ?? null
  }

  cardType(id: string): CardTypeInfo | null {
    return this.cardTypes.find((type) => type.id === id) ?? null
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

  /** Makes a project of a card; the card is filed in it and stays wherever else it is. */
  promoteCard(cardId: string, draft: ProjectFromCard): Promise<PromotedProject | undefined> {
    return this.attempt('error.promote', (api) => api.createProjectFromCard(cardId, draft))
  }

  /** Makes a project in a stream of a Trello board's export, and has the tree show it. */
  async importTrelloBoard(streamId: string, draft: TrelloBoardImport): Promise<TrelloImportResult | undefined> {
    const result = await this.attempt('trello.error', (api) => api.createProjectFromTrello(streamId, draft))
    if (result) await this.loadTree()
    return result
  }

  /** Makes a card at the end of a category of a single Trello card's export, with the Trello key and token the server has saved. */
  importTrelloCard(categoryId: string, json: string): Promise<TrelloCardImportResult | undefined> {
    return this.attempt('transfer.import_error', (api) => api.createCardFromTrello(categoryId, { json }))
  }

  /** The project on show as one document, for saving as a file. */
  async exportProject(): Promise<ProjectExport | undefined> {
    const id = this.projectId
    return id ? this.attempt('export.error', (api) => api.exportProject(id)) : undefined
  }

  /** Runs a change to the tags of the project on show, and shows what it leaves. */
  async changeProjectTags(failKey: string, change: (api: RepoApi, projectId: string) => Promise<ProjectTag[]>): Promise<boolean> {
    const view = this.view
    if (!view) return false
    const tags = await this.attempt(failKey, (api) => change(api, view.project.id))
    if (tags === undefined) return false
    if (this.view === view) view.tags = tags
    return true
  }

  /** The cards the vault's search finds for some words. A failure is the caller's to handle. */
  searchCards(query: string, limit: number): Promise<CardSearchResult[]> {
    return this.#api.searchCards(query, limit)
  }

  /** The cards changed last, newest first. */
  recentCards(limit: number): Promise<RecentCard[]> {
    return this.#api.listRecentCards(limit)
  }

  searchUnfiled(query: string, limit: number): Promise<CardSearchResult[]> {
    return this.#api.searchUnfiledCards(query, limit)
  }

  /** Runs a change to the card types or templates, then reads them again. */
  async changeCatalog<T>(failKey: string, change: (api: RepoApi) => Promise<T>): Promise<T | undefined> {
    const result = await this.attempt(failKey, change)
    if (result !== undefined) await this.#loadCardTypes()
    return result
  }

  // Edits to a card go through one queue per card: the card on show changes
  // at once, saves go out one at a time, and what the server sends back is
  // taken only when nothing newer is waiting.
  readonly #saves = new Map<string, SaveQueue<CardEdit>>()

  #queue(id: string): SaveQueue<CardEdit> {
    let queue = this.#saves.get(id)
    if (!queue) {
      queue = new SaveQueue<CardEdit>(
        async (edit) => {
          const card = await this.#api.updateCard(id, edit)
          if (!queue?.hasWaiting && this.card?.card.id === id) this.card = { ...this.card, card }
        },
        (earlier, later) => ({ ...earlier, ...later }),
      )
      this.#saves.set(id, queue)
    }
    return queue
  }

  /**
   * Changes the open card: shown at once, saved in turn. Resolves false
   * when the save failed; the user has been told and the card reloaded.
   */
  async editCard(edit: CardEdit, failKey = 'error.save'): Promise<boolean> {
    const detail = this.card
    if (!detail) return false
    const id = detail.card.id
    const queue = this.#queue(id)
    this.card = { ...detail, card: withEdit(detail.card, edit) }
    this.cardSaving = true
    const failure = await queue.push(edit)
    if (!queue.busy) {
      this.#saves.delete(id)
      if (this.cardId === id) this.cardSaving = false
    }
    if (failure) {
      showToast(t(failKey, { error: errorMessage(failure.error) }), 'error')
      if (!queue.busy && this.cardId === id) void this.#loadCard(false)
    }
    return failure === null
  }

  /** Changes the open card's blocks; a change that returns the same list saves nothing. */
  async editBlocks(change: (blocks: readonly Block[]) => readonly Block[], failKey = 'error.save'): Promise<boolean> {
    const blocks = this.card?.card.blocks
    if (!blocks) return false
    const next = change(blocks)
    return next === blocks ? true : this.editCard({ blocks: [...next] }, failKey)
  }

  /** Resolves once every edit to the open card has been saved (or has failed). */
  async cardSettled(): Promise<void> {
    await (this.cardId ? this.#saves.get(this.cardId)?.settled() : undefined)
  }

  /** Changes where the open card is filed, then shows where it is now. */
  async refile(change: (api: RepoApi, cardId: string) => Promise<unknown>): Promise<boolean> {
    const id = this.cardId
    if (!id) return false
    const done = await this.attempt('error.pin', async (api) => {
      await change(api, id)
      return true
    })
    if (done) await this.#loadCard(false)
    return done === true
  }

  /** Adds a comment to the open card: the user's own, or with `author` one brought in from a card file. Resolves false when it could not be. */
  async addComment(text: string, author?: string): Promise<boolean> {
    const id = this.cardId
    if (!id) return false
    const comment = await this.attempt('error.comment', (api) => api.createCardComment(id, author ? { author, text } : { text }))
    if (comment && this.cardId === id && !this.comments.some((other) => other.id === comment.id)) this.comments = [...this.comments, comment]
    return comment !== undefined
  }

  async editComment(commentId: string, text: string): Promise<void> {
    const id = this.cardId
    if (!id) return
    const comment = await this.attempt('error.save', (api) => api.updateCardComment(id, commentId, text))
    if (comment && this.cardId === id) this.comments = this.comments.map((other) => (other.id === commentId ? comment : other))
  }

  async deleteComment(commentId: string): Promise<void> {
    const id = this.cardId
    if (!id) return
    const done = await this.attempt('error.delete', async (api) => {
      await api.deleteCardComment(id, commentId)
      return true
    })
    if (done && this.cardId === id) this.comments = this.comments.filter((other) => other.id !== commentId)
  }

  /**
   * Attaches files to the open card, one at a time; a file that fails says
   * so and the rest carry on. Resolves the references (`attachment:<card>/<id>`)
   * of those attached, for a block to show them by.
   */
  async attachFiles(files: readonly File[]): Promise<string[]> {
    const id = this.cardId
    if (!id) return []
    await this.cardSettled()
    const refs: string[] = []
    for (const file of files) {
      try {
        const card = await this.#api.createCardAttachment(id, { name: file.name, data: await readBase64(file) })
        if (this.card?.card.id === id) this.card = { ...this.card, card }
        const added = card.file_attachments?.at(-1) // a new attachment goes last
        if (added) refs.push(formatAttachmentRef({ cardId: id, attachmentId: added.id }))
      } catch (error) {
        showToast(t('error.attach', { name: file.name, error: errorMessage(error) }), 'error')
      }
    }
    return refs
  }

  async removeAttachment(attachmentId: string): Promise<void> {
    const id = this.cardId
    if (!id) return
    await this.cardSettled()
    const card = await this.attempt('error.delete', (api) => api.deleteCardAttachment(id, attachmentId))
    if (card && this.card?.card.id === id) this.card = { ...this.card, card }
  }

  /** An address for an attachment's bytes that works for a few minutes: ask again each time it is needed. */
  async attachmentUrl(attachmentId: string): Promise<string | undefined> {
    const id = this.cardId
    if (!id) return undefined
    const path = await this.attempt('error.attachment_open', (api) => api.getCardAttachmentURL(id, attachmentId))
    return path === undefined ? undefined : this.#resolve(path)
  }

  /** The text of a text attachment of the open card. */
  async attachmentText(attachmentId: string): Promise<string | undefined> {
    const id = this.cardId
    if (!id) return undefined
    return (await this.attempt('error.attachment_open', (api) => api.getCardAttachmentText(id, attachmentId)))?.content
  }

  /** A text attachment of the open card, as the document editor reads and writes it. */
  attachmentDocument(attachmentId: string): DocumentSource | undefined {
    const id = this.cardId
    return id ? this.#attachmentSource(id, attachmentId) : undefined
  }

  #attachmentSource(cardId: string, attachmentId: string): DocumentSource {
    return {
      open: () => this.#api.getCardAttachmentText(cardId, attachmentId),
      stamp: () => this.#api.getCardAttachmentStamp(cardId, attachmentId),
      save: (content, expectedHash) => this.#api.updateCardAttachmentText(cardId, attachmentId, { content, expected_hash: expectedHash }),
      // 1.0's Save as: the text becomes a new attachment of the same card.
      saveAs: async (name, content) => {
        const card = await this.#api.createCardAttachment(cardId, { name, data: await readBase64(new Blob([content])) })
        if (this.card?.card.id === cardId) this.card = { ...this.card, card }
        const copy = card.file_attachments?.at(-1) // a new attachment goes last
        if (!copy) throw new Error(t('error.attachment_copy', { name }))
        return { source: this.#attachmentSource(cardId, copy.id), path: copy.name }
      },
    }
  }

  /** Makes the open card one of a type (or of none), adding the type's fields it lacks. */
  async applyCardType(typeId: string): Promise<void> {
    const id = this.cardId
    if (!id) return
    await this.cardSettled()
    const card = await this.attempt('error.type', (api) => api.applyCardType(id, typeId))
    if (card && this.card?.card.id === id) this.card = { ...this.card, card }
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
        this.labels.forget()
        void this.loadTree()
        void this.#loadView(false)
        void this.unfiled.refresh()
        this.#refreshInbox()
        break
      case 'project.changed':
        void this.unfiled.refresh()
        this.#refreshInbox()
        if ((payload as RepoEvents['project.changed']).project_id === this.projectId) void this.#loadView(false)
        break
      case 'card.updated':
        void this.unfiled.refresh()
        this.#refreshInbox()
        this.captures.cardsChanged()
        this.agents.cardsChanged()
        this.stage.cardUpdated((payload as RepoEvents['card.updated']).card)
        this.#cardUpdated(payload as RepoEvents['card.updated'])
        break
      case 'card.deleted':
        void this.unfiled.refresh()
        this.#refreshInbox()
        this.captures.cardsChanged()
        this.agents.cardsChanged()
        this.stage.cardDeleted((payload as RepoEvents['card.deleted']).card_id)
        this.labels.forget((payload as RepoEvents['card.deleted']).card_id)
        this.#cardDeleted((payload as RepoEvents['card.deleted']).card_id)
        break
      case 'chats.deleted':
        this.onChatsDeleted((payload as RepoEvents['chats.deleted']).chats)
        break
      case 'comments.changed':
        this.#refreshInbox()
        if ((payload as RepoEvents['comments.changed']).card_id === this.cardId) void this.#loadComments()
        break
      case 'cardtypes.changed':
        void this.#loadCardTypes()
        break
      case 'tags.changed':
        void this.#loadTagColors()
        break
      case 'chat.progress':
        this.chats.progress(payload as RepoEvents['chat.progress'])
        break
      case 'chat.changed':
        this.chats.changed(payload as RepoEvents['chat.changed'])
        break
      case 'workspace.changed':
        this.workspaces.workspaceChanged((payload as RepoEvents['workspace.changed']).project_id)
        break
      case 'foldertemplates.changed':
        this.workspaces.templatesChanged()
        break
      case 'repoprefs.changed':
        this.captures.prefsChanged((payload as RepoEvents['repoprefs.changed']).kind)
        this.stage.prefsChanged((payload as RepoEvents['repoprefs.changed']).kind)
        break
      case 'agent.changed':
        this.agents.changed(payload as RepoEvents['agent.changed'])
        break
      case 'agentscheduler.changed':
        this.agents.schedulerChanged(payload as RepoEvents['agentscheduler.changed'])
        break
      case 'mcpservers.changed':
        this.mcp.changed()
        this.agents.toolsChanged()
        break
      case 'deck.live':
        this.stage.liveChanged(payload as RepoEvents['deck.live'])
        break
      case 'presenting.changed':
        this.stage.presentingChanged(payload as RepoEvents['presenting.changed'])
        break
    }
  }

  #cardUpdated({ card, summary }: RepoEvents['card.updated']): void {
    this.labels.retitle(summary.id, summary.title)
    for (const category of this.view?.categories ?? []) {
      const at = category.cards.findIndex((candidate: CardSummary) => candidate.id === summary.id)
      if (at >= 0) category.cards[at] = summary
    }
    // While the card's own edits are in flight their echo would undo the newer ones on show.
    if (this.card && this.card.card.id === card.id && !this.#saves.get(card.id)?.busy) this.card = { ...this.card, card }
  }

  #cardDeleted(id: string): void {
    for (const category of this.view?.categories ?? []) {
      category.cards = category.cards.filter((candidate) => candidate.id !== id)
    }
  }
}
