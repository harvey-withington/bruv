<script lang="ts">
  import { t } from '../lib/i18n'
  import InlineEdit from './InlineEdit.svelte'

  // A line or two about something (a vault, a category), shown clamped to
  // two lines and edited in place on click. With nothing written it shows
  // its placeholder, so the way to add a description is always in sight.
  interface Props {
    value: string
    /** What the description is of, for assistive tech and the tooltip. */
    label: string
    placeholder: string
    onsave: (description: string) => void
    /** Told when editing starts and stops, for a parent that must not drag meanwhile. */
    onediting?: (editing: boolean) => void
  }
  let { value, label, placeholder, onsave, onediting }: Props = $props()

  let editing = $state(false)

  function set(next: boolean): void {
    editing = next
    onediting?.(next)
  }
</script>

{#if editing}
  <InlineEdit
    {value}
    {label}
    {placeholder}
    multiline
    selectAll={false}
    oncommit={(next) => {
      set(false)
      onsave(next)
    }}
    oncancel={() => set(false)}
  />
{:else}
  <button class="description" class:empty={!value} title={value || t('description.edit', { label })} aria-label={value ? undefined : label} onclick={() => set(true)}>
    {value || placeholder}
  </button>
{/if}

<style>
  .description {
    display: -webkit-box;
    padding: 0 var(--space-1);
    overflow: hidden;
    background: none;
    border: none;
    color: var(--text-muted);
    font-size: var(--text-sm);
    text-align: left;
    cursor: text;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
  }
  .description.empty {
    font-style: italic;
  }
</style>
