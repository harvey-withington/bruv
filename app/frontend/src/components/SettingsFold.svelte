<script lang="ts">
  import { ChevronDown, ChevronRight } from 'lucide-svelte'
  import { untrack, type Snippet } from 'svelte'
  import { settingsFolds } from '../lib/settingsFolds.svelte'

  // One section of a settings tab: its heading, and its fields once it is
  // open. Folded, the heading says how it is set (lib/settingsSummary).
  // Its fields are made the first time it opens (the CLIs' take seconds
  // to check) and only hidden after that, so nothing half done in them is
  // lost. Outside the dialog, or while it is searched, it doesn't fold.
  interface Props {
    id: string
    title: string
    /** How the section is set now, in a few words. */
    summary?: string
    /** Open when the dialog opens. */
    startsOpen?: boolean
    children: Snippet
  }
  let { id, title, summary = '', startsOpen = false, children }: Props = $props()

  const uid = $props.id()
  const folds = settingsFolds()
  const open = $derived(folds?.isOpen(id) ?? true)
  let made = $state(false)

  $effect(() => untrack(() => folds?.add(id, startsOpen)))
  $effect(() => {
    if (open) made = true
  })
</script>

<section aria-labelledby="{uid}-title">
  {#if folds && !folds.searching}
    <button class="field-section-label head" aria-expanded={open} aria-labelledby="{uid}-title" aria-describedby={open || !summary ? undefined : `${uid}-summary`} onclick={() => folds.toggle(id)}>
      {#if open}<ChevronDown size={14} />{:else}<ChevronRight size={14} />{/if}
      <span class="title" id="{uid}-title">{title}</span>
      {#if !open && summary}<span class="summary" id="{uid}-summary" title={summary}>{summary}</span>{/if}
    </button>
  {:else}
    <div class="field-section-label" id="{uid}-title">{title}</div>
  {/if}
  {#if open || made}
    <div class="body" hidden={!open}>{@render children()}</div>
  {/if}
</section>

<style>
  section,
  .body {
    display: flex;
    flex-direction: column;
    gap: 0.85rem;
    min-width: 0;
  }
  .body[hidden] {
    display: none;
  }
  .head {
    display: flex;
    align-items: center;
    gap: 0.35rem;
    width: 100%;
    margin: 0;
    padding: 0.35rem 0;
    background: none;
    border-width: 0 0 1px;
    font-family: inherit;
    text-align: left;
    cursor: pointer;
    transition: color var(--duration-fast);
  }
  .head:hover,
  .head:focus-visible {
    color: var(--text-primary);
  }
  .head :global(svg) {
    flex: none;
  }
  .title {
    flex: none;
    max-width: 60%;
  }
  .summary {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    color: var(--text-secondary);
    font-size: 0.75rem;
    font-weight: 400;
    letter-spacing: normal;
    text-align: right;
    text-overflow: ellipsis;
    text-transform: none;
    white-space: nowrap;
  }
  /* No room beside the title on a phone: the summary goes under it. */
  @media (max-width: 640px) {
    .head {
      flex-wrap: wrap;
      row-gap: 0.15rem;
    }
    .title {
      flex: 1;
      max-width: none;
    }
    .summary {
      flex: 0 0 100%;
      padding-left: calc(14px + 0.35rem);
      text-align: left;
      white-space: normal;
    }
  }
  @media (pointer: coarse) {
    .head {
      min-height: var(--hit);
    }
  }
</style>
