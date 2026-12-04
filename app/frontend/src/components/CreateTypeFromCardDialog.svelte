<script lang="ts">
  import { untrack } from 'svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import type { CardDetail } from '../lib/api/contract.gen'
  import { blockName } from '../lib/blocks/kinds'
  import { shownBlocks } from '../lib/blocks/ops'
  import { submitOnEnter } from '../lib/forms'
  import { t } from '../lib/i18n'
  import { DEFAULT_TYPE_COLOR, TYPE_COLORS } from '../lib/swatches'
  import { showToast } from '../lib/toast.svelte'
  import type { VaultStore } from '../lib/vault.svelte'
  import ColorSwatches from './ColorSwatches.svelte'
  import Dialog from './Dialog.svelte'

  // Makes a card type out of the open card: the blocks chosen become the
  // type's fields, and the card becomes one of that type. A field can keep
  // what the card holds as the value new cards start with.
  interface Props {
    vault: VaultStore
    detail: CardDetail
    onclose: () => void
  }
  let { vault, detail, onclose }: Props = $props()

  const blocks = untrack(() => shownBlocks(detail.card.blocks))
  let label = $state('')
  let color = $state<string>(DEFAULT_TYPE_COLOR)
  const included = new SvelteSet(blocks.map((block) => block.id))
  const kept = new SvelteSet<string>()
  let busy = $state(false)
  const id = $props.id()

  const ready = $derived(label.trim() !== '' && !busy)

  function toggle(set: SvelteSet<string>, blockId: string, on: boolean): void {
    if (on) set.add(blockId)
    else set.delete(blockId)
  }

  async function create(): Promise<void> {
    if (!ready) return
    busy = true
    const block_ids = blocks.filter((block) => included.has(block.id)).map((block) => block.id)
    const draft = { label: label.trim(), color, block_ids, keep_value_block_ids: block_ids.filter((blockId) => kept.has(blockId)) }
    const type = await vault.changeCatalog('error.create', (api) => api.createCardTypeFromCard(detail.card.id, draft))
    busy = false
    if (!type) return
    vault.reload()
    showToast(t('types.created', { name: type.label }), 'success')
    onclose()
  }
</script>

<Dialog title={t('types.from_card_title')} size="small" {onclose} onenter={submitOnEnter(() => void create())}>
  <form class="form" onsubmit={(event) => event.preventDefault()}>
    <label class="form-label" for="{id}-label">{t('types.label')}</label>
    <input id="{id}-label" class="field" type="text" autocomplete="off" data-autofocus bind:value={label} />

    <span class="form-label">{t('types.color')}</span>
    <ColorSwatches colors={TYPE_COLORS} value={color} label={t('types.color')} onpick={(picked) => (color = picked)} />

    <span class="form-label">{t('types.from_card_fields')}</span>
    {#if blocks.length === 0}
      <p class="empty-note">{t('types.from_card_empty')}</p>
    {:else}
      <p class="form-hint">{t('types.from_card_hint')}</p>
      <ul>
        {#each blocks as block (block.id)}
          {@const name = blockName(block)}
          <li>
            <label class="include"><input type="checkbox" checked={included.has(block.id)} onchange={(event) => toggle(included, block.id, event.currentTarget.checked)} />{name}</label>
            <label class="keep"><input type="checkbox" disabled={!included.has(block.id)} checked={kept.has(block.id)} aria-label={t('types.keep_value_of', { name })} onchange={(event) => toggle(kept, block.id, event.currentTarget.checked)} />{t('types.keep_value')}</label>
          </li>
        {/each}
      </ul>
    {/if}
  </form>
  {#snippet footer()}
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={!ready} onclick={() => void create()}>{t('types.create')}</button>
  {/snippet}
</Dialog>

<style>
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-2);
    min-height: var(--hit);
    border-bottom: 1px solid var(--border-muted);
  }
  label.include,
  label.keep {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    cursor: pointer;
  }
  .include {
    min-width: 0;
  }
  .keep {
    color: var(--text-muted);
    font-size: var(--text-sm);
    white-space: nowrap;
  }
  input {
    accent-color: var(--accent);
  }
</style>
