<script lang="ts">
  import { ListTree, SlidersHorizontal, Trash2 } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import type { Block } from '../lib/api/contract.gen'
  import { blockName } from '../lib/blocks/kinds'
  import type { BlockChange } from '../lib/blocks/ops'
  import { canPrepopulate, clearPrepopulated, isPrepopulated, prepopulateKind } from '../lib/blocks/prepopulate'
  import { draggable } from '../lib/dnd.svelte'
  import { t } from '../lib/i18n'
  import BlockBody from './blocks/BlockBody.svelte'
  import BlockSettingsDialog from './blocks/BlockSettingsDialog.svelte'
  import OptionsEditorDialog from './blocks/OptionsEditorDialog.svelte'
  import InlineEdit from './InlineEdit.svelte'

  // 1.0's block in a template: one compact row with the block's name
  // (click to rename), its type, Pre-populate and delete; the whole row
  // drags to reorder. Ticking Pre-populate opens what a new card starts
  // with under the row (the text or items, or the options or settings);
  // unticking it clears that again.
  interface Props {
    block: Block
    /** The zone the rows drag in. */
    zone: string
    onchange: (change: BlockChange) => void
    onrename: (label: string) => void
    ondelete: () => void
  }
  let { block, zone, onchange, onrename, ondelete }: Props = $props()

  let prepopulate = $state(untrack(() => isPrepopulated(block)))
  let renaming = $state(false)
  let configuring = $state(false)
  const kind = $derived(prepopulateKind(block.type))

  function toggle(): void {
    prepopulate = !prepopulate
    if (!prepopulate) onchange(clearPrepopulated(block.type))
  }

  function rename(label: string): void {
    renaming = false
    onrename(label)
  }

  function configure(change: BlockChange): void {
    configuring = false
    onchange(change)
  }
</script>

<li class="block-row" aria-label={blockName(block)} use:draggable={{ kind: 'template-block', id: block.id, zone }}>
  <div class="block-header">
    {#if renaming}
      <InlineEdit value={block.label} label={t('block.name')} oncommit={rename} oncancel={() => (renaming = false)} />
    {:else}
      <button class="block-label-btn" title={t('block.rename')} onclick={() => (renaming = true)}>{blockName(block)}</button>
    {/if}
    <span class="block-type-hint">{t(`block.type.${block.type}`)}</span>
    {#if canPrepopulate(block.type)}
      <label class="prepopulate-toggle">
        <input type="checkbox" checked={prepopulate} onchange={toggle} />
        <span>{t('template_editor.prepopulate')}</span>
      </label>
    {/if}
    <button class="delete-btn" title={t('block.delete')} aria-label={t('block.delete')} onclick={ondelete}><Trash2 size={13} /></button>
  </div>
  {#if prepopulate}
    <div class="prepopulate-editor">
      {#if kind === 'value'}
        <BlockBody {block} {onchange} />
      {:else if kind === 'options'}
        <button class="configure" onclick={() => (configuring = true)}><ListTree size={12} />{t('block.edit_options')}</button>
      {:else}
        <button class="configure" onclick={() => (configuring = true)}><SlidersHorizontal size={12} />{t('block.settings.open')}</button>
      {/if}
    </div>
  {/if}
</li>

{#if configuring && kind === 'options'}
  <OptionsEditorDialog {block} onsave={configure} onclose={() => (configuring = false)} />
{:else if configuring}
  <BlockSettingsDialog {block} onsave={configure} onclose={() => (configuring = false)} />
{/if}

<style>
  /* 1.0's template block row. */
  .block-row {
    display: flex;
    flex-direction: column;
    padding: 0.4rem 0.5rem;
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: var(--radius);
  }
  .block-header {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  .block-label-btn {
    flex: 1;
    min-width: 0;
    padding: 0;
    overflow: hidden;
    background: none;
    border: none;
    color: var(--text-primary);
    font-size: 0.85rem;
    text-align: left;
    text-overflow: ellipsis;
    white-space: nowrap;
    cursor: pointer;
  }
  .block-label-btn:hover {
    color: var(--accent);
  }
  .block-type-hint {
    flex-shrink: 0;
    color: var(--text-muted);
    font-size: 0.65rem;
    text-transform: uppercase;
  }
  .prepopulate-toggle {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    gap: 4px;
    color: var(--text-muted);
    font-size: 0.7rem;
    white-space: nowrap;
    cursor: pointer;
    user-select: none;
  }
  .prepopulate-toggle input {
    margin: 0;
    cursor: pointer;
  }
  .delete-btn {
    flex-shrink: 0;
    padding: 2px;
    background: none;
    border: none;
    border-radius: 3px;
    color: var(--text-muted);
    line-height: 1;
    cursor: pointer;
  }
  .delete-btn:hover {
    color: var(--danger);
  }
  .prepopulate-editor {
    margin-top: 0.4rem;
    padding-left: 1.4rem;
  }
  .configure {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.2rem 0.5rem;
    background: none;
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-muted);
    font-size: 0.75rem;
    cursor: pointer;
  }
  .configure:hover {
    border-color: var(--accent);
    color: var(--accent);
  }
</style>
