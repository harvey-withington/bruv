<script lang="ts">
  import { ChevronsDownUp, ChevronsUpDown, ListCollapse, ListTree } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import type { Block, CardDetail } from '../../lib/api/contract.gen'
  import { Folding } from '../../lib/blocks/folding.svelte'
  import { blockName, isCollapsible, type BlockType } from '../../lib/blocks/kinds'
  import { changeBlock, clearBlock, placeBlock, promoteBlock, removeBlock, renameBlock, shownBlocks, type BlockChange } from '../../lib/blocks/ops'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { dropZone, type DragItem } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import { DROP_END, type DropTarget } from '../../lib/reorder'
  import { showToast } from '../../lib/toast.svelte'
  import type { VaultStore } from '../../lib/vault.svelte'
  import DropLine from '../DropLine.svelte'
  import BlockBody from './BlockBody.svelte'
  import BlockShell from './BlockShell.svelte'
  import OptionsEditorDialog from './OptionsEditorDialog.svelte'

  // The blocks of the open card: each in its shell, in an order that can
  // be dragged (hold Ctrl to copy). Every change is one pure function from
  // lib/blocks/ops, handed to the vault, which shows it at once and saves.
  interface Props {
    vault: VaultStore
    detail: CardDetail
    /** A block added a moment ago: it is opened, ready to type in. */
    freshBlockId?: string | null
  }
  let { vault, detail, freshBlockId = null }: Props = $props()

  const ZONE = 'blocks'
  const blocks = $derived(shownBlocks(detail.card.blocks))
  const folding = new Folding(untrack(() => blocks))
  const foldable = $derived(blocks.filter(isCollapsible).length)
  /** The block whose options are being edited, by id. */
  let optionsFor = $state<string | null>(null)
  const optionsBlock = $derived(blocks.find((block) => block.id === optionsFor))

  $effect(() => {
    if (freshBlockId) untrack(() => folding.open(freshBlockId, blocks))
  })

  const edit = (change: (blocks: readonly Block[]) => readonly Block[], failKey?: string) => void vault.editBlocks(change, failKey)
  const change = (id: string, patch: BlockChange) => edit((all) => changeBlock(all, id, patch))

  async function remove(block: Block): Promise<void> {
    const sure = await askConfirm({ title: t('block.delete_title', { name: blockName(block) }), confirmLabel: t('common.delete') })
    if (sure) edit((all) => removeBlock(all, block.id), 'error.delete')
  }

  async function clear(block: Block): Promise<void> {
    const sure = await askConfirm({ title: t('block.clear_title', { name: blockName(block) }), message: t('block.clear_message'), confirmLabel: t('block.clear_confirm') })
    if (sure) edit((all) => clearBlock(all, block.id))
  }

  function saveOptions(id: string, patch: BlockChange): void {
    optionsFor = null
    change(id, patch)
  }

  function promote(block: Block, target: BlockType): void {
    edit((all) => promoteBlock(all, block.id, target))
  }

  /** Makes a card of a checklist item, filed where this card is. */
  async function promoteItem(title: string): Promise<boolean> {
    const shown = detail.category_ids.find((id) => vault.category(id) !== null)
    const draft = { title, type: detail.card.type || undefined, category_id: shown ?? detail.category_ids[0] }
    const created = await vault.attempt('error.create', (api) => api.createCard(draft))
    if (created) showToast(t('block.items.promoted', { title }), 'success')
    return created !== undefined
  }

  const accepts = (item: DragItem) => item.kind === 'block'
  const drop = (item: DragItem, before: DropTarget, copy: boolean) => edit((all) => placeBlock(all, item.id, before, copy))
</script>

{#if foldable > 1}
  <div class="toolbar" role="toolbar" aria-label={t('block.toolbar')}>
    <button class="icon-btn small" title={t('block.expand_all')} aria-label={t('block.expand_all')} onclick={() => folding.expandAll()}><ChevronsUpDown size={14} /></button>
    <button class="icon-btn small" title={t('block.collapse_all')} aria-label={t('block.collapse_all')} onclick={() => folding.collapseAll(blocks)}><ChevronsDownUp size={14} /></button>
    {#if folding.mode === 'single'}
      <button class="icon-btn small" title={t('block.mode_single_hint')} aria-label={t('block.mode_single')} aria-pressed="true" onclick={() => folding.setMode('multi', blocks)}><ListCollapse size={14} /></button>
    {:else}
      <button class="icon-btn small" title={t('block.mode_multi_hint')} aria-label={t('block.mode_single')} aria-pressed="false" onclick={() => folding.setMode('single', blocks)}><ListTree size={14} /></button>
    {/if}
  </div>
{/if}

<div class="blocks" use:dropZone={{ id: ZONE, accepts, ondrop: drop }}>
  {#each blocks as block (block.id)}
    <DropLine zone={ZONE} before={block.id} />
    <BlockShell
      {block}
      folded={folding.isFolded(block.id)}
      ontogglefold={() => folding.toggle(block.id, blocks)}
      onrename={(label) => edit((all) => renameBlock(all, block.id, label), 'error.rename')}
      onclear={() => void clear(block)}
      ondelete={() => void remove(block)}
      onpromote={(target) => promote(block, target)}
      onoptions={() => (optionsFor = block.id)}
    >
      <BlockBody {block} fresh={block.id === freshBlockId} onchange={(patch) => change(block.id, patch)} onpromoteitem={promoteItem} />
    </BlockShell>
  {/each}
  <DropLine zone={ZONE} before={DROP_END} />
</div>

{#if optionsBlock}
  <OptionsEditorDialog block={optionsBlock} onsave={(patch) => saveOptions(optionsBlock.id, patch)} onclose={() => (optionsFor = null)} />
{/if}

<style>
  .toolbar {
    display: flex;
    justify-content: flex-end;
    width: 100%;
    border-bottom: 1px solid var(--border-muted);
  }
  .blocks {
    display: flex;
    flex-direction: column;
    width: 100%;
  }
</style>
