<script lang="ts">
  import { ChevronRight } from 'lucide-svelte'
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
  const folding = $derived(folds !== undefined && !folds.searching)
  let made = $state(false)

  $effect(() => untrack(() => folds?.add(id, startsOpen)))
  $effect(() => {
    if (open) made = true
  })
</script>

<section class="settings-fold" class:folds={folding} aria-labelledby="{uid}-title">
  <div class="head">
    <h3 id="{uid}-title">
      {#if folding}
        <button aria-expanded={open} aria-describedby={open || !summary ? undefined : `${uid}-summary`} onclick={() => folds?.toggle(id)}>
          <span class="chevron" class:open><ChevronRight size={15} /></span>{title}
        </button>
      {:else}{title}{/if}
    </h3>
    {#if !open && summary}<span class="summary" id="{uid}-summary" title={summary}>{summary}</span>{/if}
  </div>
  {#if open || made}
    <div class="body" hidden={!open}>{@render children()}</div>
  {/if}
</section>

<style>
  section {
    min-width: 0;
  }
  /* Sections follow on from one another, a line between them, whatever the gap where they are. */
  :global(.settings-fold) + section {
    margin-top: calc(-1 * var(--settings-gap, 0px));
    border-top: 1px solid var(--border-muted);
  }
  .head {
    position: relative;
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-height: 44px;
    border-radius: 6px;
  }
  .folds .head:hover {
    background: var(--bg-subtle);
  }
  h3 {
    flex: none;
    max-width: 60%;
    margin: 0;
    color: var(--text-primary);
    font-size: var(--text-md);
    font-weight: 700;
  }
  button {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    padding: 0;
    background: none;
    border: none;
    color: inherit;
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  /* The whole row is the button's. */
  button::after {
    content: '';
    position: absolute;
    inset: 0;
    border-radius: inherit;
  }
  button:focus-visible {
    outline: none;
  }
  button:focus-visible::after {
    border-radius: 6px;
    outline: 2px solid var(--accent);
    outline-offset: -2px;
  }
  .chevron {
    display: flex;
    flex: none;
    color: var(--text-muted);
    transition: transform var(--duration-fast);
  }
  .chevron.open {
    transform: rotate(90deg);
  }
  .summary {
    flex: 1;
    min-width: 0;
    padding-right: var(--space-2);
    overflow: hidden;
    color: var(--text-secondary);
    font-size: 0.8rem;
    text-align: right;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .body {
    display: flex;
    flex-direction: column;
    gap: 0.85rem;
    min-width: 0;
    padding: var(--space-1) 0 var(--space-4);
  }
  /* Under the title, past the chevron. */
  .folds .body {
    padding-left: calc(15px + var(--space-2));
  }
  .body[hidden] {
    display: none;
  }
  /* On a phone the summary goes under the title, and the fields have the full width. */
  @media (max-width: 640px) {
    .head {
      flex-direction: column;
      align-items: stretch;
      justify-content: center;
      gap: 2px;
      padding: var(--space-2) 0;
    }
    h3 {
      max-width: none;
    }
    .summary {
      flex: none;
      padding-left: calc(15px + var(--space-2));
      text-align: left;
      white-space: normal;
    }
    .folds .body {
      padding-left: 0;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .chevron {
      transition: none;
    }
  }
</style>
