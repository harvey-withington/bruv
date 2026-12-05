<script lang="ts">
  import { Plus } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import type { Block, CardTemplate } from '../lib/api/contract.gen'
  import { BLOCK_TYPES, blockIcon, blockName, type BlockType } from '../lib/blocks/kinds'
  import { withKeys } from '../lib/blocks/keys'
  import { changeBlock, newBlock, placeBlock, removeBlock, renameBlock, type BlocksEdit } from '../lib/blocks/ops'
  import { askConfirm } from '../lib/confirm.svelte'
  import { dropZone, type DragItem } from '../lib/dnd.svelte'
  import { t } from '../lib/i18n'
  import { DROP_END, type DropTarget } from '../lib/reorder'
  import type { VaultStore } from '../lib/vault.svelte'
  import Dialog from './Dialog.svelte'
  import DropLine from './DropLine.svelte'
  import Popover from './Popover.svelte'
  import TemplateBlockRow from './TemplateBlockRow.svelte'

  // A card template: the blocks a card of a type starts with. Laid out as
  // 1.0's: the Template badge, the name, the types using it, each block a
  // compact row (TemplateBlockRow) dragged to reorder, and a dashed Add
  // block under them. Nothing is saved until Save.
  interface Props {
    vault: VaultStore
    /** The template to change; null makes a new one. */
    template: CardTemplate | null
    onclose: () => void
  }
  let { vault, template, onclose }: Props = $props()

  let name = $state(untrack(() => template?.name ?? ''))
  let blocks = $state.raw<readonly Block[]>(untrack(() => template?.blocks ?? []))
  let changed = $state(false)
  let busy = $state(false)
  const id = $props.id()

  const ready = $derived(name.trim() !== '' && !busy)
  /** The types whose cards start from this template. */
  const usedBy = $derived(template ? vault.cardTypes.filter((type) => type.template_id === template.id) : [])
  /** What 1.0 offered a template: every block but a survey and a slide deck, which are filled in on a card. */
  const offered = BLOCK_TYPES.filter((type) => type !== 'survey' && type !== 'slide_deck')

  let picking = $state(false)
  let addButton = $state<HTMLElement | null>(null)

  function edit(change: BlocksEdit): void {
    blocks = change(blocks)
    changed = true
  }

  function add(type: BlockType): void {
    picking = false
    const block = newBlock(type, t(`block.type.${type}`))
    edit((all) => [...all, block])
  }

  async function remove(block: Block): Promise<void> {
    if (await askConfirm({ title: t('block.delete_title', { name: blockName(block) }), confirmLabel: t('common.delete') })) edit((all) => removeBlock(all, block.id))
  }

  const ZONE = 'template-blocks'
  const accepts = (item: DragItem) => item.kind === 'template-block' && blocks.some((block) => block.id === item.id)
  const drop = (item: DragItem, before: DropTarget) => edit((all) => placeBlock(all, item.id, before))

  async function save(): Promise<void> {
    if (!ready) return
    busy = true
    const draft = { name: name.trim(), blocks: withKeys(blocks) }
    const saved = await vault.changeCatalog('error.save', (api) => (template ? api.updateCardTemplate(template.id, draft) : api.createCardTemplate(draft)))
    busy = false
    if (saved) onclose()
  }

  async function close(): Promise<void> {
    if (changed && !(await askConfirm({ title: t('types.discard_title'), confirmLabel: t('types.discard') }))) return
    onclose()
  }

  function onenter(event: KeyboardEvent): boolean | void {
    if (!(event.ctrlKey || event.metaKey)) return false
    void save()
  }
</script>

<Dialog title={t(template ? 'template_editor.title_edit' : 'template_editor.title_create')} size="medium" onclose={() => void close()} {onenter}>
  {#snippet heading()}
    <div class="header-left">
      <span class="template-badge">{t('template_editor.banner')}</span>
      <h2>{t(template ? 'template_editor.title_edit' : 'template_editor.title_create')}</h2>
    </div>
  {/snippet}
  <div class="editor">
    <div class="field-row">
      <label class="field-label" for="{id}-name">{t('template_editor.name')}</label>
      <input id="{id}-name" class="field-input" type="text" autocomplete="off" placeholder={t('template_editor.name_placeholder')} data-autofocus bind:value={name} oninput={() => (changed = true)} />
    </div>

    {#if usedBy.length > 0}
      <div class="used-by-row">
        <span class="used-by-label">{t('template_editor.used_by')}</span>
        {#each usedBy as type (type.id)}
          <span class="used-by-chip">{type.label}</span>
        {/each}
      </div>
    {/if}

    <div class="blocks-section">
      {#if blocks.length === 0}
        <p class="empty-hint">{t('template_editor.no_blocks')}</p>
      {:else}
        <ul class="blocks-list" use:dropZone={{ id: ZONE, accepts, ondrop: drop }}>
          {#each blocks as block (block.id)}
            <DropLine zone={ZONE} before={block.id} />
            <TemplateBlockRow {block} zone={ZONE} onchange={(patch) => edit((all) => changeBlock(all, block.id, patch))} onrename={(label) => edit((all) => renameBlock(all, block.id, label))} ondelete={() => void remove(block)} />
          {/each}
          <DropLine zone={ZONE} before={DROP_END} />
        </ul>
      {/if}
      <button class="add-block-btn" bind:this={addButton} aria-haspopup="menu" aria-expanded={picking} onclick={() => (picking = !picking)}><Plus size={14} />{t('template_editor.add_block')}</button>
    </div>
  </div>
  {#snippet footer()}
    <button class="btn" onclick={() => void close()}>{t('common.cancel')}</button>
    <button class="btn primary" disabled={!ready} onclick={() => void save()}>{t(busy ? 'template_editor.saving' : 'common.save')}</button>
  {/snippet}
</Dialog>

{#if picking}
  <Popover anchor={addButton} label={t('template_editor.add_block')} role="menu" onclose={() => (picking = false)}>
    <div class="block-picker">
      {#each offered as type (type)}
        {@const TypeIcon = blockIcon(type)}
        <button class="block-picker-option" role="menuitem" title={t(`block.type.${type}`)} onclick={() => add(type)}><TypeIcon size={14} /><span>{t(`block.type.${type}`)}</span></button>
      {/each}
    </div>
  </Popover>
{/if}

<style>
  /* 1.0's template editor. */
  .header-left {
    display: flex;
    align-items: center;
    gap: 0.6rem;
  }
  .template-badge {
    padding: 2px 8px;
    background: var(--accent);
    border-radius: 4px;
    color: var(--on-color);
    font-size: 0.65rem;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }
  h2 {
    margin: 0;
    font-size: 1.1rem;
    font-weight: 600;
  }
  .editor {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }
  .field-row {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
  }
  .field-label {
    color: var(--text-muted);
    font-size: 0.85rem;
    font-weight: 500;
  }
  .field-input {
    width: 100%;
    padding: 0.5rem 0.6rem;
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    color: var(--text-primary);
    font-size: 0.85rem;
  }
  .field-input:focus {
    border-color: var(--accent);
    outline: none;
  }
  .used-by-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
  }
  .used-by-label {
    color: var(--text-muted);
    font-size: 0.7rem;
  }
  .used-by-chip {
    padding: 1px 8px;
    background: var(--bg-base);
    border: 1px solid var(--border);
    border-radius: 999px;
    color: var(--text-primary);
    font-size: 0.7rem;
  }
  .blocks-section {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }
  .blocks-list {
    display: flex;
    flex-direction: column;
    gap: 4px;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .empty-hint {
    margin: 0;
    padding: 1.25rem 0;
    color: var(--text-muted);
    font-size: 0.8rem;
    text-align: center;
  }
  .add-block-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    width: 100%;
    padding: 0.4rem 0.75rem;
    background: none;
    border: 1px dashed var(--border);
    border-radius: var(--radius);
    color: var(--text-muted);
    font-size: 0.8rem;
    cursor: pointer;
  }
  .add-block-btn:hover {
    border-color: var(--accent);
    color: var(--accent);
  }
  .block-picker {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 2px;
    min-width: 220px;
  }
  .block-picker-option {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.4rem 0.6rem;
    background: transparent;
    border: none;
    border-radius: 5px;
    color: var(--text-primary);
    font-size: 0.8rem;
    white-space: nowrap;
    cursor: pointer;
  }
  .block-picker-option:hover {
    background: var(--bg-elevated);
  }
</style>
