<script lang="ts">
  import { BookmarkCheck, ChevronDown, ChevronUp, Trash2, X } from 'lucide-svelte'
  import { tick, untrack } from 'svelte'
  import type { ChatMessage, ChatRef, ModelRef } from '../../lib/api/contract.gen'
  import type { SendOptions } from '../../lib/chat/session.svelte'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { t } from '../../lib/i18n'
  import { ai } from '../../lib/llm/ai.svelte'
  import { errorMessage, showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import ModelChoiceSelect from '../ai/ModelChoiceSelect.svelte'
  import LoadError from '../LoadError.svelte'
  import ChatComposer from './ChatComposer.svelte'
  import ChatMessageRow from './ChatMessageRow.svelte'
  import ChatTurnStatus from './ChatTurnStatus.svelte'

  // A chat with the AI about a card or a project: the messages, the
  // answer as it is written, and the field to write in. The same panel
  // serves both; what it is about is in `chat`.
  interface Props {
    vault: VaultStore
    chat: ChatRef
    /** What the chat is about, by name. */
    subject: string
    /** Left out where something else closes it. */
    onclose?: () => void
    /** What the close button says it does: closing the chat, or (an open card's chat) the card itself. */
    closeLabel?: string
  }
  let { vault, chat, subject, onclose, closeLabel }: Props = $props()

  const session = $derived(vault.chats.session(chat))
  let busy = $state(false)
  let list = $state<HTMLElement | null>(null)
  const bookmarks = $derived(session.messages.filter((message) => message.bookmarked))
  let bookmarkAt = -1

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

  // What is new is what the user came for: the list follows it down.
  $effect(() => {
    void [session.messages.length, session.turn?.text, session.loadState]
    void tick().then(() => {
      if (list) list.scrollTop = list.scrollHeight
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

  async function clear(): Promise<void> {
    const sure = await askConfirm({ title: t('chat.clear.title', { subject }), message: t('chat.clear.message'), confirmLabel: t('chat.clear.confirm') })
    if (sure) await attempt('chat.error.clear', () => session.clear())
  }

  function jump(step: number): void {
    if (bookmarks.length === 0) return
    bookmarkAt = (bookmarkAt + step + bookmarks.length) % bookmarks.length
    document.getElementById(`chat-message-${bookmarks[bookmarkAt]?.id}`)?.scrollIntoView({ block: 'center' })
  }
</script>

<section class="chat" aria-label={t('chat.title')}>
  <header>
    <h2>{t('chat.title')}</h2>
    <span class="subject">{subject}</span>
    {#if ai.mode !== 'edit'}
      <span class="mode" title={t(`chat.mode.${ai.mode}_hint`)}>{t(`chat.mode.${ai.mode}`)}</span>
    {/if}
    <span class="jump" role="group" aria-label={t('chat.bookmark.title')}>
      <BookmarkCheck size={14} />
      <button class="icon-btn small" title={t('chat.bookmark.previous')} aria-label={t('chat.bookmark.previous')} disabled={bookmarks.length === 0} onclick={() => jump(-1)}><ChevronUp size={14} /></button>
      <button class="icon-btn small" title={t('chat.bookmark.next')} aria-label={t('chat.bookmark.next')} disabled={bookmarks.length === 0} onclick={() => jump(1)}><ChevronDown size={14} /></button>
    </span>
    <button class="icon-btn" title={t('chat.clear.open')} aria-label={t('chat.clear.open')} disabled={busy || session.running || session.messages.length === 0} onclick={() => void clear()}><Trash2 size={16} /></button>
    {#if onclose}
      <button class="icon-btn" title={closeLabel ?? t('chat.close')} aria-label={closeLabel ?? t('chat.close')} onclick={onclose}><X size={16} /></button>
    {/if}
  </header>
  <div class="model">
    <ModelChoiceSelect
      value={session.model}
      routing={ai.routing}
      providers={ai.providers}
      label={t('chat.model.label')}
      inheritLabel={t('chat.model.default')}
      tiers
      disabled={busy || session.running || ai.configured !== true}
      onchange={(model: ModelRef) => void attempt('chat.error.model', () => session.setModel(model))}
    />
  </div>

  <div class="messages" bind:this={list}>
    {#if session.loadState === 'error'}
      <LoadError message={t('chat.error.load', { error: session.error })} onretry={() => void session.retry()} />
    {:else if session.loadState === 'loading'}
      <p class="empty-note">{t('common.loading')}</p>
    {:else}
      {#if session.messages.length === 0 && !session.turn}
        <p class="empty-note">{t(chat.kind === 'project' ? 'chat.empty_project' : 'chat.empty_card')}</p>
      {/if}
      {#each session.messages as message (message.id)}
        <ChatMessageRow {message} {busy} onbookmark={(marked) => void attempt('chat.error.bookmark', () => session.bookmark(marked))} onsettle={(of, accept, reject) => void settle(of, accept, reject)} />
      {/each}
      {#if session.turn}
        <ChatTurnStatus turn={session.turn} onstop={() => void attempt('chat.error.stop', () => session.stop())} />
      {/if}
    {/if}
  </div>

  <ChatComposer {session} {blocked} onsend={send} />
</section>

<style>
  .chat {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
  }
  header {
    display: flex;
    flex: none;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-2) var(--space-2) var(--space-2) var(--space-3);
    border-bottom: 1px solid var(--border);
  }
  h2 {
    margin: 0;
    font-size: var(--text-md);
  }
  .subject {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    color: var(--text-muted);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .mode {
    flex: none;
    padding: 0 var(--space-2);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
    font-size: var(--text-sm);
  }
  .jump {
    display: flex;
    flex: none;
    align-items: center;
    color: var(--text-muted);
  }
  .model {
    flex: none;
    padding: var(--space-2) var(--space-3);
    border-bottom: 1px solid var(--border);
  }
  .messages {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: var(--space-3);
    min-height: 0;
    padding: var(--space-3);
    overflow: auto;
  }
</style>
