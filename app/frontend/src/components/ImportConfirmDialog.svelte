<script lang="ts">
  import { t } from '../lib/i18n'
  import type { TypeQuestion } from '../lib/transfer/importFlow.svelte'
  import Dialog from './Dialog.svelte'
  import TypeBadge from './TypeBadge.svelte'

  // Asked before a card file is imported, when the card's type cannot be
  // used here: the vault has no such type, or the category does not take
  // it. The user picks one of the types that can be used (or none), and
  // whether that type's own fields join the imported blocks. Backing out
  // imports nothing.
  type Props = TypeQuestion
  let { typeName, categoryName, reason, choices, onanswer }: Props = $props()

  /** Null until something is picked; '' is "no type". */
  let chosen = $state<string | null>(null)
  let addTypeFields = $state(false)
  const id = $props.id()
  const chosenType = $derived(choices.find((type) => type.id === chosen))
  const known = $derived(reason === 'not_accepted')

  function submit(): void {
    if (chosen !== null) onanswer({ type: chosen, addTypeFields: chosen !== '' && addTypeFields })
  }
</script>

<Dialog title={t('transfer.confirm.title')} size="small" onclose={() => onanswer(null)}>
  <p>{known ? t('transfer.confirm.not_accepted', { category: categoryName, type: typeName }) : t('transfer.confirm.unknown', { type: typeName })}</p>

  <fieldset>
    <legend class="visually-hidden">{t('transfer.confirm.pick')}</legend>
    {#each choices as type (type.id)}
      <label><input type="radio" name="{id}-type" value={type.id} bind:group={chosen} /><TypeBadge id={type.id} {type} /></label>
    {/each}
    <label><input type="radio" name="{id}-type" value="" bind:group={chosen} /><TypeBadge id="" /></label>
  </fieldset>

  {#if chosenType}
    <fieldset>
      <legend>{t('transfer.confirm.fields_question', { type: chosenType.label })}</legend>
      <label><input type="radio" name="{id}-fields" value={false} bind:group={addTypeFields} />{t('transfer.confirm.fields_keep')}</label>
      <label><input type="radio" name="{id}-fields" value={true} bind:group={addTypeFields} />{t('transfer.confirm.fields_add')}</label>
      <small>{t('transfer.confirm.fields_hint')}</small>
    </fieldset>
  {/if}

  {#snippet footer()}
    <button class="btn" onclick={() => onanswer(null)}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={chosen === null} onclick={submit}>{t('transfer.confirm.import')}</button>
  {/snippet}
</Dialog>

<style>
  p {
    margin: 0 0 var(--space-3);
    line-height: 1.5;
  }
  fieldset {
    display: grid;
    gap: var(--space-2);
    margin: 0 0 var(--space-3);
    padding: 0;
    border: none;
  }
  legend {
    margin-bottom: var(--space-2);
    padding: 0;
    line-height: 1.5;
  }
  label {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: 24px;
    cursor: pointer;
  }
  input {
    accent-color: var(--accent);
  }
  small {
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
</style>
