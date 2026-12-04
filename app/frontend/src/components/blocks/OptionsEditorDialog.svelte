<script lang="ts">
  import { GripVertical, Pencil, Trash2 } from 'lucide-svelte'
  import { untrack } from 'svelte'
  import type { Block } from '../../lib/api/contract.gen'
  import { blockName } from '../../lib/blocks/kinds'
  import type { BlockChange } from '../../lib/blocks/ops'
  import { OptionsDraft } from '../../lib/blocks/optionsDraft.svelte'
  import type { Orientation } from '../../lib/blocks/values'
  import { draggable, dropZone, type DragItem } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import { DROP_END } from '../../lib/reorder'
  import AddRow from '../AddRow.svelte'
  import Dialog from '../Dialog.svelte'
  import DropLine from '../DropLine.svelte'
  import InlineEdit from '../InlineEdit.svelte'

  // The options of a select, radio or checkbox group, and the one setting
  // that goes with them. Everything is a draft until Save: closing any
  // other way throws it away. What the block has picked is never touched.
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
  let renaming = $state<string | null>(null)

  function rename(id: string, text: string): void {
    renaming = null
    draft.rename(id, text)
  }

  const save = () => onsave(draft.change())

  /** Ctrl+Enter saves, after whatever was being typed has been taken; a plain Enter is the focused control's. */
  function onenter(event: KeyboardEvent): boolean | void {
    if (!(event.ctrlKey || event.metaKey)) return false
    save()
  }

  const accepts = (item: DragItem) => item.kind === 'option'
</script>

<Dialog title={blockName(block)} size="small" {onclose} {onenter}>
  {#if draft.dropdown}
    <label class="setting">
      <input type="checkbox" checked={draft.multi} onchange={(event) => (draft.multi = event.currentTarget.checked)} />
      {t('block.options.multi')}
    </label>
  {:else}
    <div class="setting" role="group" aria-label={t('block.options.layout')}>
      <span>{t('block.options.layout')}</span>
      {#each LAYOUTS as layout (layout)}
        <button class="btn" class:primary={draft.orientation === layout} aria-pressed={draft.orientation === layout} onclick={() => (draft.orientation = layout)}>{t(`block.options.layouts.${layout}`)}</button>
      {/each}
    </div>
  {/if}

  {#if draft.options.length === 0}
    <p class="empty-note">{t('block.options.empty')}</p>
  {/if}
  <ul use:dropZone={{ id: ZONE, accepts, ondrop: (item, before) => draft.move(item.id, before) }}>
    {#each draft.options as option (option.id)}
      <DropLine zone={ZONE} before={option.id} />
      <li use:draggable={{ kind: 'option', id: option.id, zone: ZONE, handle: '.grip' }}>
        <span class="grip" title={t('common.drag')}><GripVertical size={14} /></span>
        {#if renaming === option.id}
          <InlineEdit value={option.text} label={t('block.options.name')} oncommit={(text) => rename(option.id, text)} oncancel={() => (renaming = null)} />
        {:else}
          <button class="text" title={t('block.options.rename')} onclick={() => (renaming = option.id)}>{option.text}</button>
          <button class="icon-btn small" title={t('block.options.rename')} aria-label={t('block.options.rename')} onclick={() => (renaming = option.id)}><Pencil size={14} /></button>
          <button class="icon-btn small danger" title={t('block.options.remove')} aria-label={t('block.options.remove')} onclick={() => draft.remove(option.id)}><Trash2 size={14} /></button>
        {/if}
      </li>
    {/each}
    <DropLine zone={ZONE} before={DROP_END} />
  </ul>

  <AddRow label={t('block.options.add')} placeholder={t('block.options.placeholder')} onadd={(text) => draft.add(text)} singleLine />

  {#snippet footer()}
    <span class="count">{t(draft.options.length === 1 ? 'block.options.count_one' : 'block.options.count_many', { count: draft.options.length })}</span>
    <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
    <button class="btn primary" onclick={save}>{t('common.save')}</button>
  {/snippet}
</Dialog>

<style>
  .setting {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    margin-bottom: var(--space-3);
  }
  label.setting {
    cursor: pointer;
  }
  .setting input {
    margin: 0;
    accent-color: var(--accent);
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
    align-items: center;
    gap: var(--space-1);
    min-height: var(--hit);
  }
  .text {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    padding: var(--space-1);
    background: none;
    border: none;
    border-radius: var(--radius-sm);
    color: var(--text-body);
    text-align: left;
    text-overflow: ellipsis;
    white-space: nowrap;
    cursor: text;
  }
  .text:hover {
    background: var(--bg-hover);
  }
  .count {
    margin-right: auto;
    align-self: center;
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
</style>
