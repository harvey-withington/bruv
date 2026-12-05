<script lang="ts">
  import { Check, Pencil, Trash2, X } from 'lucide-svelte'
  import type { Comment } from '../lib/api/contract.gen'
  import { focusOnMount } from '../lib/actions'
  import { askConfirm } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n'
  import { layer } from '../lib/layers'
  import { mentionable } from '../lib/mentions.svelte'
  import type { VaultStore } from '../lib/vault.svelte'
  import AddRow from './AddRow.svelte'
  import Markdown from './Markdown.svelte'

  // 1.0's comments: the card's comments oldest first, each with its
  // author, time and (edited), Edit and Delete shown while it is hovered;
  // under them a one-line field and Post. Enter posts and leaves the field
  // ready for the next. Editing opens a box with Save and Cancel under it:
  // Enter saves, Shift+Enter is a new line, Escape cancels, and leaving
  // the box keeps the draft, so a click on Cancel lands.
  interface Props {
    vault: VaultStore
  }
  let { vault }: Props = $props()

  let editingId = $state<string | null>(null)
  let draft = $state('')
  let editFocused = $state(false)

  const when = (comment: Comment) => new Date(comment.created_at).toLocaleString()
  const edited = (comment: Comment) => comment.updated_at !== comment.created_at

  function startEdit(comment: Comment): void {
    editingId = comment.id
    draft = comment.text
  }

  function cancelEdit(): void {
    editingId = null
    draft = ''
  }

  function saveEdit(comment: Comment): void {
    const text = draft.trim()
    if (!text) return
    cancelEdit()
    if (text !== comment.text) void vault.editComment(comment.id, text)
  }

  function onEditEnter(event: KeyboardEvent, comment: Comment): boolean | void {
    if (event.shiftKey) return false
    saveEdit(comment)
    if (event.ctrlKey || event.metaKey) return false // and on to the card, which closes
  }

  async function remove(comment: Comment): Promise<void> {
    const sure = await askConfirm({ title: t('comments.delete_title'), message: t('comments.delete_message'), confirmLabel: t('common.delete') })
    if (sure) await vault.deleteComment(comment.id)
  }
</script>

<section class="comments-section" aria-label={t('comments.title')}>
  {#if vault.comments.length === 0}
    <p class="comments-empty">{t('comments.empty')}</p>
  {:else}
    <ul class="comments-list">
      {#each vault.comments as comment (comment.id)}
        <li class="comment action-reveal-parent">
          <div class="comment-meta">
            <span class="comment-author">{comment.author}</span>
            <time class="comment-time" datetime={comment.created_at}>{when(comment)}</time>
            {#if edited(comment)}<span class="comment-edited">{t('comments.edited')}</span>{/if}
            {#if editingId !== comment.id}
              <div class="comment-actions">
                <button class="action-reveal" title={t('comments.edit')} aria-label={t('comments.edit')} onclick={() => startEdit(comment)}><Pencil size={12} /></button>
                <button class="action-reveal action-reveal--danger" title={t('common.delete')} aria-label={t('common.delete')} onclick={() => void remove(comment)}><Trash2 size={12} /></button>
              </div>
            {/if}
          </div>
          {#if editingId === comment.id}
            <div use:layer={{ enabled: editFocused, onEscape: cancelEdit, onEnter: (event) => onEditEnter(event, comment) }}>
              <textarea class="comment-edit-input" rows="3" aria-label={t('comments.edit')} bind:value={draft} onfocus={() => (editFocused = true)} onblur={() => (editFocused = false)} use:focusOnMount use:mentionable></textarea>
            </div>
            <div class="comment-edit-actions">
              <button class="comment-edit-cancel" onclick={cancelEdit}><X size={12} />{t('common.cancel')}</button>
              <button class="comment-edit-save" disabled={!draft.trim()} onclick={() => saveEdit(comment)}><Check size={12} />{t('common.save')}</button>
            </div>
          {:else}
            <div class="comment-body"><Markdown text={comment.text} /></div>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
  <div class="comments-composer">
    <AddRow label={t('comments.new')} placeholder={t('comments.add_placeholder')} action={t('comments.post')} actionTitle={t('comments.add_hint')} mention onadd={(text) => void vault.addComment(text)} />
  </div>
</section>

<style>
  /* 1.0's comments. */
  .comments-section {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    width: 100%;
    padding: 0.35rem 0;
  }
  .comments-empty {
    flex: 1;
    margin: 0;
    color: var(--text-muted);
    font-size: 0.8rem;
    font-style: italic;
  }
  .comments-list {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: 0.5rem;
    margin: 0;
    padding: 0 0.25rem 0 0;
    overflow-y: auto;
    list-style: none;
  }
  .comment {
    padding: 0.5rem 0.6rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
  }
  .comment-meta {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    margin-bottom: 0.25rem;
    color: var(--text-muted);
    font-size: 0.75rem;
  }
  .comment-author {
    color: var(--text-body);
    font-weight: 600;
  }
  .comment-time,
  .comment-edited {
    color: var(--text-faint);
    font-size: 0.7rem;
  }
  .comment-edited {
    font-style: italic;
  }
  .comment-actions {
    display: flex;
    gap: 0.15rem;
    margin-left: auto;
  }
  .comment-actions .action-reveal {
    display: flex;
    align-items: center;
    padding: 0.15rem;
  }
  .comment-body {
    color: var(--text-primary);
    font-size: 0.85rem;
    overflow-wrap: break-word;
  }
  .comment-edit-input {
    width: 100%;
    padding: 0.4rem 0.5rem;
    background: var(--bg-surface);
    border: 1px solid var(--accent);
    border-radius: 4px;
    color: var(--text-primary);
    font-family: inherit;
    font-size: 0.85rem;
    resize: vertical;
    outline: none;
  }
  .comment-edit-actions {
    display: flex;
    justify-content: flex-end;
    gap: 0.3rem;
    margin-top: 0.3rem;
  }
  .comment-edit-cancel,
  .comment-edit-save {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    padding: 0.25rem 0.55rem;
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-body);
    font-family: inherit;
    font-size: 0.75rem;
    cursor: pointer;
  }
  .comment-edit-cancel:hover {
    background: var(--bg-elevated);
  }
  .comment-edit-save {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-color);
  }
  .comment-edit-save:hover:not(:disabled) {
    filter: brightness(1.1);
  }
  .comment-edit-save:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
  /* 1.0's composer: one line and Post beside it, the button as tall as the field. */
  .comments-composer :global(.add-row) {
    align-items: stretch;
    gap: 0.35rem;
  }
  .comments-composer :global(.field) {
    flex: 1;
    padding: 0.45rem 0.55rem;
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-primary);
    font-size: 0.85rem;
    outline: none;
  }
  .comments-composer :global(.field:focus) {
    border-color: var(--accent);
  }
  .comments-composer :global(.btn) {
    flex-shrink: 0;
    padding: 0 1rem;
    background: var(--accent);
    border: none;
    border-radius: 4px;
    color: var(--on-color);
    font-family: inherit;
    font-size: 0.8rem;
  }
  .comments-composer :global(.btn:disabled) {
    opacity: 0.5;
    cursor: not-allowed;
  }
  .comments-composer :global(.btn:hover:not(:disabled)) {
    filter: brightness(1.1);
  }
</style>
