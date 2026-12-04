<script lang="ts">
  import { untrack } from 'svelte'
  import type { Block } from '../../lib/api/contract.gen'
  import { blockName } from '../../lib/blocks/kinds'
  import type { BlockChange } from '../../lib/blocks/ops'
  import { limitsInOrder, settingsChange, settingsDraft } from '../../lib/blocks/settings'
  import { submitOnEnter } from '../../lib/forms'
  import { t } from '../../lib/i18n'
  import Dialog from '../Dialog.svelte'

  // The settings of a number (its limits and unit) or a rating (how many
  // stars). A draft until Save: closing any other way throws it away.
  interface Props {
    block: Block
    /** Save was pressed: the settings to write. Whoever opened the dialog closes it. */
    onsave: (change: BlockChange) => void
    onclose: () => void
  }
  let { block, onsave, onclose }: Props = $props()

  const fieldId = $props.id()
  const draft = $state(untrack(() => settingsDraft(block)))
  const rating = $derived(block.type === 'rating')
  const valid = $derived(rating || limitsInOrder(draft))

  function save(): void {
    if (valid) onsave(settingsChange(block.type, draft))
  }
</script>

<Dialog title={t('block.settings.title', { name: blockName(block) })} size="small" {onclose} onenter={submitOnEnter(save)}>
  <form class="form" onsubmit={(event) => event.preventDefault()}>
    {#if rating}
      <label class="form-label" for="{fieldId}-stars">{t('block.settings.stars')}</label>
      <input class="field" id="{fieldId}-stars" type="text" inputmode="numeric" bind:value={draft.stars} data-autofocus />
      <p class="form-hint">{t('block.settings.stars_hint')}</p>
    {:else}
      <label class="form-label" for="{fieldId}-min">{t('block.settings.min')}</label>
      <input class="field" id="{fieldId}-min" type="text" inputmode="decimal" bind:value={draft.min} data-autofocus />
      <label class="form-label" for="{fieldId}-max">{t('block.settings.max')}</label>
      <input class="field" id="{fieldId}-max" type="text" inputmode="decimal" bind:value={draft.max} />
      <p class="form-hint">{t('block.settings.limits_hint')}</p>
      <label class="form-label" for="{fieldId}-suffix">{t('block.settings.suffix')}</label>
      <input class="field" id="{fieldId}-suffix" type="text" placeholder={t('block.settings.suffix_placeholder')} bind:value={draft.suffix} />
      {#if !valid}<p class="form-failure" role="alert">{t('block.settings.limits_error')}</p>{/if}
    {/if}
  </form>

  {#snippet footer()}
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={!valid} onclick={save}>{t('common.save')}</button>
  {/snippet}
</Dialog>
