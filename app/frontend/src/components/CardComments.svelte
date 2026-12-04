<script lang="ts">
  import { Pencil, Trash2 } from 'lucide-svelte'
  import type { Comment } from '../lib/api/contract.gen'
  import { askConfirm } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n'
  import type { VaultStore } from '../lib/vault.svelte'
  import AddRow from './AddRow.svelte'
  import InlineEdit from './InlineEdit.svelte'
  import Markdown from './Markdown.svelte'

  // The comments on the open card, oldest first, and a field to add one.
  // Enter posts and leaves the field ready for the next.
  interface Props {
    vault: VaultStore
  }
  let { vault }: Props = $props()

  let editingId = $state<string | null>(null)

  const when = (comment: Comment) => new Date(comment.created_at).toLocaleString()
  const edited = (comment: Comment) => comment.updated_at !== comment.created_at

  function save(comment: Comment, text: string): void {
    editingId = null
    if (text) void vault.editComment(comment.id, text)
  }

  async function remove(comment: Comment): Promise<void> {
    const sure = await askConfirm({ title: t('comments.delete_title'), message: t('comments.delete_message'), confirmLabel: t('common.delete') })
    if (sure) await vault.deleteComment(comment.id)
  }
</script>

<section aria-label={t('comments.title')}>
  <h3>{t('comments.title')}{#if vault.comments.length > 0}<span class="count">{vault.comments.length}</span>{/if}</h3>
  {#each vault.comments as comment (comment.id)}
    <article>
      <header>
        <strong>{comment.author}</strong>
        <time datetime={comment.created_at}>{when(comment)}</time>
        {#if edited(comment)}<span>{t('comments.edited')}</span>{/if}
        <span class="actions">
          <button class="icon-btn small" title={t('comments.edit')} aria-label={t('comments.edit')} onclick={() => (editingId = comment.id)}><Pencil size={12} /></button>
          <button class="icon-btn small danger" title={t('comments.delete')} aria-label={t('comments.delete')} onclick={() => void remove(comment)}><Trash2 size={12} /></button>
        </span>
      </header>
      {#if editingId === comment.id}
        <InlineEdit value={comment.text} label={t('comments.edit')} multiline mention rows={3} selectAll={false} oncommit={(text) => save(comment, text)} oncancel={() => (editingId = null)} />
      {:else}
        <Markdown text={comment.text} />
      {/if}
    </article>
  {:else}
    <p class="empty-note">{t('comments.none')}</p>
  {/each}
  <AddRow label={t('comments.new')} placeholder={t('comments.placeholder')} action={t('comments.post')} mention onadd={(text) => void vault.addComment(text)} />
</section>

<style>
  section {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    width: 100%;
  }
  h3 {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin: var(--space-3) 0 0;
    color: var(--text-muted);
    font-size: var(--text-sm);
    font-weight: 600;
  }
  .count {
    padding: 0 var(--space-1);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    font-weight: 400;
  }
  article {
    padding: var(--space-2);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
  }
  header {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin-bottom: var(--space-1);
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  strong {
    color: var(--text-secondary);
  }
  .actions {
    display: flex;
    margin-left: auto;
    opacity: 0;
  }
  article:hover .actions,
  article:focus-within .actions {
    opacity: 1;
  }
  @media (hover: none) {
    .actions {
      opacity: 1;
    }
  }
</style>
