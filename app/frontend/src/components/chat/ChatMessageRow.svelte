<script lang="ts">
  import { Bookmark, MapPin, Wrench } from 'lucide-svelte'
  import type { ChatMessage } from '../../lib/api/contract.gen'
  import { actionLabel, createdCardId, messageTime, routeLabel, routeReason, usageText } from '../../lib/chat/labels'
  import { t } from '../../lib/i18n'
  import { route } from '../../lib/route.svelte'
  import Markdown from '../Markdown.svelte'
  import ChatEdits from './ChatEdits.svelte'
  import ChatNotice from './ChatNotice.svelte'

  // One message of a chat, as 1.0's bubble: what the user wrote on the
  // right in the accent colour, an answer on the left with what the AI did,
  // the edits it suggests and where it would pin the card, and under it
  // when it was written, by which model and at what cost. A system message
  // carries only a notice.
  interface Props {
    message: ChatMessage
    /** A project's chat: its edits may touch several cards. */
    project?: boolean
    /** A change to the chat is being sent: its buttons wait. */
    busy?: boolean
    onsettle: (message: ChatMessage, accept: string[], reject: string[]) => void
  }
  let { message, project = false, busy = false, onsettle }: Props = $props()

  const mine = $derived(message.role === 'user')
  const pin = $derived(project ? null : (message.pin_suggestion ?? null))
</script>

<article class="chat-msg chat-msg-{message.role}" data-msg-id={message.id} aria-label={t(mine ? 'chat.message.yours' : 'chat.message.ai')}>
  {#if message.bookmarked}
    <span class="chat-msg-bookmark" title={t('chat.nav.bookmarked')}><Bookmark size={11} /></span>
  {/if}
  {#if message.role === 'system' && message.notice}
    <ChatNotice notice={message.notice} />
  {:else}
    <div class="chat-msg-content"><Markdown text={message.content} /></div>
    {#if message.notice}
      <ChatNotice notice={message.notice} footer />
    {/if}
  {/if}

  {#if message.tool_actions?.length}
    <div class="tool-actions">
      {#each message.tool_actions as action, index (index)}
        {@const made = createdCardId(action)}
        <div class="tool-action">
          <Wrench size={10} />
          <span>{actionLabel(action)}</span>
          {#if made}
            <button class="open-card-link" onclick={() => route.openCard(made)}>{t('chat.open_card')}</button>
          {/if}
        </div>
      {/each}
    </div>
  {/if}

  {#if message.pending_edits?.length}
    <ChatEdits edits={message.pending_edits} {project} {busy} onsettle={(accept, reject) => onsettle(message, accept, reject)} />
  {/if}

  {#if pin}
    <div class="pin-suggestion" class:accepted={pin.status === 'accepted'} class:rejected={pin.status === 'rejected'}>
      <div class="pin-suggestion-header"><MapPin size={12} /><span>{t('chat.pin.title')}</span></div>
      <div class="pin-suggestion-breadcrumb">{pin.breadcrumb || pin.category_name}</div>
      {#if pin.reason}
        <div class="pin-suggestion-reason">{pin.reason}</div>
      {/if}
      {#if pin.status === 'accepted'}
        <div class="pin-suggestion-resolved">{t('chat.pin.accepted')}</div>
      {:else if pin.status === 'rejected'}
        <div class="pin-suggestion-resolved">{t('chat.pin.dismissed')}</div>
      {/if}
    </div>
  {/if}

  <span class="chat-msg-time">
    {messageTime(message.timestamp)}
    {#if message.route}
      <span class="chat-msg-model" title={routeReason(message.route)}>· {routeLabel(message.route)}</span>
    {/if}
    {#if message.usage}
      <span>· {usageText(message.usage)}</span>
    {/if}
  </span>
</article>

<style>
  .chat-msg {
    position: relative;
    max-width: 90%;
    padding: 6px 10px;
    border-radius: 8px;
    font-size: 0.85rem;
    line-height: 1.4;
    overflow-wrap: anywhere;
  }
  .chat-msg-user {
    align-self: flex-end;
    background: var(--accent);
    color: var(--on-color);
  }
  .chat-msg-assistant {
    align-self: flex-start;
    background: var(--bg-elevated);
    color: var(--text-primary);
  }
  .chat-msg-system {
    align-self: center;
    max-width: 100%;
    background: none;
    color: var(--text-muted);
    font-size: 0.75rem;
    font-style: italic;
  }
  /* Pinned to the bubble's top corner, outside the text: a disc of the
     panel's colour reads on the accent bubble and the elevated one. */
  .chat-msg-bookmark {
    position: absolute;
    top: -7px;
    left: -7px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 2px;
    border: 1px solid var(--border);
    border-radius: 50%;
    background: var(--bg-elevated);
    color: var(--accent);
  }
  .chat-msg-user .chat-msg-bookmark {
    right: -7px;
    left: auto;
  }
  .chat-msg-content :global(.markdown) {
    line-height: inherit;
  }
  .chat-msg-content :global(.markdown p) {
    margin: 0;
  }
  .chat-msg-content :global(.markdown p + p) {
    margin-top: 4px;
  }
  .chat-msg-content :global(a) {
    border-bottom: 1px solid color-mix(in srgb, var(--link) 40%, transparent);
    color: var(--link);
    text-decoration: none;
    transition:
      color var(--duration-fast) var(--ease-out),
      border-color var(--duration-fast) var(--ease-out);
  }
  .chat-msg-content :global(a:hover) {
    border-bottom-color: var(--link-hover);
    color: var(--link-hover);
  }
  .chat-msg-user .chat-msg-content :global(a) {
    color: inherit;
  }
  .chat-msg-time {
    display: block;
    margin-top: 2px;
    color: var(--text-muted);
    font-size: 0.65rem;
  }
  .chat-msg-model {
    cursor: help;
  }
  .chat-msg-user .chat-msg-time {
    color: var(--on-color-faint);
    text-align: right;
  }
  .tool-actions {
    display: flex;
    flex-direction: column;
    gap: 2px;
    margin-top: 4px;
  }
  .tool-action {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 2px 0;
    color: var(--text-muted);
    font-size: 0.7rem;
  }
  .open-card-link {
    padding: 0 2px;
    border: none;
    background: none;
    color: var(--accent);
    font-size: 0.7rem;
    font-weight: 500;
    text-decoration: underline;
    cursor: pointer;
  }
  .open-card-link:hover {
    color: var(--accent-hover);
  }
  .pin-suggestion {
    margin-top: 6px;
    padding: 6px 8px;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-surface);
  }
  .pin-suggestion.accepted {
    border-color: var(--success);
    background: color-mix(in srgb, var(--success) 8%, var(--bg-surface));
  }
  .pin-suggestion.rejected {
    opacity: 0.5;
  }
  .pin-suggestion-header {
    display: flex;
    align-items: center;
    gap: 4px;
    color: var(--accent);
    font-size: 0.7rem;
    font-weight: 600;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
  .pin-suggestion-breadcrumb {
    margin-top: 2px;
    color: var(--text-primary);
    font-size: 0.8rem;
    font-weight: 500;
  }
  .pin-suggestion-reason {
    margin-top: 2px;
    color: var(--text-muted);
    font-size: 0.72rem;
    line-height: 1.3;
  }
  .pin-suggestion-resolved {
    margin-top: 4px;
    color: var(--text-muted);
    font-size: 0.7rem;
    font-style: italic;
  }
</style>
