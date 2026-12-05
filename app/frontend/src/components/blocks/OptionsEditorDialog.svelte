<script lang="ts">
  import { Plus, X } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import type { Block } from '../../lib/api/contract.gen'
  import { blockName } from '../../lib/blocks/kinds'
  import type { BlockChange } from '../../lib/blocks/ops'
  import { OptionsDraft } from '../../lib/blocks/optionsDraft.svelte'
  import type { Orientation } from '../../lib/blocks/values'
  import { draggable, dropZone, type DragItem } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import { layer } from '../../lib/layers'
  import { DROP_END } from '../../lib/reorder'
  import Dialog from '../Dialog.svelte'
  import DropLine from '../DropLine.svelte'
  import OptionRow from './OptionRow.svelte'

  // 1.0's options editor for a select, radio or checkbox group: the one
  // setting that goes with them, the options (double-click or the pencil
  // to rename, dragged by the row), a field to add one, the count, Cancel
  // and Save. Everything is a draft until Save: closing any other way
  // throws it away. What the block has picked is never touched.
  interface Props {
    block: Block
    /** Save was pressed: the options and setting to write. Whoever opened the editor closes it. */
    onsave: (change: BlockChange) => void
    onclose: () => void
  }
  let { block, onsave, onclose }: Props = $props()

  const ZONE = 'options'
  const LAYOUTS: Orientation[] = ['vertical', 'horizontal']
  const draft = new OptionsDraft(untrack(() => block))
  const title = untrack(() => blockName(block))
  let adding = $state('')
  let addFocused = $state(false)
  let addField = $state<HTMLInputElement | null>(null)

  function add(): void {
    if (draft.add(adding)) adding = ''
  }

  const save = () => onsave(draft.change())

  /** Ctrl+Enter saves, after whatever was being typed has been taken; a plain Enter is the focused control's. */
  function onenter(event: KeyboardEvent): boolean | void {
    if (!(event.ctrlKey || event.metaKey)) return false
    save()
  }

  /** The add field: Enter adds and leaves it ready for the next; Ctrl+Enter adds and goes on to save. */
  function onAddEnter(event: KeyboardEvent): boolean | void {
    add()
    if (event.ctrlKey || event.metaKey) return false
  }

  function onAddEscape(): void {
    adding = ''
    addField?.blur()
  }

  const accepts = (item: DragItem) => item.kind === 'option'
</script>

<Dialog {title} size="small" bare {onclose} {onenter}>
  <header class="head">
    <h3>{title}</h3>
    <button class="close" title={t('common.close')} aria-label={t('common.close')} onclick={onclose}><X size={16} /></button>
  </header>

  <div class="toolbar">
    {#if draft.dropdown}
      <label class="toggle">
        <input type="checkbox" checked={draft.multi} onchange={(event) => (draft.multi = event.currentTarget.checked)} />
        <span>{t('block.options.multi')}</span>
      </label>
    {:else}
      <div class="orientation" role="group" aria-label={t('block.options.layout')}>
        <span class="orientation-label">{t('block.options.layout')}</span>
        {#each LAYOUTS as layout (layout)}
          <button class="orient" class:active={draft.orientation === layout} aria-pressed={draft.orientation === layout} onclick={() => (draft.orientation = layout)}>{t(`block.options.layouts.${layout}`)}</button>
        {/each}
      </div>
    {/if}
  </div>

  <div class="list">
    <ul use:dropZone={{ id: ZONE, accepts, ondrop: (item, before) => draft.move(item.id, before) }}>
      {#each draft.options as option (option.id)}
        <DropLine zone={ZONE} before={option.id} />
        <li use:draggable={{ kind: 'option', id: option.id, zone: ZONE }}>
          <OptionRow text={option.text} onrename={(text) => draft.rename(option.id, text)} onremove={() => draft.remove(option.id)} />
        </li>
      {/each}
      <DropLine zone={ZONE} before={DROP_END} />
    </ul>
    {#if draft.options.length === 0}
      <p class="empty">{t('block.options.empty')}</p>
    {/if}
  </div>

  <div class="add-row" use:layer={{ enabled: addFocused, onEscape: onAddEscape, onEnter: onAddEnter }}>
    <input type="text" aria-label={t('block.options.add')} placeholder={t('block.options.placeholder')} bind:value={adding} bind:this={addField} onfocus={() => (addFocused = true)} onblur={() => (addFocused = false)} />
    <button class="add" disabled={!adding.trim()} onclick={add}><Plus size={14} /><span>{t('common.add')}</span></button>
  </div>

  <footer class="foot">
    <span class="count">{t(draft.options.length === 1 ? 'block.options.count_one' : 'block.options.count_many', { count: draft.options.length })}</span>
    <div class="foot-actions">
      <button class="cancel" onclick={onclose}>{t('common.cancel')}</button>
      <button class="save" onclick={save}>{t('common.save')}</button>
    </div>
  </footer>
</Dialog>

<style>
  .head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 1rem 1.25rem 0.75rem;
    border-bottom: 1px solid var(--border-muted);
  }
  h3 {
    margin: 0;
    color: var(--text-primary);
    font-size: 1rem;
    font-weight: 600;
  }
  .close {
    display: flex;
    padding: 4px;
    background: none;
    border: none;
    border-radius: 4px;
    color: var(--text-muted);
    cursor: pointer;
  }
  .close:hover {
    background: var(--bg-hover);
    color: var(--text-primary);
  }
  .toolbar {
    display: flex;
    align-items: center;
    gap: 1rem;
    padding: 0.6rem 1.25rem;
    border-bottom: 1px solid var(--border-muted);
  }
  .toggle {
    display: flex;
    align-items: center;
    gap: 6px;
    color: var(--text-secondary);
    font-size: 0.8rem;
    cursor: pointer;
  }
  .toggle input {
    accent-color: var(--accent);
  }
  .orientation {
    display: flex;
    align-items: center;
    gap: 4px;
  }
  .orientation-label {
    margin-right: 4px;
    color: var(--text-muted);
    font-size: 0.8rem;
  }
  .orient {
    padding: 2px 10px;
    background: none;
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-muted);
    font-size: 0.75rem;
    cursor: pointer;
  }
  .orient.active {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-color);
  }
  .orient:hover:not(.active) {
    border-color: var(--accent);
    color: var(--accent);
  }
  .list {
    flex: 1;
    min-height: 100px;
    max-height: 340px;
    padding: 0.5rem 0;
    overflow-y: auto;
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 0.35rem 1.25rem;
    transition: background var(--duration-fast);
  }
  li:hover {
    background: var(--bg-hover);
  }
  .empty {
    margin: 0;
    padding: 1.5rem;
    color: var(--text-muted);
    font-size: 0.85rem;
    font-style: italic;
    text-align: center;
  }
  .add-row {
    display: flex;
    gap: 6px;
    padding: 0.6rem 1.25rem;
    border-top: 1px solid var(--border-muted);
  }
  .add-row input {
    flex: 1;
    min-width: 0;
    padding: 6px 10px;
    background: var(--bg-surface);
    border: 1px solid var(--border);
    border-radius: 6px;
    color: var(--text-primary);
    font-size: 0.9rem;
  }
  .add-row input:focus {
    border-color: var(--accent);
    outline: none;
  }
  .add {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 6px 12px;
    background: var(--accent);
    border: none;
    border-radius: 6px;
    color: var(--on-color);
    font-size: 0.85rem;
    white-space: nowrap;
    cursor: pointer;
  }
  .add:disabled {
    opacity: 0.4;
    cursor: default;
  }
  .add:hover:not(:disabled) {
    filter: brightness(1.1);
  }
  .foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0.75rem 1.25rem;
    border-top: 1px solid var(--border-muted);
  }
  .count {
    color: var(--text-faint);
    font-size: 0.75rem;
  }
  .foot-actions {
    display: flex;
    gap: 0.5rem;
  }
  .cancel,
  .save {
    padding: 0.4rem 0.9rem;
    border-radius: 5px;
    font-size: 0.85rem;
    cursor: pointer;
  }
  .cancel {
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    color: var(--text-body);
  }
  .cancel:hover {
    background: var(--bg-surface);
  }
  .save {
    background: var(--accent);
    border: none;
    color: var(--on-color);
    font-weight: 500;
  }
  .save:hover {
    filter: brightness(1.1);
  }
</style>
