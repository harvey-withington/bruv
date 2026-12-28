// A chat on UNCLI's engine (decision 0011): what BRUV does for the
// <uncli-chat> element. That covers its sign-in, @mentions of cards,
// bruv: links and what the chat is about with each turn. It also covers
// which of UNCLI's sessions is the chat's now, recorded beside that UNCLI
// (Shell.GetLocalUncliChat): its earlier ones, before its New chat, have
// the same meta. UncliChat mounts the element; this is the logic, without
// Svelte, so it is tested as plain functions.
import type { ChatHost, ComposerControl, Mention, Tone, UncliChat } from '@goodegg/uncli-chat/element'
import type { AIMode, CardSearchResult, ChatRef, LLMConfig, UncliRunsOn, UncliProvider } from '../api/contract.gen'
import { cardLink } from '../mentions.svelte'
import type { EnterKey } from './enterKey.svelte'

/** Link schemes the chat keeps in answers, besides the web's. */
export const UNCLI_LINK_SCHEMES = 'bruv'

/** What a session is for, given to UNCLI when it's made, and the key its
 *  record is kept by: the vault's, and the card's or project's. */
export function chatMeta(repoId: string, chat: ChatRef): string {
  return `bruv/${repoId}/${chat.kind}/${chat.id}`
}

/** Where a chat's session is recorded, and what new ones are made with. */
export interface ChatSessions {
  get(): Promise<string>
  set(session: string): Promise<void>
  /** The chat's name as a session starts: the new session's title, which the user can rename. */
  title(): string
  meta: string
  /** The CLI and model new sessions open on, as chosen now; null: UNCLI's default. */
  runsOn(): UncliRunsOn | null
}

/** A chosen CLI and model, or null for UNCLI's default. */
export function chosenRunsOn(runsOn: UncliRunsOn | null | undefined): UncliRunsOn | null {
  return runsOn?.provider || runsOn?.model ? runsOn : null
}

/** Shows the chat in el: the session it had, or a new one recorded as the chat's. */
export async function openChatSession(el: UncliChat, sessions: ChatSessions): Promise<void> {
  const existing = await sessions.get()
  if (existing) {
    el.session = existing
    return
  }
  await startNewChat(el, sessions)
}

/** Starts a session for the chat on its CLI and model, and records it.
 *  A chosen CLI that can't run now rejects with UNCLI's reason, and no
 *  session is made. */
export async function startNewChat(el: UncliChat, sessions: ChatSessions): Promise<void> {
  const { provider, model } = sessions.runsOn() ?? { provider: '', model: '' }
  const created = await el.newSession('chat', '', model, { meta: sessions.meta, title: sessions.title(), ...(provider ? { provider } : {}) })
  await sessions.set(created)
}

/** How long a page nobody is at waits, after its chat was deleted, for the
 *  page it was deleted on to start the next one. */
export const DELETED_ELSEWHERE_MS = 3000

/** Keeps the chat's recorded session right as the element changes it.
 *  Its New chat is made here, with the meta. A session it started itself
 *  is recorded, and one UNCLI no longer has is replaced. So is a deleted
 *  one, once: UNCLI doesn't say who deleted it, and every page showing the
 *  chat hears. Another page's replacement is shown instead of making a
 *  second, and a chat no longer on record went with its card or project.
 *  Returns the cleanup. */
export function followChatSessions(el: UncliChat, sessions: ChatSessions, onError: (e: unknown) => void): () => void {
  let stopped = false
  const onNewChat = (e: Event) => {
    e.preventDefault()
    void startNewChat(el, sessions).catch(onError)
  }
  const replace = async (gone: string, recorded: string) => {
    if (stopped) return
    if (recorded && recorded !== gone) el.session = recorded
    else await startNewChat(el, sessions)
  }
  const missing = async (gone: string) => replace(gone, await sessions.get())
  const deleted = async (gone: string) => {
    let recorded = await sessions.get()
    if (recorded === gone && !document.hasFocus()) {
      await new Promise((resolve) => setTimeout(resolve, DELETED_ELSEWHERE_MS))
      recorded = await sessions.get()
    }
    if (recorded) await replace(gone, recorded)
  }
  const onMissing = (e: CustomEvent<{ session: string }>) => void missing(e.detail.session).catch(onError)
  const onDeleted = (e: CustomEvent<{ session: string }>) => void deleted(e.detail.session).catch(onError)
  const onNewSession = (e: CustomEvent<{ session: string }>) => void sessions.set(e.detail.session).catch(onError)
  el.addEventListener('uncli-new-chat', onNewChat)
  el.addEventListener('uncli-deleted', onDeleted)
  el.addEventListener('uncli-missing', onMissing)
  el.addEventListener('uncli-new-session', onNewSession)
  return () => {
    stopped = true
    el.removeEventListener('uncli-new-chat', onNewChat)
    el.removeEventListener('uncli-deleted', onDeleted)
    el.removeEventListener('uncli-missing', onMissing)
    el.removeEventListener('uncli-new-session', onNewSession)
  }
}

/** The CLI and model new chats open on, as a device's or a server's settings have them. */
export type UncliChoice = Pick<LLMConfig, 'uncli_runs_on' | 'uncli_project_runs_on'>

/** The same settings, with whether chats a restart cut off carry on. */
export type UncliChatChoice = UncliChoice & Pick<LLMConfig, 'uncli_carry_on'>

/** What a card's or a project's new chat opens on: a project's own choice, else the same as a card's. */
export function runsOnFor(kind: ChatRef['kind'], choice: UncliChoice | null): UncliRunsOn | null {
  return (kind === 'project' ? chosenRunsOn(choice?.uncli_project_runs_on) : null) ?? choice?.uncli_runs_on ?? null
}

// --- Choosing what chats open on (Settings → AI) ---

/** A <select> value for a choice: '' is UNCLI's default. */
export function runsOnValue(r: UncliRunsOn | null | undefined): string {
  const chosen = chosenRunsOn(r)
  return chosen ? JSON.stringify([chosen.provider, chosen.model]) : ''
}

export function parseRunsOn(value: string): UncliRunsOn {
  if (!value) return { provider: '', model: '' }
  const [provider, model] = JSON.parse(value) as [string, string]
  return { provider, model }
}

export interface RunsOnOption {
  value: string
  label: string
  disabled: boolean
}
/** One CLI's choices; a CLI that can't run now is listed, disabled, with why. */
export interface RunsOnGroup {
  label: string
  options: RunsOnOption[]
}

type Translate = (key: string, params?: Record<string, string>) => string

/** The choices for what chats open on, a group per CLI: its default model, then each model. */
export function runsOnGroups(providers: readonly UncliProvider[], t: Translate): RunsOnGroup[] {
  return providers.map((p) => {
    const disabled = !p.ready
    const defaultLabel = p.models.find((m) => m.id === p.default_model)?.label ?? p.default_model ?? ''
    return {
      label: p.ready ? p.name : t('uncli.runs_on.unready', { cli: p.name, reason: p.reason ?? '' }),
      options: [
        {
          value: runsOnValue({ provider: p.id, model: '' }),
          label: defaultLabel ? t('uncli.runs_on.cli_default', { cli: p.name, model: defaultLabel }) : t('uncli.runs_on.cli_picks', { cli: p.name }),
          disabled,
        },
        ...p.models.map((m) => ({ value: runsOnValue({ provider: p.id, model: m.id }), label: `${p.name} · ${m.label}`, disabled })),
      ],
    }
  })
}

// --- What each turn is told (model-facing, so not localized, like
// BRUV's own chat prompts). The chat's board tools come with its whole
// brief (the server's instructions), so a turn is told only what is open. ---

export function cardTurnContext(card: { id: string; title: string; type: string }): string {
  const type = card.type ? `, a ${card.type} card,` : ''
  return `The user has the BRUV card ${cardLink(card.title, card.id)}${type} open beside this chat. Read and change it with the bruv board tools.`
}

export function projectTurnContext(project: { label: string }): string {
  return `The user has the BRUV project "${project.label}" open beside this chat. Read and change its cards with the bruv board tools.`
}

/** What a turn is told: what is open and, in Chat mode, that the board
 *  can't be changed. Told before it tries, since a CLI may end its turn
 *  without a word when a call is refused. */
export function turnContext(about: string, mode: AIMode): string {
  if (mode !== 'chat') return about
  return `${about} BRUV's AI is in Chat mode now, so the board can't be changed: don't call the tools that change it. Asked for a change, say what you would change, and that they can switch to Suggest or Edit mode to have it made.`
}

// --- The Chat / Suggest / Edit control, in the element's message box ---

const MODES: readonly AIMode[] = ['chat', 'suggest', 'edit']
const MODE_LOOK: Record<AIMode, { icon: string; tone: Tone }> = {
  chat: { icon: 'message-circle', tone: 'success' },
  suggest: { icon: 'list-checks', tone: 'warning' },
  edit: { icon: 'pencil-line', tone: 'danger' },
}

/** The AI's mode as a drop-down drawn by UNCLI, for every chat, as the built-in chat's button. */
export function modeControl(mode: AIMode, t: Translate, onChange: (mode: AIMode) => void): ComposerControl {
  return {
    id: 'mode',
    label: t('llm.behaviour.mode'),
    value: mode,
    options: MODES.map((m) => ({ id: m, label: t(`chat.mode.${m}`), hint: t(`chat.mode.${m}_hint`), ...MODE_LOOK[m] })),
    onChange: (id) => {
      const chosen = MODES.find((m) => m === id)
      if (chosen) onChange(chosen)
    },
  }
}

// --- The host hooks ---

export interface ChatHostOptions {
  /** The token BRUV's sign-in in front of /uncli/ wants. */
  token: string
  /** Follows a bruv: link, given what follows "bruv:" ("card:<id>"). */
  follow: (target: string) => void
  searchCards: (query: string) => Promise<CardSearchResult[]>
  /** What the chat is about, told to the model with each turn. */
  context: () => string | null
  /** The message box's own controls (modeControl). */
  controls: ComposerControl[]
  /** What Enter does in the message box, as in BRUV's own chat (lib/chat/enterKey). */
  enter: EnterKey
}

const MENTION_LIMIT = 8

export function chatHost(o: ChatHostOptions): ChatHost {
  return {
    headers: () => ({ Authorization: `Bearer ${o.token}` }),
    openLink: (href) => {
      if (!href.startsWith('bruv:')) return false
      o.follow(href.slice('bruv:'.length))
      return true
    },
    complete: async (query): Promise<Mention[]> => {
      const hits = query.trim() ? await o.searchCards(query.trim()) : []
      return hits.slice(0, MENTION_LIMIT).map((h) => ({ label: h.title, detail: h.project_context || undefined, insert: cardLink(h.title, h.card_id) }))
    },
    turnContext: o.context,
    enter: o.enter,
    composerControls: o.controls,
  }
}
