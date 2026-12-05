<script lang="ts">
  import { ArrowUpRight, Square, SquareCheck, Trash2 } from 'lucide-svelte'
  import { asChecklist, asList, newId, type ChecklistItem, type ListItem } from '../../lib/blocks/values'
  import { draggable, dropZone, type DragItem } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import { DROP_END, reorder, type DropTarget } from '../../lib/reorder'
  import AddRow from '../AddRow.svelte'
  import DropLine from '../DropLine.svelte'
  import ItemText from '../ItemText.svelte'
  import type { BlockEditorProps } from './types'

  // 1.0's EditableChecklist and EditableList: the same rows, with a tick
  // box (and a progress bar) when the block is a checklist, a bullet when
  // it is a list. Every change saves at once. A row is dragged by itself;
  // a press in its text edits instead.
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
  <div class="bar-row">
    {#if done > 0}
      <button class="uncheck-all" title={t('block.items.uncheck_all')} aria-label={t('block.items.uncheck_all')} onclick={() => save(items.map((item) => ({ ...item, done: false })))}><Square size={16} /></button>
    {/if}
    <div class="bar" role="progressbar" aria-label={t('card.checklist_progress', { done, total: items.length })} aria-valuemin={0} aria-valuemax={items.length} aria-valuenow={done}>
      <div class="fill" style:width="{(done / items.length) * 100}%"></div>
    </div>
  </div>
{/if}

<ul use:dropZone={{ id: zone, accepts, ondrop: drop }}>
  {#each items as item (item.id)}
    <DropLine {zone} before={item.id} />
    <li class:done={item.done} use:draggable={{ kind: 'item', id: item.id, zone }}>
      {#if checkable}
        <button class="tick" role="checkbox" aria-checked={item.done === true} aria-label={item.text} title={t('block.items.toggle')} onclick={() => patch(item.id, { done: !item.done })}>
          {#if item.done}<SquareCheck size={16} />{:else}<Square size={16} />{/if}
        </button>
      {:else}
        <span class="bullet" aria-hidden="true">•</span>
      {/if}
      <ItemText text={item.text} label={t('block.items.item')} struck={item.done === true} onsave={(text) => patch(item.id, { text })} />
      {#if checkable && onpromote}
        <button class="act promote" title={t('block.items.promote')} aria-label={t('block.items.promote')} onclick={() => void promote(item)}><ArrowUpRight size={12} /></button>
      {/if}
      <button class="act danger" title={t('block.items.remove')} aria-label={t('block.items.remove')} onclick={() => save(items.filter((other) => other.id !== item.id))}><Trash2 size={12} /></button>
    </li>
  {/each}
  <DropLine {zone} before={DROP_END} />
</ul>

<div class="add">
  <AddRow label={t('block.items.add')} placeholder={t('block.items.placeholder')} onadd={add} mention />
</div>

<style>
  .bar-row {
    display: flex;
    align-items: center;
    gap: 0.35rem;
    margin-bottom: 0.4rem;
  }
  .bar {
    flex: 1;
    height: 4px;
    overflow: hidden;
    background: var(--bg-elevated);
    border-radius: 2px;
  }
  .fill {
    height: 100%;
    background: var(--success);
    border-radius: 2px;
    transition: width var(--duration-moderate);
  }
  .uncheck-all {
    display: inline-flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    width: 16px;
    height: 16px;
    padding: 0;
    background: transparent;
    border: none;
    border-radius: 3px;
    color: var(--text-muted);
    cursor: pointer;
  }
  .uncheck-all:hover,
  .uncheck-all:focus-visible {
    background: var(--bg-elevated);
    color: var(--text-primary);
    outline: none;
  }
  ul {
    display: flex;
    flex-direction: column;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: flex-start;
    gap: 0.35rem;
    padding: 2px 0;
    border-radius: 4px;
  }
  .tick {
    display: inline-flex;
    margin-top: 2px;
    padding: 0;
    background: none;
    border: none;
    color: var(--text-muted);
    cursor: pointer;
  }
  li.done .tick {
    color: var(--success);
  }
  .bullet {
    flex-shrink: 0;
    width: 16px;
    margin-top: 3px;
    color: var(--text-muted);
    font-size: 1rem;
    line-height: 1;
    text-align: center;
  }
  /* 1.0's .action-reveal: shown while the row is hovered. */
  .act {
    display: inline-flex;
    padding: 0.15rem 0.3rem;
    background: none;
    border: none;
    border-radius: 3px;
    color: transparent;
    cursor: pointer;
    transition: color var(--duration-fast), background var(--duration-fast);
  }
  li:hover .act,
  .act:focus-visible {
    color: var(--text-muted);
  }
  /* 1.0's promote arrow is always there, in the accent. */
  .act.promote {
    color: var(--accent);
  }
  .act:hover {
    background: var(--bg-elevated);
    color: var(--text-primary) !important;
  }
  .act.danger:hover {
    background: var(--danger-hover-bg);
    color: var(--danger-light) !important;
  }
  .act.danger:focus-visible {
    color: var(--danger-light);
  }
  @media (pointer: coarse) {
    .act {
      color: var(--text-muted);
    }
  }
  /* 1.0's add row: a field that grows, and Add. */
  .add {
    margin-top: 0.4rem;
  }
  .add :global(.add-row) {
    gap: 0.4rem;
  }
  .add :global(.field) {
    flex: 1;
    min-height: 0;
    padding: 0.3rem 0.5rem;
    background: var(--bg-elevated);
    border-radius: 4px;
    font-size: 0.85rem;
    line-height: 1.4;
  }
  .add :global(.btn) {
    min-height: 0;
    padding: 0.3rem 0.6rem;
    color: var(--text-secondary);
    font-size: 0.8rem;
    white-space: nowrap;
  }
  .add :global(.btn:disabled) {
    opacity: 1;
    cursor: pointer;
  }
  .add :global(.btn:hover) {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-color);
  }
</style>
