<script lang="ts">
  import type { CategoryCardsFate, CategoryView } from '../lib/api/contract.gen'
  import { t } from '../lib/i18n'
  import Dialog from './Dialog.svelte'

  // Deleting a category that has cards in it: the cards can stay in the
  // vault (unfiled, unless filed elsewhere too), move to another category
  // of the project, or go with it.
  interface Props {
    category: CategoryView
    /** The project's other categories, to move the cards to. */
    others: readonly CategoryView[]
    ondelete: (fate: CategoryCardsFate) => void
    onclose: () => void
  }
  let { category, others, ondelete, onclose }: Props = $props()

  type Choice = 'keep' | 'move' | 'delete'
  let choice = $state<Choice>('keep')
  let target = $state('')
  const id = $props.id()
  const count = $derived(category.cards.length)
  const ready = $derived(choice !== 'move' || target !== '')

  function submit(): void {
    if (!ready) return
    ondelete(choice === 'move' ? { move_to_category_id: target } : choice === 'delete' ? { delete_cards: true } : {})
  }
</script>

<Dialog title={t('category.delete_title')} role="alertdialog" size="small" {onclose}>
  <p>{t('category.delete_choose', { name: category.name, count })}</p>
  <fieldset>
    <legend class="visually-hidden">{t('category.delete_cards')}</legend>
    <label>
      <input type="radio" name="{id}-fate" value="keep" bind:group={choice} />
      <span>{t('category.delete_keep')}<small>{t('category.delete_keep_hint')}</small></span>
    </label>
    <label class:off={others.length === 0}>
      <input type="radio" name="{id}-fate" value="move" disabled={others.length === 0} bind:group={choice} />
      <span>
        {t('category.delete_move')}
        <small>{t(others.length === 0 ? 'category.delete_move_none' : 'category.delete_move_hint')}</small>
        <select class="field" aria-label={t('category.delete_move_to')} disabled={choice !== 'move'} bind:value={target}>
          <option value="">{t('category.delete_move_pick')}</option>
          {#each others as other (other.id)}
            <option value={other.id}>{other.name}</option>
          {/each}
        </select>
      </span>
    </label>
    <label>
      <input type="radio" name="{id}-fate" value="delete" bind:group={choice} />
      <span>{t('category.delete_all')}<small>{t('category.delete_all_hint')}</small></span>
    </label>
  </fieldset>
  {#snippet footer()}
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn danger" disabled={!ready} onclick={submit}>{t('common.delete')}</button>
  {/snippet}
</Dialog>

<style>
  p {
    margin: 0 0 var(--space-2);
    line-height: 1.5;
  }
  fieldset {
    display: grid;
    gap: var(--space-2);
    margin: 0;
    padding: 0;
    border: none;
  }
  label {
    display: flex;
    align-items: flex-start;
    gap: var(--space-2);
    cursor: pointer;
  }
  label.off {
    color: var(--text-faint);
    cursor: default;
  }
  label > span {
    display: grid;
    flex: 1;
    gap: 2px;
    min-width: 0;
  }
  input {
    margin-top: 4px;
    accent-color: var(--accent);
  }
  small {
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
</style>
