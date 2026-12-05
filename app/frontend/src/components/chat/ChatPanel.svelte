<script lang="ts">
  import { tick, untrack } from 'svelte'
  import type { AIMode, ChatMessage, ChatRef, ModelRef } from '../../lib/api/contract.gen'
  import type { SendOptions } from '../../lib/chat/session.svelte'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { ai } from '../../lib/llm/ai.svelte'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import LoadError from '../LoadError.svelte'
  import ChatComposer from './ChatComposer.svelte'
  import ChatHeader from './ChatHeader.svelte'
  import ChatMessageRow from './ChatMessageRow.svelte'
  import ChatNav from './ChatNav.svelte'
  import ChatTurnStatus from './ChatTurnStatus.svelte'

  // A chat with the AI about a card or a project, as 1.0's chat panel: the
  // header, the messages, the answer as it is written, and the field to
  // write in. The same panel serves both; what it is about is in `chat`.
  interface Props {
    vault: VaultStore
    chat: ChatRef
    /** Left out where something else closes it. */
    onclose?: () => void
    /** What the close button says it does: closing the chat, or (an open card's chat) the card itself. */
    closeLabel?: string
  }
  let { vault, chat, onclose, closeLabel }: Props = $props()

  const id = $props.id()
  const NEXT_MODE: Record<AIMode, AIMode> = { edit: 'suggest', suggest: 'chat', chat: 'edit' }
  // Within this of the bottom the reader is still at it, and the list follows what is new.
  const FOLLOW_SLACK = 120

  const session = $derived(vault.chats.session(chat))
  const project = $derived(chat.kind === 'project')
  let busy = $state(false)
  let list = $state<HTMLElement | null>(null)
  /** When the turn Stop was pressed for started: it says Stopping… until that turn ends. */
  let stoppedTurn = $state('')
  const stopping = $derived(session.turn !== null && stoppedTurn === session.turn.started_at)

  const blocked = $derived.by(() => {
    if (ai.error) return t('chat.blocked.error', { error: ai.error })
    if (ai.configured === false) return t('chat.blocked.no_model')
    return ''
  })

  $effect(() => {
    const opened = session
    untrack(() => {
      void ai.ensure()
      void opened.load()
    })
  })

  // What is new is what the user came for: the list follows it down,
  // unless the reader has scrolled up to read something again.
  $effect(() => {
    void [session.messages.length, session.turn?.text, session.loadState]
    const follow = !list || list.scrollHeight - list.scrollTop - list.clientHeight < FOLLOW_SLACK
    void tick().then(() => {
      if (follow && list) list.scrollTop = list.scrollHeight
    })
  })

  /** Runs a change to the chat, showing a failure as a toast. */
  async function attempt(failKey: string, change: () => Promise<unknown>): Promise<boolean> {
    busy = true
    try {
      await change()
      return true
    } catch (error) {
      showToast(t(failKey, { error: errorMessage(error) }), 'error')
      return false
    } finally {
      busy = false
    }
  }

  const send = (options: SendOptions) => void attempt('chat.error.send', () => session.send(options))

  async function settle(message: ChatMessage, accept: string[], reject: string[]): Promise<void> {
    let settled: ChatMessage | undefined
    if (!(await attempt('chat.error.apply', async () => (settled = await session.settle(message.id, accept, reject))))) return
    const refused = settled?.pending_edits?.filter((edit) => accept.includes(edit.id) && edit.status === 'failed').length ?? 0
    if (refused > 0) showToast(t('chat.edits.some_failed', { count: refused }), 'error')
  }

  async function stop(): Promise<void> {
    const turn = session.turn
    if (!turn) return
    stoppedTurn = turn.started_at
    if (!(await attempt('chat.error.stop', () => session.stop()))) stoppedTurn = ''
  }

  async function clear(): Promise<void> {
    const sure = await askConfirm({ title: t('chat.clear.title'), confirmLabel: t('chat.clear.confirm') })
    if (sure && (await attempt('chat.error.clear', () => session.clear()))) showToast(t('chat.cleared'), 'success')
  }

  /** Moves the AI to its next mode (Edit, Suggest, Chat), for every chat, as 1.0's button did. */
  const cycleMode = () => void attempt('chat.error.mode', () => ai.setMode(NEXT_MODE[ai.mode]))
</script>

<section class="chat-panel" class:hosted={project} aria-label={t(project ? 'chat.project_title' : 'chat.title')}>
  <ChatHeader
    {project}
    count={session.messages.length}
    model={session.model}
    locked={busy || session.running || ai.configured !== true}
    onmodel={(model: ModelRef) => void attempt('chat.error.model', () => session.setModel(model))}
    {onclose}
    {closeLabel}
  />

  {#if blocked}
    <div class="chat-banner" id="{id}-why">{blocked}</div>
  {/if}

  <div class="chat-messages" bind:this={list}>
    {#if session.loadState === 'error'}
      <LoadError message={t('chat.error.load', { error: session.error })} onretry={() => void session.retry()} />
    {:else if session.loadState === 'loading'}
      <div class="chat-empty">{t('common.loading')}</div>
    {:else}
      {#if session.messages.length === 0 && !session.turn}
        <div class="chat-empty">{t('chat.empty')}</div>
      {/if}
      {#each session.messages as message (message.id)}
        <ChatMessageRow {message} {project} {busy} onsettle={(of, accept, reject) => void settle(of, accept, reject)} />
      {/each}
      {#if session.turn}
        <ChatTurnStatus turn={session.turn} {stopping} onstop={() => void stop()} />
      {/if}
    {/if}
  </div>

  <ChatComposer {session} mode={ai.mode} blocked={blocked !== ''} describedby="{id}-why" onsend={send} onmode={cycleMode}>
    {#snippet nav()}
      <ChatNav
        {list}
        messages={session.messages}
        clearable={session.messages.length > 0 && !busy && !session.running}
        onbookmark={(message) => void attempt('chat.error.bookmark', () => session.bookmark(message))}
        onclear={() => void clear()}
      />
    {/snippet}
  </ChatComposer>
</section>

<style>
  .chat-panel {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
    background: var(--bg-surface);
  }
  /* A project's chat sits in the side panel beside the board, as 1.0's
     hosted chat did: the base colour and a slightly tighter header. */
  .hosted {
    background: var(--bg-base);
  }
  .hosted :global(.chat-header) {
    padding: 0.55rem 0.75rem;
  }
  .chat-banner {
    flex-shrink: 0;
    padding: 0.5rem 0.75rem;
    border-bottom: 1px solid var(--border-muted);
    background: var(--bg-elevated);
    color: var(--text-muted);
    font-size: 0.75rem;
    line-height: 1.4;
  }
  .chat-messages {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: 6px;
    min-height: 0;
    padding: 0.75rem;
    overflow-y: auto;
    scrollbar-gutter: stable;
    background: var(--bg-surface);
  }
  .chat-empty {
    padding: 2rem 0.5rem;
    color: var(--text-muted);
    font-size: 0.8rem;
    text-align: center;
  }
</style>
