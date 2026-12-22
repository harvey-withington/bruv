<script lang="ts">
  import { ListChecks, MessageCircle, PencilLine, Send, Sparkles } from 'lucide-svelte'
  import type { Snippet } from 'svelte'
  import type { AIMode } from '../../lib/api/contract.gen'
  import { enterKey, sendsOn } from '../../lib/chat/enterKey.svelte'
  import { chatPanel } from '../../lib/chat/panel.svelte'
  import type { ChatSession, SendOptions } from '../../lib/chat/session.svelte'
  import { t } from '../../lib/i18n'

  // Where a message to the AI is typed, as 1.0's: the field, and beside it
  // the AI's mode (pressed, it moves to the next) over Send. A card's chat
  // also has Create with AI. Enter does what this device chose, as in
  // UNCLI's chats (lib/chat/enterKey): a new line, with Ctrl+Enter or the
  // button sending, or it sends, with Shift+Enter a new line. What is
  // typed is kept until it is sent. When the chat can't be used the field
  // stays, off, described by the line saying what is missing.
  interface Props {
    session: ChatSession
    mode: AIMode
    /** Nothing can be sent; `describedby` names the line that says why. */
    blocked?: boolean
    describedby?: string
    /** What floats over the top edge: 1.0's question and bookmark steps. */
    nav?: Snippet
    onsend: (options: SendOptions) => void
    onmode: () => void
  }
  let { session, mode, blocked = false, describedby, nav, onsend, onmode }: Props = $props()

  const MAX_HEIGHT = 150
  const MODE_ICONS = { edit: PencilLine, suggest: ListChecks, chat: MessageCircle } as const
  const ModeIcon = $derived(MODE_ICONS[mode])
  const project = $derived(session.ref.kind === 'project')
  const ready = $derived(!blocked && !session.running && !session.sending && session.draft.trim() !== '')
  let field = $state<HTMLTextAreaElement | null>(null)

  // The field grows with what is typed, up to 1.0's 150px, and shrinks back once it is sent.
  $effect(() => {
    void session.draft
    if (!field) return
    field.style.height = 'auto'
    field.style.height = `${Math.min(field.scrollHeight, MAX_HEIGHT)}px`
  })

  function send(populate = false): void {
    if (!ready) return
    onsend(project ? { contextLevel: chatPanel.contextLevel } : populate ? { populate: true } : {})
  }

  function onkeydown(event: KeyboardEvent): void {
    if (!sendsOn(enterKey.choice, event)) return
    event.preventDefault()
    // The dialog or panel around the field has its own use for Enter.
    event.stopPropagation()
    send()
  }
</script>

<div class="chat-input-wrapper">
  {@render nav?.()}
  <div class="chat-input-row">
    <textarea
      bind:this={field}
      rows="2"
      aria-label={t('chat.compose.label')}
      aria-describedby={blocked ? describedby : undefined}
      placeholder={t(`chat.compose.placeholder.${enterKey.choice}`)}
      enterkeyhint={enterKey.choice === 'send' ? 'send' : 'enter'}
      disabled={blocked}
      bind:value={session.draft}
      {onkeydown}
    ></textarea>
    <div class="chat-actions-col">
      <button class="mode-btn mode-{mode}" title={t(`chat.mode.${mode}_hint`)} onclick={onmode}><ModeIcon size={11} />{t(`chat.mode.${mode}`)}</button>
      {#if !project}
        <button class="mode-btn" disabled={!ready} title={t('chat.populate_hint')} aria-label={t('chat.populate')} onclick={() => send(true)}><Sparkles size={11} /></button>
      {/if}
      <button class="chat-send-btn" disabled={!ready} onclick={() => send()}><Send size={14} />{t('chat.send')}</button>
    </div>
  </div>
</div>

<style>
  .chat-input-wrapper {
    position: relative;
    flex-shrink: 0;
    border-top: 1px solid var(--border-muted);
  }
  .chat-input-row {
    display: flex;
    align-items: stretch;
    gap: 6px;
    padding: 0.65rem 0.75rem 0.5rem;
  }
  textarea {
    flex: 1;
    min-height: 52px;
    max-height: 150px;
    padding: 6px 10px;
    overflow-y: auto;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-elevated);
    color: var(--text-primary);
    font-family: inherit;
    font-size: 0.85rem;
    line-height: 1.4;
    resize: none;
  }
  textarea:focus {
    border-color: var(--accent);
    outline: none;
  }
  .chat-actions-col {
    display: flex;
    flex-direction: column;
    flex-shrink: 0;
    gap: 4px;
    width: 72px;
  }
  .mode-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 4px;
    width: 100%;
    padding: 4px 0;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-elevated);
    color: var(--text-muted);
    font-size: 0.7rem;
    font-weight: 500;
    cursor: pointer;
    transition:
      color 0.15s,
      border-color 0.15s,
      background 0.15s;
  }
  .mode-btn:hover:not(:disabled) {
    color: var(--text-primary);
  }
  .mode-btn:disabled {
    opacity: 0.4;
    cursor: default;
  }
  .mode-btn.mode-chat {
    border-color: color-mix(in srgb, var(--success) 50%, transparent);
    color: var(--success);
  }
  .mode-btn.mode-suggest {
    border-color: color-mix(in srgb, var(--warning) 50%, transparent);
    color: var(--warning);
  }
  .mode-btn.mode-edit {
    border-color: color-mix(in srgb, var(--danger) 50%, transparent);
    color: var(--danger);
  }
  .chat-send-btn {
    display: flex;
    flex: 1;
    align-items: center;
    justify-content: center;
    gap: 4px;
    width: 100%;
    border: none;
    border-radius: 6px;
    background: var(--accent);
    color: var(--on-color);
    font-size: 0.7rem;
    font-weight: 500;
    cursor: pointer;
  }
  .chat-send-btn:hover:not(:disabled) {
    background: var(--accent-hover);
  }
  .chat-send-btn:disabled {
    opacity: 0.4;
    cursor: default;
  }
</style>
