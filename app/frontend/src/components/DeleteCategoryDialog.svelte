<script lang="ts">
  import type { CategoryCardsFate, CategoryView } from '../lib/api/contract.gen'
  import { t } from '../lib/i18n'
  import Dialog from './Dialog.svelte'

  // Deleting a category that has cards in it, as 1.0 asked: the cards move
  // (to the Inbox, which leaves them in the vault, unfiled unless filed
  // elsewhere too; or to another category of the project), or, unticked,
  // they are deleted with it.
  interface Props {
    category: CategoryView
    /** The project's other categories, to move the cards to. */
    others: readonly CategoryView[]
    ondelete: (fate: CategoryCardsFate) => void
    onclose: () => void
  }
  let { category, others, ondelete, onclose }: Props = $props()

  const INBOX = ''
  let moveCards = $state(true)
  let target = $state(INBOX)
  const count = $derived(category.cards.length)

  function submit(): void {
    ondelete(!moveCards ? { delete_cards: true } : target === INBOX ? {} : { move_to_category_id: target })
  }
</script>

<Dialog title={t('category.delete_confirm', { name: category.name })} role="alertdialog" size="small" {onclose}>
  <p class="delete-msg">{t('category.delete_has_cards', { count })}</p>
  <label class="move-check">
    <input type="checkbox" bind:checked={moveCards} />
    <span>{t('category.move_cards_to')}</span>
  </label>
  {#if moveCards}
    <select class="move-select" aria-label={t('category.move_cards_to')} bind:value={target}>
      <option value={INBOX}>{t('category.move_to_inbox')}</option>
      {#each others as other (other.id)}
        <option value={other.id}>{other.name}</option>
      {/each}
    </select>
  {:else}
    <p class="delete-warning">{t('category.delete_cards_warning', { count })}</p>
  {/if}
  <div class="delete-actions">
    <button class="btn-ghost" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn-danger" onclick={submit}>{t(moveCards ? 'category.delete_and_move' : 'category.delete_everything')}</button>
  </div>
</Dialog>

<style>
  /* 1.0's delete-category dialog. */
  .delete-msg {
    margin: 0 0 1rem;
    color: var(--text-secondary);
    font-size: 0.85rem;
  }
  .move-check {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    margin-bottom: 0.5rem;
    color: var(--text-secondary);
    font-size: 0.85rem;
    cursor: pointer;
  }
  .move-check input {
    accent-color: var(--accent);
  }
  .move-select {
    width: 100%;
    margin-bottom: 1rem;
    padding: 0.4rem 0.6rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-primary);
    font-size: 0.85rem;
    outline: none;
  }
  .move-select:focus {
    border-color: var(--accent);
  }
  .delete-warning {
    margin: 0 0 1rem;
    color: var(--danger);
    font-size: 0.82rem;
    font-weight: 500;
  }
  .delete-actions {
    display: flex;
    justify-content: flex-end;
    gap: 0.5rem;
  }
  .btn-ghost,
  .btn-danger {
    padding: 0.4rem 0.85rem;
    border: none;
    border-radius: 6px;
    font-size: 0.85rem;
    cursor: pointer;
  }
  .btn-ghost {
    background: transparent;
    color: var(--text-secondary);
  }
  .btn-ghost:hover {
    color: var(--text-primary);
  }
  .btn-danger {
    background: var(--danger);
    color: var(--on-color);
    font-weight: 500;
  }
  .btn-danger:hover {
    background: var(--danger-light);
  }
</style>
