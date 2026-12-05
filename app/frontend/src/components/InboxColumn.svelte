<script lang="ts">
  import type { Snippet } from 'svelte'
  import { t } from '../lib/i18n'
  import LoadError from './LoadError.svelte'

  // One column of the Inbox, as 1.0 drew it: a small uppercase heading
  // that stays put while the column scrolls, then whichever of these
  // applies: it couldn't load, it is loading, it has nothing, or its
  // content.
  interface Props {
    title: string
    /** Buttons beside the heading. */
    tools?: Snippet
    /** Why it couldn't load; '' when it could. */
    failure: string
    onretry: () => void
    loading: boolean
    /** What to say when there is nothing to show; '' when there is something. */
    empty: string
    /** The empty line in the fainter colour 1.0 used for an empty feed. */
    faint?: boolean
    /** Offers Clear search under the empty line, for a search that matched nothing. */
    onclear?: () => void
    children: Snippet
  }
  let { title, tools, failure, onretry, loading, empty, faint = false, onclear, children }: Props = $props()

  const headingId = $props.id()
</script>

<section class="inbox-col" aria-labelledby={headingId}>
  <div class="col-heading-row">
    <h2 class="col-heading" id={headingId}>{title}</h2>
    {#if tools}{@render tools()}{/if}
  </div>
  {#if failure}
    <LoadError message={failure} {onretry} />
  {:else if loading}
    <p class="col-note">{t('inbox.loading')}</p>
  {:else if empty && onclear}
    <div class="col-empty-filtered">
      <p>{empty}</p>
      <button class="clear-search-btn" onclick={onclear}>{t('inbox.filter_clear')}</button>
    </div>
  {:else if empty}
    <p class="col-note" class:faint>{empty}</p>
  {:else}
    {@render children()}
  {/if}
</section>

<style>
  .inbox-col {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    height: 100%;
    padding-right: 0.35rem;
    padding-bottom: 1rem;
    overflow-x: hidden;
    overflow-y: auto;
  }
  .col-heading-row {
    position: sticky;
    top: 0;
    z-index: 1;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding-top: 0.25rem;
    padding-bottom: 0.4rem;
    background: var(--bg-base);
  }
  .col-heading {
    margin: 0;
    padding: 0 0.1rem;
    color: var(--text-secondary);
    font-size: 0.8rem;
    font-weight: 600;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }
  .col-note {
    margin: 0;
    color: var(--text-muted);
    font-size: 0.88rem;
    animation: fade-in var(--duration-moderate) var(--ease-out);
  }
  .col-note.faint {
    color: var(--text-faint);
  }
  .col-empty-filtered {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.4rem;
    padding: 1.5rem 0.5rem;
    text-align: center;
  }
  .col-empty-filtered p {
    margin: 0;
    color: var(--text-muted);
    font-size: 0.8rem;
  }
  .clear-search-btn {
    padding: 0.2rem 0.6rem;
    background: var(--bg-surface);
    border: 1px solid var(--border-muted);
    border-radius: 4px;
    color: var(--accent);
    font-size: 0.72rem;
    cursor: pointer;
    transition: background 0.15s;
  }
  .clear-search-btn:hover {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-color);
  }
</style>
