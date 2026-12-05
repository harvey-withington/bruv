<script lang="ts">
  import { ChevronDown, ChevronRight, Pencil, Smile, Trash2 } from 'lucide-svelte'
  import { draggable, type DraggableParams } from '../lib/dnd.svelte'
  import { t } from '../lib/i18n'
  import Icon from './Icon.svelte'
  import NodeEditor, { type NodeChange } from './NodeEditor.svelte'

  // One row of the sidebar tree: a brand, a stream or a project. The row
  // is dragged by its body; its icon, rename and delete appear over its
  // right end on hover and focus (always, on touch), the name fading out
  // under them, as in 1.0. Renaming edits the description too.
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

<div class="row" class:selected class:brand={depth === 0} class:stream={depth === 1} class:leaf={expanded === undefined} style:--depth={depth} use:draggable={{ ...drag, disabled: editing || drag.disabled }}>
  {#if editing}
    <NodeEditor {name} {description} {oncommit} {oncancel} />
  {:else}
    <button class="label" title={tooltip} aria-expanded={expanded} aria-current={selected ? 'page' : undefined} onclick={onactivate}>
      {#if expanded !== undefined}
        <span class="chevron">{#if expanded}<ChevronDown size={12} />{:else}<ChevronRight size={12} />{/if}</span>
      {/if}
      {#if icon}<Icon value={icon} size={14} />{/if}
      <span class="name">{name}</span>
    </button>
    <span class="actions">
      <button title={t('tree.icon')} aria-label={t('tree.icon_named', { name })} onclick={onicon}><Smile size={12} /></button>
      <button title={t('tree.rename')} aria-label={t('tree.rename_named', { name })} onclick={onedit}><Pencil size={12} /></button>
      <button class="danger" title={t('common.delete')} aria-label={t('tree.delete_named', { name })} onclick={ondelete}><Trash2 size={12} /></button>
    </span>
  {/if}
</div>

<style>
  /* 1.0's tree row: each level a rem further in, a project a little more. */
  .row {
    position: relative;
    display: flex;
    align-items: center;
    margin-left: calc(var(--depth) * 1rem);
    transition: background var(--duration-fast) var(--ease-out);
  }
  .row:hover,
  .row:focus-within {
    background: var(--accent-glow-2);
  }
  .row.selected {
    background: var(--accent-glow-1);
  }
  .label {
    font-family: var(--font-control);
    display: flex;
    flex: 1;
    align-items: center;
    gap: 0.4rem;
    min-width: 0;
    padding: 0.35rem 0.75rem;
    background: none;
    border: none;
    color: var(--text-body);
    font-size: 0.85rem;
    line-height: 1rem;
    text-align: left;
    cursor: inherit;
  }
  .brand .label {
    color: var(--text-strong);
    font-weight: 600;
  }
  .stream .label {
    color: var(--text-secondary);
  }
  .leaf .label {
    padding-left: 2rem;
  }
  .row.selected .label {
    color: var(--text-primary);
    font-weight: 500;
  }
  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .chevron {
    display: inline-flex;
    flex: none;
    width: 0.8rem;
    color: var(--text-muted);
  }
  .actions {
    position: absolute;
    top: 50%;
    right: 0.25rem;
    display: flex;
    opacity: 0;
    transform: translateY(-50%);
    transition: opacity var(--duration-fast);
  }
  .actions button {
    display: flex;
    padding: 0.15rem 0.2rem;
    background: none;
    border: none;
    color: var(--text-muted);
    cursor: pointer;
    transition: color var(--duration-fast);
  }
  .actions button:hover {
    color: var(--text-strong);
  }
  .actions .danger:hover {
    color: var(--danger);
  }
  .row.selected .actions button {
    color: var(--text-primary);
  }
  .row:hover .actions,
  .row:focus-within .actions {
    opacity: 1;
  }
  /* The name fades out under the buttons rather than running into them. */
  .row:hover .name,
  .row:focus-within .name {
    mask-image: linear-gradient(to right, var(--mask-solid) calc(100% - 3.75rem), transparent calc(100% - 2.75rem));
  }
  @media (pointer: coarse) {
    .label {
      min-height: var(--hit);
      padding-right: 4rem;
    }
    .actions {
      opacity: 1;
    }
    .actions button {
      padding: 0.5rem 0.4rem;
    }
  }
</style>
