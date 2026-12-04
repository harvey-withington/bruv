<script lang="ts">
  import type { Snippet } from 'svelte'
  import { t } from '../lib/i18n'
  import LoadError from './LoadError.svelte'

  // One column of the Inbox: its heading and count, then whichever of
  // these applies: it couldn't load, it is loading, it has nothing, or
  // its content.
  interface Props {
    title: string
    count: string | number
    /** Buttons beside the heading. */
    tools?: Snippet
    /** Why it couldn't load; '' when it could. */
    failure: string
    onretry: () => void
    loading: boolean
    /** What to say when there is nothing to show; '' when there is something. */
    empty: string
    children: Snippet
  }
  let { title, count, tools, failure, onretry, loading, empty, children }: Props = $props()

  const headingId = $props.id()
</script>

<section class="column" aria-labelledby={headingId}>
  <header>
    <h2 id={headingId}>{title}</h2>
    <span class="count">{count}</span>
    {#if tools}<span class="tools">{@render tools()}</span>{/if}
  </header>
  {#if failure}
    <LoadError message={failure} {onretry} />
  {:else if loading}
    <p class="note">{t('common.loading')}</p>
  {:else if empty}
    <p class="note">{empty}</p>
  {:else}
    {@render children()}
  {/if}
</section>

<style>
  .column {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    min-width: 0;
    min-height: 0;
    height: 100%;
  }
  header {
    display: flex;
    flex: none;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--hit);
  }
  h2 {
    margin: 0;
    color: var(--text-muted);
    font-size: var(--text-sm);
    font-weight: 600;
    /* As tall as a button, so the headings line up when a column's tools wrap under its own. */
    line-height: var(--hit);
    text-transform: uppercase;
  }
  .count {
    padding: 0 var(--space-2);
    background: var(--bg-subtle);
    border-radius: 999px;
    color: var(--text-secondary);
    font-size: var(--text-sm);
  }
  .tools {
    display: flex;
    flex-wrap: wrap;
    gap: var(--space-2);
    margin-left: auto;
  }
  .note {
    display: grid;
    flex: 1;
    place-content: center;
    margin: 0;
    padding: var(--space-4) 0;
    color: var(--text-muted);
    text-align: center;
  }
</style>
