<script lang="ts">
  import { untrack } from 'svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import type { Block, CardDetail } from '../lib/api/contract.gen'
  import { blockName } from '../lib/blocks/kinds'
  import { shownBlocks } from '../lib/blocks/ops'
  import { submitOnEnter } from '../lib/forms'
  import { t } from '../lib/i18n'
  import { DEFAULT_TYPE_COLOR } from '../lib/swatches'
  import { showToast } from '../lib/toast.svelte'
  import type { VaultStore } from '../lib/vault.svelte'
  import CardTypeLook from './CardTypeLook.svelte'
  import Dialog from './Dialog.svelte'

  // Makes a card type out of the open card, as 1.0's: a name, a colour and
  // an icon, and which blocks become the type's fields; the card becomes
  // one of that type. A checklist or list keeps its items as a starting
  // structure unless told not to; any other block can keep its value.
  interface Props {
    vault: VaultStore
    detail: CardDetail
    onclose: () => void
  }
  let { vault, detail, onclose }: Props = $props()

  const LIST_TYPES = new Set(['checklist', 'list'])
  const itemCount = (block: Block): number => (Array.isArray(block.value) ? block.value.length : 0)
  const isList = (block: Block): boolean => LIST_TYPES.has(block.type)

  const blocks = untrack(() => shownBlocks(detail.card.blocks))
  let name = $state('')
  let color = $state<string>(DEFAULT_TYPE_COLOR)
  let icon = $state('')
  const included = new SvelteSet(blocks.map((block) => block.id))
  const kept = new SvelteSet(blocks.filter((block) => isList(block) && itemCount(block) > 0).map((block) => block.id))
  let busy = $state(false)
  const id = $props.id()

  function toggle(set: SvelteSet<string>, blockId: string): void {
    if (set.has(blockId)) set.delete(blockId)
    else set.add(blockId)
  }

  function keepLabel(block: Block): string {
    if (!isList(block)) return t('types.keep_value')
    const count = itemCount(block)
    return count === 1 ? t('types.keep_items_one') : t('types.keep_items', { count })
  }

  async function create(): Promise<void> {
    if (busy) return
    if (!name.trim()) {
      showToast(t('types.from_card_name_required'), 'error')
      return
    }
    busy = true
    const block_ids = blocks.filter((block) => included.has(block.id)).map((block) => block.id)
    const draft = { label: name.trim(), color, icon, block_ids, keep_value_block_ids: block_ids.filter((blockId) => kept.has(blockId)) }
    const type = await vault.changeCatalog('types.from_card_error', (api) => api.createCardTypeFromCard(detail.card.id, draft))
    busy = false
    if (!type) return
    vault.reload()
    onclose()
  }
</script>

<Dialog title={t('types.from_card_title')} size="small" {onclose} onenter={submitOnEnter(() => void create())}>
  <form class="editor" onsubmit={(event) => event.preventDefault()}>
    <div class="field-row">
      <label class="field-label" for="{id}-name">{t('types.from_card_name')}</label>
      <input id="{id}-name" class="field-input" type="text" autocomplete="off" placeholder={t('types.from_card_name_placeholder')} data-autofocus bind:value={name} />
    </div>

    <CardTypeLook bind:color bind:icon preview={name || t('types.from_card_name_placeholder')} />

    <div class="field-row">
      <span class="field-label">{t('types.from_card_fields')}</span>
      {#if blocks.length === 0}
        <p class="empty-note">{t('types.from_card_empty')}</p>
      {:else}
        <div class="block-list">
          {#each blocks as block (block.id)}
            {@const label = blockName(block)}
            <label class="block-row">
              <input type="checkbox" checked={included.has(block.id)} onchange={() => toggle(included, block.id)} />
              <span class="block-name">{label}</span>
              <span class="block-type">{block.type}</span>
            </label>
            {#if included.has(block.id) && (!isList(block) || itemCount(block) > 0)}
              <label class="keep-row">
                <input type="checkbox" checked={kept.has(block.id)} aria-label={t('types.keep_value_of', { name: label })} onchange={() => toggle(kept, block.id)} />
                <span class="keep-label">{keepLabel(block)}</span>
              </label>
            {/if}
          {/each}
        </div>
        <span class="hint">{t('types.from_card_blocks_hint')}</span>
      {/if}
    </div>
  </form>
  {#snippet footer()}
    <button class="btn-secondary" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn-primary" disabled={busy || !name.trim()} onclick={() => void create()}>{t(busy ? 'common.saving' : 'types.create')}</button>
  {/snippet}
</Dialog>

<style>
  /* 1.0's CreateTypeFromCardDialog, which wore CardTypeEditor's chrome. */
  .editor { display: flex; flex-direction: column; gap: 0.85rem; padding-top: 0.25rem; }
  .field-row { display: flex; flex-direction: column; gap: 0.35rem; }
  .field-label { font-size: 0.85rem; font-weight: 500; color: var(--text-muted); }
  .field-input {
    width: 100%;
    padding: 0.45rem 0.6rem;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-primary);
    font-family: inherit;
    font-size: 0.85rem;
    outline: none;
  }
  .field-input:focus { border-color: var(--accent); }

  .block-list {
    display: flex;
    flex-direction: column;
    gap: 2px;
    max-height: 220px;
    overflow-y: auto;
    padding: 4px;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: 6px;
  }
  .block-row {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.35rem 0.5rem;
    border-radius: 5px;
    cursor: pointer;
  }
  .block-row:hover { background: var(--bg-hover); }
  .block-row input,
  .keep-row input { cursor: pointer; }
  .keep-row {
    display: flex;
    align-items: center;
    gap: 0.45rem;
    padding: 0.2rem 0.5rem 0.4rem 1.9rem;
    cursor: pointer;
  }
  .keep-label { font-size: 0.75rem; color: var(--text-muted); }
  .keep-row:hover .keep-label { color: var(--text-primary); }
  .block-name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    color: var(--text-primary);
    font-size: 0.85rem;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .block-type {
    flex-shrink: 0;
    padding: 1px 6px;
    border-radius: 3px;
    color: var(--text-muted);
    font-size: 0.65rem;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
  .empty-note { margin: 0; font-size: 0.8rem; color: var(--text-muted); font-style: italic; }
  .hint { font-size: 0.7rem; color: var(--text-muted); }

  .btn-primary,
  .btn-secondary {
    padding: 0.5rem 1rem;
    border-radius: 6px;
    font-size: 0.85rem;
    cursor: pointer;
  }
  .btn-primary {
    background: var(--accent);
    border: none;
    color: var(--on-color);
    font-weight: 500;
  }
  .btn-primary:hover { opacity: 0.9; }
  .btn-primary:disabled { opacity: 0.5; cursor: not-allowed; }
  .btn-secondary {
    background: none;
    border: 1px solid var(--border);
    color: var(--text-primary);
  }
  .btn-secondary:hover { background: var(--bg-hover); }
</style>
