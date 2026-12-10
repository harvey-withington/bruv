<script lang="ts" module>
  /** An argument as the editor holds it: with an id of its own, for the drag. */
  export interface ArgRow {
    id: string
    value: string
  }
</script>

<script lang="ts">
  import { GripVertical, Plus, X } from 'lucide-svelte'
  import { draggable, dropZone, type DragItem } from '../../lib/dnd.svelte'
  import { t } from '../../lib/i18n'
  import { uuid } from '../../lib/ids'
  import { DROP_END, reorder } from '../../lib/reorder'
  import DropLine from '../DropLine.svelte'

  // An MCP server's arguments, as 1.0 edits them: one field an argument,
  // so nobody thinks about shell quoting, dragged by the grip that shows
  // on hover to change their order (it is positional). Each row has an id
  // of its own for the drag; the arguments themselves are plain strings.
  interface Props {
    rows: ArgRow[]
  }
  let { rows = $bindable() }: Props = $props()

  const ZONE = $props.id()
  const accepts = (item: DragItem): boolean => item.kind === 'mcp-arg' && item.zone === ZONE

  function update(id: string, value: string): void {
    rows = rows.map((row) => (row.id === id ? { ...row, value } : row))
  }
</script>

<div class="args-list" role="list" use:dropZone={{ id: ZONE, accepts, ondrop: (item, before) => (rows = [...reorder(rows, item.id, before)]) }}>
  {#each rows as row (row.id)}
    <DropLine zone={ZONE} before={row.id} />
    <div class="arg-row" role="listitem" use:draggable={{ kind: 'mcp-arg', id: row.id, zone: ZONE, handle: '.arg-drag-handle' }}>
      <span class="arg-drag-handle" title={t('common.drag')}><GripVertical size={14} /></span>
      <input class="field-input mono" type="text" autocomplete="off" spellcheck="false" aria-label={t('mcp.field_args')} placeholder={t('mcp.field_arg_placeholder')} value={row.value} oninput={(event) => update(row.id, event.currentTarget.value)} />
      <button class="row-btn danger" type="button" aria-label={t('mcp.remove_arg')} onclick={() => (rows = rows.filter((each) => each.id !== row.id))}><X size={12} /></button>
    </div>
  {/each}
  <DropLine zone={ZONE} before={DROP_END} />
  <button class="small-btn" type="button" onclick={() => (rows = [...rows, { id: uuid(), value: '' }])}><Plus size={12} /> {t('mcp.add_arg')}</button>
</div>

<style>
  .args-list {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .arg-row {
    display: flex;
    gap: 6px;
    align-items: center;
  }
  /* Revealed on row hover, as 1.0's (EditableChecklist's handle). */
  .arg-drag-handle {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    color: var(--text-faint);
    cursor: grab;
    flex-shrink: 0;
    opacity: 0;
    transition: opacity var(--duration-fast) var(--ease-out);
  }
  .arg-row:hover .arg-drag-handle {
    opacity: 1;
  }
  .field-input {
    flex: 1;
    padding: 6px 10px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: transparent;
    color: var(--text-primary);
    font-size: 13px;
    min-width: 0;
  }
  .field-input:focus {
    outline: none;
    border-color: var(--accent);
  }
  .mono {
    font-family: var(--font-mono);
    font-size: 12px;
  }
  .row-btn {
    background: none;
    border: none;
    cursor: pointer;
    color: var(--text-muted);
    padding: 4px;
    border-radius: 4px;
    line-height: 1;
    display: flex;
    align-items: center;
  }
  .row-btn.danger:hover {
    color: var(--danger);
    background: var(--bg-hover);
  }
  .small-btn {
    display: inline-flex;
    align-self: flex-start;
    align-items: center;
    gap: 5px;
    padding: 4px 10px;
    font-size: 11px;
    border-radius: var(--radius);
    border: 1px solid var(--border);
    background: transparent;
    color: var(--text-primary);
    cursor: pointer;
  }
  .small-btn:hover {
    background: var(--bg-hover);
  }
</style>
