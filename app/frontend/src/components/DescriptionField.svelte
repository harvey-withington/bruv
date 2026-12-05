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
  <span class="editor">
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
  </span>
{:else}
  <button class="description" class:empty={!value} title={value || t('description.edit', { label })} aria-label={value ? undefined : label} onclick={() => set(true)}>
    {value || placeholder}
  </button>
{/if}

<style>
  /* As 1.0's column description; what holds it may set --description-size, -color, -font and -padding. */
  .description {
    display: -webkit-box;
    width: 100%;
    padding: var(--description-padding, 0.1rem 0.2rem);
    overflow: hidden;
    background: none;
    border: none;
    border-radius: 3px;
    color: var(--description-color, var(--text-muted));
    font-family: var(--description-font, inherit);
    font-size: var(--description-size, 0.7rem);
    line-height: 1.3;
    text-align: left;
    cursor: pointer;
    transition: color var(--duration-normal);
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
  }
  /* 1.0's description box: as small as the text it edits. */
  .editor {
    display: flex;
    width: 100%;
  }
  .editor :global(.field) {
    padding: 0.2rem 0.35rem;
    background: var(--bg-elevated);
    border-radius: 4px;
    font-family: var(--description-font, inherit);
    font-size: var(--description-size, 0.7rem);
    line-height: 1.3;
  }
  .description:hover {
    color: var(--text-secondary);
  }
  .description.empty {
    color: color-mix(in srgb, var(--description-color, var(--text-muted)) 50%, transparent);
    font-style: italic;
  }
</style>
