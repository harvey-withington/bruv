<script lang="ts">
  import { Plus, X } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import { layer } from '../lib/layers'
  import { addTags, removeTag } from '../lib/tags'

  // A short list of words kept as chips: type one and press Enter (or the
  // plus) to add it, press a chip's X to take it off. A word already there,
  // in any case, is not added twice.
  interface Props {
    values: readonly string[]
    /** What the field adds, for assistive tech. */
    label: string
    placeholder?: string
    onchange: (values: string[]) => void
  }
  let { values, label, placeholder = '', onchange }: Props = $props()

  let draft = $state('')
  let focused = $state(false)
  const typed = $derived(draft.trim() !== '')

  function add(): void {
    const next = addTags(values, draft)
    draft = ''
    if (next !== values) onchange([...next])
  }

  // While something is typed, Enter adds it and Escape empties the field;
  // otherwise both are the dialog's.
  function onEnter(event: KeyboardEvent): boolean | void {
    add()
    if (event.ctrlKey || event.metaKey) return false // and on to the dialog, which saves
  }
</script>

<div class="chips">
  {#each values as value (value)}
    <span class="chip">
      <span class="name">{value}</span>
      <button type="button" title={t('chips.remove', { name: value })} aria-label={t('chips.remove', { name: value })} onclick={() => onchange([...removeTag(values, value)])}><X size={12} /></button>
    </span>
  {/each}
</div>
<div class="add" use:layer={{ enabled: focused && typed, onEscape: () => void (draft = ''), onEnter }}>
  <input class="field" type="text" aria-label={label} {placeholder} enterkeyhint="done" bind:value={draft} onfocus={() => (focused = true)} onblur={() => (focused = false)} />
  <button class="icon-btn" type="button" disabled={!typed} title={t('common.add')} aria-label={t('common.add')} onclick={add}><Plus size={16} /></button>
</div>

<style>
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-1);
  }
  .chips:empty {
    display: none;
  }
  .chip {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    min-width: 0;
    padding: 0 var(--space-1) 0 var(--space-2);
    background: var(--bg-subtle);
    border-radius: var(--radius-sm);
    color: var(--text-body);
    font-size: var(--text-sm);
    line-height: 1.6rem;
  }
  .name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .chip button {
    display: grid;
    place-items: center;
    padding: 4px;
    background: none;
    border: none;
    border-radius: 50%;
    color: inherit;
    cursor: pointer;
    opacity: 0.7;
  }
  .chip button:hover {
    opacity: 1;
  }
  .add {
    display: flex;
    gap: var(--space-1);
  }
  .add .field {
    flex: 1;
    min-width: 0;
  }
</style>
