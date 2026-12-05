<script lang="ts">
  import { Bookmark, ChevronDown, ChevronsDown, ChevronsUp, ChevronUp, Trash2 } from 'lucide-svelte'
  import type { ChatMessage } from '../../lib/api/contract.gen'
  import { t } from '../../lib/i18n'

  // 1.0's small buttons over the top edge of the field: step to the
  // previous or next question, to the previous or next bookmarked one (or
  // the first or last question when none is left that way), bookmark the
  // question at the top of the view, and clear the chat.
  interface Props {
    /** The scrolling list of messages. */
    list: HTMLElement | null
    messages: readonly ChatMessage[]
    /** Clear is offered only when there is something to clear. */
    clearable: boolean
    onbookmark: (message: ChatMessage) => void
    onclear: () => void
  }
  let { list, messages, clearable, onbookmark, onclear }: Props = $props()

  // Below a question by less than this is still at it: smooth scrolls land on fractions of a pixel.
  const SLACK = 2

  const questions = (): HTMLElement[] => (list ? [...list.querySelectorAll<HTMLElement>('.chat-msg-user')] : [])
  const marked = (element: HTMLElement): boolean => messages.some((message) => message.id === element.dataset.msgId && message.bookmarked)
  const go = (element: HTMLElement | undefined) => element?.scrollIntoView({ behavior: 'smooth', block: 'start' })

  /** How far down the list a message starts, whatever its offset parent. */
  function top(element: HTMLElement): number {
    if (!list) return 0
    return element.getBoundingClientRect().top - list.getBoundingClientRect().top + list.scrollTop
  }

  function previous(only: (element: HTMLElement) => boolean): void {
    const all = questions()
    const at = list?.scrollTop ?? 0
    go(lastOf(all, (element) => top(element) < at - SLACK && only(element)) ?? all[0])
  }

  function next(only: (element: HTMLElement) => boolean, otherwise: () => void): void {
    const at = list?.scrollTop ?? 0
    const found = questions().find((element) => top(element) > at + SLACK && only(element))
    if (found) go(found)
    else otherwise()
  }

  const toEnd = () => {
    if (list) list.scrollTop = list.scrollHeight
  }

  /** The question the reader is at: the last that starts at or above the top of the view. */
  function bookmarkCurrent(): void {
    const all = questions()
    const at = list?.scrollTop ?? 0
    const id = (lastOf(all, (element) => top(element) <= at + SLACK) ?? all[0])?.dataset.msgId
    const message = messages.find((each) => each.id === id)
    if (message) onbookmark(message)
  }

  const any = () => true
  /** The last element that passes, as Array.findLast (newer than the target) would. */
  const lastOf = (all: HTMLElement[], test: (element: HTMLElement) => boolean): HTMLElement | undefined => [...all].reverse().find(test)
</script>

<div class="chat-nav-row">
  <button class="chat-nav-btn" title={t('chat.nav.prev_bookmark')} aria-label={t('chat.nav.prev_bookmark')} onclick={() => previous(marked)}><ChevronsUp size={14} /></button>
  <button class="chat-nav-btn" title={t('chat.nav.prev_question')} aria-label={t('chat.nav.prev_question')} onclick={() => previous(any)}><ChevronUp size={14} /></button>
  <button class="chat-nav-btn" title={t('chat.nav.next_question')} aria-label={t('chat.nav.next_question')} onclick={() => next(any, toEnd)}><ChevronDown size={14} /></button>
  <button class="chat-nav-btn" title={t('chat.nav.next_bookmark')} aria-label={t('chat.nav.next_bookmark')} onclick={() => next(marked, () => go(questions().at(-1)))}><ChevronsDown size={14} /></button>
  <button class="chat-nav-btn" title={t('chat.nav.toggle_bookmark')} aria-label={t('chat.nav.toggle_bookmark')} onclick={bookmarkCurrent}><Bookmark size={14} /></button>
  {#if clearable}
    <button class="chat-nav-btn chat-nav-clear" title={t('chat.clear.open')} aria-label={t('chat.clear.open')} onclick={onclear}><Trash2 size={12} /></button>
  {/if}
</div>

<style>
  .chat-nav-row {
    position: absolute;
    top: -12px;
    left: 50%;
    z-index: 2;
    display: flex;
    gap: 4px;
    transform: translateX(-50%);
  }
  .chat-nav-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 18px;
    padding: 0;
    border: 1px solid color-mix(in srgb, var(--border) 40%, transparent);
    border-radius: 4px;
    background: var(--bg-surface);
    color: color-mix(in srgb, var(--text-muted) 40%, transparent);
    cursor: pointer;
    transition:
      color 0.15s ease,
      border-color 0.15s ease;
  }
  .chat-nav-btn:hover {
    border-color: var(--accent);
    color: var(--text-primary);
  }
  .chat-nav-clear:hover {
    border-color: var(--danger);
    color: var(--danger);
  }
</style>
