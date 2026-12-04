<script lang="ts">
  import { ChevronRight, Pencil, Smile, Trash2 } from 'lucide-svelte'
  import { draggable, type DraggableParams } from '../lib/dnd.svelte'
  import { t } from '../lib/i18n'
  import Icon from './Icon.svelte'
  import NodeEditor, { type NodeChange } from './NodeEditor.svelte'

  // One row of the sidebar tree: a brand, a stream or a project. The row
  // is dragged by its body; its icon, rename and delete appear on hover
  // and focus (always, on touch). Renaming edits the description too.
  interface Props {
    name: string
    description?: string
    icon?: string
    /** How deep the row sits: 0 for a brand. */
    depth: number
    /** Dragging: the row's kind, id and the list it is in. */
    drag: DraggableParams
    /** Set for rows that hold others; omit for a leaf. */
    expanded?: boolean
    selected?: boolean
    /** Show the name and description as an editor instead. */
    editing?: boolean
    onactivate: () => void
    onedit: () => void
    oncommit: (change: NodeChange) => void
    oncancel: () => void
    onicon: () => void
    ondelete: () => void
  }
  let { name, description = '', icon = '', depth, drag, expanded, selected = false, editing = false, onactivate, onedit, oncommit, oncancel, onicon, ondelete }: Props = $props()

  const tooltip = $derived(description ? `${name} — ${description}` : name)
</script>

<div class="row" class:selected style:--depth={depth} use:draggable={{ ...drag, disabled: editing || drag.disabled }}>
  {#if editing}
    <NodeEditor {name} {description} {oncommit} {oncancel} />
  {:else}
    <button class="label" title={tooltip} aria-expanded={expanded} aria-current={selected ? 'page' : undefined} onclick={onactivate}>
      {#if expanded !== undefined}
        <span class="chevron" class:open={expanded}><ChevronRight size={12} /></span>
      {/if}
      {#if icon}<Icon value={icon} size={14} />{/if}
      <span class="name">{name}</span>
    </button>
    <span class="actions">
      <button class="icon-btn" title={t('tree.icon')} aria-label={t('tree.icon_named', { name })} onclick={onicon}><Smile size={12} /></button>
      <button class="icon-btn" title={t('tree.rename')} aria-label={t('tree.rename_named', { name })} onclick={onedit}><Pencil size={12} /></button>
      <button class="icon-btn danger" title={t('common.delete')} aria-label={t('tree.delete_named', { name })} onclick={ondelete}><Trash2 size={12} /></button>
    </span>
  {/if}
</div>

<style>
  .row {
    position: relative;
    display: flex;
    align-items: center;
    padding-left: calc(var(--depth) * var(--space-4));
    border-radius: var(--radius-sm);
  }
  .row:hover,
  .row:focus-within {
    background: var(--bg-hover);
  }
  .row.selected {
    background: var(--accent-glow-3);
  }
  .label {
    display: flex;
    flex: 1;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
    min-height: var(--hit);
    padding: 0 var(--space-2);
    background: none;
    border: none;
    color: var(--text-body);
    text-align: left;
    cursor: inherit;
  }
  .row.selected .label {
    color: var(--text-primary);
    font-weight: 500;
  }
  .name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .chevron {
    display: grid;
    flex: none;
    transition: transform var(--duration-fast);
  }
  .chevron.open {
    transform: rotate(90deg);
  }
  .actions {
    display: flex;
    flex: none;
    opacity: 0;
  }
  .row:hover .actions,
  .row:focus-within .actions {
    opacity: 1;
  }
  .actions .icon-btn {
    width: calc(var(--hit) - var(--space-1));
  }
  @media (pointer: coarse) {
    .actions {
      opacity: 1;
    }
  }
</style>
