<script lang="ts">
  import { ArrowUpRight, GripVertical, Square, SquareCheck, Trash2 } from 'lucide-svelte'
  import { asChecklist, asList, newId, type ChecklistItem, type ListItem } from '../../lib/blocks/values'
  import { draggable, dropZone, type DragItem } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import { DROP_END, reorder, type DropTarget } from '../../lib/reorder'
  import AddRow from '../AddRow.svelte'
  import DropLine from '../DropLine.svelte'
  import ItemText from '../ItemText.svelte'
  import type { BlockEditorProps } from './types'

  // A checklist or a list: the same rows, with a tick box (and a progress
  // bar) when the block is a checklist. Every change saves at once. Rows
  // are dragged by their grip, since the text is somewhere to click.
  interface Props extends BlockEditorProps {
    /** Makes a card of an item; resolves true once it exists. Checklists only. */
    onpromote?: (text: string) => Promise<boolean>
  }
  let { block, onchange, onpromote }: Props = $props()

  type Item = ListItem & Partial<Pick<ChecklistItem, 'done'>>

  const checkable = $derived(block.type === 'checklist')
  const items = $derived<Item[]>(checkable ? asChecklist(block.value) : asList(block.value))
  const done = $derived(items.filter((item) => item.done).length)
  const zone = $derived(`items:${block.id}`)

  const save = (value: readonly Item[]) => onchange({ value })
  const patch = (id: string, change: Partial<Item>) => save(items.map((item) => (item.id === id ? { ...item, ...change } : item)))

  function add(text: string): void {
    save([...items, checkable ? { id: newId('ck'), text, done: false } : { id: newId('li'), text }])
  }

  async function promote(item: Item): Promise<void> {
    if (await onpromote?.(item.text)) patch(item.id, { done: true })
  }

  const accepts = (item: DragItem) => item.kind === 'item' && item.zone === zone
  const drop = (item: DragItem, before: DropTarget) => {
    const next = reorder(items, item.id, before)
    if (next !== items) save(next)
  }
</script>

{#if checkable && items.length > 0}
  <div class="progress">
    {#if done > 0}
      <button class="icon-btn small" title={t('block.items.uncheck_all')} aria-label={t('block.items.uncheck_all')} onclick={() => save(items.map((item) => ({ ...item, done: false })))}><Square size={14} /></button>
    {/if}
    <div class="bar" role="progressbar" aria-label={t('card.checklist_progress', { done, total: items.length })} aria-valuemin={0} aria-valuemax={items.length} aria-valuenow={done}>
      <div class="fill" style:width="{(done / items.length) * 100}%"></div>
    </div>
  </div>
{/if}

<ul use:dropZone={{ id: zone, accepts, ondrop: drop }}>
  {#each items as item (item.id)}
    <DropLine {zone} before={item.id} />
    <li use:draggable={{ kind: 'item', id: item.id, zone, handle: '.grip' }}>
      <span class="grip" title={t('common.drag')}><GripVertical size={14} /></span>
      {#if checkable}
        <button class="icon-btn small tick" class:done={item.done} role="checkbox" aria-checked={item.done === true} aria-label={item.text} title={t('block.items.toggle')} onclick={() => patch(item.id, { done: !item.done })}>
          {#if item.done}<SquareCheck size={16} />{:else}<Square size={16} />{/if}
        </button>
      {:else}
        <span class="bullet" aria-hidden="true">•</span>
      {/if}
      <ItemText text={item.text} label={t('block.items.item')} struck={item.done === true} onsave={(text) => patch(item.id, { text })} />
      <span class="actions">
        {#if checkable && onpromote}
          <button class="icon-btn small" title={t('block.items.promote')} aria-label={t('block.items.promote')} onclick={() => void promote(item)}><ArrowUpRight size={14} /></button>
        {/if}
        <button class="icon-btn small danger" title={t('block.items.remove')} aria-label={t('block.items.remove')} onclick={() => save(items.filter((other) => other.id !== item.id))}><Trash2 size={14} /></button>
      </span>
    </li>
  {/each}
  <DropLine {zone} before={DROP_END} />
</ul>

<AddRow label={t('block.items.add')} placeholder={t('block.items.placeholder')} onadd={add} mention />

<style>
  .progress {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: 24px;
    margin-bottom: var(--space-1);
  }
  .bar {
    flex: 1;
    height: 4px;
    overflow: hidden;
    background: var(--bg-subtle);
    border-radius: 2px;
  }
  .fill {
    height: 100%;
    background: var(--success);
    transition: width var(--duration-normal);
  }
  ul {
    display: flex;
    flex-direction: column;
    margin: 0 0 var(--space-2);
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: flex-start;
    gap: var(--space-1);
  }
  .bullet {
    width: 16px;
    padding-top: var(--space-1);
    color: var(--text-muted);
    text-align: center;
  }
  .tick.done {
    color: var(--success);
  }
  .actions {
    display: flex;
    opacity: 0;
    transition: opacity var(--duration-fast);
  }
  li .grip {
    opacity: 0;
  }
  li:hover .actions,
  li:focus-within .actions,
  li:hover .grip {
    opacity: 1;
  }
  @media (hover: none) {
    .actions,
    li .grip {
      opacity: 1;
    }
  }
</style>
