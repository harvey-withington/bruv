<script lang="ts">
  import { Bookmark, MapPin, TriangleAlert, Wrench } from 'lucide-svelte'
  import type { ChatMessage } from '../../lib/api/contract.gen'
  import { noticeText, routeLabel, routeReason, toolLabel, usageText } from '../../lib/chat/labels'
  import { t } from '../../lib/i18n'
  import Markdown from '../Markdown.svelte'
  import ChatEdits from './ChatEdits.svelte'

  // One message of a chat. What the user wrote sits to the right; an
  // answer says under it which model wrote it, what it did, what it cost,
  // and why it ended if it ended unusually. A system message carries only
  // such a notice.
  interface Props {
    message: ChatMessage
    /** A change to the chat is being sent: its buttons wait. */
    busy?: boolean
    onbookmark: (message: ChatMessage) => void
    onsettle: (message: ChatMessage, accept: string[], reject: string[]) => void
  }
  let { message, busy = false, onbookmark, onsettle }: Props = $props()

  const mine = $derived(message.role === 'user')
  const actions = $derived(message.tool_actions ?? [])
  const edits = $derived(message.pending_edits ?? [])
  const pin = $derived(message.pin_suggestion ?? null)
  const failed = $derived(message.notice?.code === 'failed' || message.notice?.code === 'rate_limited')
</script>

<article class="message" class:mine class:system={message.role === 'system'} class:bookmarked={message.bookmarked} id="chat-message-{message.id}" aria-label={t(mine ? 'chat.message.yours' : 'chat.message.ai')}>
  <div class="bubble">
    {#if message.content}
      {#if mine}
        <p class="plain">{message.content}</p>
      {:else}
        <Markdown text={message.content} />
      {/if}
    {/if}
    {#if message.notice}
      <p class="notice" class:failed role="note"><TriangleAlert size={14} />{noticeText(message.notice)}</p>
    {/if}
    {#if actions.length > 0}
      <details class="actions">
        <summary><Wrench size={12} />{t('chat.actions', { count: actions.length })}</summary>
        <ul>
          {#each actions as action, index (index)}
            <li>{toolLabel(action)}</li>
          {/each}
        </ul>
      </details>
    {/if}
    {#if pin}
      <p class="pin" title={pin.reason}><MapPin size={14} />{t(`chat.pin.${pin.status === 'accepted' || pin.status === 'rejected' ? pin.status : 'pending'}`, { place: pin.breadcrumb || pin.category_name })}</p>
    {/if}
    {#if edits.length > 0}
      <ChatEdits {edits} {busy} onsettle={(accept, reject) => onsettle(message, accept, reject)} />
    {/if}
  </div>
  <footer>
    {#if message.route}
      <span class="route" title={routeReason(message.route)}>{routeLabel(message.route)}</span>
    {/if}
    {#if message.usage}
      <span class="usage">{usageText(message.usage)}</span>
    {/if}
    <button
      class="icon-btn small mark"
      aria-pressed={message.bookmarked === true}
      title={t(message.bookmarked ? 'chat.bookmark.remove' : 'chat.bookmark.add')}
      aria-label={t(message.bookmarked ? 'chat.bookmark.remove' : 'chat.bookmark.add')}
      disabled={busy}
      onclick={() => onbookmark(message)}
    >
      <Bookmark size={14} />
    </button>
  </footer>
</article>

<style>
  .message {
    display: grid;
    justify-items: start;
    gap: 2px;
    scroll-margin: var(--space-3);
  }
  .message.mine {
    justify-items: end;
  }
  .bubble {
    max-width: 100%;
    min-width: 0;
    padding: var(--space-2) var(--space-3);
    background: var(--bg-subtle);
    border: 1px solid var(--border);
    border-radius: 10px;
    overflow-wrap: anywhere;
  }
  .mine .bubble {
    max-width: 85%;
    background: color-mix(in srgb, var(--accent) 18%, transparent);
    border-color: transparent;
  }
  .system .bubble {
    background: none;
    border-style: dashed;
  }
  .bookmarked .bubble {
    border-color: var(--accent);
  }
  .plain {
    margin: 0;
    white-space: pre-wrap;
  }
  .notice,
  .pin {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    margin: var(--space-1) 0 0;
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .notice.failed {
    color: var(--danger);
  }
  .actions {
    margin-top: var(--space-1);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  summary {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    cursor: pointer;
  }
  .actions ul {
    margin: var(--space-1) 0 0;
    padding-left: var(--space-4);
  }
  footer {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: 24px;
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .mark {
    opacity: 0;
  }
  .message:hover .mark,
  .mark:focus-visible,
  .mark[aria-pressed='true'] {
    opacity: 1;
  }
  .mark[aria-pressed='true'] {
    color: var(--accent);
  }
  @media (pointer: coarse) {
    .mark {
      opacity: 1;
    }
  }
</style>
