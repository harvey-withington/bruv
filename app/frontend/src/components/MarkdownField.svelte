<script lang="ts">
  import { Maximize2, Minimize2 } from 'lucide-svelte'
  import { t } from '../lib/i18n'
  import InlineEdit from './InlineEdit.svelte'
  import Markdown from './Markdown.svelte'

  // A piece of prose, shown as Markdown and edited in place: click it (or
  // press Enter on it) to edit, Enter saves, Escape cancels. Tasks in it
  // tick without opening the editor. Long text is capped, with a way to
  // see it all.
  interface Props {
    value: string
    /** What the field is, for assistive tech. */
    label: string
    placeholder: string
    onsave: (text: string) => void
    editing?: boolean
  }
  let { value, label, placeholder, onsave, editing = $bindable(false) }: Props = $props()

  let expanded = $state(false)
  let overflowing = $state(false)
  let display = $state<HTMLElement | null>(null)

  $effect(() => {
    void value // re-measure when the text changes
    if (display && !expanded) overflowing = display.scrollHeight > display.clientHeight + 1
  })

  function onKeydown(event: KeyboardEvent): void {
    if (event.target !== event.currentTarget || (event.key !== 'Enter' && event.key !== ' ')) return
    event.preventDefault()
    editing = true
  }

  function commit(text: string): void {
    editing = false
    onsave(text)
  }
</script>

{#if editing}
  <InlineEdit {value} {label} {placeholder} multiline raw mention rows={4} selectAll={false} oncommit={commit} oncancel={() => (editing = false)} />
{:else}
  <div class="prose" class:expanded class:overflowing bind:this={display} role="button" tabindex="0" title={t('markdown.edit', { label })} onclick={() => (editing = true)} onkeydown={onKeydown}>
    {#if value}
      <Markdown text={value} ontoggle={onsave} />
    {:else}
      <span class="placeholder">{placeholder}</span>
    {/if}
  </div>
  {#if overflowing || expanded}
    <button class="more" onclick={() => (expanded = !expanded)}>
      {#if expanded}<Minimize2 size={12} />{t('markdown.collapse')}{:else}<Maximize2 size={12} />{t('markdown.expand')}{/if}
    </button>
  {/if}
{/if}

<style>
  .prose {
    width: 100%;
    max-height: 200px;
    overflow: auto;
    padding: var(--space-1);
    border: 1px solid transparent;
    border-radius: var(--radius-sm);
    color: var(--text-body);
    cursor: text;
  }
  .prose:hover,
  .prose:focus-visible {
    border-color: var(--border);
    outline: none;
  }
  .prose.expanded {
    max-height: none;
  }
  .prose.overflowing:not(.expanded) {
    mask-image: linear-gradient(to bottom, black calc(100% - 32px), transparent);
  }
  .placeholder {
    color: var(--text-faint);
    font-style: italic;
  }
  .more {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    align-self: flex-start;
    padding: 0 var(--space-1);
    background: none;
    border: none;
    color: var(--text-muted);
    font-size: var(--text-sm);
    cursor: pointer;
  }
  .more:hover {
    color: var(--text-primary);
  }
</style>
