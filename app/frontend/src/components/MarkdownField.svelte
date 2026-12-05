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
    /** Long text is held to a few lines, with a way to see it all; uncapped, it shows in full (the card's description, as in 1.0). */
    capped?: boolean
  }
  let { value, label, placeholder, onsave, editing = $bindable(false), capped = true }: Props = $props()

  let expanded = $state(false)
  let overflowing = $state(false)
  let display = $state<HTMLElement | null>(null)

  $effect(() => {
    void value // re-measure when the text changes
    if (display && capped && !expanded) overflowing = display.scrollHeight > display.clientHeight + 1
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
  <div class="prose" class:capped class:expanded class:overflowing bind:this={display} role="button" tabindex="0" title={t('markdown.edit', { label })} onclick={() => (editing = true)} onkeydown={onKeydown}>
    {#if value}
      <Markdown text={value} ontoggle={onsave} />
    {:else}
      <span class="placeholder">{placeholder}</span>
    {/if}
  </div>
  {#if overflowing || expanded}
    <button class="more" onclick={() => (expanded = !expanded)}>
      {#if expanded}<Minimize2 size={11} />{t('markdown.collapse')}{:else}<Maximize2 size={11} />{t('markdown.expand')}{/if}
    </button>
  {/if}
{/if}

<style>
  /* 1.0's description: a hover background says it can be edited. */
  .prose {
    width: 100%;
    padding: 0.5rem;
    border-radius: 6px;
    color: var(--text-body);
    font-size: 0.9rem;
    line-height: 1.5;
    cursor: text;
    transition: background var(--duration-fast);
  }
  .prose:hover,
  .prose:focus-visible {
    background: var(--bg-elevated);
    outline: none;
  }
  .prose.capped {
    max-height: 200px;
    overflow: auto;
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
  /* 1.0's text block "Show full content" / "Collapse". */
  .more {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.2rem 0;
    background: none;
    border: none;
    color: var(--text-muted);
    font-size: 0.7rem;
    cursor: pointer;
  }
  .more:hover {
    color: var(--accent);
  }
</style>
