<script lang="ts">
  import { untrack } from 'svelte'
  import type { Block } from '../../lib/api/contract.gen'
  import { Folding } from '../../lib/blocks/folding.svelte'
  import { blockName, isCollapsible, type BlockType } from '../../lib/blocks/kinds'
  import { hasSettings } from '../../lib/blocks/settings'
  import { changeBlock, clearBlock, placeBlock, promoteBlock, removeBlock, renameBlock, shownBlocks, type BlockChange, type BlocksEdit } from '../../lib/blocks/ops'
  import { askConfirm } from '../../lib/confirm.svelte'
  import { dropZone, type DragItem } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import { DROP_END, type DropTarget } from '../../lib/reorder'
  import DropLine from '../DropLine.svelte'
  import FoldToolbar from '../FoldToolbar.svelte'
  import BlockBody from './BlockBody.svelte'
  import BlockShell from './BlockShell.svelte'
  import BlockSettingsDialog from './BlockSettingsDialog.svelte'
  import OptionsEditorDialog from './OptionsEditorDialog.svelte'
  import type { BlockHost } from './types'

  // A list of blocks, each in its shell, in an order that can be dragged
  // (hold Ctrl to copy). Every change is one pure function from
  // lib/blocks/ops, handed to whoever holds the blocks: an open card saves
  // it at once, a template being edited keeps it until Save.
  interface Props {
    blocks: readonly Block[]
    /** A change to the whole list; failKey names the message if it can't be kept. */
    onedit: (change: BlocksEdit, failKey?: string) => void
    /** A block added a moment ago: it is opened, ready to type in. */
    freshBlockId?: string | null
    /** Makes a card of a checklist item. Left out where that makes no sense. */
    onpromoteitem?: (title: string) => Promise<boolean>
    /** The card the blocks are on. Left out for a template. */
    host?: BlockHost
  }
  let { blocks: all, onedit: edit, freshBlockId = null, onpromoteitem, host }: Props = $props()

  const ZONE = 'blocks'
  const blocks = $derived(shownBlocks(all))
  const folding = new Folding(untrack(() => blocks))
  const foldable = $derived(blocks.filter(isCollapsible).length)
  /** The block whose options or settings are being edited, by id. */
  let optionsFor = $state<string | null>(null)
  const optionsBlock = $derived(blocks.find((block) => block.id === optionsFor))

  $effect(() => {
    if (freshBlockId) untrack(() => folding.open(freshBlockId, blocks))
  })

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

  const accepts = (item: DragItem) => item.kind === 'block' && blocks.some((block) => block.id === item.id)
  const drop = (item: DragItem, before: DropTarget, copy: boolean) => edit((all) => placeBlock(all, item.id, before, copy))
</script>

<!-- 1.0's rule above the blocks, its fold controls on it once there are two to fold. -->
<div class="rule">
  {#if foldable > 1}
    <FoldToolbar
      label={t('block.toolbar')}
      expandLabel={t('block.expand_all')}
      collapseLabel={t('block.collapse_all')}
      single={folding.mode === 'single'}
      modeLabel={t(folding.mode === 'single' ? 'block.mode_single' : 'block.mode_multi')}
      modeHint={t(folding.mode === 'single' ? 'block.mode_single_hint' : 'block.mode_multi_hint')}
      onexpand={() => folding.expandAll()}
      oncollapse={() => folding.collapseAll(blocks)}
      ontogglemode={() => folding.setMode(folding.mode === 'single' ? 'multi' : 'single', blocks)}
    />
  {/if}
</div>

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
      fresh={block.id === freshBlockId}
    >
      <BlockBody {block} fresh={block.id === freshBlockId} onchange={(patch) => change(block.id, patch)} {onpromoteitem} {host} />
    </BlockShell>
  {/each}
  <DropLine zone={ZONE} before={DROP_END} />
</div>

{#if optionsBlock && hasSettings(optionsBlock.type)}
  <BlockSettingsDialog block={optionsBlock} onsave={(patch) => saveOptions(optionsBlock.id, patch)} onclose={() => (optionsFor = null)} />
{:else if optionsBlock}
  <OptionsEditorDialog block={optionsBlock} onsave={(patch) => saveOptions(optionsBlock.id, patch)} onclose={() => (optionsFor = null)} />
{/if}

<style>
  .rule {
    position: relative;
    width: 100%;
    height: 0;
    margin: 0.75rem 0;
    border-top: 1px solid var(--border-muted);
  }
  .blocks {
    display: flex;
    flex-direction: column;
    width: 100%;
  }
</style>
