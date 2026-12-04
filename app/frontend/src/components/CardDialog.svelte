<script lang="ts">
  import { Trash2 } from 'lucide-svelte'
  import type { CardDetail } from '../lib/api/contract.gen'
  import { askConfirm } from '../lib/confirm.svelte'
  import { t } from '../lib/i18n'
  import type { VaultStore } from '../lib/vault.svelte'
  import Dialog from './Dialog.svelte'
  import InlineEdit from './InlineEdit.svelte'
  import LoadError from './LoadError.svelte'

  // The open card. Its title and description are edited in place: Enter
  // commits, Escape cancels the edit (and only then closes the card),
  // Ctrl+Enter commits and closes.
  interface Props {
    vault: VaultStore
    onclose: () => void
  }
  let { vault, onclose }: Props = $props()

  type Field = 'title' | 'description'
  let editing = $state<Field | null>(null)
  let touched = false

  const detail = $derived(vault.card)
  const fresh = $derived(detail !== null && vault.freshCardId === detail.card.id)

  // A card just created opens with its title ready to type over.
  $effect(() => {
    if (fresh && !touched) editing = 'title'
  })

  function save(field: Field, value: string): void {
    const id = detail?.card.id
    editing = null
    touched = true
    if (!id || (field === 'title' && !value)) return
    void vault.attempt('error.save', (api) => api.updateCard(id, { [field]: value }))
  }

  // Escape on a new card nobody typed into means it was not wanted.
  function cancel(): void {
    editing = null
    if (fresh && !touched) void discard()
  }

  async function discard(): Promise<void> {
    const id = detail?.card.id
    if (!id) return
    close()
    await vault.attempt('error.delete', (api) => api.deleteCard(id))
  }

  async function remove(current: CardDetail): Promise<void> {
    const sure = await askConfirm({ title: t('card.delete_title'), message: t('card.delete_message', { title: current.card.title }), confirmLabel: t('common.delete') })
    if (sure) await discard()
  }

  function close(): void {
    vault.freshCardId = null
    onclose()
  }

  // Ctrl+Enter anywhere in the card closes it; an edit in progress has
  // already committed on the way (it is the layer above).
  function onenter(event: KeyboardEvent): boolean | void {
    if (!(event.ctrlKey || event.metaKey)) return false
    close()
  }
</script>

<Dialog title={detail?.card.title ?? t('card.title')} size="large" onclose={close} {onenter}>
  {#if vault.cardState === 'error'}
    <LoadError message={t('card.error', { error: vault.cardError })} onretry={close} />
  {:else if !detail}
    <p class="note">{t('common.loading')}</p>
  {:else}
    <div class="card">
      {#if editing === 'title'}
        <InlineEdit value={detail.card.title} label={t('card.title')} oncommit={(value) => save('title', value)} oncancel={cancel} />
      {:else}
        <button class="title" title={t('card.edit_title')} onclick={() => (editing = 'title')}>{detail.card.title}</button>
      {/if}

      <h3>{t('card.description')}</h3>
      {#if editing === 'description'}
        <InlineEdit value={detail.card.description ?? ''} label={t('card.description')} placeholder={t('card.description_placeholder')} multiline selectAll={false} oncommit={(value) => save('description', value)} oncancel={() => (editing = null)} />
      {:else}
        <button class="description" class:empty={!detail.card.description} title={t('card.edit_description')} onclick={() => (editing = 'description')}>
          {detail.card.description || t('card.description_placeholder')}
        </button>
      {/if}
    </div>
  {/if}
  {#snippet heading()}
    {#if detail}
      <span class="type">{detail.card.type || t('card.no_type')}</span>
    {/if}
  {/snippet}
  {#snippet footer()}
    {#if detail}
      <span class="created">{t('card.created', { date: detail.card.created_at.slice(0, 10) })}</span>
      <button class="btn danger" title={t('card.delete_hint')} onclick={() => void remove(detail)}><Trash2 size={14} />{t('common.delete')}</button>
    {/if}
  {/snippet}
</Dialog>

<style>
  .note {
    margin: 0;
    color: var(--text-muted);
  }
  .card {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-2);
  }
  .type {
    padding: 0 var(--space-1);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    color: var(--text-secondary);
    font-size: 0.7rem;
    font-weight: 700;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
  .title,
  .description {
    width: 100%;
    padding: var(--space-1);
    background: none;
    border: 1px solid transparent;
    border-radius: var(--radius-sm);
    text-align: left;
    cursor: text;
  }
  .title:hover,
  .description:hover {
    border-color: var(--border);
  }
  .title {
    color: var(--text-primary);
    font-size: var(--text-lg);
    font-weight: 600;
  }
  .description {
    min-height: 4rem;
    color: var(--text-body);
    line-height: 1.5;
    white-space: pre-wrap;
  }
  .description.empty {
    color: var(--text-faint);
    font-style: italic;
  }
  h3 {
    margin: var(--space-3) 0 0;
    color: var(--text-muted);
    font-size: var(--text-sm);
    font-weight: 600;
  }
  .created {
    margin-right: auto;
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
</style>
